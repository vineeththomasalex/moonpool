//go:build !windows

package mermaid

import "errors"

// binaryPath returns an error on non-Windows platforms because moonpool only
// embeds the Windows mmdr binary today. The rest of the package is build-tag
// gated to no-op on these platforms.
func binaryPath() (string, error) {
	return "", errors.New("mermaid: rendering is only supported on Windows in this build")
}
