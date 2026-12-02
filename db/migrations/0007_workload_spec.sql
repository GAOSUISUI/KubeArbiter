-- 0007: placement_decisions 增加完整 workload 规格 JSONB。
-- 背景：此前只存 workload/namespace 两列文本，提交执行读回时 replicas/requests 全为 0，
-- 审批面板与执行器拿不到真实资源需求。新列保存完整 WorkloadSpec，旧行回退旧逻辑。

ALTER TABLE placement_decisions
    ADD COLUMN IF NOT EXISTS workload_spec JSONB;
