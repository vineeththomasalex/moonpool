package present

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	figure "github.com/common-nighthawk/go-figure"
)

// Renderer takes a slide body (with the title heading already stripped) and
// the available width, and returns the rendered ANSI-coloured string. Callers
// typically wrap glamour + mermaid/images preprocessors here. The presenter
// renders the title separately as ASCII art, so the renderer must NOT also
// render the title — see StripTitleHeading in this package.
type Renderer func(body string, termWidth int) (string, error)

// Model is the Bubble Tea model for presentation mode.
type Model struct {
	slides   []Slide
	current  int
	width    int
	height   int
	filename string
	render   Renderer
	viewport viewport.Model
	ready    bool
	err      string

	// sixelOverflow tracks the extra visual rows the current slide's body
	// consumes beyond its text-line count, because Sixel DCS sequences
	// occupy ~20 visual rows but only 1 text-line each. Recomputed on every
	// render so layout stays aligned to actual visual rows.
	sixelOverflow int
}

// NewModel constructs a present.Model.
func NewModel(slides []Slide, filename string, render Renderer) Model {
	return Model{slides: slides, filename: filename, render: render}
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd { return nil }

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.resizeViewport()
		if !m.ready {
			m.ready = true
		}
		m.renderCurrent()
		return m, tea.ClearScreen

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "right", "l", "n", " ", "pgdown", "pagedown":
			return m.goTo(m.current + 1)
		case "left", "h", "p", "b", "pgup", "pageup":
			return m.goTo(m.current - 1)
		case "home", "g":
			return m.goTo(0)
		case "end", "G":
			return m.goTo(len(m.slides) - 1)
		case "r":
			m.renderCurrent()
			return m, tea.ClearScreen
		}
		if len(msg.String()) == 1 {
			c := msg.String()[0]
			if c >= '1' && c <= '9' {
				return m.goTo(int(c - '1'))
			}
		}
	}

	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

// resizeViewport recalculates body height based on the title ASCII art for the
// current slide. Title height varies per slide (some have none) so the body
// region shrinks/grows accordingly. Called on resize and on every navigation.
func (m *Model) resizeViewport() {
	if m.width == 0 || m.height == 0 {
		return
	}
	bodyH := m.bodyHeight()
	if !m.ready {
		m.viewport = viewport.New(m.width, bodyH)
	} else {
		m.viewport.Width = m.width
		m.viewport.Height = bodyH
	}
}

func (m *Model) renderCurrent() {
	if !m.ready || len(m.slides) == 0 {
		return
	}
	body := StripTitleHeading(m.slides[m.current].Body)
	wrapW := m.width - 4
	if wrapW < 20 {
		wrapW = m.width
	}
	out, err := m.render(body, wrapW)
	if err != nil {
		m.sixelOverflow = 0
		m.resizeViewport()
		m.err = err.Error()
		m.viewport.SetContent(errorStyle.Render(
			fmt.Sprintf("render error on slide %d: %v", m.current+1, err)))
		return
	}
	// Loosen line spacing for slide readability — glamour packs list items
	// tight by default which makes decks feel cramped. Done before Sixel
	// overflow calc so the extra blank lines are part of the body the
	// viewport will measure.
	out = expandLineSpacing(out)
	// Recompute Sixel overflow BEFORE sizing the viewport — the body region's
	// text-line allotment must be reduced by the extra visual rows that
	// embedded Sixel sequences consume, otherwise the footer falls below the
	// bottom of the screen, the terminal scrolls, and the title gets
	// overwritten by the scrolled-up Sixel pixels.
	m.sixelOverflow = countSixelOverflowRows(out)
	m.resizeViewport()
	m.err = ""
	m.viewport.SetContent(out)
	m.viewport.GotoTop()
}

// goTo navigates to slide index i and returns a tea.ClearScreen cmd so the
// terminal framebuffer is wiped before the next frame. This is essential when
// the previous slide contained Sixel graphics — the bubbletea renderer can't
// track Sixel pixels (they live below the cell grid) so without an explicit
// clear, previous mermaid/image content ghosts onto the new slide.
func (m Model) goTo(i int) (Model, tea.Cmd) {
	if i < 0 {
		i = 0
	}
	if i > len(m.slides)-1 {
		i = len(m.slides) - 1
	}
	if i == m.current {
		return m, nil
	}
	m.current = i
	m.renderCurrent()
	return m, tea.ClearScreen
}

// ---------- Layout ---------------------------------------------------------

var (
	titleColor   = lipgloss.Color("63")  // bright purple
	accentColor  = lipgloss.Color("62")  // muted purple
	mutedColor   = lipgloss.Color("242") // grey
	subtleColor  = lipgloss.Color("245") // light grey
	dangerColor  = lipgloss.Color("196") // red
	pageNumColor = lipgloss.Color("214") // amber

	titleArtStyle  = lipgloss.NewStyle().Foreground(titleColor).Bold(true)
	titlePlainStyle = lipgloss.NewStyle().Foreground(titleColor).Bold(true)
	sepStyle       = lipgloss.NewStyle().Foreground(accentColor).Faint(true)
	footerPageStyle = lipgloss.NewStyle().Bold(true).Foreground(pageNumColor)
	footerNameStyle = lipgloss.NewStyle().Foreground(subtleColor)
	footerHintStyle = lipgloss.NewStyle().Faint(true).Foreground(mutedColor)
	errorStyle      = lipgloss.NewStyle().Foreground(dangerColor)
	bodyStyle       = lipgloss.NewStyle().Padding(0, 2)
)

// View implements tea.Model. Composes a fixed-size frame:
//
//	[blank padding row]
//	[ASCII-art title — centred horizontally]
//	[separator]
//	[body — left-padded, scrolls inside the viewport]
//	[separator]
//	[footer — page count + filename + nav hint]
//
// Using lipgloss to enforce exact width/height on every region prevents the
// "footer duplication" bug — bubbletea's diff renderer needs each frame to
// occupy exactly (height) rows or stale content from the previous frame
// remains visible below.
func (m Model) View() string {
	if !m.ready || m.width == 0 || m.height == 0 {
		return ""
	}

	titleArt := m.titleArt()
	sep := sepStyle.Render(strings.Repeat("─", m.width))
	footer := m.footer()

	bodyH := m.bodyHeight()
	body := bodyStyle.
		Width(m.width).
		Height(bodyH).
		MaxHeight(bodyH).
		Render(m.viewport.View())

	parts := []string{}
	if titleArt != "" {
		parts = append(parts, titleArt, sep)
	}
	parts = append(parts, body, sep, footer)

	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}

// titleRegionHeight returns the number of rows the current slide's title
// section consumes (ASCII art height + 1 separator). 0 if no title.
func (m Model) titleRegionHeight() int {
	art := m.titleArt()
	if art == "" {
		return 0
	}
	return lipgloss.Height(art) + 1 // art + separator
}

// bodyHeight returns the number of TEXT-LINES available for body content,
// given the current title art height + fixed footer/separator overhead, MINUS
// the visual rows consumed by Sixel images in the body. Subtracting the Sixel
// overflow is essential: each Sixel sequence consumes ~20 visual rows but
// only one text-line. Without this subtraction the body region would visually
// overflow the screen, the terminal would scroll, and the title would be
// overwritten by the scrolled-up Sixel pixels.
func (m Model) bodyHeight() int {
	overhead := m.titleRegionHeight() + 2 // separator above footer + footer line
	h := m.height - overhead - m.sixelOverflow
	if h < 1 {
		h = 1
	}
	return h
}

// titleArt renders the current slide's title as ASCII art (centred), with a
// graceful fallback to lipgloss-styled bold text when the terminal is too
// narrow, the title is too long for the chosen figlet font, or the title
// contains characters the FIGlet font cannot render.
func (m Model) titleArt() string {
	if len(m.slides) == 0 {
		return ""
	}
	title := strings.TrimSpace(m.slides[m.current].Title)
	if title == "" {
		return ""
	}

	// Below ~60 cols, ASCII art tends to wrap awkwardly. Drop to plain.
	if m.width < 60 {
		return lipgloss.NewStyle().
			Width(m.width).
			Align(lipgloss.Center).
			Render(titlePlainStyle.Render(title))
	}

	// go-figure's FIGlet fonts only ship ASCII 32-126 glyphs. Feeding it
	// anything outside that range calls log.Fatal("invalid input.") inside
	// the library, which kills the whole TUI. Sanitise to printable ASCII
	// first; if nothing recognisable survives, fall back to plain text.
	figTitle := asciiForFiglet(title)
	if figTitle == "" {
		return lipgloss.NewStyle().
			Width(m.width).
			Align(lipgloss.Center).
			Render(titlePlainStyle.Render(title))
	}

	fig := figure.NewFigure(figTitle, "small", true)
	art := fig.String()
	art = strings.TrimRight(art, "\n")
	if lipgloss.Width(art) > m.width-4 {
		return lipgloss.NewStyle().
			Width(m.width).
			Align(lipgloss.Center).
			Render(titlePlainStyle.Render(title))
	}
	return lipgloss.NewStyle().
		Width(m.width).
		Align(lipgloss.Center).
		Render(titleArtStyle.Render(art))
}

// asciiForFiglet converts a slide title to characters that go-figure's bundled
// FIGlet fonts can render (ASCII 32-126). Smart punctuation is folded down to
// ASCII equivalents; emoji and any other non-representable runes are dropped.
// Whitespace is collapsed so multiple stripped runes don't leave gaps.
func asciiForFiglet(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	prevSpace := false
	for _, r := range s {
		var out rune
		switch r {
		case '\u2014', '\u2013': // em-dash, en-dash
			out = '-'
		case '\u2018', '\u2019', '\u02BC': // curly single quotes, modifier letter apostrophe
			out = '\''
		case '\u201C', '\u201D': // curly double quotes
			out = '"'
		case '\u2026': // ellipsis
			// expanded to three dots
			b.WriteString("...")
			prevSpace = false
			continue
		case '\u00A0': // non-breaking space
			out = ' '
		default:
			if r >= 32 && r <= 126 {
				out = r
			} else {
				// Unrenderable rune: treat as a soft space so words don't fuse.
				out = ' '
			}
		}
		if out == ' ' {
			if prevSpace {
				continue
			}
			prevSpace = true
		} else {
			prevSpace = false
		}
		b.WriteRune(out)
	}
	return strings.TrimSpace(b.String())
}

func (m Model) footer() string {
	if m.width == 0 {
		return ""
	}
	total := len(m.slides)
	page := fmt.Sprintf(" %d / %d ", m.current+1, total)
	fn := m.filename
	if fn == "" {
		fn = "(stdin)"
	}
	hint := "← → nav  ·  1-9 jump  ·  g/G first/last  ·  q quit "

	left := footerPageStyle.Render(page) + footerNameStyle.Render(" "+fn)
	right := footerHintStyle.Render(hint)

	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		// Terminal too narrow for the hint — drop it but pad to width so
		// bubbletea's diff renderer doesn't leave stale content in trailing
		// cells of the row.
		return lipgloss.NewStyle().Width(m.width).Render(left)
	}
	return left + strings.Repeat(" ", gap) + right
}

// countSixelOverflowRows scans `content` for Sixel DCS sequences (ESC P ...
// ESC \) and returns the total extra visual rows they consume beyond their
// text-line count. Each Sixel occupies (cellRows - 1 + bufferRows) extra
// rows, where cellRows = ceil(pixelHeight / cellPxHeight) and bufferRows is
// a safety margin (default 2) that intentionally over-reserves space around
// each diagram so the frame still fits when cell pixel height is
// mis-estimated (e.g. during a window resize, or with an unusual font). The
// pixel height is derived from the number of Sixel bands (one band per 6
// vertical pixels, separated by '-'). Cell pixel height defaults to 20 and
// can be overridden via MOONPOOL_SIXEL_CELL_PX_H. Buffer rows can be
// overridden via MOONPOOL_SIXEL_PAD_ROWS (set to 0 to turn the margin off).
func countSixelOverflowRows(content string) int {
	cellPx := 20
	if v := strings.TrimSpace(os.Getenv("MOONPOOL_SIXEL_CELL_PX_H")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cellPx = n
		}
	}
	bufferRows := 2
	if v := strings.TrimSpace(os.Getenv("MOONPOOL_SIXEL_PAD_ROWS")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			bufferRows = n
		}
	}
	overflow := 0
	rest := content
	for {
		start := strings.Index(rest, "\x1bP")
		if start < 0 {
			break
		}
		end := strings.Index(rest[start:], "\x1b\\")
		if end < 0 {
			break
		}
		end += start
		dcs := rest[start : end+2]
		bands := strings.Count(dcs, "-") + 1
		pxRows := bands * 6
		cellRows := (pxRows + cellPx - 1) / cellPx
		if cellRows < 1 {
			cellRows = 1
		}
		overflow += cellRows - 1 + bufferRows
		rest = rest[end+2:]
	}
	return overflow
}
