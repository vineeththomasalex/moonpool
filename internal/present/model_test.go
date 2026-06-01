package present

import (
	"strings"
	"testing"
)

func TestAsciiForFiglet(t *testing.T) {
	cases := []struct {
		name, in, want string
	}{
		{"plain ascii passes through", "Hello World", "Hello World"},
		{"emoji is dropped", "🌊 Moonpool", "Moonpool"},
		{"em-dash folded to hyphen", "Mermaid subsystem — the fork", "Mermaid subsystem - the fork"},
		{"en-dash folded to hyphen", "Pages 1–3", "Pages 1-3"},
		{"curly quotes folded", "What\u2019s next \u201Cnow\u201D", "What's next \"now\""},
		{"ellipsis expanded", "Loading\u2026", "Loading..."},
		{"non-breaking space folded", "A\u00A0B", "A B"},
		{"multiple emoji collapse to single space", "🎉🎉 done", "done"},
		{"all-emoji becomes empty", "🌊🎉📎", ""},
		{"backticks preserved", "`code` in title", "`code` in title"},
		{"ampersand preserved", "Images & security", "Images & security"},
		{"leading/trailing whitespace trimmed", "  hi  ", "hi"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := asciiForFiglet(tc.in)
			if got != tc.want {
				t.Errorf("asciiForFiglet(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestCountSixelOverflowRows(t *testing.T) {
	// makeSixel constructs a fake DCS Sixel sequence with `bands` bands
	// (separated by '-'). Each band represents 6 vertical pixels.
	makeSixel := func(bands int) string {
		body := strings.Repeat("!~", 10) // some sixel data
		for i := 1; i < bands; i++ {
			body += "-" + strings.Repeat("!~", 10)
		}
		return "\x1bPq" + body + "\x1b\\"
	}

	// With default cellPx=20 and 6 px per band: ceil(bands*6 / 20)
	// 1 band  → 6px  → ceil(6/20)  = 1 cell  → overflow 0
	// 4 bands → 24px → ceil(24/20) = 2 cells → overflow 1
	// 10 bands → 60px → ceil(60/20) = 3 cells → overflow 2
	// 20 bands → 120px → ceil(120/20) = 6 cells → overflow 5
	cases := []struct {
		name        string
		content     string
		wantMinimum int
	}{
		{"no sixel", "just plain text\nwith some lines", 0},
		{"single small sixel", "before\n" + makeSixel(1) + "\nafter", 0},
		{"single medium sixel", makeSixel(4), 1},
		{"single large sixel", makeSixel(20), 5},
		{"two sixels accumulate", makeSixel(10) + "\nmid\n" + makeSixel(10), 4},
		{"truncated dcs ignored", "\x1bPq...no terminator", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := countSixelOverflowRows(tc.content)
			if got != tc.wantMinimum {
				t.Errorf("countSixelOverflowRows() = %d, want %d", got, tc.wantMinimum)
			}
		})
	}
}

func TestCountSixelOverflowRows_RespectsEnvOverride(t *testing.T) {
	// 10 bands = 60 px. cellPx=10 → ceil(60/10)=6 cells → overflow 5
	t.Setenv("MOONPOOL_SIXEL_CELL_PX_H", "10")
	body := "\x1bPq" + strings.Repeat("!~", 10)
	for i := 1; i < 10; i++ {
		body += "-" + strings.Repeat("!~", 10)
	}
	body += "\x1b\\"
	if got := countSixelOverflowRows(body); got != 5 {
		t.Errorf("with cellPx=10, overflow = %d, want 5", got)
	}
}
