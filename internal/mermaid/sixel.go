package mermaid

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"

	"github.com/mattn/go-sixel"
)

// EncodePNGToSixel turns a PNG byte slice into a Sixel escape sequence string
// that can be written directly to a Sixel-capable terminal. The output begins
// with the DCS introducer (ESC P ... q) and ends with the string terminator
// (ESC \).
func EncodePNGToSixel(png []byte) (string, error) {
	img, format, err := image.Decode(bytes.NewReader(png))
	if err != nil {
		return "", fmt.Errorf("mermaid: decode png: %w", err)
	}
	if format != "png" {
		return "", fmt.Errorf("mermaid: expected png, got %q", format)
	}
	var buf bytes.Buffer
	enc := sixel.NewEncoder(&buf)
	if err := enc.Encode(img); err != nil {
		return "", fmt.Errorf("mermaid: sixel encode: %w", err)
	}
	return buf.String(), nil
}
