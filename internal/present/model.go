package present

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Renderer takes a Slide and the available terminal width, returns the
// rendered ANSI-coloured string ready for display. Callers typically wrap
// glamour + mermaid/images preprocessors here.
type Renderer func(slide Slide, termWidth int) (string, error)

// Model is the Bubble Tea model for presentation mode.
type Model struct {
	slides   []Slide
	current  int // 0-based
	width    int
	height   int
	filename string
	render   Renderer
	viewport viewport.Model
	ready    bool
	err      string
}

// NewModel constructs a present.Model.
func NewModel(slides []Slide, filename string, render Renderer) Model {
	return Model{
		slides:   slides,
		filename: filename,
		render:   render,
	}
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd { return nil }

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		footerH := 1
		bodyH := msg.Height - footerH
		if bodyH < 1 {
			bodyH = 1
		}
		if !m.ready {
			m.viewport = viewport.New(msg.Width, bodyH)
			m.ready = true
		} else {
			m.viewport.Width = msg.Width
			m.viewport.Height = bodyH
		}
		m.renderCurrent()
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "right", "l", "n", " ", "pgdown", "pagedown":
			next, cmd := m.goTo(m.current + 1)
			return next, cmd
		case "left", "h", "p", "b", "pgup", "pageup":
			next, cmd := m.goTo(m.current - 1)
			return next, cmd
		case "home", "g":
			next, cmd := m.goTo(0)
			return next, cmd
		case "end", "G":
			next, cmd := m.goTo(len(m.slides) - 1)
			return next, cmd
		case "r":
			m.renderCurrent()
			return m, nil
		}
		// Numeric jumps 1..9 (10+ requires outline view in Phase 3).
		if len(msg.String()) == 1 {
			c := msg.String()[0]
			if c >= '1' && c <= '9' {
				next, cmd := m.goTo(int(c - '1'))
				return next, cmd
			}
		}
	}

	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m *Model) renderCurrent() {
	if !m.ready || len(m.slides) == 0 {
		return
	}
	out, err := m.render(m.slides[m.current], m.width)
	if err != nil {
		m.err = err.Error()
		m.viewport.SetContent(lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Render(
			fmt.Sprintf("render error on slide %d: %v", m.current+1, err)))
		return
	}
	m.err = ""
	m.viewport.SetContent(out)
	m.viewport.GotoTop()
}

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
	return m, nil
}

// View implements tea.Model.
func (m Model) View() string {
	if !m.ready {
		return ""
	}
	return m.viewport.View() + "\n" + m.footer()
}

var (
	footerPageStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("63"))
	footerNameStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	footerHintStyle = lipgloss.NewStyle().Faint(true).Foreground(lipgloss.Color("242"))
)

func (m Model) footer() string {
	if m.width == 0 {
		return ""
	}
	total := len(m.slides)
	page := fmt.Sprintf("%d / %d", m.current+1, total)
	fn := m.filename
	if fn == "" {
		fn = "(stdin)"
	}
	hint := "← → nav  ·  1-9 jump  ·  g/G first/last  ·  q quit"

	left := footerPageStyle.Render(page) + "  " + footerNameStyle.Render(fn)
	right := footerHintStyle.Render(hint)

	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		// Terminal too narrow for the hint — drop it.
		return left
	}
	return left + strings.Repeat(" ", gap) + right
}
