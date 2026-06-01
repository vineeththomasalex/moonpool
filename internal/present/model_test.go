package present

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// passthroughRenderer is a test Renderer that returns the body verbatim. It
// keeps View() output deterministic so we can assert on visual structure
// without depending on glamour styling or terminal width fold behaviour.
func passthroughRenderer(body string, _ int) (string, error) { return body, nil }

// drive walks a fresh Model through a WindowSizeMsg so it becomes ready and
// renders the first slide. Mirrors what bubbletea does on real startup.
func drive(slides []Slide, w, h int) Model {
	m := NewModel(slides, "test.mdp", passthroughRenderer)
	updated, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return updated.(Model)
}

// fakeSixel constructs a synthetic Sixel DCS sequence with `bands` bands
// (each band = 6 vertical pixels). Used to assert that View() correctly
// reserves visual rows for inline images without scrolling over the title.
func fakeSixel(bands int) string {
	body := strings.Repeat("!~", 8)
	for i := 1; i < bands; i++ {
		body += "-" + strings.Repeat("!~", 8)
	}
	return "\x1bPq" + body + "\x1b\\"
}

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
		{"single small sixel", "before\n" + fakeSixel(1) + "\nafter", 0},
		{"single medium sixel", fakeSixel(4), 1},
		{"single large sixel", fakeSixel(20), 5},
		{"two sixels accumulate", fakeSixel(10) + "\nmid\n" + fakeSixel(10), 4},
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
	body := fakeSixel(10)
	if got := countSixelOverflowRows(body); got != 5 {
		t.Errorf("with cellPx=10, overflow = %d, want 5", got)
	}
}

// TestView_FitsHeightExactly_NoSixel asserts the baseline frame invariant:
// for a slide with no embedded images, View() produces exactly m.height
// text-lines. If this regresses, bubbletea's diff renderer will leak stale
// content into trailing rows on resize/navigation.
func TestView_FitsHeightExactly_NoSixel(t *testing.T) {
	slides := []Slide{{Title: "Hello", Body: "# Hello\n\nSome body text here.", Index: 1}}
	m := drive(slides, 80, 24)
	out := m.View()
	if got := lipgloss.Height(out); got != 24 {
		t.Fatalf("View() height = %d, want exactly 24 (the terminal height)", got)
	}
}

// TestView_FitsHeightExactly_WithSixel is the REGRESSION test for the bug
// where embedded Sixel images consumed ~20 visual rows but only 1 text-line,
// causing the body region to overflow the screen, the terminal to scroll,
// and the Sixel pixels to overwrite the slide title.
//
// The invariant: text-lines + sixel visual overflow == m.height. If that
// equality breaks, the fix in bodyHeight() has regressed.
func TestView_FitsHeightExactly_WithSixel(t *testing.T) {
	// 20-band Sixel = 120 px = ~6 cells at default cellPx=20.
	slides := []Slide{{
		Title: "Diagram",
		Body:  "# Diagram\n\nSome text\n\n" + fakeSixel(20) + "\n\nmore text",
		Index: 1,
	}}
	m := drive(slides, 80, 30)
	out := m.View()

	textLines := lipgloss.Height(out)
	sixelOverflow := countSixelOverflowRows(out)
	visualRows := textLines + sixelOverflow

	if visualRows != 30 {
		t.Errorf("visual rows = %d (text=%d + sixelOverflow=%d), want 30 — frame doesn't fit screen exactly",
			visualRows, textLines, sixelOverflow)
	}
	if visualRows > 30 {
		t.Errorf("REGRESSION: frame consumes more visual rows than screen height — terminal would scroll and overwrite title")
	}
}

// TestView_FitsHeightExactly_MultipleSixels stresses the per-Sixel
// accumulation in countSixelOverflowRows by including several DCS sequences
// in one body.
func TestView_FitsHeightExactly_MultipleSixels(t *testing.T) {
	body := "# Multi\n\n" + fakeSixel(10) + "\n\ntext\n\n" + fakeSixel(15) + "\n\nend"
	slides := []Slide{{Title: "Multi", Body: body, Index: 1}}
	m := drive(slides, 80, 40)
	out := m.View()

	textLines := lipgloss.Height(out)
	sixelOverflow := countSixelOverflowRows(out)
	visualRows := textLines + sixelOverflow

	if visualRows != 40 {
		t.Errorf("visual rows = %d (text=%d + sixelOverflow=%d), want 40", visualRows, textLines, sixelOverflow)
	}
}

// TestView_EmojiTitleDoesNotCrash is the REGRESSION test for the go-figure
// bug. The figure library calls log.Fatal("invalid input.") on emoji input,
// which would kill the entire TUI. The asciiForFiglet sanitizer must absorb
// these characters before they reach figure.NewFigure.
func TestView_EmojiTitleDoesNotCrash(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("emoji title caused a panic (likely go-figure regression): %v", r)
		}
	}()
	slides := []Slide{
		{Title: "🌊 Moonpool — what's next…", Body: "# 🌊 Moonpool — what's next…\n\nbody", Index: 1},
	}
	m := drive(slides, 80, 24)
	out := m.View()
	if out == "" {
		t.Fatal("View() returned empty string for emoji-title slide")
	}
	if lipgloss.Height(out) != 24 {
		t.Errorf("View() height = %d, want 24", lipgloss.Height(out))
	}
}

// TestView_EmojiOnlyTitleFallsBackToPlain covers the edge case where the
// sanitizer empties the title (all-emoji); the presenter should fall back to
// a non-ASCII-art rendering rather than crash or render a blank title.
func TestView_EmojiOnlyTitleFallsBackToPlain(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("all-emoji title caused a panic: %v", r)
		}
	}()
	slides := []Slide{{Title: "🌊🎉📎", Body: "# 🌊🎉📎\n\nbody", Index: 1}}
	m := drive(slides, 80, 24)
	out := m.View()
	if out == "" {
		t.Fatal("View() returned empty string for emoji-only title")
	}
}

// TestView_FooterShowsPageCount asserts that the footer renders the current
// slide position. Strips ANSI before comparing to keep the assertion
// independent of styling.
func TestView_FooterShowsPageCount(t *testing.T) {
	slides := []Slide{
		{Title: "A", Body: "# A\n\none", Index: 1},
		{Title: "B", Body: "# B\n\ntwo", Index: 2},
		{Title: "C", Body: "# C\n\nthree", Index: 3},
	}
	m := drive(slides, 80, 24)
	plain := stripANSI(m.View())
	if !strings.Contains(plain, "1 / 3") {
		t.Errorf("footer should show '1 / 3', got:\n%s", lastLine(plain))
	}
}

// TestModel_NavigatesForwardAndBackward exercises the keyboard handlers.
// Catches accidental breakage of go-to-next/prev or 1-9 jump shortcuts.
func TestModel_NavigatesForwardAndBackward(t *testing.T) {
	slides := []Slide{
		{Title: "A", Body: "# A\n\none", Index: 1},
		{Title: "B", Body: "# B\n\ntwo", Index: 2},
		{Title: "C", Body: "# C\n\nthree", Index: 3},
	}
	m := drive(slides, 80, 24)

	// Right arrow → slide 2
	mm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m = mm.(Model)
	if m.current != 1 {
		t.Errorf("after Right: current = %d, want 1", m.current)
	}

	// '3' jumps to slide 3 (index 2)
	mm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	m = mm.(Model)
	if m.current != 2 {
		t.Errorf("after '3': current = %d, want 2", m.current)
	}

	// G → last
	mm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'G'}})
	m = mm.(Model)
	if m.current != 2 {
		t.Errorf("after 'G': current = %d, want 2", m.current)
	}

	// g → first
	mm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}})
	m = mm.(Model)
	if m.current != 0 {
		t.Errorf("after 'g': current = %d, want 0", m.current)
	}

	// Left from slide 0 stays at 0 (no wrap-around)
	mm, _ = m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	m = mm.(Model)
	if m.current != 0 {
		t.Errorf("after Left at slide 0: current = %d, want 0 (no wrap)", m.current)
	}
}

// TestView_ResizeRecomputesFrame catches regressions in resizeViewport: after
// a WindowSizeMsg the frame must still equal the new height exactly.
func TestView_ResizeRecomputesFrame(t *testing.T) {
	slides := []Slide{{Title: "Resize", Body: "# Resize\n\nbody", Index: 1}}
	m := drive(slides, 80, 24)

	mm, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	m = mm.(Model)
	if got := lipgloss.Height(m.View()); got != 40 {
		t.Errorf("after resize to 100x40: View() height = %d, want 40", got)
	}

	mm, _ = m.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
	m = mm.(Model)
	if got := lipgloss.Height(m.View()); got != 20 {
		t.Errorf("after resize to 60x20: View() height = %d, want 20", got)
	}
}

// stripANSI removes CSI/SGR sequences for assertions on rendered output.
// Keep it minimal — the bigger codebase has helpers but the present package
// doesn't import them to avoid a test-only dep cycle.
func stripANSI(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\x1b' && i+1 < len(s) && s[i+1] == '[' {
			// CSI: skip until letter (final byte in range @–~)
			i += 2
			for i < len(s) && !(s[i] >= '@' && s[i] <= '~') {
				i++
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func lastLine(s string) string {
	lines := strings.Split(s, "\n")
	return lines[len(lines)-1]
}
