package mermaid

import (
	"os"
	"os/exec"
	"strconv"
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
// Policy: **default to enabled**. We only return false when we have positive
// evidence that Sixel won't work. This is the right default in 2025+ because:
//   - Windows Terminal has had Sixel since 1.22 (Oct 2024) and is on auto-update.
//   - WezTerm, mlterm, foot, yaft, kitty, ghostty, contour all support it.
//   - The most common non-Sixel cases (legacy conhost, classic xterm) either
//     gracefully ignore the DCS sequence or print garbage — and in those cases
//     the user can opt out with --sixel=never or MOONPOOL_SIXEL=off.
//
// Detection order:
//  1. MOONPOOL_SIXEL env var ("on"/"1"/"true" → force on; "off"/"0"/"false" → force off)
//  2. Confirmed pre-1.22 Windows Terminal (via wt --version, when it parses)
//  3. Confirmed legacy conhost (no WT_SESSION, no Sixel-friendly TERM/TERM_PROGRAM, on Windows)
//  4. Default: assume supported.
func SixelSupported() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("MOONPOOL_SIXEL"))) {
	case "on", "1", "true", "always":
		return true
	case "off", "0", "false", "never":
		return false
	}
	if os.Getenv("WT_SESSION") != "" {
		// Windows Terminal: only deny if we can *prove* version < 1.22.
		// Empty / unreadable `wt --version` (common when stdout is redirected)
		// leaves us assuming the user is on a modern build.
		if known, atLeast := windowsTerminalVersionKnown(1, 22); known && !atLeast {
			return false
		}
		return true
	}
	// Not in WT. On Windows the only remaining terminal is usually classic
	// conhost.exe, which doesn't render Sixel — but it also doesn't crash on
	// the DCS sequence. We still default to enabled per the policy above; the
	// user can pass --sixel=never to disable.
	return true
}

// windowsTerminalVersionKnown asks wt.exe for its version. It returns
// (known, atLeast): `known` is true only when we successfully parsed a version
// number; `atLeast` then says whether that version meets the major.minor
// constraint. Both are false when wt.exe is missing, errors out, or returns
// output we can't parse (e.g. empty output when stdout is redirected).
func windowsTerminalVersionKnown(major, minor int) (known, atLeast bool) {
	path, err := exec.LookPath("wt.exe")
	if err != nil {
		return false, false
	}
	out, err := exec.Command(path, "--version").Output()
	if err != nil {
		return false, false
	}
	if strings.TrimSpace(string(out)) == "" {
		return false, false
	}
	return true, versionAtLeast(string(out), major, minor)
}

// windowsTerminalVersionAtLeast is kept for backward compatibility with the
// existing tests. It returns true only when a version is positively known to
// meet the constraint — empty/missing output yields false.
func windowsTerminalVersionAtLeast(major, minor int) bool {
	known, atLeast := windowsTerminalVersionKnown(major, minor)
	return known && atLeast
}

func versionAtLeast(text string, major, minor int) bool {
	for _, field := range strings.Fields(text) {
		parts := strings.Split(field, ".")
		if len(parts) < 2 {
			continue
		}
		maj, err1 := strconv.Atoi(parts[0])
		min, err2 := strconv.Atoi(parts[1])
		if err1 != nil || err2 != nil {
			continue
		}
		if maj > major || (maj == major && min >= minor) {
			return true
		}
		// First numeric token found that doesn't satisfy the constraint
		// determines the answer.
		return false
	}
	return false
}
