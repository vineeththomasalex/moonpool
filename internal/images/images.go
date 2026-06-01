// Package images renders local markdown image references (![alt](path))
// inline as Sixel escape sequences, reusing the same pipeline pattern as
// internal/mermaid.
//
// Phase 1 scope:
//   - Local files only (PNG, JPEG, static GIF first frame). No network fetches
//     — moonpool will never reach out to http/https/data/file URLs.
//   - Whole-line image references only — splicing a multi-row Sixel block
//     into the middle of a paragraph would tear the layout. Inline images
//     fall back to glamour's alt-text rendering.
//   - Auto-fit width to terminal columns; never upscales small images.
//
// Animated GIF playback is intentionally out of scope and tracked as a
// reach feature pending kitty-graphics or iTerm2 inline-image support in
// the user's terminal.
package images

import (
	"bytes"
	"fmt"
	"image"

	"github.com/mattn/go-sixel"
)

// EncodeToSixel converts a decoded image into a Sixel DCS escape sequence.
// The sequence begins with ESC P (DCS introducer) and ends with ESC \ (ST),
// ready to be written directly to a Sixel-capable terminal.
func EncodeToSixel(img image.Image) (string, error) {
	var buf bytes.Buffer
	enc := sixel.NewEncoder(&buf)
	if err := enc.Encode(img); err != nil {
		return "", fmt.Errorf("images: sixel encode: %w", err)
	}
	return buf.String(), nil
}
