# 版本锁（M1 回填）

- 回填日期：2026-11-22
- 规则（`docs/00-freeze.md` §4）：只记录实测输出，不凭记忆填写；未安装项标为"待安装"，不得预填版本。
- 校验环境：Windows 11，本机 shell（部分命令需完整路径，因当前 shell 的 PATH 未刷新）。

## 1. 已安装组件

| 组件 | 实际版本 | 安装日期 | 校验命令与实测输出 |
|---|---|---|---|
| Go | go1.27.4 windows/amd64 | 2026-11-22（M0 已装） | `go version` → `go version go1.27.4 windows/amd64` |
| Git | 2.56.1.windows.1 | 2026-11-22（M0 已装） | `git --version` → `git version 2.56.1.windows.1` |
| gcc (mingw-w64) | 16.2.0 (UCRT, posix-seh, Brecht Sanders r3) | 2026-11-22（M0 已装） | `gcc --version` → `gcc.exe (MinGW-W64 x86_64-ucrt-posix-seh, built by Brecht Sanders, r3) 16.2.0` |
| kubectl | v1.37.2（Kustomize v5.8.1） | 2026-11-22 | `kubectl version --client` → `Client Version: v1.37.2` |
| Helm | v3.20.0（go1.25.6，GitTreeState=clean） | 2026-11-22 | `helm version` → `version.BuildInfo{Version:"v3.20.0", ...}` |
| Python | 3.13.17 | 2026-11-22 | `python --version` → `Python 3.13.17` |
| Kubernetes 集群（kubeadm） | v1.37.2，4 节点 | 2026-12-01 | `kubectl get nodes` → ka-cp1（control-plane）/ ka-w1 / ka-w2 / ka-w3 均 Ready，v1.37.2 |
| containerd | 2.2.1 | 2026-11-23 | 节点 `CONTAINER-RUNTIME` 列 → `containerd://2.2.1` |
| Flannel | v0.28.11 | 2026-12-01 | `kubectl -n kube-flannel get ds` → 4/4 READY |
| arbiter-api 镜像 | `docker.io/kubearbiter/arbiter-api:0.9.18`（单层 OCI，内嵌 Vue 控制台 + AIOps 底座 + 负载预测 + GPU/gang 调度 + 网络带宽/IP 容量；根路径 `/` 默认跳转改为「监控大盘」，与侧栏首页顺序一致；manifest `sha256:cf75ae17e1cc041124002fc540291b8479ce4c15991888378eed1839dfbe0b6e`） | 2026-12-02 | 四节点 ctr import（manifest 一致）→ `kubectl -n kubearbiter set image deploy/arbiter-api` 滚动完成；实测线上 `index-BxbHTkCl.js` 内 `redirect:"/monitor"` |
| 上一版镜像 | `docker.io/kubearbiter/arbiter-api:0.9.17`，manifest `sha256:f8b165e8086323ab684efd6c624e38efdaf409b39bc0141fc83aa3cbc2b875a8`，2026-12-02 部署 | 2026-12-02 | 侧栏导航按「监控大盘 → 节点与容量 → 模拟工作台 → 任务与审计 → 异常事件 → 策略管理 → 公平性与历史 → 容量预测 → SLO 治理」重排，「预测与容量」更名为「容量预测」 |
| 更早版本 | `docker.io/kubearbiter/arbiter-api:0.9.16`，manifest `sha256:31bdca1541dd3d997958fc2f81420d22c22b5614510a94ff2a8886acb5dbcb1c` | 2026-12-02 | 异常事件详情改为「基本信息 → 观测事实 → 诊断推断 → 恢复动作」；修复 ka-w3 `cni0` 残留地址后 `IMAGE_PULL_BACKOFF` 自动 RESOLVED，健康分回到 100 |
| 更早版本 | `docker.io/kubearbiter/arbiter-api:0.9.15`，manifest `sha256:37f2fa34c27d30b2fb7924fce7d63a3e2543d255c7011ead298c74163723744b` | 2026-12-02 | 修复快照哈希误判 `DECISION_STALE`：`Hash(snap)` 剔除 `Usage/UsageKnown` 与 `TakenAt`，只保留结构性状态 |
| 上一版镜像 | `docker.io/kubearbiter/arbiter-api:0.9.14`，manifest `sha256:380ec96e2f74d46ecc0a7e31bca539b9819db8b652162927a5228f17da07eaa2`，2026-12-02 部署 | 2026-12-02 | `placement_decisions` 增加 `workload_spec JSONB`（迁移 0007）：此前只存 workload 名字/命名空间，读回时 replicas/requests 全为 0，审批面板与执行器拿不到真实资源需求 |
| 更早版本 | `docker.io/kubearbiter/arbiter-api:0.9.13`，manifest `sha256:23bb68dac587a43337cb7a327d67aa91ee642b6065144b3c6747d1c1fb5f9c19`，2026-12-01 部署 | 2026-12-01 | 贡献算式因数精度提升——权重 1 位小数、得分 4 位小数，算式可肉眼核对 |
| 更早版本（0.9.7–0.9.12） | 0.9.12 `sha256:4c0117b8…`（贡献条与悬浮提示统一两位小数）；0.9.11 `sha256:bf7291cc…`（条形图分数 toFixed(2)）；0.9.10 `sha256:14c58b48…`（修复 NodesView 缺 `pct` 导入的整页白屏、模拟页两栏等高）；0.9.9 `sha256:4b47fb0d…`（大盘 8 卡、异常事件时间筛选、镜像引用带 `docker.io` 前缀）；0.9.8 `sha256:fade888f…`（等待任务卡与时间筛选，导入曾因缺前缀 ImagePullBackOff）；0.9.7 `sha256:b7e6b07f…`（P4 网络维 E2E：INSUFFICIENT_NET、max_pods/ip_used/net_mbps） | 2026-11-27 ~ 12-01 | 详见 `git log`；0.9.7 部署前已执行 0004/0005/0006 迁移 |
| 前端构建链 | Node 22.13.0（便携版）+ Vite 6 + Vue 3 + ECharts | 2026-11-23 | `npm run build` 输出到 `internal/webui/dist`，随 `go build` 嵌入二进制；路由懒加载 + ECharts 按需注册，构建产物从单包 1.25 MB 拆为入口 20 kB / vendor 110 kB / echarts 605 kB |

> Helm 说明：winget 默认装到 v4.3.2，与冻结包"Helm 3.x 稳定版"冲突，已卸载并改装 v3.20.0。
> kubectl/helm 二进制位于 `%LOCALAPPDATA%\Microsoft\WinGet\Packages\...`，当前 shell 的 PATH 需重开后才生效。
> Python 说明：安装到 `%LOCALAPPDATA%\Programs\Python\Python313\`，仅用于 `scripts/analysis/` 离线统计，不参与服务构建与部署。
> 数据库迁移：0001–0006 于 2026-11-27 前完成；**0007（`workload_spec JSONB`）于 2026-12-02 在 `kubearbiter/postgres-0` 内执行**（`kubectl exec ... psql`，输出 `ALTER TABLE`），必须先于 0.9.14+ 镜像滚动，否则新代码查询该列会报错。
> 执行语义：`PLACEMENT_APPLY` 不创建 workload，目标 Deployment 必须已存在；执行器只做 dry-run 校验 + nodeAffinity 注入。E2E 验证：`team-c/sidescar` 注入 `kubernetes.io/hostname In [ka-w3]` 后，新副本被调度到 ka-w3。
> 集群 CNI（2026-12-02）：ka-w3 的 `cni0` 残留旧网段 `10.244.1.1/24`，与 flannel `FLANNEL_SUBNET=10.244.3.1/24` 冲突，新 Pod 一直 `ContainerCreating`（`FailedCreatePodSandBox ... "cni0" already has an IP address different from 10.244.3.1/24`）；原地改为 `10.244.3.1/24` 并重建卡住的 Pod 后恢复，非 arbiter 代码问题。

## 2. Go 模块（实际解析版本）

| 模块 | 版本 | 校验命令 |
|---|---|---|
| `github.com/gin-gonic/gin` | v1.10.1 | `go list -m github.com/gin-gonic/gin` |
| `github.com/google/uuid` | v1.6.0 | `go list -m github.com/google/uuid` |
| `k8s.io/client-go` | v0.37.2 | `go list -m k8s.io/client-go` |
| `github.com/jackc/pgx/v5` | v5.13.0 | `go list -m github.com/jackc/pgx/v5` |
| `k8s.io/api` | v0.37.2 | `go list -m k8s.io/api` |
| `k8s.io/apimachinery` | v0.37.2 | `go list -m k8s.io/apimachinery` |

> gin 说明：最新 v1.12.0 会引入 `quic-go`、`mongo-driver/v2` 等间接依赖，超出依赖白名单的意图，故锁 v1.10.1。
> client-go 说明：与 kubectl v1.37.2 同 minor（v0.37.2），满足冻结包"偏差不超过 ±1"。
> `go.mod` 的 `go` 指令随依赖要求升到 **1.26.0**（gin 阶段 1.25.0，client-go 阶段 1.26.0），本机工具链 go1.27.4 可正常构建与 `-race` 测试。

## 3. 待安装 / 待回填

| 组件 | 计划版本 | 阻塞原因 |
|---|---|---|
| Docker Desktop | — | 用户决定不安装；PostgreSQL 改用集群内 containerd 直接运行 |
| PostgreSQL 16 | 16.16（Debian 16.16-1.pgdg13+1），`postgres@sha256:3950ad7c3148ca2175ef1b6c36c9efbf78957ae8fbe8b3a5d7c35af50500382f` | 已部署：`kubearbiter/postgres-0`，hostPath `/var/lib/kubearbiter/pg`，trust 认证仅集群内可达 |
| ingress-nginx | 与集群兼容的稳定版 | M2 前回填 `helm list -n ingress-nginx` |
| Node.js LTS | LTS | M5 前回填 |
