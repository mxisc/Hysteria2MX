package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestApplyUDPBufferWith(t *testing.T) {
	sysctlPath := filepath.Join(t.TempDir(), "99-mxinhy-udp-buffer.conf")
	var ran []string
	run := func(cmd string) (string, error) {
		ran = append(ran, cmd)
		return "", nil
	}

	if err := applyUDPBufferWith(16, sysctlPath, run); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(sysctlPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"net.core.rmem_max=16777216", "net.core.wmem_max=16777216"} {
		if !strings.Contains(string(content), want) {
			t.Fatalf("sysctl file missing %q: %s", want, string(content))
		}
	}
	if len(ran) != 1 || !strings.Contains(ran[0], "sysctl -p") {
		t.Fatalf("expected sysctl -p command, got %v", ran)
	}

	if err := applyUDPBufferWith(0, sysctlPath, run); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(sysctlPath); !os.IsNotExist(err) {
		t.Fatalf("expected sysctl file removed when reset to 0, err=%v", err)
	}
}

func TestBuildPortHopScripts(t *testing.T) {
	disabled := buildPortHopApplyScript(portHopConfig{Enabled: false, PortRange: "20000-40000", ListenPort: 443})
	if strings.Contains(disabled, "redirect to :443") || !strings.Contains(disabled, "nft delete table inet mxinhy_hop") {
		t.Fatalf("disabled script unexpected: %s", disabled)
	}

	enabled := buildPortHopApplyScript(portHopConfig{Enabled: true, PortRange: "20000-40000", ListenPort: 443})
	for _, want := range []string{
		"nft delete table inet mxinhy_hop",
		"udp dport 20000-40000 redirect to :443",
		"for tool in iptables ip6tables",
		"--dport 20000:40000 -j REDIRECT --to-ports 443",
	} {
		if !strings.Contains(enabled, want) {
			t.Fatalf("enabled script missing %q:\n%s", want, enabled)
		}
	}

	invalid := buildPortHopApplyScript(portHopConfig{Enabled: true, PortRange: "20000-40000;rm -rf /", ListenPort: 443})
	if strings.Contains(invalid, "rm -rf") || strings.Contains(invalid, "redirect to :443") {
		t.Fatalf("invalid range was not rejected safely: %s", invalid)
	}

	if runtime.GOOS == "linux" {
		for _, script := range []string{disabled, enabled} {
			if out, err := exec.Command("sh", "-n", "-c", script).CombinedOutput(); err != nil {
				t.Fatalf("sh -n failed: %v\noutput: %s\nscript: %s", err, string(out), script)
			}
		}
	}
}

func TestUpdatePortHopAndUDPBufferPersist(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "agent.json")
	if err := os.WriteFile(cfgPath, []byte(`{"node_id":1,"keep":"yes"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	a := &agent{cfg: config{AgentConfigPath: cfgPath}}

	var udpApplied []int
	fakeApplyUDP := func(mb int) error {
		udpApplied = append(udpApplied, mb)
		return nil
	}
	var hopApplied []portHopConfig
	fakeApplyHop := func(cfg portHopConfig) error {
		hopApplied = append(hopApplied, cfg)
		return nil
	}

	if err := a.updateUDPBufferWith(32, fakeApplyUDP); err != nil {
		t.Fatal(err)
	}
	if err := a.updateUDPBufferWith(32, fakeApplyUDP); err != nil {
		t.Fatal(err)
	}
	if len(udpApplied) != 1 || udpApplied[0] != 32 {
		t.Fatalf("unexpected udpApplied=%v", udpApplied)
	}

	wantHop := portHopConfig{Enabled: true, PortRange: "20000-40000", ListenPort: 443}
	if err := a.updatePortHopWith(wantHop, fakeApplyHop); err != nil {
		t.Fatal(err)
	}
	if err := a.updatePortHopWith(wantHop, fakeApplyHop); err != nil {
		t.Fatal(err)
	}
	if len(hopApplied) != 1 || hopApplied[0] != wantHop {
		t.Fatalf("unexpected hopApplied=%v", hopApplied)
	}

	data, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	var saved map[string]any
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if saved["keep"] != "yes" {
		t.Fatalf("lost existing field: %v", saved)
	}
	if int(saved["udp_buffer_mb"].(float64)) != 32 {
		t.Fatalf("udp_buffer_mb=%v want 32", saved["udp_buffer_mb"])
	}
	hop := saved["port_hop"].(map[string]any)
	if hop["enabled"] != true || hop["port_range"] != "20000-40000" || int(hop["listen_port"].(float64)) != 443 {
		t.Fatalf("unexpected persisted port_hop: %v", hop)
	}
}
