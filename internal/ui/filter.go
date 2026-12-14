package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// filter is a small incremental search box.
type filter struct {
	input textinput.Model
	on    bool
}

func newFilter(placeholder string) filter {
	ti := textinput.New()
	ti.Placeholder = placeholder
	ti.Prompt = "/"
	ti.PromptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("6")).Bold(true)
	ti.TextStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("7"))
	ti.PlaceholderStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	ti.CharLimit = 80
	return filter{input: ti}
}

func (f *filter) open() tea.Cmd {
	f.on = true
	return f.input.Focus()
}

func (f *filter) close() {
	f.on = false
	f.input.Blur()
}

func (f *filter) visible() bool {
	return f.on || f.input.Value() != ""
}

func (f *filter) value() string {
	return strings.ToLower(strings.TrimSpace(f.input.Value()))
}

func (f *filter) text() string {
	return f.input.Value()
}

// key handles the keys used while the filter is open. The apply callback
// re-runs the filter. handled is false when the filter is not open.
func (f *filter) key(key tea.KeyMsg, apply func()) (tea.Cmd, bool) {
	if !f.on {
		return nil, false
	}
	switch key.String() {
	case "esc":
		f.reset()
		apply()
		return nil, true
	case "enter":
		f.close()
		return nil, true
	}
	cmd := f.update(key)
	apply()
	return cmd, true
}

// clearIfSet resets a filter that has text. It reports whether it changed.
func (f *filter) clearIfSet() bool {
	if f.input.Value() == "" {
		return false
	}
	f.reset()
	return true
}

// matches reports whether every search token occurs in the given fields.
func (f *filter) matches(fields ...string) bool {
	q := f.value()
	if q == "" {
		return true
	}
	haystack := strings.ToLower(strings.Join(fields, " "))
	for _, token := range strings.Fields(q) {
		if !strings.Contains(haystack, token) {
			return false
		}
	}
	return true
}

func (f *filter) view(width int) string {
	f.input.Width = max(1, width-2)
	return f.input.View()
}

func (f *filter) update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	f.input, cmd = f.input.Update(msg)
	return cmd
}

func (f *filter) reset() {
	f.input.SetValue("")
	f.close()
}
