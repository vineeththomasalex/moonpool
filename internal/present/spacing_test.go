package present

import (
	"strings"
	"testing"
)

func TestExpandLineSpacing_AddsBlankAfterBullets(t *testing.T) {
	t.Setenv("MOONPOOL_PRESENT_SPACING", "")
	t.Setenv("MOONPOOL_PRESENT_BULLET_GAP", "")
	in := "• item 1\n• item 2\n• item 3\n"
	out := expandLineSpacing(in)
	want := "• item 1\n\n• item 2\n\n• item 3\n"
	if out != want {
		t.Fatalf("got:\n%q\nwant:\n%q", out, want)
	}
}

func TestExpandLineSpacing_AddsBlankAfterNumberedItems(t *testing.T) {
	in := "1. first\n2. second\n3. third\n"
	out := expandLineSpacing(in)
	want := "1. first\n\n2. second\n\n3. third\n"
	if out != want {
		t.Fatalf("got:\n%q\nwant:\n%q", out, want)
	}
}

func TestExpandLineSpacing_TolerateLeadingANSI(t *testing.T) {
	// Glamour wraps bullets with SGR codes; the regex must see past them.
	in := "\x1b[36m• colored item\x1b[0m\n\x1b[36m• another\x1b[0m\n"
	out := expandLineSpacing(in)
	if !strings.Contains(out, "colored item\x1b[0m\n\n\x1b[36m• another") {
		t.Fatalf("expected blank line between coloured bullets, got: %q", out)
	}
}

func TestExpandLineSpacing_DoesNotDoubleUp(t *testing.T) {
	// If a blank already follows the bullet, don't add another.
	in := "• item\n\nparagraph\n"
	out := expandLineSpacing(in)
	if out != in {
		t.Fatalf("should be idempotent on already-spaced content; got:\n%q", out)
	}
}

func TestExpandLineSpacing_LeavesNonBulletsAlone(t *testing.T) {
	in := "regular line 1\nregular line 2\nregular line 3\n"
	out := expandLineSpacing(in)
	if out != in {
		t.Fatalf("non-list lines should pass through verbatim; got:\n%q", out)
	}
}

func TestExpandLineSpacing_TightModeDisables(t *testing.T) {
	t.Setenv("MOONPOOL_PRESENT_SPACING", "tight")
	in := "• item 1\n• item 2\n"
	out := expandLineSpacing(in)
	if out != in {
		t.Fatalf("tight mode should return input verbatim; got:\n%q", out)
	}
}

func TestExpandLineSpacing_GapEnvOverride(t *testing.T) {
	t.Setenv("MOONPOOL_PRESENT_BULLET_GAP", "2")
	// Use a trailing non-bullet line so the gap actually applies to item 2.
	in := "• item 1\n• item 2\nparagraph\n"
	out := expandLineSpacing(in)
	want := "• item 1\n\n\n• item 2\n\n\nparagraph\n"
	if out != want {
		t.Fatalf("got:\n%q\nwant:\n%q", out, want)
	}
}

func TestExpandLineSpacing_GapZeroDisables(t *testing.T) {
	t.Setenv("MOONPOOL_PRESENT_BULLET_GAP", "0")
	in := "• item 1\n• item 2\n"
	out := expandLineSpacing(in)
	if out != in {
		t.Fatalf("gap=0 should pass through; got:\n%q", out)
	}
}

func TestExpandLineSpacing_PreservesSixelInterior(t *testing.T) {
	// A Sixel DCS line embedded in the content — its interior bytes must
	// not get blank lines injected even if they happen to look bullet-ish.
	sixel := "\x1bP" + "q!~!~-!~!~" + "\x1b\\"
	in := "• before\n" + sixel + "\n• after\n"
	out := expandLineSpacing(in)
	// The DCS bytes must still be intact and contiguous.
	if !strings.Contains(out, sixel) {
		t.Fatalf("Sixel DCS was corrupted by spacing expansion: %q", out)
	}
	// And both bullets should still get their blank-line separators.
	if !strings.HasPrefix(out, "• before\n\n") {
		t.Fatalf("expected blank line after first bullet; got: %q", out)
	}
}

func TestExpandLineSpacing_IndentedBullets(t *testing.T) {
	in := "  • nested 1\n  • nested 2\n"
	out := expandLineSpacing(in)
	want := "  • nested 1\n\n  • nested 2\n"
	if out != want {
		t.Fatalf("got:\n%q\nwant:\n%q", out, want)
	}
}
