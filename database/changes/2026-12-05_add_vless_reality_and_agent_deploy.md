# 新增 VLESS+REALITY+Vision 协议与 Agent 远程部署模式支持

## 目的

在现有 Hysteria2 节点与用户模型基础上，增加 `VLESS + REALITY + XTLS-Vision`（基于 Xray-core）协议支持、同机双协议共存模式（`dual`）以及无 SSH 的 `agent` 远程部署方式，同时保证存量 Hysteria2 节点平滑兼容。

## 范围

- 表：`server_nodes`
  - 修改列：
    - `deploy_mode ENUM('ssh', 'local', 'agent') NOT NULL DEFAULT 'ssh'`（新增 `agent` 部署方式）
  - 新增列：
    - `protocol_mode ENUM('hysteria2', 'vless_reality', 'dual') NOT NULL DEFAULT 'hysteria2'`
    - `vless_listen_port INT NOT NULL DEFAULT 443`
    - `vless_service_name VARCHAR(128) NOT NULL DEFAULT 'xray'`
    - `vless_config_path VARCHAR(255) NOT NULL DEFAULT '/usr/local/etc/xray/config.json'`
    - `vless_api_listen VARCHAR(64) NOT NULL DEFAULT '127.0.0.1:10085'`
    - `reality_dest VARCHAR(255) NOT NULL DEFAULT 'www.microsoft.com:443'`
    - `reality_server_names VARCHAR(512) NOT NULL DEFAULT 'www.microsoft.com'`
    - `reality_private_key TEXT NULL`（由面板加密后存储）
    - `reality_public_key VARCHAR(128) NOT NULL DEFAULT ''`
    - `reality_short_ids VARCHAR(255) NOT NULL DEFAULT ''`
    - `reality_fingerprint VARCHAR(64) NOT NULL DEFAULT 'chrome'`
    - `reality_flow VARCHAR(64) NOT NULL DEFAULT 'xtls-rprx-vision'`
    - `reality_xver TINYINT UNSIGNED NOT NULL DEFAULT 0`
- 表：`hysteria_users`
  - 新增列：
    - `vless_uuid VARCHAR(36) NOT NULL DEFAULT ''`（并为已有用户回填唯一小写 UUID）

## 执行顺序

1. 备份当前 MySQL `server_nodes` 与 `hysteria_users` 表数据。
2. 执行幂等迁移脚本 `database/migrations/2026-12-05_add_vless_reality_and_agent_deploy.sql`（面板启动时 `migrationService.ensureUpToDate` 也会按序自动执行）。
3. 部署新版面板后端、前端及升级节点 `mxinhy-agent`。

## 回滚

如需回滚，应先确认不存在 `deploy_mode = 'agent'` 且不存在 `protocol_mode IN ('vless_reality', 'dual')` 的节点，再执行：

```sql
ALTER TABLE hysteria_users DROP COLUMN vless_uuid;

ALTER TABLE server_nodes
  DROP COLUMN reality_xver,
  DROP COLUMN reality_flow,
  DROP COLUMN reality_fingerprint,
  DROP COLUMN reality_short_ids,
  DROP COLUMN reality_public_key,
  DROP COLUMN reality_private_key,
  DROP COLUMN reality_server_names,
  DROP COLUMN reality_dest,
  DROP COLUMN vless_api_listen,
  DROP COLUMN vless_config_path,
  DROP COLUMN vless_service_name,
  DROP COLUMN vless_listen_port,
  DROP COLUMN protocol_mode;

ALTER TABLE server_nodes
  MODIFY COLUMN deploy_mode ENUM('ssh', 'local') NOT NULL DEFAULT 'ssh';
```

## 验证

- 重复执行迁移脚本不报错且不产生重复列或覆盖已有 `vless_uuid`。
- 存量节点默认保持 `deploy_mode = 'ssh'`、`protocol_mode = 'hysteria2'`。
- 存量 `hysteria_users` 记录均已回填合法的 36 位小写 `vless_uuid`。
- `database/schema.sql` 与迁移脚本新增列的类型、默认值与空值约束完全一致。

## 风险

- `reality_private_key` 属于敏感凭据，必须经面板 `EncryptValue` 加密后落库，并在接口返回中脱敏。
- 在 `dual`（同机双协议共存）模式下，Hysteria2（UDP 443）与 VLESS+REALITY（TCP 443）共用 443 端口时，Hysteria2 不应使用占用 TCP 443 的 ACME `TLS-ALPN-01` 校验方式（可使用自签证书或放行 HTTP-01）。
