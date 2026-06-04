package images

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// makePNG writes a w×h opaque red PNG to a temp file and returns its path.
func makePNG(t *testing.T, dir string, name string, w, h int) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: 220, G: 50, B: 50, A: 255})
		}
	}
	path := filepath.Join(dir, name)
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create png: %v", err)
	}
	t.Cleanup(func() { _ = f.Close() })
	if err := png.Encode(f, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return path
}

func TestResolve_LocalRelative(t *testing.T) {
	dir := t.TempDir()
	_ = makePNG(t, dir, "ok.png", 8, 8)

	abs, ok, reason := Resolve(dir, "ok.png")
	if !ok {
		t.Fatalf("expected resolution to succeed, got reason %q", reason)
	}
	if !filepath.IsAbs(abs) {
		t.Errorf("expected absolute path, got %q", abs)
	}
}

func TestResolve_LocalAbsolute(t *testing.T) {
	dir := t.TempDir()
	abs := makePNG(t, dir, "abs.png", 4, 4)

	got, ok, reason := Resolve("", abs)
	if !ok {
		t.Fatalf("absolute path should resolve, got reason %q", reason)
	}
	if got != filepath.Clean(abs) {
		t.Errorf("got %q want %q", got, abs)
	}
}

func TestResolve_RejectsRemoteURLs(t *testing.T) {
	cases := []string{
		"http://example.com/x.png",
		"https://example.com/x.png",
		"data:image/png;base64,AAA",
		"file:///etc/passwd",
		"mailto:foo@bar",
		"javascript:alert(1)",
	}
	for _, src := range cases {
		_, ok, reason := Resolve(".", src)
		if ok {
			t.Errorf("%q should have been rejected", src)
		}
		if reason == "" {
			t.Errorf("%q rejected with empty reason", src)
		}
	}
}

func TestResolve_RejectsUnsupportedExt(t *testing.T) {
	dir := t.TempDir()
	// Create a real file so the rejection isn't "missing file".
	bmp := filepath.Join(dir, "x.bmp")
	if err := os.WriteFile(bmp, []byte("BMP"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := Resolve(dir, "x.bmp"); ok {
		t.Errorf("bmp should be rejected (Phase 1 supports png/jpg/jpeg/gif only)")
	}
	if _, ok, _ := Resolve(dir, "x.svg"); ok {
		t.Errorf("svg should be rejected")
	}
}

func TestResolve_MissingFile(t *testing.T) {
	dir := t.TempDir()
	if _, ok, reason := Resolve(dir, "nope.png"); ok {
		t.Errorf("nonexistent file should not resolve (reason=%q)", reason)
	}
}

func TestResolve_WindowsDriveLetterNotMistakenForScheme(t *testing.T) {
	// Drive-letter paths have a colon at index 1 followed by a separator.
	// blockedScheme must allow them through. The actual file doesn't exist
	// so we'll get a stat error — but crucially, NOT a scheme error.
	_, ok, reason := Resolve("", `C:\does\not\exist\image.png`)
	if ok {
		t.Errorf("expected stat failure, got ok=true")
	}
	if strings.Contains(reason, "scheme") || strings.Contains(reason, "URL") {
		t.Errorf("drive letter was wrongly classified as URL/scheme: %q", reason)
	}
}

func TestRender_PNGProducesSixel(t *testing.T) {
	path := makePNG(t, t.TempDir(), "r.png", 16, 16)
	seq, err := Render(path, 0)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !strings.HasPrefix(seq, "\x1bP") {
		t.Errorf("output does not start with DCS introducer ESC P: %q", seq[:min(8, len(seq))])
	}
	if !strings.HasSuffix(seq, "\x1b\\") {
		t.Errorf("output does not end with ST (ESC \\)")
	}
}

func TestRender_ResizeWiderImage(t *testing.T) {
	// 200×100 source, request 80px target → should resize.
	path := makePNG(t, t.TempDir(), "big.png", 200, 100)
	seq, err := Render(path, 80)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !strings.HasPrefix(seq, "\x1bP") {
		t.Error("expected sixel output")
	}
	// Smaller image → smaller sixel payload than the untouched version.
	full, _ := Render(path, 0)
	if len(seq) >= len(full) {
		t.Errorf("expected resized sixel (%d) to be smaller than full (%d)", len(seq), len(full))
	}
}

func TestPreprocess_LocalWholeLineImageGetsPlaceholder(t *testing.T) {
	dir := t.TempDir()
	_ = makePNG(t, dir, "diagram.png", 12, 12)
	md := "intro\n\n![alt](diagram.png)\n\noutro\n"

	out, subs := Preprocess(md, dir, 0, nil)
	if len(subs) != 1 {
		t.Fatalf("expected 1 substitution, got %d", len(subs))
	}
	if !strings.Contains(out, placeholderPrefix) {
		t.Error("output should contain a placeholder marker")
	}
	if strings.Contains(out, "![alt](diagram.png)") {
		t.Error("original image markdown should have been replaced")
	}
}

func TestPreprocess_RemoteURLLeftAlone(t *testing.T) {
	md := "![remote](https://example.com/x.png)\n"
	out, subs := Preprocess(md, ".", 0, nil)
	if len(subs) != 0 {
		t.Errorf("remote URL must not be rendered, got %d subs", len(subs))
	}
	if !strings.Contains(out, "https://example.com/x.png") {
		t.Error("remote URL line should be left as-is for glamour to alt-text-render")
	}
}

func TestPreprocess_SkipsInsideFencedCodeBlock(t *testing.T) {
	dir := t.TempDir()
	_ = makePNG(t, dir, "x.png", 4, 4)
	md := "```\n![alt](x.png)\n```\n"
	out, subs := Preprocess(md, dir, 0, nil)
	if len(subs) != 0 {
		t.Errorf("image inside fenced code block must be skipped, got %d subs", len(subs))
	}
	if !strings.Contains(out, "![alt](x.png)") {
		t.Error("code-fence content must be preserved verbatim")
	}
}

func TestPreprocess_SkipsInlineImage(t *testing.T) {
	// Phase 1 only processes whole-line images. Inline-in-paragraph image
	// references must be left untouched.
	dir := t.TempDir()
	_ = makePNG(t, dir, "x.png", 4, 4)
	md := "See ![alt](x.png) in the middle of a sentence.\n"
	_, subs := Preprocess(md, dir, 0, nil)
	if len(subs) != 0 {
		t.Errorf("inline image must not be substituted in Phase 1, got %d subs", len(subs))
	}
}

func TestPreprocess_UsesInjectedRenderer(t *testing.T) {
	dir := t.TempDir()
	_ = makePNG(t, dir, "z.png", 4, 4)
	called := 0
	fake := func(abs string, w int) (string, error) {
		called++
		return "\x1bPq#FAKE\x1b\\", nil
	}
	md := "![alt](z.png)\n"
	_, subs := Preprocess(md, dir, 0, fake)
	if called != 1 {
		t.Errorf("expected fake renderer called once, got %d", called)
	}
	if len(subs) != 1 {
		t.Fatalf("expected 1 sub, got %d", len(subs))
	}
	for _, v := range subs {
		if !strings.Contains(v, "FAKE") {
			t.Errorf("expected fake renderer output in subs, got %q", v)
		}
	}
}

func TestPostProcess_ReplacesPlaceholderLine(t *testing.T) {
	subs := map[string]string{"MOONPOOLIMAGEPHabc123def456": "\x1bPq#FAKE\x1b\\"}
	rendered := "before\nMOONPOOLIMAGEPHabc123def456\nafter\n"
	out := PostProcess(rendered, subs)
	if !strings.Contains(out, "FAKE") {
		t.Errorf("placeholder line should have been replaced with sixel sequence")
	}
	if strings.Contains(out, "MOONPOOLIMAGEPHabc123def456") {
		t.Errorf("placeholder text should be gone from output")
	}
}

func TestPostProcess_StripsAnsiAroundPlaceholder(t *testing.T) {
	// Simulate glamour wrapping the placeholder line in styling escapes.
	subs := map[string]string{"MOONPOOLIMAGEPHabc123def456": "\x1bPq#FAKE\x1b\\"}
	rendered := "\x1b[38;5;252mMOONPOOLIMAGEPHabc123def456\x1b[0m"
	out := PostProcess(rendered, subs)
	if !strings.Contains(out, "FAKE") {
		t.Errorf("ANSI-wrapped placeholder should still match (got %q)", out)
	}
}

// TestPostProcess_PadsSixelWithBlankLines verifies that the substitution
// wraps the Sixel sequence in leading and trailing blank text-lines. This
// gives the rendered image visible breathing room from adjacent paragraphs
// and acts as a buffer against the presenter's visual-row overflow
// mis-estimating during a window resize.
func TestPostProcess_PadsSixelWithBlankLines(t *testing.T) {
	const sixel = "\x1bPq#FAKE\x1b\\"
	subs := map[string]string{"MOONPOOLIMAGEPHabc123def456": sixel}
	rendered := "before\nMOONPOOLIMAGEPHabc123def456\nafter\n"
	out := PostProcess(rendered, subs)
	want := "before\n\n" + sixel + "\n\nafter\n"
	if out != want {
		t.Errorf("PostProcess() = %q,\n               want %q", out, want)
	}
}

func TestTargetWidthPx_DefaultsAndOverrides(t *testing.T) {
	// Default: 80 cols * 10 px = 800
	if got := TargetWidthPx(80); got != 800 {
		t.Errorf("default 80 cols → %d, want 800", got)
	}
	// Cell-aligned (snaps DOWN to nearest cell multiple)
	if got := TargetWidthPx(85); got%10 != 0 {
		t.Errorf("expected cell-aligned width, got %d", got)
	}
	// Non-positive cols → max
	if got := TargetWidthPx(0); got != 1600 {
		t.Errorf("cols=0 → %d, want 1600 (max)", got)
	}
	// Cap at max
	if got := TargetWidthPx(500); got != 1600 {
		t.Errorf("huge cols → %d, want 1600 (capped)", got)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
