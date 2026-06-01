package images

import (
	"os"
	"path/filepath"
	"strings"
)

// supportedExts is the closed set of image formats Phase 1 can render.
// Anything else falls back to glamour's default alt-text rendering.
var supportedExts = map[string]bool{
	".png":  true,
	".jpg":  true,
	".jpeg": true,
	".gif":  true,
}

// Resolve maps a markdown image src to an absolute filesystem path. It
// returns ok=false (with a human-readable reason) when the src is:
//
//   - a URL with a scheme (http, https, data, file, mailto, ...) — moonpool
//     never fetches images from the network or other origins, by policy
//   - a path whose extension is not in the Phase 1 supported set
//   - a path that does not exist on disk, or refers to a directory
//
// `mdDir` is the directory containing the markdown source; relative paths
// resolve against it. Absolute paths are used as-is.
func Resolve(mdDir, src string) (absPath string, ok bool, reason string) {
	src = strings.TrimSpace(src)
	if src == "" {
		return "", false, "empty src"
	}
	if reason, blocked := blockedScheme(src); blocked {
		return "", false, reason
	}

	var abs string
	if filepath.IsAbs(src) {
		abs = filepath.Clean(src)
	} else {
		base := mdDir
		if base == "" {
			base = "."
		}
		abs = filepath.Clean(filepath.Join(base, src))
	}

	ext := strings.ToLower(filepath.Ext(abs))
	if !supportedExts[ext] {
		return "", false, "unsupported extension " + ext
	}

	st, err := os.Stat(abs)
	if err != nil {
		return "", false, "stat: " + err.Error()
	}
	if st.IsDir() {
		return "", false, "is a directory"
	}
	return abs, true, ""
}

// blockedScheme reports whether src looks like a URL or non-file URI. It is
// careful to allow Windows drive-letter paths like "C:\foo\bar.png" — those
// have a colon at index 1 but the byte that follows is a path separator, not
// a URI authority.
func blockedScheme(src string) (string, bool) {
	if strings.Contains(src, "://") {
		return "remote URL not supported", true
	}
	// Reject single-colon URI schemes (mailto:, data:, tel:, file:, ...).
	// We only check the first 16 bytes — any legitimate scheme is short.
	colon := -1
	scan := src
	if len(scan) > 16 {
		scan = scan[:16]
	}
	for i := 0; i < len(scan); i++ {
		c := scan[i]
		if c == ':' {
			colon = i
			break
		}
		// Schemes are ASCII letters/digits/+-. Anything else means we're
		// already inside a path component.
		if !isSchemeByte(c) {
			return "", false
		}
	}
	if colon <= 0 {
		return "", false
	}
	// Windows drive letter: "C:\..." or "C:/...". One letter followed by ':'
	// then a path separator is a local path, not a scheme.
	if colon == 1 {
		if len(src) > 2 && (src[2] == '\\' || src[2] == '/') {
			return "", false
		}
	}
	return "URI schemes not supported", true
}

func isSchemeByte(c byte) bool {
	switch {
	case c >= 'a' && c <= 'z':
		return true
	case c >= 'A' && c <= 'Z':
		return true
	case c >= '0' && c <= '9':
		return true
	case c == '+' || c == '-' || c == '.':
		return true
	}
	return false
}
