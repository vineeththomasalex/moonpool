package mermaid

import (
	"os"
	"strings"
)

// SixelMode controls when moonpool tries to emit Sixel for mermaid blocks.
type SixelMode int

const (
	// SixelAuto enables Sixel only when the terminal is detected to support it.
	SixelAuto SixelMode = iota
	// SixelAlways forces Sixel emission regardless of detection.
	SixelAlways
	// SixelNever disables Sixel; mermaid blocks render as fenced code blocks.
	SixelNever
)

// ParseSixelMode parses a CLI flag value into a SixelMode. Unknown values fall
// back to SixelAuto.
func ParseSixelMode(s string) SixelMode {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "always", "on", "force":
		return SixelAlways
	case "never", "off", "none":
		return SixelNever
	default:
		return SixelAuto
	}
}

// Enabled reports whether mermaid Sixel rendering should run for this mode.
func (m SixelMode) Enabled() bool {
	switch m {
	case SixelAlways:
		return true
	case SixelNever:
		return false
	default:
		return SixelSupported()
	}
}

// SixelSupported reports whether the current terminal should be assumed
// Sixel-capable.
//
// Policy: **default to enabled** and rely on env hints to disable. We do NOT
// probe terminal capabilities by shelling out to anything — earlier versions of
// this function called `wt.exe --version`, which spawns a Windows Terminal
// help-dialog window for every invocation because `--version` is not a
// recognised wt.exe argument. The user experience (popups everywhere) was
// strictly worse than the alternative (a transient render glitch on
// pre-1.22 Windows Terminal, which is on auto-update and ~2 years old now).
//
// Detection order:
//  1. MOONPOOL_SIXEL env var ("on"/"1"/"true" → force on; "off"/"0"/"false" → force off)
//  2. Default: assume supported. Users on a hostile terminal can opt out with
//     --sixel=never or MOONPOOL_SIXEL=off.
//
// Why this is safe:
//   - Windows Terminal has shipped Sixel since 1.22 (Oct 2024) and auto-updates.
//   - WezTerm, mlterm, foot, yaft, kitty, ghostty, contour all support Sixel.
//   - The most common non-Sixel cases (legacy conhost, classic xterm) either
//     gracefully ignore the DCS sequence or print garbage — and either way
//     the user can opt out with --sixel=never or MOONPOOL_SIXEL=off.
func SixelSupported() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("MOONPOOL_SIXEL"))) {
	case "on", "1", "true", "always":
		return true
	case "off", "0", "false", "never":
		return false
	}
	return true
}
