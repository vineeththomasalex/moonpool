package images

import (
	"regexp"
	"strings"
)

// ansiCSIOrOSC strips ANSI CSI and OSC sequences that glamour wraps around
// our placeholder text when rendering it as part of a paragraph. Mirrors
// the equivalent in internal/mermaid.
var ansiCSIOrOSC = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]|\x1b\][^\x07\x1b]*(\x07|\x1b\\)`)

// PostProcess walks `rendered` line by line, locates lines whose visible
// text (after ANSI stripping) is exactly a placeholder from `subs`, and
// replaces the whole line with the matching Sixel escape sequence, padded
// with a leading and trailing blank text-line so the image sits on its own
// row with visible breathing room from surrounding paragraphs.
func PostProcess(rendered string, subs map[string]string) string {
	if len(subs) == 0 {
		return rendered
	}
	lines := strings.Split(rendered, "\n")
	for i, line := range lines {
		visible := strings.TrimSpace(ansiCSIOrOSC.ReplaceAllString(line, ""))
		if !strings.HasPrefix(visible, placeholderPrefix) {
			continue
		}
		if seq, ok := subs[visible]; ok {
			lines[i] = "\n" + seq + "\n"
		}
	}
	return strings.Join(lines, "\n")
}
