package mermaid

import (
	"os"
	"testing"
)

func TestTargetWidthPx_DefaultsAndCap(t *testing.T) {
	// Snapshot + clear env vars so the test is deterministic.
	saved := map[string]string{}
	for _, k := range []string{"MOONPOOL_MERMAID_CELL_PX", "MOONPOOL_MERMAID_MAX_PX"} {
		saved[k] = os.Getenv(k)
		os.Unsetenv(k)
	}
	t.Cleanup(func() {
		for k, v := range saved {
			if v == "" {
				os.Unsetenv(k)
			} else {
				os.Setenv(k, v)
			}
		}
	})

	cases := []struct {
		name string
		cols int
		want int
	}{
		{"typical-80-cols", 80, 800},  // 80 * 10 = 800, snapped to 10
		{"small-40-cols", 40, 400},    // 40 * 10 = 400, hits min floor anyway
		{"very-small-20-cols", 20, 400}, // 200 below min → floored to 400, snapped to 10 → 400
		{"large-200-cols", 200, 1600}, // 2000 > max 1600 → capped to 1600
		{"zero-cols", 0, 1600},        // no terminal info → use max
		{"negative-cols", -5, 1600},   // garbage → use max
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := TargetWidthPx(c.cols)
			if got != c.want {
				t.Errorf("TargetWidthPx(%d) = %d, want %d", c.cols, got, c.want)
			}
		})
	}
}

func TestTargetWidthPx_EnvOverride(t *testing.T) {
	saved := map[string]string{
		"MOONPOOL_MERMAID_CELL_PX": os.Getenv("MOONPOOL_MERMAID_CELL_PX"),
		"MOONPOOL_MERMAID_MAX_PX":  os.Getenv("MOONPOOL_MERMAID_MAX_PX"),
	}
	t.Cleanup(func() {
		for k, v := range saved {
			if v == "" {
				os.Unsetenv(k)
			} else {
				os.Setenv(k, v)
			}
		}
	})

	os.Setenv("MOONPOOL_MERMAID_CELL_PX", "16")
	os.Setenv("MOONPOOL_MERMAID_MAX_PX", "2000")

	// 80 cols * 16 px = 1280, snapped to 16 -> 1280
	if got := TargetWidthPx(80); got != 1280 {
		t.Errorf("TargetWidthPx(80) with cell=16 = %d, want 1280", got)
	}

	// 200 cols * 16 px = 3200, capped to 2000, snapped to 16 -> 2000 (2000 = 16 * 125)
	if got := TargetWidthPx(200); got != 2000 {
		t.Errorf("TargetWidthPx(200) with cell=16/max=2000 = %d, want 2000", got)
	}

	// Garbage values should fall back to defaults gracefully.
	os.Setenv("MOONPOOL_MERMAID_CELL_PX", "garbage")
	os.Setenv("MOONPOOL_MERMAID_MAX_PX", "")
	if got := TargetWidthPx(80); got != 800 {
		t.Errorf("with garbage env vars, TargetWidthPx(80) = %d, want 800", got)
	}
}

func TestSnap(t *testing.T) {
	cases := []struct{ n, unit, want int }{
		{800, 10, 800},
		{805, 10, 800},
		{1234, 16, 1232},
		{5, 10, 10}, // below unit → bumped up to unit
		{100, 0, 100},
	}
	for _, c := range cases {
		if got := snap(c.n, c.unit); got != c.want {
			t.Errorf("snap(%d, %d) = %d, want %d", c.n, c.unit, got, c.want)
		}
	}
}
