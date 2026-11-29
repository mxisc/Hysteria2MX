package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestWatchdogRecoversOnlyStoppedServices(t *testing.T) {
	for _, status := range []string{"active", "activating", "deactivating", "unknown", "inactive", "failed"} {
		t.Run(status, func(t *testing.T) {
			a := &agent{cfg: config{AgentConfigPath: filepath.Join(t.TempDir(), "agent.json"), ServiceName: "hysteria-server"}}
			starts := 0
			run := func(command string) (string, error) {
				if strings.Contains(command, "is-active") {
					return status, errors.New("exit 3")
				}
				starts++
				return "", nil
			}
			a.recoverServiceWith(run)
			want := 0
			if status == "inactive" || status == "failed" {
				want = 1
			}
			if starts != want {
				t.Fatalf("starts=%d want=%d", starts, want)
			}
			if err := a.setServiceStopped(true); err != nil {
				t.Fatal(err)
			}
			// A new Agent instance must preserve a manual stop across restarts.
			b := &agent{cfg: a.cfg}
			b.recoverServiceWith(run)
			if starts != want {
				t.Fatal("manual stop was overridden")
			}
			if err := b.setServiceStopped(false); err != nil {
				t.Fatal(err)
			}
			b.recoverServiceWith(run)
			if starts != 2*want {
				t.Fatal("manual start did not rearm recovery")
			}
			b.selfUninstalling = true
			b.recoverServiceWith(run)
			if starts != 2*want {
				t.Fatal("recovery ran during uninstall")
			}
		})
	}
}

func TestWatchdogIntervalBounds(t *testing.T) {
	for _, seconds := range []int{0, -1, 4, 3601} {
		if watchdogInterval(seconds) != 30*time.Second {
			t.Fatal(seconds)
		}
	}
	if watchdogInterval(60) != time.Minute {
		t.Fatal("custom interval ignored")
	}
}

func TestUpdateWatchdogIntervalPersistsAndSignals(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "agent.json")
	initial := `{"node_id":1,"service_name":"hysteria-server","custom_field":"keep"}`
	if err := os.WriteFile(cfgPath, []byte(initial), 0o600); err != nil {
		t.Fatal(err)
	}
	a := &agent{cfg: config{AgentConfigPath: cfgPath, ServiceName: "hysteria-server"}}
	ch := a.watchdogSignalChan()

	// Unchanged default (30s) should not emit a signal.
	if err := a.updateWatchdogInterval(30); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ch:
		t.Fatal("unexpected signal when interval did not change")
	default:
	}

	if err := a.updateWatchdogInterval(10); err != nil {
		t.Fatal(err)
	}
	if a.getWatchdogInterval() != 10*time.Second {
		t.Fatalf("got %v want 10s", a.getWatchdogInterval())
	}
	select {
	case <-ch:
	default:
		t.Fatal("expected hot-reload signal after interval change")
	}

	data, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	var saved map[string]any
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if saved["custom_field"] != "keep" {
		t.Fatalf("unknown field was not preserved: %v", saved)
	}
	if int(saved["watchdog_interval_seconds"].(float64)) != 10 {
		t.Fatalf("persisted watchdog_interval_seconds=%v want 10", saved["watchdog_interval_seconds"])
	}
}

func TestRunServiceWatchdogImmediateAndHotReload(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "agent.json")
	if err := os.WriteFile(cfgPath, []byte(`{"node_id":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	a := &agent{cfg: config{AgentConfigPath: cfgPath, WatchdogIntervalSeconds: 60}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var checks atomic.Int32
	done := make(chan struct{})
	go func() {
		defer close(done)
		a.runServiceWatchdogWith(ctx, func() {
			checks.Add(1)
		})
	}()

	deadline := time.Now().Add(time.Second)
	for checks.Load() < 1 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if checks.Load() < 1 {
		t.Fatal("watchdog did not run an initial check immediately")
	}

	if err := a.updateWatchdogInterval(12); err != nil {
		t.Fatal(err)
	}
	deadline = time.Now().Add(time.Second)
	for checks.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if checks.Load() < 2 {
		t.Fatal("watchdog did not re-check after hot-reload")
	}
	cancel()
	<-done
}
