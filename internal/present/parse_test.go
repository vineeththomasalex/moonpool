package present

import (
	"strings"
	"testing"
)

func TestParse_Empty(t *testing.T) {
	if got := Parse(""); len(got) != 0 {
		t.Fatalf("expected 0 slides for empty input, got %d", len(got))
	}
	if got := Parse("   \n\n\t\n"); len(got) != 0 {
		t.Fatalf("expected 0 slides for whitespace input, got %d", len(got))
	}
}

func TestParse_SingleSlide(t *testing.T) {
	md := "# Title\n\nSome body text."
	slides := Parse(md)
	if len(slides) != 1 {
		t.Fatalf("expected 1 slide, got %d", len(slides))
	}
	if slides[0].Title != "Title" {
		t.Errorf("title = %q, want %q", slides[0].Title, "Title")
	}
	if slides[0].Index != 1 {
		t.Errorf("index = %d, want 1", slides[0].Index)
	}
	if !strings.Contains(slides[0].Body, "Some body text") {
		t.Errorf("body missing expected text: %q", slides[0].Body)
	}
}

func TestParse_MultipleSlides(t *testing.T) {
	md := "# A\n\nfirst\n\n---\n\n# B\n\nsecond\n\n---\n\n## C\nthird"
	slides := Parse(md)
	if len(slides) != 3 {
		t.Fatalf("expected 3 slides, got %d", len(slides))
	}
	wantTitles := []string{"A", "B", "C"}
	for i, s := range slides {
		if s.Title != wantTitles[i] {
			t.Errorf("slide %d title = %q, want %q", i+1, s.Title, wantTitles[i])
		}
		if s.Index != i+1 {
			t.Errorf("slide %d index = %d, want %d", i+1, s.Index, i+1)
		}
	}
}

func TestParse_NoTitle(t *testing.T) {
	md := "first paragraph with no heading\n\n---\n\n# Has Title"
	slides := Parse(md)
	if len(slides) != 2 {
		t.Fatalf("expected 2 slides, got %d", len(slides))
	}
	if slides[0].Title != "" {
		t.Errorf("slide 1 expected no title, got %q", slides[0].Title)
	}
	if slides[1].Title != "Has Title" {
		t.Errorf("slide 2 title = %q, want %q", slides[1].Title, "Has Title")
	}
}

func TestParse_HrInsideFenceIgnored(t *testing.T) {
	md := "# One\n\n```\n---\n```\n\n---\n\n# Two"
	slides := Parse(md)
	if len(slides) != 2 {
		t.Fatalf("expected 2 slides (--- inside fence must not split), got %d", len(slides))
	}
	if slides[0].Title != "One" || slides[1].Title != "Two" {
		t.Errorf("titles = %q,%q want One,Two", slides[0].Title, slides[1].Title)
	}
}

func TestParse_TildeFenceIgnored(t *testing.T) {
	md := "# A\n\n~~~yaml\n---\nkey: val\n---\n~~~\n\n---\n\n# B"
	slides := Parse(md)
	if len(slides) != 2 {
		t.Fatalf("expected 2 slides, got %d (titles=%v)", len(slides), titlesOf(slides))
	}
}

func TestParse_FrontmatterStripped(t *testing.T) {
	md := "---\ntitle: My Deck\nauthor: me\n---\n\n# First\n\nbody\n\n---\n\n# Second"
	slides := Parse(md)
	if len(slides) != 2 {
		t.Fatalf("expected 2 slides (frontmatter must not count as page break), got %d", len(slides))
	}
	if slides[0].Title != "First" || slides[1].Title != "Second" {
		t.Errorf("titles = %v, want [First Second]", titlesOf(slides))
	}
	// The frontmatter content itself must not appear in the body.
	for _, s := range slides {
		if strings.Contains(s.Body, "author: me") {
			t.Errorf("frontmatter leaked into slide body: %q", s.Body)
		}
	}
}

func TestParse_EmptyTrailingSlideDropped(t *testing.T) {
	md := "# Only one\n\nstuff\n\n---\n\n   \n\n"
	slides := Parse(md)
	if len(slides) != 1 {
		t.Fatalf("expected 1 slide (trailing empty must be dropped), got %d", len(slides))
	}
}

func TestParse_LeadingHrDropsFirstEmpty(t *testing.T) {
	md := "---\n\n# Only one\nbody"
	slides := Parse(md)
	if len(slides) != 1 {
		t.Fatalf("leading bare --- must not create an empty slide, got %d", len(slides))
	}
}

func TestParse_DifferentHeadingLevelsBecomeTitles(t *testing.T) {
	md := "## H2 title\nbody\n\n---\n\n### H3 title\nbody2"
	slides := Parse(md)
	if len(slides) != 2 {
		t.Fatalf("expected 2 slides, got %d", len(slides))
	}
	if slides[0].Title != "H2 title" {
		t.Errorf("slide 1 title = %q, want H2 title", slides[0].Title)
	}
	if slides[1].Title != "H3 title" {
		t.Errorf("slide 2 title = %q, want H3 title", slides[1].Title)
	}
}

func TestParse_HrIgnoresLooserForms(t *testing.T) {
	// Phase 1 deliberately only treats `---` as a break — `***` and `___`
	// are commonly used as stylistic dividers and would tear decks.
	md := "# A\n\n***\n\nstill on A\n\n___\n\nstill on A\n\n---\n\n# B"
	slides := Parse(md)
	if len(slides) != 2 {
		t.Fatalf("expected 2 slides (only --- breaks pages), got %d", len(slides))
	}
}

func TestExtractTitle(t *testing.T) {
	cases := []struct {
		body string
		want string
	}{
		{"# Hello", "Hello"},
		{"## Heading two", "Heading two"},
		{"###### Six-level", "Six-level"},
		{"   # Indented up to 3 spaces is still a heading", "Indented up to 3 spaces is still a heading"},
		{"\n\n# After blank lines", "After blank lines"},
		{"Just text", ""},
		{"", ""},
		{"# Trailing hashes ###", "Trailing hashes"},
	}
	for _, tc := range cases {
		got := extractTitle(tc.body)
		if got != tc.want {
			t.Errorf("extractTitle(%q) = %q, want %q", tc.body, got, tc.want)
		}
	}
}

func TestStripFrontmatter(t *testing.T) {
	in := "---\ntitle: x\n---\nbody"
	got := stripFrontmatter(in)
	if got != "body" {
		t.Errorf("stripFrontmatter = %q, want %q", got, "body")
	}
	// No frontmatter — return unchanged.
	in2 := "# heading\n\n---\n\n# other"
	if got := stripFrontmatter(in2); got != in2 {
		t.Errorf("input without frontmatter must be returned unchanged")
	}
	// Unclosed frontmatter — treat as no frontmatter (safe fallback).
	in3 := "---\nstart but never closes\nmore content"
	if got := stripFrontmatter(in3); got != in3 {
		t.Errorf("unclosed frontmatter must be returned unchanged")
	}
}

func titlesOf(s []Slide) []string {
	out := make([]string, len(s))
	for i, x := range s {
		out[i] = x.Title
	}
	return out
}

func TestStripTitleHeading(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"plain heading + body", "# Title\n\nbody line 1\nbody line 2", "body line 1\nbody line 2"},
		{"heading with no blank line", "## Heading\nbody", "body"},
		{"heading at any level", "###### h6\n\nbody", "body"},
		{"leading blank lines before heading", "\n\n# Title\n\nbody", "body"},
		{"no heading - body unchanged", "just body text\nmore text", "just body text\nmore text"},
		{"only a heading - returns empty", "# Title", ""},
		{"heading followed by multiple blanks", "# Title\n\n\n\nbody", "body"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := StripTitleHeading(tc.in); got != tc.want {
				t.Fatalf("StripTitleHeading(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
