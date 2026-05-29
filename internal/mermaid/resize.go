package mermaid

import (
	"bytes"
	"fmt"
	"image"
	pngenc "image/png"

	"golang.org/x/image/draw"
)

// resizePNGIfWider returns a PNG that is at most maxWidth pixels wide,
// preserving aspect ratio. If the input is already narrow enough, the
// original bytes are returned untouched. On any decode/encode failure the
// original bytes are returned so rendering still succeeds (the worst case
// is a too-wide diagram, not a missing one).
func resizePNGIfWider(in []byte, maxWidth int) []byte {
	if maxWidth <= 0 {
		return in
	}
	src, err := decodePNG(in)
	if err != nil {
		return in
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= maxWidth {
		return in
	}
	newH := h * maxWidth / w
	if newH < 1 {
		newH = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, maxWidth, newH))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Over, nil)
	var buf bytes.Buffer
	if err := pngenc.Encode(&buf, dst); err != nil {
		return in
	}
	return buf.Bytes()
}

func decodePNG(in []byte) (image.Image, error) {
	img, format, err := image.Decode(bytes.NewReader(in))
	if err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	if format != "png" {
		return nil, fmt.Errorf("expected png, got %q", format)
	}
	return img, nil
}
