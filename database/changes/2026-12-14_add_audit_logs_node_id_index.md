# 为 audit_logs 增加 node_id 列与复合索引以消除节点筛选全表扫描

## 目的

`GET /api/audit-logs?node_id=...` 原先在 `WHERE` 条件中使用 `CAST(audit_logs.target_id AS UNSIGNED)` 与 `JSON_UNQUOTE(JSON_EXTRACT(audit_logs.details_json, '$.node_id'))`，无法利用索引，导致随审计日志增长出现全表扫描。本次变更通过新增 `node_id` 冗余列并建立 `(node_id, id)` 复合索引，使按节点分页查询走索引扫描。

## 范围

- 表：`audit_logs`
  - 新增列：`node_id BIGINT UNSIGNED NULL AFTER target_id`
  - 新增索引：`INDEX idx_audit_logs_node_id_id (node_id, id)`
  - 历史数据回填：仅对 `node_id IS NULL` 且可从 `target_type = 'node'` 的 `target_id` 或 `details_json.node_id` 提取正整数节点 ID 的记录进行幂等回填。

## 执行顺序

1. 备份当前 MySQL `audit_logs` 表数据。
2. 执行幂等迁移脚本 `database/migrations/2026-12-14_add_audit_logs_node_id_index.sql`（面板启动时 `migrationService.ensureUpToDate` 也会按序自动执行）。
3. 部署新版面板后端。

## 回滚

```sql
ALTER TABLE audit_logs DROP INDEX idx_audit_logs_node_id_id;
ALTER TABLE audit_logs DROP COLUMN node_id;
```

## 验证

- 重复执行迁移脚本不报错，不产生重复列或重复索引。
- `SHOW INDEX FROM audit_logs` 可见 `idx_audit_logs_node_id_id (node_id, id)`。
- `EXPLAIN SELECT ... FROM audit_logs WHERE node_id = 1 ORDER BY id DESC LIMIT 10` 使用 `idx_audit_logs_node_id_id`。

## 风险

- `audit_logs` 记录数极大时，首次 `ALTER TABLE` 与历史回填 `UPDATE` 可能短暂持有元数据锁/行锁，建议在低峰期执行。
