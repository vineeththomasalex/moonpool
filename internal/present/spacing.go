package present

import (
	"os"
	"regexp"
	"strconv"
	"strings"
)

// bulletLine matches lines whose visible content begins with a list-item
// marker that glamour emits — `•` (unordered), `◦` / `▪` (nested), or
// `N.` (ordered) — preceded by optional whitespace. Leading ANSI SGR
// sequences (\x1b[...m) are tolerated because glamour colours bullets.
var bulletLine = regexp.MustCompile(`^(?:\x1b\[[0-9;]*m)*[ \t]*(?:[•◦▪]|[0-9]+\.)[ \t]+`)

// dcsStart / dcsEnd bracket Sixel DCS sequences whose interior must not
// be touched (the bytes inside encode an image, not text).
const (
	dcsStart = "\x1bP"
	dcsEnd   = "\x1b\\"
)

// expandLineSpacing injects a blank line after every list-item line in the
// rendered slide body so bullets visually "breathe" on a slide instead of
// stacking tight. Paragraph breaks already get a blank line from glamour;
// list items don't by default, which makes decks feel cramped. Lines
// inside a Sixel DCS sequence are passed through untouched — adding a
// newline mid-DCS would corrupt the image.
//
// Disabled by setting MOONPOOL_PRESENT_SPACING=tight.
// Default is to add one blank line after each bullet (loose).
func expandLineSpacing(content string) string {
	if strings.EqualFold(strings.TrimSpace(os.Getenv("MOONPOOL_PRESENT_SPACING")), "tight") {
		return content
	}
	// Extra blank lines after a bullet line. Default 1 (one blank line).
	gap := 1
	if v := strings.TrimSpace(os.Getenv("MOONPOOL_PRESENT_BULLET_GAP")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			gap = n
		}
	}
	if gap == 0 {
		return content
	}

	lines := strings.Split(content, "\n")
	out := make([]string, 0, len(lines)+len(lines)/4)
	inDCS := false
	for i, line := range lines {
		out = append(out, line)
		// Track whether we're inside a Sixel DCS sequence so we don't
		// inject blank lines mid-image.
		if !inDCS && strings.Contains(line, dcsStart) && !strings.Contains(line, dcsEnd) {
			inDCS = true
		} else if inDCS && strings.Contains(line, dcsEnd) {
			inDCS = false
			continue
		}
		if inDCS {
			continue
		}
		if !bulletLine.MatchString(line) {
			continue
		}
		// Skip if the very next line is already blank — don't double up.
		if i+1 < len(lines) && strings.TrimSpace(stripANSIForSpacing(lines[i+1])) == "" {
			continue
		}
		for j := 0; j < gap; j++ {
			out = append(out, "")
		}
	}
	return strings.Join(out, "\n")
}

// stripANSIForSpacing removes SGR (\x1b[...m) sequences from s so we can
// match against the visible text without ANSI colour noise. Intentionally
// minimal — only strips CSI SGR, not OSC / DCS / other escapes.
var sgrRE = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripANSIForSpacing(s string) string {
	return sgrRE.ReplaceAllString(s, "")
}
