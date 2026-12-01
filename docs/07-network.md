# 高性能网络：带宽建模与 IP 容量感知（P4）

本文描述网络语义的口径：节点出口带宽建模、Pod IP 容量感知、配额与执行边界。实现位于 `pkg/schedcore`、`internal/decision/capacity`、`internal/api`。

## 1. 范围红线

遵循 `docs/00-freeze.md`：**不做 CNI / Service 转发 / 网络底层诊断，不做限速落地**（限速需要 TC/cgroup，属网络底层）。P4 的全部输出是调度决策语义与建议：

- 带宽是"request 式占用"：节点注解声明容量，负载声明需求，调度器做可行性判断；
- IP 容量是"placement 式检查"：防止把 Pod 派到 IP 已满的节点；
- 不采集网卡吞吐、不配置限速、不诊断网络故障。

## 2. 带宽建模

- `Resources` 加 `NetMbps int64`（第五维，Mbps）。
- 节点容量来源**仅** node annotation `kubearbiter.io/net-egress-mbps`（缺失或非法按 0）。不建模为 allocatable 扩展资源，避免依赖设备插件/CNI 上报。
- **0 = 未声明 = 不限**：带宽维只在节点显式声明容量时参与决策（过滤、DRF 主导份额、s_pack 打分）。未声明带宽的集群行为与 P3 完全一致。
- 过滤报因固定顺序：CPU → 内存 → GPU → NET → IP（`INSUFFICIENT_NET`，evidence 含 remaining/request）。
- DRF 水位法、FIFO/HARD_QUOTA 分配器逐维贯通（同 GPU 模式）；`dominantShare` 的带宽维只在集群总容量 > 0 时参与。
- s_pack 打分：带宽余量比在容量 > 0 时并入打包维度平均。

## 3. Pod IP 容量

- `NodeView` 增加 `MaxPods`（Pod IP 容量）与 `IPUsedPods`（占用 IP 的 Pod 数 = PodCount − hostNetwork Pod）。
- `MaxPods` 来源：注解 `kubearbiter.io/max-pods` 优先，缺省取 `node.Status.Allocatable["pods"]`（kubelet 按 maxPods 配置算好，kubeadm 默认 110）；两者都缺时为 0 = 不检查。
- 单副本过滤：`IPUsedPods+1 > MaxPods` → `INSUFFICIENT_IP_CAPACITY`（evidence 含 max_pods/ip_used/ip_free）。**按单副本判定**，与 CPU/内存/GPU 的单副本语义一致；多副本的部分装箱由 gang 的逐节点 cap 负责（`PlaceGang` 里 `cap = min(cap, MaxPods−IPUsedPods)`）。
- 假定新增 Pod 均占用 IP（Workload 不建模 hostNetwork 需求，控制改动面）。
- 节点 API（`/api/v1/capacity/nodes`）返回 `max_pods` / `ip_used` / `ip_usage_ratio`，前端节点页显示 IP 使用率。

## 4. 租户配额（逐维 0 = 不限）

- `quotas.resource` 增加 `'net'`（0006 迁移幂等；既有租户补 hard=0 行）。hard 对 net 的单位是 Mbps。
- **配额逐维检查且每维仅在 hard > 0 时生效**：0 表示"不限"，不会因为没有配额行就拒绝带该维 request 的负载（P3 的 GPU 维同步修正为该语义）。
- 超限 evidence 含 quota_net_mbps / after_net_mbps。

## 5. 契约与哈希

- `Resources` JSON 增加 `net_mbps`（ResourcePair/NodeCapacity schema 同步）；快照哈希随 Nodes 自动纳入 NetMbps 与 MaxPods/IPUsedPods——存量集群首次打注解/统计 IP 后哈希一次性漂移，属正确语义变化。
- 决策 evidence `schema_version` 自 P4 起为 **3**。
- actuator 不注入任何带宽/IP 相关对象（无需落地的 K8s 原生概念），执行链路不变。

## 6. 验证方式

节点打注解即可验证全链路（无需真实网卡能力）：

```powershell
kubectl patch node ka-w2 --type=merge `
  -p '{"metadata":{"annotations":{"kubearbiter.io/net-egress-mbps":"1000"}}}'
```

- 模拟 net_mbps=500×2 副本 → 成功；3000 单副本 → INSUFFICIENT_NET；
- 未打注解的节点 net 维跳过；
- IP：`kubectl get node -o custom-columns=NAME:.metadata.name,PODS:.status.allocatable.pods`（预期 110），IP 用满的节点被 INSUFFICIENT_IP_CAPACITY 过滤，gang 装箱不超过单节点 IP 余量。

## 7. 限制

- 带宽是声明式 request，不代表实测流量；节点实际上行拥塞由 AIOps 的节点级指标间接体现（CPU/负载），不做网卡级监控（留待 P5 若引入 metrics-server/node-exporter 再评估）。
- IP 容量假定 1 Pod = 1 IP；IPv6 双栈、hostNetwork 需求、多网卡 podIPs 场景未建模。
- 带宽不做方向区分（出口单一值）；未来可扩展 ingress/egress 两维。
- MaxPods 缺省来自 allocatable.pods，与 CNI 的实际 IP 分配能力（如 /24 前缀 254 − 网关）可能不一致；需要精确时用 `kubearbiter.io/max-pods` 注解覆盖。
