# 新增分流规则表 `routing_rules` 支持全局/用户级规则与无冲突下发

## 目的

支持在面板配置全局分流规则（含 `force` 强制级与 `normal` 推荐级）及按逻辑用户名的个人覆盖规则，并在 Clash / Mihomo / OpenClash 完整订阅与独立 Rule Provider 规则集中按确定性优先级渲染，同时检测跨层覆盖与规则遮蔽冲突。

## 范围

- 新增表：`routing_rules`
  - 作用域：`scope`（`global` / `user`）、`username`
  - 层级与匹配：`tier`（`force` / `normal`）、`match_type`（`DOMAIN` / `DOMAIN-SUFFIX` / `DOMAIN-KEYWORD` / `IP-CIDR` / `IP-CIDR6`）、`pattern`、`action`（`PROXY` / `DIRECT` / `REJECT`）
  - 调度与状态：`priority`、`enabled`、`note`
  - 唯一约束：`uniq_routing_rule_scope_match (scope, username, match_type, pattern)`
  - 查询索引：`idx_routing_rules_lookup (scope, username, enabled, tier, priority, id)`

## 执行顺序

1. 备份当前数据库。
2. 执行幂等迁移脚本 `database/migrations/2026-12-17_add_routing_rules.sql`（面板启动时 `migrationService.ensureUpToDate` 也会按序自动执行）。
3. 部署新版面板后端与前端。

## 回滚

```sql
DROP TABLE IF EXISTS routing_rules;
```

## 验证

- 重复执行迁移脚本不报错。
- `SHOW TABLES LIKE 'routing_rules'` 与 `SHOW INDEX FROM routing_rules` 返回完整表结构与索引。

## 风险

- 本次仅新增独立表及 `system_settings` 默认键（`routing_default_action`、`routing_bypass_private`、`routing_update_interval_hours`），不影响存量节点、用户与审计表结构。
