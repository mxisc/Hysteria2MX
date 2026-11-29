package panel

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	defaultWatchdogIntervalSeconds = 30
	minWatchdogIntervalSeconds     = 5
	maxWatchdogIntervalSeconds     = 3600

	defaultPortHopIntervalSeconds = 30
	minPortHopIntervalSeconds     = 5
	maxPortHopIntervalSeconds     = 3600
)

type portHopSyncConfig struct {
	Enabled    bool   `json:"enabled"`
	PortRange  string `json:"port_range"`
	ListenPort int    `json:"listen_port"`
}

func normalizeWatchdogIntervalSeconds(seconds int) int {
	if seconds < minWatchdogIntervalSeconds || seconds > maxWatchdogIntervalSeconds {
		return defaultWatchdogIntervalSeconds
	}
	return seconds
}

func normalizePortHopIntervalSeconds(seconds int) int {
	if seconds < minPortHopIntervalSeconds || seconds > maxPortHopIntervalSeconds {
		return defaultPortHopIntervalSeconds
	}
	return seconds
}

func normalizeUDPBufferMB(mb int) int {
	switch mb {
	case 0, 8, 16, 32, 64:
		return mb
	default:
		return 0
	}
}

func normalizePortHopRange(raw string, listenPort int) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	parts := strings.Split(trimmed, "-")
	if len(parts) != 2 {
		return "", errors.New("端口跳跃范围格式无效，请填写如 20000-40000")
	}
	start, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
	end, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err1 != nil || err2 != nil || start < 1024 || end > 65535 || start >= end {
		return "", errors.New("端口跳跃范围必须在 1024-65535 之间且起始端口小于结束端口")
	}
	if listenPort > 0 && start <= listenPort && listenPort <= end {
		return "", errors.New("端口跳跃范围不能包含主监听端口，请避开主监听端口")
	}
	return fmt.Sprintf("%d-%d", start, end), nil
}

func buildNodePortHopSyncConfig(node nodeRecord) portHopSyncConfig {
	normalizedRange, err := normalizePortHopRange(node.PortHopRange, node.ListenPort)
	enabled := node.PortHopEnabled && err == nil && normalizedRange != ""
	if !enabled {
		return portHopSyncConfig{
			Enabled:    false,
			PortRange:  "",
			ListenPort: node.ListenPort,
		}
	}
	return portHopSyncConfig{
		Enabled:    true,
		PortRange:  normalizedRange,
		ListenPort: node.ListenPort,
	}
}
