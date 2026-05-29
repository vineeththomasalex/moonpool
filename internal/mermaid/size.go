package mermaid

import (
	"os"
	"strconv"
)

// Default sizing constants for translating a terminal column count into a
// target PNG width. Cell width is an estimate because the actual pixel size
// of a terminal cell varies with the user's font + zoom and no portable
// query is currently used. The estimate of 10px/cell matches Windows
// Terminal's defaults closely; users can override via env vars.
const (
	defaultCellWidthPx = 10
	defaultMaxWidthPx  = 1600
	defaultMinWidthPx  = 400
)

// TargetWidthPx returns the PNG width, in pixels, that mermaid diagrams
// should be rendered or resampled to so they fit the terminal's column
// width without horizontal clipping. The result is snapped to a multiple of
// the cell width so the image aligns to terminal cell boundaries.
//
// Tuning env vars:
//
//   - MOONPOOL_MERMAID_CELL_PX  estimated terminal cell width in pixels
//     (default 10). Set this if your font/zoom makes
//     diagrams render too small or too big.
//   - MOONPOOL_MERMAID_MAX_PX   upper bound on render width in pixels
//     (default 1600). Stops gigantic terminals from
//     producing oversized images.
//
// A value of 0 or a negative cols argument yields the default max so the
// renderer still has a sensible canvas to work with.
func TargetWidthPx(cols int) int {
	cell := envInt("MOONPOOL_MERMAID_CELL_PX", defaultCellWidthPx)
	if cell < 4 {
		cell = 4
	}
	maxPx := envInt("MOONPOOL_MERMAID_MAX_PX", defaultMaxWidthPx)
	if maxPx < defaultMinWidthPx {
		maxPx = defaultMinWidthPx
	}

	if cols <= 0 {
		return snap(maxPx, cell)
	}

	target := cols * cell
	if target > maxPx {
		target = maxPx
	}
	if target < defaultMinWidthPx {
		target = defaultMinWidthPx
	}
	return snap(target, cell)
}

// snap rounds n down to the nearest multiple of unit (>= unit).
func snap(n, unit int) int {
	if unit <= 0 {
		return n
	}
	s := (n / unit) * unit
	if s < unit {
		s = unit
	}
	return s
}

func envInt(key string, defaultVal int) int {
	v := os.Getenv(key)
	if v == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return defaultVal
	}
	return n
}
