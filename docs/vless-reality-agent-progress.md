# VLESS + REALITY + Vision 与 Agent 远程部署 —— 实施进度

> 计划来源：Antigravity 会话 `348e5835-5cb3-4c70-a6ac-8b6b48adefa0`（2026-12-05），方案 B。
> 进度由执行代理在每个里程碑完成后更新本文件。

## 里程碑状态

| 状态 | 里程碑 | 说明 |
| --- | --- | --- |
| ✅ | S1 数据库迁移与变更文档 | 迁移脚本、`schema.sql`、变更文档 |
| ✅ | S2 面板协议模型与 Xray 配置生成 | `vless_reality.go`、节点/用户模型、REALITY 密钥、配置生成、探测 |
| ✅ | S3 多协议订阅与用户 UUID 管理 | 订阅 URI / Clash 输出接入 VLESS |
| ✅ | S4 Agent 远程部署协议与面板 API | 无 SSH 的 Agent 引导安装、安装命令接口、运行时安装任务 |
| ✅ | S5 Agent 轻量 Xray 与核心托管 | Xray 安装、配置下发、statsquery 流量采集 |
| ✅ | S6 Agent 多协议心跳、看门狗与日志整合 | 双协议状态、流量合并、服务动作、日志与自愈 |
| ✅ | S7 前端协议选择与 REALITY 配置界面 | 节点表单、协议切换、目标探测、Agent 引导、日志选项卡 |
| ✅ | S8 全面测试、清理审查与文档同步 | 回归测试、清理、文档 |

## S1 —— 数据库迁移与变更文档 ✅

- `database/migrations/2026-12-05_add_vless_reality_and_agent_deploy.sql`：幂等扩展 `deploy_mode`、新增 `protocol_mode` 与 12 个 `vless_*`/`reality_*` 列、`hysteria_users.vless_uuid` 及存量回填。
- `database/schema.sql` 同步。
- `database/changes/2026-12-05_add_vless_reality_and_agent_deploy.md`：目的、范围、执行顺序、回滚、验证、风险。

## S2 —— 面板协议模型与 Xray 配置生成 ✅

- `internal/panel/vless_reality.go`
  - 协议模式常量与归一化：`hysteria2` / `vless_reality` / `dual`。
  - X25519（REALITY）密钥：`generateRealityKeyPair` / `deriveRealityPublicKey`，兼容 `xray x25519` 的 43 字符 Base64URL 格式。
  - UUID v4、REALITY dest / serverNames / shortIds / fingerprint / flow / xver 归一化。
  - `buildXrayRealityConfig`：生成 Xray-core 配置（api 入站、vless-reality 入站、stats/policy、内网 CIDR 直连阻断，不依赖 geoip.dat）。
  - `probeRealityTarget`：带 SSRF 防护（拒绝回环/私网/链路本地）的 TLS 1.3 + h2 探测。
  - `normalizeVlessAPIListen`、`normalizeVlessNodeFields`：节点负载校验与自动补齐密钥 / ShortID。
- `internal/panel/hysteria.go`
  - `nodeRecord` / `userRecord` 扩展协议字段；`scanNodeRecord`（`reality_private_key` 用 `sql.NullString`）、`scanUserRecord` 同步。
  - 所有 `server_nodes` / `hysteria_users` 查询的列顺序与扫描字段对齐。
  - `normalizeDeployMode` 支持 `agent`；`normalizeNodePayload` 处理 agent 部署（无需 SSH 凭据）、纯 VLESS（不强制域名/ACME）与 dual（保留 Hysteria2 校验）。
  - `assertNodeIdentityAvailable` 纳入 `protocol_mode` / `vless_listen_port`，agent 模式按主机维度去重。
  - `normalizeUserPayload` 自动生成/校验 `vless_uuid`；订阅用户同步时补齐 UUID。
- `internal/panel/node_secret.go`：`reality_private_key` 参与脱敏与按需查看。
- `internal/panel/vless_reality.go` 的单元测试曾覆盖密钥往返、UUID、dest/serverNames/shortIds、Xray 配置、agent/dual/编辑保留密钥与探测 SSRF 防护；按用户要求，测试文件已移入 `Trash/`。

## S3 —— 多协议订阅与用户 UUID 管理 ✅

- `vless://` 分享链接生成：`uuid@host:vless_listen_port`，携带 `security=reality`、`sni`、`fp`、`pbk`、`sid`、`flow`、`type=tcp`。
- Clash（mihomo）输出新增 `type: vless` 代理，含 `reality-opts.public-key` / `short-id`、`client-fingerprint`、`flow`。
- `dual` 节点同时输出 Hy2 与 VLESS 两条订阅项；纯 `vless_reality` 节点不再输出 Hy2 项。
- 订阅解析时对缺失/非法 `vless_uuid` 自动补发并落库；订阅信息接口返回节点 `protocol_mode`。
- 订阅测试曾覆盖 URI 参数、Clash 代理、dual 双协议与无 UUID 跳过；测试文件已移入 `Trash/`。

## S4 —— Agent 远程部署协议与面板 API ✅

- 无 SSH 引导安装：`GET /api/agent/install.sh?agent_id=&expires=&signature=`（HMAC 签名，有效期 15 分钟）返回 root 引导脚本，自动识别架构、下载 agent、写入配置与 systemd 单元并启动。
- 面板接口：`GET /api/nodes/{id}/agent-bootstrap` 返回一次性安装命令（`curl -fsSL ... | sudo bash`），仅 `node.manage` 权限可用，且只对 `deploy_mode=agent` 节点开放。
- `deploy_mode=agent` 节点的安装流程不再走 SSH：agent 离线时返回安装命令；在线时通过新增 opcode `14`（运行时安装）执行运行时安装脚本，随后下发配置并重启。
- Agent 新增 `installRuntime` 任务与 `runCommandWithTimeout`（安装 240s 超时），其余命令保持 15s。
- 安装引导测试曾覆盖签名、安装命令 URL、引导脚本内容与 root 校验；测试文件已移入 `Trash/`。

## S5 —— Agent 轻量 Xray 与核心托管 ✅

- Agent 新增 opcode `15`（下发 Xray 配置）与 `16`（读取 Xray 流量）；日常配置下发统一走 opcode `10`，Hysteria2 与 Xray 配置共用一次任务，按协议模式决定实际执行部分。
- `applyXrayConfig`：写入 `vless_config_path`、`xray run -test -config` 校验、`systemctl enable/restart`；无 VLESS 的节点直接跳过。
- 流量采集：`xray api statsquery` 本地 CLI 解析 `user>>>{email}>>>traffic>>>uplink/downlink`，与 Hysteria 流量接口保持同一数据结构，不引入 gRPC 依赖。
- 面板侧：`buildConfigTaskPayload` 附带 `xray_config_base64`；`syncTrafficUsage` 对 VLESS 节点走 opcode `16`，双协议节点合并两种来源；SSH / Agent 安装流程都会安装 Xray（官方安装脚本）。
- Xray 统计解析测试曾覆盖 statsquery 输出解析、协议判定与默认值；测试文件已移入 `Trash/`。

## S6 —— Agent 多协议心跳、看门狗与日志整合 ✅

- 心跳新增 `xray_service_status` / `xray_service_message`（落库在 `last_payload_json`，无需改表），双协议节点同时上报两套服务状态。
- 流量合并：纯 VLESS 只取 Xray 统计，双协议按用户累加两侧流量；纯 VLESS 节点不再因为缺少 Hysteria 流量接口而导致心跳失败。
- 服务动作：`start/stop/restart/status` 按协议模式作用于对应 systemd 单元（双协议同时处理）。
- 看门狗：按协议模式逐个检查并拉起 `hysteria-server` / `xray`，保留手动停机意图文件。
- 日志：新增 `xray` 日志来源（`journalctl -u xray`），Agent 日志源白名单与面板 `NodeLogSource` 同步。

## S7 —— 前端协议选择与 REALITY 配置界面 ✅

- 节点表单：部署位置新增「Agent 部署」，协议模式三选一；纯 VLESS 时隐藏 Hysteria2 专属字段（TLS、域名、ACME、混淆等）。
- REALITY 参数区：port、服务名、配置路径、API 监听、dest、serverNames、ShortID、指纹、Flow、xver、公钥（只读）；目标探测按钮调用 `POST /api/nodes/reality-probe` 校验 TLS 1.3 + H2 并展示 RTT。
- Agent 引导：部署位置为 agent 时提供「获取 Agent 安装命令」与一键复制。
- 节点列表展示协议类型与端口（`udp` / `tcp` / 双协议）；日志页新增「Xray」选项卡。
- 前端 `vue-tsc --noEmit` 与 `npm run build` 均通过。

## S8 —— 全面测试、清理审查与文档同步 ✅

- `go build ./...`、`go test ./...`、`vue-tsc --noEmit`、`npm run build` 全部通过；其中 `go test` 在测试文件移出后不再包含具体用例。
- 按用户要求，仓库内 25 个 `*_test.go` 已全部移入 `Trash/`（保留原目录结构），不再参与构建与测试。
- 文档：本进度文档、README 功能特性和数据库变更说明已同步。
- `go vet` 仍存在历史遗留的 `smtp.go` IPv6 提示，与本次改动无关。
- 已知限制：纯 VLESS 的「在线连接」暂时为空（Xray 需额外 HandlerService 在线查询）；SSH 部署的 VLESS 节点不支持实时流量（推荐 agent 模式）。
- 卸载覆盖双运行时：按协议模式清理 Hysteria2 / Xray，最后以脱离进程的方式移除 Agent 自身；agent 离线且非 SSH 部署时会给出明确提示。

## 后续注意

- 双协议同机共存时，Hysteria2（UDP 443）与 VLESS+REALITY（TCP 443）端口可复用；但 Hysteria2 的 ACME 不应使用占用 TCP 443 的 `TLS-ALPN-01`。
- `reality_private_key` 必须加密落库，接口默认脱敏。

