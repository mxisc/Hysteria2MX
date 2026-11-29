package panel

import "testing"

func TestNormalizeNodeNetworkSettings(t *testing.T) {
	for _, invalid := range []int{-10, 0, 1, 4, 3601, 9999} {
		if got := normalizeWatchdogIntervalSeconds(invalid); got != defaultWatchdogIntervalSeconds {
			t.Fatalf("normalizeWatchdogIntervalSeconds(%d) = %d, want %d", invalid, got, defaultWatchdogIntervalSeconds)
		}
		if got := normalizePortHopIntervalSeconds(invalid); got != defaultPortHopIntervalSeconds {
			t.Fatalf("normalizePortHopIntervalSeconds(%d) = %d, want %d", invalid, got, defaultPortHopIntervalSeconds)
		}
	}
	for _, valid := range []int{5, 10, 30, 60, 3600} {
		if got := normalizeWatchdogIntervalSeconds(valid); got != valid {
			t.Fatalf("normalizeWatchdogIntervalSeconds(%d) = %d, want %d", valid, got, valid)
		}
		if got := normalizePortHopIntervalSeconds(valid); got != valid {
			t.Fatalf("normalizePortHopIntervalSeconds(%d) = %d, want %d", valid, got, valid)
		}
	}

	for _, valid := range []int{0, 8, 16, 32, 64} {
		if got := normalizeUDPBufferMB(valid); got != valid {
			t.Fatalf("normalizeUDPBufferMB(%d) = %d, want %d", valid, got, valid)
		}
	}
	for _, invalid := range []int{-1, 4, 12, 128} {
		if got := normalizeUDPBufferMB(invalid); got != 0 {
			t.Fatalf("normalizeUDPBufferMB(%d) = %d, want 0", invalid, got)
		}
	}

	if got, err := normalizePortHopRange(" 20000 - 40000 ", 443); err != nil || got != "20000-40000" {
		t.Fatalf("normalizePortHopRange valid failed: got=%q err=%v", got, err)
	}
	for _, bad := range []string{"443", "80-443", "40000-20000", "20000-20000", "20000-70000", "abc-def", "20000-30000,40000"} {
		if _, err := normalizePortHopRange(bad, 443); err == nil {
			t.Fatalf("normalizePortHopRange(%q) should fail", bad)
		}
	}
	if _, err := normalizePortHopRange("20000-40000", 25000); err == nil {
		t.Fatal("normalizePortHopRange containing listenPort should fail")
	}
}
