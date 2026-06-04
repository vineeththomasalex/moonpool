package present

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

// Run starts an interactive presentation TUI over the given parsed slides.
// It blocks until the user quits. Filename is shown in the footer; pass "" for
// stdin input.
//
// The renderer is invoked for each slide as it becomes visible — typically a
// closure that wraps glamour + mermaid + image preprocessors so diagrams and
// inline images render the same way as the regular pager.
func Run(slides []Slide, filename string, renderer Renderer) error {
	if len(slides) == 0 {
		return fmt.Errorf("present: no slides to display (empty input?)")
	}
	m := NewModel(slides, filename, renderer)
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("present: tui error: %w", err)
	}
	return nil
}
