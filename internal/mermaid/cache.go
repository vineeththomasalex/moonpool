package mermaid

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// renderCacheDir returns the directory where rendered+resampled PNGs are
// cached, creating it lazily.
var (
	renderCacheOnce sync.Once
	renderCacheRoot string
	renderCacheErr  error
)

func renderCacheDir() (string, error) {
	renderCacheOnce.Do(func() {
		root, err := os.UserCacheDir()
		if err != nil {
			renderCacheErr = err
			return
		}
		dir := filepath.Join(root, "moonpool", "mermaid-cache")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			renderCacheErr = err
			return
		}
		renderCacheRoot = dir
	})
	return renderCacheRoot, renderCacheErr
}

// cacheKey deterministically derives a filename for a rendered PNG that
// depends on the diagram source, the requested width, and the theme path
// (so theme changes invalidate the cache).
func cacheKey(source []byte, widthPx int, themePath string) string {
	h := sha256.New()
	h.Write(source)
	fmt.Fprintf(h, "|w=%d|theme=%s|v=%s", widthPx, themePath, mmdrVersion)
	return hex.EncodeToString(h.Sum(nil))[:24] + ".png"
}

// cacheGet returns the cached PNG bytes for the given key, or nil if missing.
func cacheGet(key string) []byte {
	dir, err := renderCacheDir()
	if err != nil {
		return nil
	}
	b, err := os.ReadFile(filepath.Join(dir, key))
	if err != nil {
		return nil
	}
	return b
}

// cachePut writes png under the given key. Errors are swallowed because the
// cache is a best-effort optimisation, never a correctness requirement.
func cachePut(key string, png []byte) {
	dir, err := renderCacheDir()
	if err != nil {
		return
	}
	// Use a temp file + rename so a concurrent reader never sees a
	// half-written PNG.
	tmp, err := os.CreateTemp(dir, "render-*.tmp")
	if err != nil {
		return
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(png); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return
	}
	_ = os.Rename(tmpPath, filepath.Join(dir, key))
}
