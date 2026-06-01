package mermaid

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// placeholderPrefix is the literal string we splice into the markdown in place
// of a mermaid block. It is chosen to be plain ASCII letters/digits so glamour
// treats it as ordinary inline text and does not reflow, escape, or otherwise
// mangle it. Each placeholder ends with a 12-char SHA-256 prefix of the
// original mermaid source for uniqueness.
const placeholderPrefix = "MOONPOOLMERMAIDPH"

// Renderer is the function used by Preprocess to turn mermaid source into a
// Sixel escape sequence. The targetWidthPx parameter is the desired image
// width in pixels (0 means "use renderer defaults" — no resampling). The
// renderer may ignore the hint if it cannot honor it. Injected so tests can
// substitute a fake.
type Renderer func(source []byte, targetWidthPx int) (string, error)

// DefaultRenderer renders via the embedded mmdr binary + go-sixel encoder.
// The targetWidthPx is forwarded to Render so the PNG is resampled before
// Sixel encoding if it would otherwise overflow the terminal.
func DefaultRenderer(source []byte, targetWidthPx int) (string, error) {
	png, err := Render(source, targetWidthPx)
	if err != nil {
		return "", err
	}
	return EncodePNGToSixel(png)
}

// Preprocess replaces every ```mermaid block in `md` with a unique
// placeholder paragraph and returns the modified markdown plus a map of
// placeholder → Sixel escape sequence ready to be spliced back in by
// PostProcess. When `render` is nil DefaultRenderer is used.
//
// targetWidthPx is the pixel width hint passed to each render call so the
// produced image fits the terminal's column width. Pass 0 to render at
// renderer defaults.
//
// Blocks that fail to render are left in place as plain ```mermaid fenced
// code blocks with an `_mermaid render error: …_` line so the user still
// sees the source.
func Preprocess(md string, render Renderer, targetWidthPx int) (string, map[string]string) {
	if render == nil {
		render = DefaultRenderer
	}
	subs := map[string]string{}

	// Normalise line endings for scanning but preserve them in the output by
	// operating on the original string slice.
	lines := strings.Split(md, "\n")
	var out strings.Builder
	out.Grow(len(md))

	i := 0
	for i < len(lines) {
		indent, fence, info, ok := splitFenceLine(lines[i])
		if !ok || strings.TrimSpace(info) != "mermaid" {
			out.WriteString(lines[i])
			if i < len(lines)-1 {
				out.WriteByte('\n')
			}
			i++
			continue
		}

		// Look for the matching closing fence: a line whose only content (after
		// the same indent) is at least `len(fence)` backticks.
		startBody := i + 1
		end := -1
		for j := startBody; j < len(lines); j++ {
			if isClosingFence(lines[j], len(fence)) {
				end = j
				break
			}
		}
		if end == -1 {
			// Unterminated fence — leave the document unchanged.
			out.WriteString(lines[i])
			if i < len(lines)-1 {
				out.WriteByte('\n')
			}
			i++
			continue
		}

		bodyLines := lines[startBody:end]
		// Strip any common indentation that matches the fence indent from each
		// body line so the source we render matches what the author typed.
		body := stripIndent(bodyLines, indent)
		source := strings.Join(body, "\n")
		sixelSeq, err := render([]byte(source), targetWidthPx)
		if err != nil {
			out.WriteString(renderErrorBlock(indent, body, err))
			// Don't write a trailing newline — renderErrorBlock already
			// terminates each line with '\n'; we strip the final one if the
			// surrounding context expected to add it back.
			if end < len(lines)-1 {
				// Already written a trailing newline; just advance.
			} else {
				// At end of document; trim the final newline added above.
				s := out.String()
				out.Reset()
				out.WriteString(strings.TrimRight(s, "\n"))
			}
			i = end + 1
			continue
		}
		key := placeholderKey(source)
		subs[key] = sixelSeq
		// A blank line above and below keeps glamour from absorbing the
		// placeholder into a neighbouring paragraph.
		out.WriteByte('\n')
		out.WriteString(indent)
		out.WriteString(key)
		out.WriteString("\n")
		if end < len(lines)-1 {
			out.WriteByte('\n')
		}
		i = end + 1
	}

	return out.String(), subs
}

// splitFenceLine inspects a line and reports whether it is an opening fence
// line of the form `   ```info-string`. It returns the leading indent
// (0–3 spaces or tabs), the fence (a run of 3+ backticks) and the trimmed
// info string.
func splitFenceLine(line string) (indent, fence, info string, ok bool) {
	stripped := strings.TrimRight(line, "\r")
	j := 0
	for j < len(stripped) && j < 4 && (stripped[j] == ' ' || stripped[j] == '\t') {
		j++
	}
	if j > 3 {
		return "", "", "", false
	}
	indent = stripped[:j]
	k := j
	for k < len(stripped) && stripped[k] == '`' {
		k++
	}
	if k-j < 3 {
		return "", "", "", false
	}
	fence = stripped[j:k]
	info = strings.TrimSpace(stripped[k:])
	return indent, fence, info, true
}

// isClosingFence reports whether `line` qualifies as a closing fence for a
// block opened with `minBackticks` backticks. CommonMark allows the closing
// fence to be longer than the opening, and to have leading whitespace.
func isClosingFence(line string, minBackticks int) bool {
	stripped := strings.TrimRight(line, "\r")
	j := 0
	for j < len(stripped) && j < 4 && (stripped[j] == ' ' || stripped[j] == '\t') {
		j++
	}
	if j > 3 {
		return false
	}
	k := j
	for k < len(stripped) && stripped[k] == '`' {
		k++
	}
	if k-j < minBackticks {
		return false
	}
	// Anything after the backticks (other than trailing whitespace) means it's
	// not a closing fence.
	return strings.TrimSpace(stripped[k:]) == ""
}

func stripIndent(lines []string, indent string) []string {
	if indent == "" {
		return lines
	}
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = strings.TrimPrefix(l, indent)
	}
	return out
}

// placeholderKey deterministically derives a unique placeholder for a given
// mermaid source.
func placeholderKey(source string) string {
	sum := sha256.Sum256([]byte(source))
	return placeholderPrefix + hex.EncodeToString(sum[:])[:12]
}

// renderErrorBlock re-emits the block as a fenced mermaid code block with an
// inline error annotation so the document still tells the user what went
// wrong without disappearing the diagram source.
func renderErrorBlock(indent string, bodyLines []string, err error) string {
	var b strings.Builder
	b.WriteString("\n")
	b.WriteString(indent)
	b.WriteString("```mermaid\n")
	for _, line := range bodyLines {
		b.WriteString(indent)
		b.WriteString(line)
		b.WriteString("\n")
	}
	b.WriteString(indent)
	b.WriteString("```\n")
	b.WriteString(indent)
	b.WriteString(fmt.Sprintf("_mermaid render error: %s_\n", err))
	return b.String()
}

