package schedcore

import "testing"

// TestFilterNetOnlyOnDeclaredNodes 验证带宽语义：仅在节点声明了容量
// （Allocatable.NetMbps > 0）时检查；未声明 = 不限，任何 request 放行。
func TestFilterNetOnlyOnDeclaredNodes(t *testing.T) {
	declared := Node{
		Name: "net-a", Ready: true,
		Allocatable: Resources{CPUMilli: 8000, MemBytes: 16 << 30, NetMbps: 1000},
	}
	undeclared := Node{
		Name: "net-b", Ready: true,
		Allocatable: Resources{CPUMilli: 8000, MemBytes: 16 << 30},
	}
	wl := Workload{Replicas: 1, Requests: Resources{CPUMilli: 500, MemBytes: 1 << 30, NetMbps: 3000}}
	ctx := ClusterContext{Nodes: []Node{declared, undeclared}, TopologyCounts: map[string]int{}}

	if ok, reason, _ := filterNode(ctx, wl, declared); ok {
		t.Fatal("声明 1000Mbps 但请求 3000Mbps 应被过滤")
	} else if reason != ReasonInsufficientNet {
		t.Fatalf("reason = %s, 想要 INSUFFICIENT_NET", reason)
	}
	if ok, reason, _ := filterNode(ctx, wl, undeclared); !ok {
		t.Fatalf("未声明带宽的节点应放行，实际被拒: %s", reason)
	}
}

// TestFilterIPCapacity 验证 IP 容量：单副本都放不下（IPUsed+1 > MaxPods）时拒绝；
// 还有余量时放行（多副本的部分装箱由 gang cap 负责）；MaxPods=0（未知）时不检查。
func TestFilterIPCapacity(t *testing.T) {
	node := Node{
		Name: "ip-a", Ready: true,
		Allocatable: Resources{CPUMilli: 8000, MemBytes: 16 << 30},
		MaxPods:     110, IPUsedPods: 110, // IP 已用满
	}
	wl := Workload{Replicas: 1, Requests: Resources{CPUMilli: 500, MemBytes: 1 << 30}}
	ctx := ClusterContext{Nodes: []Node{node}, TopologyCounts: map[string]int{}}

	if ok, reason, ev := filterNode(ctx, wl, node); ok {
		t.Fatal("110/110 已无空闲 IP 应被过滤")
	} else if reason != ReasonInsufficientIP {
		t.Fatalf("reason = %s, 想要 INSUFFICIENT_IP_CAPACITY", reason)
	} else if ev["ip_free"].(int64) != 0 {
		t.Fatalf("ip_free = %v, 想要 0", ev["ip_free"])
	}

	// 还有 2 个 IP 时单副本放行（replicas=3 的部分可行性由 gang cap 处理）。
	node.IPUsedPods = 108
	if ok, reason, _ := filterNode(ctx, wl, node); !ok {
		t.Fatalf("108+1 ≤ 110 应放行: %s", reason)
	}

	// MaxPods 未知 → 不检查。
	unknown := node
	unknown.MaxPods = 0
	unknown.IPUsedPods = 200
	if ok, reason, _ := filterNode(ctx, wl, unknown); !ok {
		t.Fatalf("MaxPods=0 表示未知，应放行: %s", reason)
	}
}

// TestPlaceGangIPCappedAssignment 验证 gang 装箱受 IP 余量 cap：
// 节点 CPU 够放 6 份，但 IP 只剩 2 个 → 该节点最多 2 副本。
func TestPlaceGangIPCappedAssignment(t *testing.T) {
	nodes := []Node{
		{
			Name: "n1", Ready: true,
			Allocatable: Resources{CPUMilli: 6000, MemBytes: 16 << 30},
			MaxPods:     110, IPUsedPods: 108, // 仅剩 2 个 IP
		},
		{
			Name: "n2", Ready: true,
			Allocatable: Resources{CPUMilli: 6000, MemBytes: 16 << 30},
			MaxPods:     110, IPUsedPods: 100, // 剩 10 个
		},
	}
	wl := Workload{Replicas: 6, Requests: Resources{CPUMilli: 500, MemBytes: 1 << 30}}
	ctx := ClusterContext{
		Nodes: nodes, Capacity: Resources{CPUMilli: 12000, MemBytes: 32 << 30},
		MetricsKnown: false, MinPendingPod: Resources{CPUMilli: 100},
		Tenants: map[string]TenantState{}, TopologyCounts: map[string]int{},
	}

	d, err := PlaceGang(ctx, wl, Weights{CPU: 1}, 6)
	if err != nil {
		t.Fatalf("PlaceGang: %v", err)
	}
	if d.Status != StatusOK {
		t.Fatalf("Status = %s, 想要 OK", d.Status)
	}
	byNode := map[string]int{}
	for _, a := range d.Assignments {
		byNode[a.Node] = a.Replicas
	}
	if byNode["n1"] != 2 {
		t.Fatalf("n1 副本 = %d, 想要 2（IP cap）", byNode["n1"])
	}
	if byNode["n2"] != 4 {
		t.Fatalf("n2 副本 = %d, 想要 4", byNode["n2"])
	}
}

// TestQuotaPerDimZeroMeansUnlimited 验证配额逐维语义：hard=0 的维不参与
// 拒绝（0 = 不限）。只设 CPU 配额的租户申请 GPU 负载不应被拒。
func TestQuotaPerDimZeroMeansUnlimited(t *testing.T) {
	node := Node{Name: "a", Ready: true, Allocatable: Resources{CPUMilli: 8000, MemBytes: 16 << 30, GPU: 4}}
	ctx := ClusterContext{
		Nodes: []Node{node}, TopologyCounts: map[string]int{},
		Tenants: map[string]TenantState{
			"t1": {
				ID: "t1", Weight: 1,
				Quota: Resources{CPUMilli: 2000}, // 其余维 0 = 不限
			},
		},
	}
	wl := Workload{Replicas: 1, TenantID: "t1", Requests: Resources{CPUMilli: 500, MemBytes: 1 << 30, GPU: 2}}

	if ok, reason, _ := filterNode(ctx, wl, node); !ok {
		t.Fatalf("CPU 配额内、GPU 无配额应放行: %s", reason)
	}

	// CPU 超配仍应拒绝。
	wlBig := Workload{Replicas: 5, TenantID: "t1", Requests: Resources{CPUMilli: 500, MemBytes: 1 << 30}}
	if ok, reason, ev := filterNode(ctx, wlBig, node); ok {
		t.Fatal("CPU 超配应被拒")
	} else if reason != ReasonTenantQuotaExceeded {
		t.Fatalf("reason = %s, 想要 TENANT_QUOTA_EXCEEDED", reason)
	} else if ev["after_cpu_milli"].(int64) != 2500 {
		t.Fatalf("after_cpu_milli = %v, 想要 2500", ev["after_cpu_milli"])
	}
}

// TestDominantShareNetDimension 验证 DRF 主导份额的带宽维：仅声明了容量的
// 集群参与，未声明不参与。
func TestDominantShareNetDimension(t *testing.T) {
	cap := Resources{CPUMilli: 1000, NetMbps: 1000}
	got := dominantShare(Resources{CPUMilli: 500, NetMbps: 500}, cap)
	if got != 0.5 {
		t.Fatalf("dominantShare = %v, 想要 0.5", got)
	}
	noNet := Resources{CPUMilli: 1000}
	if got := dominantShare(Resources{CPUMilli: 100, NetMbps: 99999}, noNet); got != 0.1 {
		t.Fatalf("无带宽容量时应只算 CPU: %v, 想要 0.1", got)
	}
}
