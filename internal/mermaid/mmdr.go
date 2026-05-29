// Package mermaid renders fenced ```mermaid code blocks in markdown documents
// to inline raster images using the embedded mmdr binary
// (https://github.com/1jehuang/mermaid-rs-renderer, MIT) and the mattn/go-sixel
// encoder. The result is splice-able Sixel escape sequences that Sixel-capable
// terminals such as Windows Terminal ≥ 1.22 render inline.
package mermaid

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// renderTimeout caps each mmdr subprocess so a runaway diagram cannot stall
// the whole document.
const renderTimeout = 20 * time.Second

// Render invokes the embedded mmdr binary, piping `source` (raw mermaid DSL)
// into stdin and reading PNG bytes from a temp file. The returned slice owns
// its bytes and the temp file is removed before the function returns.
//
// If targetWidthPx > 0 and the rendered PNG is wider than targetWidthPx, it
// is resampled down (preserving aspect ratio) so it fits the terminal. The
// result — keyed by (source, width, theme) — is cached on disk so subsequent
// calls (e.g. terminal resize re-renders) are fast.
func Render(source []byte, targetWidthPx int) ([]byte, error) {
	if len(bytes.TrimSpace(source)) == 0 {
		return nil, fmt.Errorf("mermaid: empty source")
	}
	theme := themeArg()
	key := cacheKey(source, targetWidthPx, theme)
	if cached := cacheGet(key); cached != nil {
		return cached, nil
	}

	bin, err := binaryPath()
	if err != nil {
		return nil, err
	}

	tmp, err := os.CreateTemp("", "moonpool-mermaid-*.png")
	if err != nil {
		return nil, fmt.Errorf("mermaid: create temp file: %w", err)
	}
	tmpPath := tmp.Name()
	// We don't write through this handle; mmdr writes to the path directly.
	tmp.Close()
	defer os.Remove(tmpPath)

	ctx, cancel := context.WithTimeout(context.Background(), renderTimeout)
	defer cancel()

	args := []string{"-i", "-", "-e", "png", "-o", tmpPath}
	if theme != "" {
		args = append(args, "-c", theme)
	}

	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Stdin = bytes.NewReader(source)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	cmd.Stdout = io.Discard

	if err := cmd.Run(); err != nil {
		msg := bytes.TrimSpace(stderr.Bytes())
		if len(msg) == 0 {
			return nil, fmt.Errorf("mermaid: mmdr %s failed: %w", filepath.Base(bin), err)
		}
		return nil, fmt.Errorf("mermaid: mmdr render failed: %w: %s", err, msg)
	}

	png, err := os.ReadFile(tmpPath)
	if err != nil {
		return nil, fmt.Errorf("mermaid: read png: %w", err)
	}
	if len(png) < 8 || string(png[:8]) != "\x89PNG\r\n\x1a\n" {
		return nil, fmt.Errorf("mermaid: mmdr did not produce a valid PNG (%d bytes)", len(png))
	}

	png = resizePNGIfWider(png, targetWidthPx)
	cachePut(key, png)
	return png, nil
}

// themeArg returns the path to a Mermaid config JSON to pass to mmdr via -c,
// or an empty string to render with mmdr's built-in defaults.
//
// Selection (case-insensitive, env: MOONPOOL_MERMAID_THEME):
//   - "" (unset) or "dark"   → embedded dark theme matching moonpool's UI
//   - "light" or "none"      → mmdr default (no -c flag)
//   - <path to a .json file> → custom user-supplied theme
//
// If the embedded theme cannot be extracted, falls back to no -c flag so
// rendering still succeeds (just with default mmdr colors).
func themeArg() string {
	choice := strings.ToLower(strings.TrimSpace(os.Getenv("MOONPOOL_MERMAID_THEME")))
	switch choice {
	case "", "dark":
		path, err := darkThemePath()
		if err != nil {
			return ""
		}
		return path
	case "light", "none", "off":
		return ""
	default:
		// Treat as a file path. If it doesn't exist, fall back silently.
		if _, err := os.Stat(choice); err == nil {
			return choice
		}
		return ""
	}
}
