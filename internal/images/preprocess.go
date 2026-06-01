package images

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"regexp"
	"strings"
)

// placeholderPrefix is the marker we splice into the markdown in place of a
// resolvable image reference. Plain ASCII so glamour treats it as ordinary
// inline text (no wrapping / escaping). Each placeholder ends with a
// 12-char SHA-256 prefix of the resolved path + width for uniqueness.
const placeholderPrefix = "MOONPOOLIMAGEPH"

// wholeLineImage matches a line whose entire visible content is a single
// markdown image link: `![alt](path)` or `![alt](path "title")` with
// optional leading/trailing whitespace.
//
// Phase 1 restricts to whole-line matches on purpose — splicing a multi-row
// Sixel block into the middle of a paragraph would tear the layout. Inline
// images fall through to glamour's default alt-text rendering.
var wholeLineImage = regexp.MustCompile(`^(\s*)!\[([^\]]*)\]\(([^)\s]+)(?:\s+"[^"]*")?\)\s*$`)

// Renderer is the function used to turn a resolved local path into a Sixel
// sequence. Injected so tests can supply a deterministic fake.
type Renderer func(absPath string, targetWidthPx int) (string, error)

// Preprocess scans `md` line by line, looking for whole-line image
// references that resolve to a local file. Matches are replaced with a
// placeholder line which PostProcess later swaps for the rendered Sixel.
//
//   - `mdDir`         directory containing the source markdown; relative
//     image paths resolve against it. Pass "" to use the CWD.
//   - `targetWidthPx` width hint passed to the renderer; usually
//     TargetWidthPx(columns).
//   - `render`        injectable renderer; nil → Render.
//
// Images that cannot be resolved (missing file, unsupported extension,
// remote URL, decode error) are left untouched so glamour still shows the
// alt text. Lines inside fenced code blocks are skipped.
func Preprocess(md, mdDir string, targetWidthPx int, render Renderer) (string, map[string]string) {
	if render == nil {
		render = Render
	}
	subs := map[string]string{}
	lines := strings.Split(md, "\n")
	var out strings.Builder
	out.Grow(len(md) + 256)

	inFence := false
	for i, line := range lines {
		trimmed := strings.TrimLeft(line, " \t")
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			writeLine(&out, line, i, len(lines))
			continue
		}
		if inFence {
			writeLine(&out, line, i, len(lines))
			continue
		}

		m := wholeLineImage.FindStringSubmatch(line)
		if m == nil {
			writeLine(&out, line, i, len(lines))
			continue
		}
		indent, src := m[1], m[3]

		abs, ok, _ := Resolve(mdDir, src)
		if !ok {
			writeLine(&out, line, i, len(lines))
			continue
		}
		sixelSeq, err := render(abs, targetWidthPx)
		if err != nil {
			writeLine(&out, line, i, len(lines))
			continue
		}
		key := placeholderKey(abs, targetWidthPx)
		subs[key] = sixelSeq
		// Blank-line padding ensures glamour treats the placeholder as its
		// own paragraph rather than absorbing it into a neighbouring one.
		out.WriteByte('\n')
		out.WriteString(indent)
		out.WriteString(key)
		out.WriteString("\n")
		if i < len(lines)-1 {
			out.WriteByte('\n')
		}
	}
	return out.String(), subs
}

func writeLine(out *strings.Builder, line string, i, total int) {
	out.WriteString(line)
	if i < total-1 {
		out.WriteByte('\n')
	}
}

// placeholderKey returns a stable placeholder string for a (path, width)
// pair so the same image at the same width always hashes identically.
func placeholderKey(absPath string, widthPx int) string {
	h := sha256.New()
	h.Write([]byte(absPath))
	var wbuf [4]byte
	binary.BigEndian.PutUint32(wbuf[:], uint32(widthPx))
	h.Write(wbuf[:])
	sum := h.Sum(nil)
	return placeholderPrefix + hex.EncodeToString(sum)[:12]
}
