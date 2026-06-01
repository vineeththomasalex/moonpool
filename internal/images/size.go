package images

import (
	"os"
	"strconv"
)

// Sizing constants tuned for typical Windows Terminal / WezTerm cells. Unlike
// mermaid diagrams (which have a minimum readable size), images should never
// be upscaled — a 32x32 icon stays 32x32, not blown up to fit the column
// width — so there is no minimum floor here.
const (
	defaultImageCellWidthPx = 10
	defaultImageMaxWidthPx  = 1600
)

// TargetWidthPx returns the maximum pixel width an image should be resampled
// to so it fits the terminal's column count. The returned value is snapped to
// a multiple of the cell width so the rendered image aligns to terminal cell
// boundaries (matches the mermaid pipeline's cell-aligned widths).
//
// Tuning env vars:
//
//   - MOONPOOL_IMAGE_CELL_PX  estimated terminal cell width in pixels
//     (default 10). Override if your font/zoom makes
//     images look too small or too big.
//   - MOONPOOL_IMAGE_MAX_PX   upper bound on render width in pixels
//     (default 1600). Caps the canvas on huge terminals.
//
// A non-positive cols falls back to the configured max — useful when the
// terminal width isn't known (piped stdout).
func TargetWidthPx(cols int) int {
	cell := envInt("MOONPOOL_IMAGE_CELL_PX", defaultImageCellWidthPx)
	if cell < 4 {
		cell = 4
	}
	maxPx := envInt("MOONPOOL_IMAGE_MAX_PX", defaultImageMaxWidthPx)
	if maxPx < cell {
		maxPx = cell
	}
	if cols <= 0 {
		return snapDown(maxPx, cell)
	}
	target := cols * cell
	if target > maxPx {
		target = maxPx
	}
	return snapDown(target, cell)
}

// snapDown rounds n down to the nearest multiple of unit (at least unit).
func snapDown(n, unit int) int {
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
