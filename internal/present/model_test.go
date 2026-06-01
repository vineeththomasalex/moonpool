package present

import "testing"

func TestAsciiForFiglet(t *testing.T) {
	cases := []struct {
		name, in, want string
	}{
		{"plain ascii passes through", "Hello World", "Hello World"},
		{"emoji is dropped", "🌊 Moonpool", "Moonpool"},
		{"em-dash folded to hyphen", "Mermaid subsystem — the fork", "Mermaid subsystem - the fork"},
		{"en-dash folded to hyphen", "Pages 1–3", "Pages 1-3"},
		{"curly quotes folded", "What\u2019s next \u201Cnow\u201D", "What's next \"now\""},
		{"ellipsis expanded", "Loading\u2026", "Loading..."},
		{"non-breaking space folded", "A\u00A0B", "A B"},
		{"multiple emoji collapse to single space", "🎉🎉 done", "done"},
		{"all-emoji becomes empty", "🌊🎉📎", ""},
		{"backticks preserved", "`code` in title", "`code` in title"},
		{"ampersand preserved", "Images & security", "Images & security"},
		{"leading/trailing whitespace trimmed", "  hi  ", "hi"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := asciiForFiglet(tc.in)
			if got != tc.want {
				t.Errorf("asciiForFiglet(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
