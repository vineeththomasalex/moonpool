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

// SixelSupported best-effort detects whether the current terminal can render
// Sixel images. Today we recognise Windows Terminal ≥ 1.22.
func SixelSupported() bool {
	if os.Getenv("WT_SESSION") != "" && windowsTerminalVersionAtLeast(1, 22) {
		return true
	}
	// Common Sixel-capable non-Windows terminals advertise themselves through
	// TERM_PROGRAM or COLORTERM. We add a few well-known ones; this list can
	// grow over time without breaking the default behaviour.
	switch os.Getenv("TERM_PROGRAM") {
	case "WezTerm", "mlterm":
		return true
	}
	if t := os.Getenv("TERM"); strings.Contains(t, "mlterm") || strings.Contains(t, "yaft") || strings.Contains(t, "foot") {
		return true
	}
	return false
}

// windowsTerminalVersionAtLeast asks wt.exe for its version and compares it to
// the supplied major.minor pair. On any error we conservatively return false.
func windowsTerminalVersionAtLeast(major, minor int) bool {
	path, err := exec.LookPath("wt.exe")
	if err != nil {
		return false
	}
	out, err := exec.Command(path, "--version").Output()
	if err != nil {
		return false
	}
	// `wt --version` prints something like "Windows Terminal 1.24.10921.0".
	return versionAtLeast(string(out), major, minor)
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
