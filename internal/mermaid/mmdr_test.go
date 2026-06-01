//go:build windows

package mermaid

import (
	"bytes"
	"strings"
	"testing"
)

func TestRender_FlowchartProducesPNG(t *testing.T) {
	png, err := Render([]byte("flowchart LR\n    A-->B\n"), 0)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	if len(png) < 100 {
		t.Fatalf("PNG suspiciously small (%d bytes)", len(png))
	}
	if !bytes.HasPrefix(png, []byte("\x89PNG\r\n\x1a\n")) {
		t.Errorf("output is not a PNG; first 8 bytes = %x", png[:8])
	}
}

func TestRender_EmptySourceRejected(t *testing.T) {
	if _, err := Render([]byte("   \n\t\n"), 0); err == nil {
		t.Error("expected error for empty source, got nil")
	}
}

func TestEncodePNGToSixel(t *testing.T) {
	png, err := Render([]byte("flowchart LR; A-->B\n"), 0)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	sx, err := EncodePNGToSixel(png)
	if err != nil {
		t.Fatalf("EncodePNGToSixel failed: %v", err)
	}
	if !strings.HasPrefix(sx, "\x1bP") {
		t.Errorf("Sixel output missing DCS intro; got prefix %q", sx[:min(len(sx), 8)])
	}
	if !strings.HasSuffix(sx, "\x1b\\") {
		t.Errorf("Sixel output missing string terminator; got suffix %q", sx[max(0, len(sx)-4):])
	}
}

func TestDefaultRenderer_EndToEnd(t *testing.T) {
	out, err := DefaultRenderer([]byte("flowchart LR; A-->B\n"), 0)
	if err != nil {
		t.Fatalf("DefaultRenderer failed: %v", err)
	}
	if !strings.HasPrefix(out, "\x1bP") || !strings.HasSuffix(out, "\x1b\\") {
		t.Errorf("DefaultRenderer output is not a proper Sixel sequence")
	}
}

func TestBinaryPath_ExtractsAndIsExecutable(t *testing.T) {
	p, err := binaryPath()
	if err != nil {
		t.Fatalf("binaryPath: %v", err)
	}
	if p == "" {
		t.Fatal("binaryPath returned empty path with no error")
	}
	if !strings.HasSuffix(strings.ToLower(p), ".exe") {
		t.Errorf("expected .exe extension on extracted binary, got %q", p)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
