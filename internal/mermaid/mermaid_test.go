package mermaid

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"
)

func TestParseSixelMode(t *testing.T) {
	cases := map[string]SixelMode{
		"":        SixelAuto,
		"auto":    SixelAuto,
		"Auto":    SixelAuto,
		"always":  SixelAlways,
		"ALWAYS":  SixelAlways,
		"on":      SixelAlways,
		"force":   SixelAlways,
		"never":   SixelNever,
		"NEVER":   SixelNever,
		"off":     SixelNever,
		"none":    SixelNever,
		"bogus":   SixelAuto,
		"  auto ": SixelAuto,
	}
	for in, want := range cases {
		if got := ParseSixelMode(in); got != want {
			t.Errorf("ParseSixelMode(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestSixelMode_Enabled(t *testing.T) {
	if !SixelAlways.Enabled() {
		t.Error("SixelAlways should always be enabled")
	}
	if SixelNever.Enabled() {
		t.Error("SixelNever should never be enabled")
	}
	// SixelAuto's result depends on the host terminal and is exercised
	// elsewhere; we don't assert on it here.
}

func TestSixelSupported_Defaults(t *testing.T) {
	// Snapshot and clear all env vars that influence detection so the test
	// is deterministic regardless of where it runs.
	saved := map[string]string{}
	for _, k := range []string{"MOONPOOL_SIXEL", "WT_SESSION", "TERM_PROGRAM", "TERM"} {
		saved[k] = os.Getenv(k)
		os.Unsetenv(k)
	}
	t.Cleanup(func() {
		for k, v := range saved {
			if v == "" {
				os.Unsetenv(k)
			} else {
				os.Setenv(k, v)
			}
		}
	})

	// Default-on policy: with no env hints at all, assume Sixel works.
	if !SixelSupported() {
		t.Error("default policy should assume Sixel is supported")
	}

	// MOONPOOL_SIXEL=off forces false.
	os.Setenv("MOONPOOL_SIXEL", "off")
	if SixelSupported() {
		t.Error("MOONPOOL_SIXEL=off should disable Sixel")
	}

	// MOONPOOL_SIXEL=on forces true (even on a hostile terminal).
	os.Setenv("MOONPOOL_SIXEL", "on")
	os.Setenv("TERM", "dumb")
	if !SixelSupported() {
		t.Error("MOONPOOL_SIXEL=on should enable Sixel")
	}

	// WT_SESSION alone does not affect the answer — we no longer probe wt.exe
	// (that probe spawned a Windows Terminal help-dialog window on every call
	// because --version isn't a recognised wt.exe argument). The default-on
	// policy handles WT users implicitly.
	os.Unsetenv("MOONPOOL_SIXEL")
	os.Setenv("WT_SESSION", "test-session")
	if !SixelSupported() {
		t.Error("WT_SESSION present should imply Sixel support by default")
	}
}

func TestPreprocess_NoBlocks(t *testing.T) {
	in := "# Hello\n\nJust prose, no diagrams.\n"
	out, subs := Preprocess(in, failRenderer(t), 0)
	if out != in {
		t.Errorf("Preprocess changed unrelated markdown:\nwant %q\ngot  %q", in, out)
	}
	if len(subs) != 0 {
		t.Errorf("expected empty subs map, got %d entries", len(subs))
	}
}

func TestPreprocess_OneBlock(t *testing.T) {
	in := "# Diagram\n\n```mermaid\nflowchart LR; A-->B\n```\n\nMore text.\n"
	rendered := false
	out, subs := Preprocess(in, func(src []byte, w int) (string, error) {
		rendered = true
		if !bytes.Equal(bytes.TrimSpace(src), []byte("flowchart LR; A-->B")) {
			t.Errorf("renderer received unexpected source: %q", src)
		}
		return "\x1bP;FAKE-SIXEL\x1b\\", nil
	}, 800)
	if !rendered {
		t.Fatal("renderer was not called")
	}
	if len(subs) != 1 {
		t.Fatalf("expected 1 substitution, got %d", len(subs))
	}
	if strings.Contains(out, "```mermaid") {
		t.Errorf("Preprocess output still contains mermaid fence:\n%s", out)
	}
	if !strings.Contains(out, placeholderPrefix) {
		t.Errorf("Preprocess output missing placeholder prefix:\n%s", out)
	}
}

func TestPreprocess_MultipleBlocks(t *testing.T) {
	in := "```mermaid\nA\n```\n\nfoo\n\n```mermaid\nB\n```\n"
	count := 0
	out, subs := Preprocess(in, func(src []byte, w int) (string, error) {
		count++
		return "\x1bP;X\x1b\\", nil
	}, 0)
	if count != 2 {
		t.Errorf("expected 2 render calls, got %d", count)
	}
	// Both diagram bodies were different, so we should have 2 distinct subs.
	if len(subs) != 2 {
		t.Errorf("expected 2 substitutions, got %d", len(subs))
	}
	if strings.Contains(out, "```mermaid") {
		t.Errorf("Preprocess output still contains mermaid fence:\n%s", out)
	}
}

func TestPreprocess_IdenticalBlocksDedupe(t *testing.T) {
	in := "```mermaid\nA\n```\n\n```mermaid\nA\n```\n"
	out, subs := Preprocess(in, func(src []byte, w int) (string, error) {
		return "\x1bP;X\x1b\\", nil
	}, 0)
	if len(subs) != 1 {
		t.Errorf("identical sources should produce one substitution entry, got %d", len(subs))
	}
	// Output should still contain two placeholder occurrences though.
	if got := strings.Count(out, placeholderPrefix); got != 2 {
		t.Errorf("expected 2 placeholder occurrences in output, got %d:\n%s", got, out)
	}
}

func TestPreprocess_RenderError(t *testing.T) {
	in := "```mermaid\nbad\n```\n"
	out, subs := Preprocess(in, func(src []byte, w int) (string, error) {
		return "", errors.New("kaboom")
	}, 0)
	if len(subs) != 0 {
		t.Errorf("error path should not register substitutions, got %d", len(subs))
	}
	if !strings.Contains(out, "```mermaid") {
		t.Errorf("error path should preserve fenced block; got:\n%s", out)
	}
	if !strings.Contains(out, "render error: kaboom") {
		t.Errorf("error path should annotate error; got:\n%s", out)
	}
}

func TestPreprocess_UnterminatedBlock(t *testing.T) {
	in := "```mermaid\nA-->B\n"
	out, subs := Preprocess(in, failRenderer(t), 0)
	if len(subs) != 0 {
		t.Errorf("unterminated block should not be rendered, got %d subs", len(subs))
	}
	if out != in {
		t.Errorf("unterminated block should be left as-is; got %q", out)
	}
}

func TestPreprocess_FourBackticks(t *testing.T) {
	in := "````mermaid\nflowchart LR; A-->B\n````\n"
	out, subs := Preprocess(in, func(src []byte, w int) (string, error) {
		return "\x1bPSIXEL\x1b\\", nil
	}, 0)
	if len(subs) != 1 {
		t.Errorf("4-backtick fence should render, got %d subs", len(subs))
	}
	if strings.Contains(out, "````") {
		t.Errorf("4-backtick fence should have been stripped; got:\n%s", out)
	}
}

func TestPreprocess_NotMermaid(t *testing.T) {
	in := "```go\nfunc main() {}\n```\n"
	out, subs := Preprocess(in, failRenderer(t), 0)
	if len(subs) != 0 {
		t.Errorf("non-mermaid fence should be untouched, got %d subs", len(subs))
	}
	if out != in {
		t.Errorf("non-mermaid fence should pass through unchanged:\n%q", out)
	}
}

func TestPreprocess_WidthForwardedToRenderer(t *testing.T) {
	in := "```mermaid\nflowchart LR; A-->B\n```\n"
	var gotWidth int
	Preprocess(in, func(src []byte, w int) (string, error) {
		gotWidth = w
		return "\x1bPSIXEL\x1b\\", nil
	}, 1234)
	if gotWidth != 1234 {
		t.Errorf("Preprocess should forward width to renderer; got %d, want 1234", gotWidth)
	}
}

func TestPostProcess_RoundTrip(t *testing.T) {
	source := "flowchart LR; A-->B"
	in := "intro\n\n```mermaid\n" + source + "\n```\n\noutro\n"
	const fakeSixel = "\x1bP;DUMMY\x1b\\"
	stage1, subs := Preprocess(in, func(src []byte, w int) (string, error) {
		return fakeSixel, nil
	}, 0)
	// Simulate glamour wrapping our placeholder paragraph in ANSI styling.
	stage2 := strings.ReplaceAll(stage1, placeholderKey(source), "\x1b[38;2;255;0;0m"+placeholderKey(source)+"\x1b[0m")
	out := PostProcess(stage2, subs)
	if !strings.Contains(out, fakeSixel) {
		t.Errorf("PostProcess did not splice Sixel back in; got:\n%q", out)
	}
	if strings.Contains(out, placeholderKey(source)) {
		t.Errorf("PostProcess left placeholder in output; got:\n%q", out)
	}
}

func TestPostProcess_NilMap(t *testing.T) {
	in := "no placeholders here\n"
	got := PostProcess(in, nil)
	if got != in {
		t.Errorf("PostProcess with nil map should be identity; got %q", got)
	}
}

// TestPostProcess_PadsSixelWithBlankLines verifies the substitution wraps
// the Sixel sequence in leading and trailing blank text-lines. This gives
// the rendered diagram visible breathing room from adjacent paragraphs and
// acts as a safety buffer against the presenter's visual-row overflow
// mis-estimating during a window resize.
func TestPostProcess_PadsSixelWithBlankLines(t *testing.T) {
	const source = "flowchart LR; A-->B"
	const sixel = "\x1bPq#FAKE\x1b\\"
	key := placeholderKey(source)
	subs := map[string]string{key: sixel}
	rendered := "before\n" + key + "\nafter\n"
	out := PostProcess(rendered, subs)
	want := "before\n\n" + sixel + "\n\nafter\n"
	if out != want {
		t.Errorf("PostProcess() = %q,\n               want %q", out, want)
	}
}

// failRenderer returns a Renderer that fails the test if called. Useful for
// asserting that Preprocess takes the no-op path on inputs with no mermaid
// blocks.
func failRenderer(t *testing.T) Renderer {
	return func(src []byte, w int) (string, error) {
		t.Helper()
		t.Errorf("renderer should not have been called; source=%q", src)
		return "", nil
	}
}
