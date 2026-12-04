package panel

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	agentInstallSignaturePrefix = "install"

	// xrayInstallScript installs Xray-core through the official XTLS installer.
	xrayInstallScript = `bash -c "$(curl -fsSL https://github.com/XTLS/Xray-install/raw/main/install-release.sh)" @ install`
)

// buildAgentInstallSignature signs the agent install script URL. The signature only
// grants permission to fetch the bootstrap script, never to run tasks.
func buildAgentInstallSignature(agentID string, expiresAt int64, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(agentInstallSignaturePrefix + "." + agentID + "." + strconv.FormatInt(expiresAt, 10)))
	return hex.EncodeToString(mac.Sum(nil))
}

func buildAgentInstallURL(panelAPIBaseURL string, agentID string, expiresAt int64, signature string) string {
	return strings.TrimRight(panelAPIBaseURL, "/") + "/agent/install.sh?agent_id=" + url.QueryEscape(agentID) +
		"&expires=" + strconv.FormatInt(expiresAt, 10) + "&signature=" + url.QueryEscape(signature)
}

func (s *agentService) authorizeInstallScript(ctx context.Context, agentID string, expiresAt int64, signature string) (map[string]any, error) {
	agentID = strings.TrimSpace(agentID)
	if agentID == "" || expiresAt < 1 || strings.TrimSpace(signature) == "" {
		return nil, errors.New("Agent 安装凭证无效")
	}
	now := time.Now().Unix()
	if expiresAt < now || expiresAt > now+agentDownloadTokenMaxTTL {
		return nil, errors.New("Agent 安装凭证已过期，请回到面板重新获取安装命令")
	}
	record, err := s.getAgentRecordByAgentID(ctx, agentID)
	if err != nil || record == nil {
		return nil, errors.New("Agent 记录不存在")
	}
	deleted, err := s.isNodeDeleted(ctx, int64Value(record["node_id"]))
	if err != nil {
		return nil, err
	}
	if deleted {
		return nil, errors.New("节点已删除，无法继续安装")
	}
	expected := buildAgentInstallSignature(agentID, expiresAt, toString(record["shared_secret"]))
	if !hmac.Equal([]byte(expected), []byte(signature)) {
		return nil, errors.New("Agent 安装凭证无效")
	}
	return record, nil
}

type agentBootstrapArtifacts struct {
	ConfigJSON  []byte
	ServiceUnit string
	InstallPath string
	ConfigPath  string
	ServiceName string
	AgentID     string
}

// renderAgentBootstrapScript builds the root bootstrap shell script that installs the
// agent binary, config and systemd unit on a node without requiring SSH access.
func renderAgentBootstrapScript(artifacts agentBootstrapArtifacts, amd64URL string, arm64URL string) string {
	lines := []string{
		"#!/usr/bin/env bash",
		"set -euo pipefail",
		`if [ "$(id -u)" -ne 0 ]; then echo "请使用 root 权限执行（可加 sudo）" >&2; exit 1; fi`,
		`ARCH="$(uname -m)"`,
		`case "$ARCH" in`,
		`  x86_64|amd64) URL=` + shellQuote(amd64URL) + ` ;;`,
		`  aarch64|arm64) URL=` + shellQuote(arm64URL) + ` ;;`,
		`  *) echo "当前服务器架构不受支持，仅支持 x86_64/amd64 与 aarch64/arm64" >&2; exit 1 ;;`,
		`esac`,
		`TMP_BIN="$(mktemp)"`,
		`if command -v curl >/dev/null 2>&1; then`,
		`  curl -fsSL "$URL" -o "$TMP_BIN"`,
		`elif command -v wget >/dev/null 2>&1; then`,
		`  wget -qO "$TMP_BIN" "$URL"`,
		`else`,
		`  echo "节点服务器需要安装 curl 或 wget 才能部署 Agent" >&2; exit 1`,
		`fi`,
		`mkdir -p ` + shellQuote(dirOf(artifacts.InstallPath)),
		`mv "$TMP_BIN" ` + shellQuote(artifacts.InstallPath),
		`chmod 755 ` + shellQuote(artifacts.InstallPath),
		`mkdir -p ` + shellQuote(dirOf(artifacts.ConfigPath)),
		`printf '%s' ` + shellQuote(base64Std(artifacts.ConfigJSON)) + ` | base64 -d > ` + shellQuote(artifacts.ConfigPath),
		`chmod 600 ` + shellQuote(artifacts.ConfigPath),
		`printf '%s' ` + shellQuote(base64Std([]byte(artifacts.ServiceUnit))) + ` | base64 -d > ` + shellQuote("/etc/systemd/system/"+artifacts.ServiceName+".service"),
		`chmod 644 ` + shellQuote("/etc/systemd/system/"+artifacts.ServiceName+".service"),
		`systemctl daemon-reload`,
		`systemctl enable ` + shellQuote(artifacts.ServiceName) + ` >/dev/null 2>&1 || true`,
		`systemctl restart ` + shellQuote(artifacts.ServiceName),
		`echo "Agent 已安装并启动（agent_id=` + artifacts.AgentID + `）"`,
	}
	return strings.Join(lines, "\n") + "\n"
}

func dirOf(path string) string {
	trimmed := strings.TrimSpace(path)
	if idx := strings.LastIndex(trimmed, "/"); idx > 0 {
		return trimmed[:idx]
	}
	return "/usr/local/bin"
}

func base64Std(raw []byte) string {
	return base64.StdEncoding.EncodeToString(raw)
}

func (s *hysteriaService) buildAgentBootstrapArtifacts(ctx context.Context, node nodeRecord, panelBaseURL string) (agentBootstrapArtifacts, error) {
	bootstrap, err := s.agents.buildBootstrapConfig(ctx, node, panelBaseURL)
	if err != nil {
		return agentBootstrapArtifacts{}, err
	}
	configMap := map[string]any{
		"cpu_protection":             bootstrap["cpu_protection"],
		"watchdog_interval_seconds":  bootstrap["watchdog_interval_seconds"],
		"udp_buffer_mb":              bootstrap["udp_buffer_mb"],
		"port_hop":                   bootstrap["port_hop"],
		"node_id":                    node.ID,
		"agent_id":                   bootstrap["agent_id"],
		"agent_secret":               bootstrap["agent_secret"],
		"panel_api_base_url":         bootstrap["panel_api_base_url"],
		"service_name":               bootstrap["service_name"],
		"config_path":                bootstrap["config_path"],
		"traffic_stats_listen":       bootstrap["traffic_stats_listen"],
		"traffic_stats_secret":       bootstrap["traffic_stats_secret"],
		"local_auth_listen":          bootstrap["local_auth_listen"],
		"local_auth_state_path":      bootstrap["local_auth_state_path"],
		"report_interval_seconds":    bootstrap["report_interval_seconds"],
		"task_poll_interval_seconds": bootstrap["task_poll_interval_seconds"],
		"agent_service_name":         bootstrap["agent_service_name"],
		"protocol_mode":              normalizeProtocolMode(node.ProtocolMode),
		"vless_listen_port":          maxInt(node.VlessListenPort, defaultVlessListenPort),
		"vless_service_name":         defaultString(node.VlessServiceName, defaultVlessServiceName),
		"vless_config_path":          defaultString(node.VlessConfigPath, defaultVlessConfigPath),
		"vless_api_listen":           defaultString(node.VlessAPIListen, defaultVlessAPIListen),
	}
	configJSON, err := json.Marshal(configMap)
	if err != nil {
		return agentBootstrapArtifacts{}, errors.New("Agent 配置生成失败")
	}
	serviceUnit, err := s.renderAgentServiceUnit(toString(bootstrap["agent_install_path"]), toString(bootstrap["agent_config_path"]))
	if err != nil {
		return agentBootstrapArtifacts{}, err
	}
	return agentBootstrapArtifacts{
		ConfigJSON:  configJSON,
		ServiceUnit: serviceUnit,
		InstallPath: toString(bootstrap["agent_install_path"]),
		ConfigPath:  toString(bootstrap["agent_config_path"]),
		ServiceName: toString(bootstrap["agent_service_name"]),
		AgentID:     toString(bootstrap["agent_id"]),
	}, nil
}

func (s *hysteriaService) resolvePanelBaseURL(apiBaseURL string) string {
	resolved := normalizePublicAPIBaseURL(apiBaseURL)
	if resolved == "" && s.cfg != nil {
		resolved = normalizePublicAPIBaseURL(s.cfg.PublicAPIBaseURL)
	}
	return resolved
}

// buildAgentInstallCommand returns the one-liner that installs the agent on a node.
func (s *hysteriaService) buildAgentInstallCommand(ctx context.Context, node nodeRecord, apiBaseURL string) (map[string]any, error) {
	if s.agents == nil {
		return nil, errors.New("Agent 服务不可用，请稍后重试")
	}
	resolved := s.resolvePanelBaseURL(apiBaseURL)
	if resolved == "" {
		return nil, errors.New("请先在系统设置中配置面板公网地址，并确认节点可以访问该地址")
	}
	record, err := s.agents.ensureAgentRecordForNode(ctx, node)
	if err != nil {
		return nil, err
	}
	agentID := toString(record["agent_id"])
	secret := toString(record["shared_secret"])
	expiresAt := time.Now().Unix() + agentDownloadTokenMaxTTL
	signature := buildAgentInstallSignature(agentID, expiresAt, secret)
	installURL := buildAgentInstallURL(resolved, agentID, expiresAt, signature)
	return map[string]any{
		"command":            "curl -fsSL " + shellQuote(installURL) + " | sudo bash",
		"agent_id":           agentID,
		"panel_api_base_url": resolved,
		"expires_at":         expiresAt,
		"online":             s.agents.isRecordOnline(record),
	}, nil
}

// renderAgentInstallScript renders the bootstrap script served to nodes. The panel base
// URL is used for the signed agent binary download links.
func (s *hysteriaService) renderAgentInstallScript(ctx context.Context, node nodeRecord, panelBaseURL string) (string, error) {
	resolved := s.resolvePanelBaseURL(panelBaseURL)
	if resolved == "" {
		return "", errors.New("面板公网地址未配置，无法生成安装脚本")
	}
	artifacts, err := s.buildAgentBootstrapArtifacts(ctx, node, resolved)
	if err != nil {
		return "", err
	}
	record, err := s.agents.getAgentRecordByNodeID(ctx, node.ID)
	if err != nil || record == nil {
		return "", errors.New("Agent 记录不存在，请重新获取安装命令")
	}
	secret := toString(record["shared_secret"])
	amd64URL := s.buildAgentBinaryDownloadURL(resolved, "linux-amd64", artifacts.AgentID, secret)
	arm64URL := s.buildAgentBinaryDownloadURL(resolved, "linux-arm64", artifacts.AgentID, secret)
	return renderAgentBootstrapScript(artifacts, amd64URL, arm64URL), nil
}

// installViaAgent provisions a node that has no SSH access: the agent install command is
// returned when the agent is offline, otherwise runtime installation runs as an agent task.
func (s *hysteriaService) installViaAgent(ctx context.Context, node nodeRecord, apiBaseURL string) (map[string]any, error) {
	if s.agents == nil {
		return nil, errors.New("Agent 服务不可用，请稍后重试")
	}
	record, err := s.agents.getAgentRecordByNodeID(ctx, node.ID)
	if err != nil {
		return nil, err
	}
	if record == nil || !s.agents.isRecordOnline(record) {
		info, err := s.buildAgentInstallCommand(ctx, node, apiBaseURL)
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"command":   "agent/bootstrap",
			"exitCode":  0,
			"bootstrap": info,
			"output":    "节点 Agent 尚未在线。请在节点服务器以 root 执行以下命令安装 Agent，完成后回到面板重新执行安装：\n" + toString(info["command"]),
		}, nil
	}

	outputs := make([]string, 0, 3)
	if nodeHasHysteria2(node) {
		result, err := s.runAgentTask(ctx, node, opcodeInstallRuntime, map[string]any{"script": runtimeInstallScript(node), "label": "hysteria2"}, 300)
		if err != nil {
			return nil, err
		}
		outputs = append(outputs, toString(result["output"]))
		if intValue(result["exitCode"]) != 0 {
			result["output"] = s.humanizeNodeInstallOutput(joinInstallOutputs(outputs...))
			return result, nil
		}
	}
	if nodeHasVlessReality(node) {
		result, err := s.runAgentTask(ctx, node, opcodeInstallRuntime, map[string]any{"script": xrayInstallScript, "label": "xray"}, 300)
		if err != nil {
			return nil, err
		}
		outputs = append(outputs, toString(result["output"]))
		if intValue(result["exitCode"]) != 0 {
			result["output"] = s.humanizeNodeInstallOutput(joinInstallOutputs(outputs...))
			return result, nil
		}
	}

	deployResult, err := s.deployConfig(ctx, apiBaseURL, node.ID)
	if err != nil {
		return nil, err
	}
	outputs = append(outputs, toString(deployResult["output"]))
	if intValue(deployResult["exitCode"]) != 0 {
		deployResult["output"] = s.humanizeNodeInstallOutput(joinInstallOutputs(outputs...))
		return deployResult, nil
	}

	if nodeHasHysteria2(node) {
		restartResult, err := s.runAgentTask(ctx, node, opcodeRestartHY2, nil, 30)
		if err != nil {
			return nil, err
		}
		outputs = append(outputs, toString(restartResult["output"]))
		if intValue(restartResult["exitCode"]) != 0 {
			restartResult["output"] = s.humanizeNodeInstallOutput(joinInstallOutputs(outputs...))
			return restartResult, nil
		}
	}

	return map[string]any{
		"command":  "agent/install",
		"exitCode": 0,
		"output":   joinInstallOutputs(outputs...),
	}, nil
}

func runtimeInstallScript(node nodeRecord) string {
	script := strings.TrimSpace(node.InstallScript)
	if script == "" {
		return "bash <(curl -fsSL https://get.hy2.sh/)"
	}
	return script
}
