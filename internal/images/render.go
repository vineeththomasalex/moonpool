package images

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"  // register gif decoder (first frame only — Phase 1)
	_ "image/jpeg" // register jpeg decoder
	_ "image/png"  // register png decoder
	"os"

	xdraw "golang.org/x/image/draw"
)

// Render loads a local image file, decodes it (PNG / JPEG / static GIF —
// animated GIFs surface as their first frame only), resizes it to fit
// within targetWidthPx if it is wider, flattens any alpha channel onto a
// white background, and returns the Sixel DCS escape sequence.
//
// targetWidthPx of 0 or negative disables resizing (the image is encoded at
// its native resolution).
func Render(absPath string, targetWidthPx int) (string, error) {
	raw, err := os.ReadFile(absPath)
	if err != nil {
		return "", fmt.Errorf("images: read %s: %w", absPath, err)
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return "", fmt.Errorf("images: decode %s: %w", absPath, err)
	}
	img = resizeIfWider(img, targetWidthPx)
	img = flattenIfAlpha(img)
	return EncodeToSixel(img)
}

// resizeIfWider downsamples src to maxWidth (preserving aspect ratio) only
// when it is wider than maxWidth. Smaller images are returned unchanged —
// we never upscale icons or thumbnails.
func resizeIfWider(src image.Image, maxWidth int) image.Image {
	if maxWidth <= 0 {
		return src
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= maxWidth {
		return src
	}
	newH := h * maxWidth / w
	if newH < 1 {
		newH = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, maxWidth, newH))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, b, xdraw.Over, nil)
	return dst
}

// flattenIfAlpha composites images that carry transparency onto an opaque
// white background. The mattn/go-sixel encoder quantises transparent regions
// to an arbitrary palette colour otherwise, which looks like dirty
// rectangles in most terminals. Fully-opaque images skip this step.
func flattenIfAlpha(src image.Image) image.Image {
	if op, ok := src.(interface{ Opaque() bool }); ok && op.Opaque() {
		return src
	}
	b := src.Bounds()
	dst := image.NewRGBA(b)
	white := image.NewUniform(color.RGBA{R: 255, G: 255, B: 255, A: 255})
	draw.Draw(dst, b, white, image.Point{}, draw.Src)
	draw.Draw(dst, b, src, b.Min, draw.Over)
	return dst
}
