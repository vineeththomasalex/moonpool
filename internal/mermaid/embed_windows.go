//go:build windows

package mermaid

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

//go:embed bin/mmdr.exe
var mmdrBinary []byte

//go:embed themes/dark.json
var darkThemeJSON []byte

// mmdrVersion is bumped whenever bin/mmdr.exe is updated.
// It participates in the cache filename so old extractions are not reused.
const mmdrVersion = "v0.2.2"

// themeVersion is bumped whenever the embedded dark theme JSON changes,
// so the on-disk cache file is invalidated.
const themeVersion = "v1"

var (
	extractOnce sync.Once
	extractPath string
	extractErr  error

	themeOnce sync.Once
	themePathStr string
	themeErr  error
)

// binaryPath returns the absolute path to the extracted mmdr executable on
// disk. The first call writes the embedded bytes to the user cache directory
// (re-using an existing copy if SHA-256 matches). Subsequent calls reuse the
// memoised path.
func binaryPath() (string, error) {
	extractOnce.Do(func() {
		extractPath, extractErr = extractBinary()
	})
	return extractPath, extractErr
}

func extractBinary() (string, error) {
	if len(mmdrBinary) == 0 {
		return "", errors.New("mermaid: embedded mmdr binary is empty")
	}
	cacheRoot, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("mermaid: locate user cache dir: %w", err)
	}
	dir := filepath.Join(cacheRoot, "moonpool")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("mermaid: create cache dir: %w", err)
	}

	want := sha256.Sum256(mmdrBinary)
	wantHex := hex.EncodeToString(want[:])
	// Include version + first 12 chars of hash so re-bundling a new binary
	// always produces a new cache file.
	name := fmt.Sprintf("mmdr-%s-%s.exe", mmdrVersion, wantHex[:12])
	path := filepath.Join(dir, name)

	if existing, err := os.ReadFile(path); err == nil {
		got := sha256.Sum256(existing)
		if got == want {
			return path, nil
		}
	}

	tmp, err := os.CreateTemp(dir, "mmdr-*.tmp")
	if err != nil {
		return "", fmt.Errorf("mermaid: create temp file: %w", err)
	}
	tmpPath := tmp.Name()
	if _, err := io.Copy(tmp, bytes.NewReader(mmdrBinary)); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return "", fmt.Errorf("mermaid: write mmdr binary: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return "", fmt.Errorf("mermaid: close temp file: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		// Rename can fail on Windows if the destination exists and is locked
		// (e.g. another moonpool process is currently running). In that case
		// the destination is already the correct binary (we already SHA
		// matched above or it's identical), so swallow the error.
		os.Remove(tmpPath)
		if _, statErr := os.Stat(path); statErr != nil {
			return "", fmt.Errorf("mermaid: install mmdr binary: %w", err)
		}
	}
	return path, nil
}

// darkThemePath returns the absolute path to the extracted dark theme JSON
// on disk, writing it to the user cache directory on first call. Subsequent
// calls reuse the memoised path.
func darkThemePath() (string, error) {
	themeOnce.Do(func() {
		themePathStr, themeErr = extractTheme()
	})
	return themePathStr, themeErr
}

func extractTheme() (string, error) {
	if len(darkThemeJSON) == 0 {
		return "", errors.New("mermaid: embedded dark theme is empty")
	}
	cacheRoot, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("mermaid: locate user cache dir: %w", err)
	}
	dir := filepath.Join(cacheRoot, "moonpool")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("mermaid: create cache dir: %w", err)
	}

	want := sha256.Sum256(darkThemeJSON)
	wantHex := hex.EncodeToString(want[:])
	name := fmt.Sprintf("mermaid-theme-dark-%s-%s.json", themeVersion, wantHex[:12])
	path := filepath.Join(dir, name)

	if existing, err := os.ReadFile(path); err == nil {
		got := sha256.Sum256(existing)
		if got == want {
			return path, nil
		}
	}

	tmp, err := os.CreateTemp(dir, "mermaid-theme-*.tmp")
	if err != nil {
		return "", fmt.Errorf("mermaid: create temp theme file: %w", err)
	}
	tmpPath := tmp.Name()
	if _, err := io.Copy(tmp, bytes.NewReader(darkThemeJSON)); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return "", fmt.Errorf("mermaid: write theme: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return "", fmt.Errorf("mermaid: close temp theme file: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		os.Remove(tmpPath)
		if _, statErr := os.Stat(path); statErr != nil {
			return "", fmt.Errorf("mermaid: install theme: %w", err)
		}
	}
	return path, nil
}