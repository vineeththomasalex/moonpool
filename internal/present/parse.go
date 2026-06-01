// Package present implements moonpool's slide-deck (.mdp) rendering mode.
//
// An .mdp file is a strict subset of markdown — every .mdp is valid .md.
// Pages are separated by horizontal rules (`---` on its own line, outside
// fenced code blocks). The first heading on a page (any level) becomes the
// page title. Frontmatter (--- ... ---) at the very top of the file is
// treated as YAML metadata and stripped before page splitting, not as a
// page break.
//
// Detection: files with the `.mdp` extension auto-enter present mode.
// Any markdown file can also be forced into present mode via the
// `--present` / `-P` CLI flag.
package present

import (
	"regexp"
	"strings"
)

// Slide is one rendered page in a presentation.
type Slide struct {
	// Title is the text of the first heading found on the slide (any level,
	// `#` through `######`). Empty when the slide has no heading.
	Title string
	// Body is the slide's markdown content, including the heading line if
	// present. Leading/trailing blank lines are trimmed.
	Body string
	// Index is the 1-based slide number.
	Index int
}

var headingRE = regexp.MustCompile(`^\s{0,3}#{1,6}\s+(.+?)\s*#*\s*$`)

// hrRE matches a thematic break — three or more `-` characters, optionally
// indented up to 3 spaces, on a line by itself. Phase 1 limits us to `---`
// because that is what the LLM-author skill produces and what we document;
// supporting `***` and `___` would let stylistic dividers cause accidental
// page breaks.
var hrRE = regexp.MustCompile(`^\s{0,3}-{3,}\s*$`)

// Parse splits markdown into Slide objects.
//
// Frontmatter at the very top of the input (a YAML block delimited by `---`
// lines) is stripped first so the closing `---` does NOT trigger a spurious
// page break. Inside fenced code blocks, `---` is ignored as content. Empty
// trailing slides are dropped.
func Parse(md string) []Slide {
	md = stripFrontmatter(md)

	lines := strings.Split(md, "\n")
	var slides []Slide
	var current []string
	inFence := false
	fenceMarker := ""

	flush := func() {
		body := strings.TrimSpace(strings.Join(current, "\n"))
		current = current[:0]
		if body == "" {
			return
		}
		slides = append(slides, Slide{
			Title: extractTitle(body),
			Body:  body,
			Index: len(slides) + 1,
		})
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !inFence {
			if strings.HasPrefix(trimmed, "```") {
				inFence = true
				fenceMarker = "```"
			} else if strings.HasPrefix(trimmed, "~~~") {
				inFence = true
				fenceMarker = "~~~"
			}
		} else {
			if strings.HasPrefix(trimmed, fenceMarker) {
				inFence = false
				fenceMarker = ""
			}
		}

		if !inFence && hrRE.MatchString(line) {
			flush()
			continue
		}
		current = append(current, line)
	}
	flush()

	return slides
}

// StripTitleHeading removes the first ATX heading line from the body so the
// caller can render the title separately (e.g. as ASCII art) without
// duplicating it inside the rendered markdown. Any blank lines immediately
// following the stripped heading are also removed. If the body has no
// leading heading, it is returned unchanged.
func StripTitleHeading(body string) string {
	lines := strings.Split(body, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if !headingRE.MatchString(line) {
			return body
		}
		rest := lines[i+1:]
		for len(rest) > 0 && strings.TrimSpace(rest[0]) == "" {
			rest = rest[1:]
		}
		return strings.Join(rest, "\n")
	}
	return ""
}

// extractTitle returns the text of the first ATX heading on the slide,
// scanning past blank lines but stopping at the first content line. Returns
// empty string if the first non-blank line is not a heading.
func extractTitle(body string) string {
	for _, line := range strings.Split(body, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if m := headingRE.FindStringSubmatch(line); m != nil {
			return strings.TrimSpace(m[1])
		}
		return ""
	}
	return ""
}

// stripFrontmatter removes a leading YAML frontmatter block (--- ... ---)
// from the input, returning the rest. If no frontmatter is present, the
// input is returned unchanged.
//
// We re-implement this (rather than calling utils.RemoveFrontmatter) so the
// present package stays free of cross-cutting dependencies and remains
// trivially unit-testable.
func stripFrontmatter(md string) string {
	if !strings.HasPrefix(md, "---\n") && !strings.HasPrefix(md, "---\r\n") {
		return md
	}
	lines := strings.SplitN(md, "\n", -1)
	// lines[0] is "---" (or "---\r")
	for i := 1; i < len(lines); i++ {
		if strings.TrimRight(lines[i], "\r") == "---" {
			return strings.Join(lines[i+1:], "\n")
		}
	}
	// No closing fence found — treat as no frontmatter.
	return md
}
