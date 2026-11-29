# 为节点表增加端口跳跃、UDP 缓冲区与守护轮询间隔配置

## 目的

统一在 MySQL `server_nodes` 表中持久化管理节点的端口跳跃（Port Hopping）、内核 UDP 缓冲区大小及 Agent 进程守护轮询间隔，避免分散存储，并支持通过面板配置后经 Agent 心跳自动热同步至节点宿主机。

## 范围

- 表：`server_nodes`
- 新增列：
  - `port_hop_enabled TINYINT(1) NOT NULL DEFAULT 0`（是否开启端口跳跃）
  - `port_hop_range VARCHAR(64) NOT NULL DEFAULT ''`（端口跳跃范围，如 `20000-40000`）
  - `port_hop_interval_seconds INT NOT NULL DEFAULT 30`（订阅下发给 Clash/Mihomo 的跳跃间隔秒数，范围 `5-3600`）
  - `udp_buffer_mb INT NOT NULL DEFAULT 0`（宿主机 UDP 缓冲区上限 MB，允许值 `0/8/16/32/64`，`0` 表示不修改系统默认）
  - `watchdog_interval_seconds INT NOT NULL DEFAULT 30`（Agent 进程守护轮询间隔秒数，范围 `5-3600`）

## 执行顺序

1. 备份当前 MySQL `server_nodes` 表数据。
2. 执行可重复迁移脚本 `database/migrations/2026-11-29_add_node_port_hop_udp_buffer_watchdog.sql`（面板启动时 `migrationService.ensureUpToDate` 也会自动按序幂等执行）。
3. 部署新版面板后端与前端。
4. 升级节点 `mxinhy-agent` 二进制，等待心跳自动热同步端口跳跃、UDP 缓冲及守护轮询参数。

## 回滚

如需回滚，先在面板关闭各节点端口跳跃并将 UDP 缓冲恢复为「系统默认」让 Agent 清理宿主机转发与 sysctl 规则，再回退面板版本并按需执行：

```sql
ALTER TABLE server_nodes
  DROP COLUMN watchdog_interval_seconds,
  DROP COLUMN udp_buffer_mb,
  DROP COLUMN port_hop_interval_seconds,
  DROP COLUMN port_hop_range,
  DROP COLUMN port_hop_enabled;
```

## 验证

- 重复执行迁移脚本不报错且不产生重复列。
- 已有历史节点默认值正常：`port_hop_enabled=0`、`port_hop_range=''`、`port_hop_interval_seconds=30`、`udp_buffer_mb=0`、`watchdog_interval_seconds=30`。
- 开启端口跳跃后，Clash 订阅输出 `ports` 和 `hop-interval`，URI 订阅输出 `mport`；Agent 在宿主机建立独立转发规则并在关闭时自动清理。
- 设置 UDP 缓冲为 `16 MB` 后，宿主机 `net.core.rmem_max` 与 `net.core.wmem_max` 更新为 `16777216`。

## 风险

- 端口跳跃依赖云厂商安全组放行对应 UDP 端口范围；若云安全组未放行，客户端跳跃后可能无法连通。
- 宿主机无 `nft` 且无 `iptables` 时，Agent 会记录告警日志并跳过端口转发规则写入，不影响主端口运行。
