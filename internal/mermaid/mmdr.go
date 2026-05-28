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
	"time"
)

// renderTimeout caps each mmdr subprocess so a runaway diagram cannot stall
// the whole document.
const renderTimeout = 20 * time.Second

// Render invokes the embedded mmdr binary, piping `source` (raw mermaid DSL)
// into stdin and reading PNG bytes from a temp file. The returned slice owns
// its bytes and the temp file is removed before the function returns.
func Render(source []byte) ([]byte, error) {
	if len(bytes.TrimSpace(source)) == 0 {
		return nil, fmt.Errorf("mermaid: empty source")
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

	cmd := exec.CommandContext(ctx, bin, "-i", "-", "-e", "png", "-o", tmpPath)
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
	return png, nil
}
