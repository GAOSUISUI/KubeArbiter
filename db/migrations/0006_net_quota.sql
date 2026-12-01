-- 0006: 网络带宽配额维度（P4 高性能网络）。
-- quotas.resource 增加 'net'；hard 的语义对 net 是 Mbps（millicore / byte / GPU 卡 / Mbps）。
-- 带宽容量由节点注解 kubearbiter.io/net-egress-mbps 声明，未声明 = 不限（见 docs/07-network.md）。
-- 幂等：重复执行不会报错；既有租户补 hard=0 的 net 行（0 = 不限，与缺行语义一致）。
ALTER TABLE quotas DROP CONSTRAINT IF EXISTS quotas_resource_check;
ALTER TABLE quotas ADD CONSTRAINT quotas_resource_check
    CHECK (resource IN ('cpu','memory','gpu','net'));

INSERT INTO quotas (tenant_id, resource, hard, fair_share)
SELECT t.id, 'net', 0, 0
FROM tenants t
WHERE NOT EXISTS (
    SELECT 1 FROM quotas q WHERE q.tenant_id = t.id AND q.resource = 'net'
);
