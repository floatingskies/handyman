package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Theme holds every style used by the app. Only the 16 ANSI colours are used
// so the TUI always follows the active terminal theme.
type Theme struct {
	Text        lipgloss.Style
	Muted       lipgloss.Style
	Accent      lipgloss.Style
	Danger      lipgloss.Style
	DangerBold  lipgloss.Style
	Success     lipgloss.Style
	Warn        lipgloss.Style
	Selected    lipgloss.Style
	Border      lipgloss.Style
	BorderFocus lipgloss.Style
	Title       lipgloss.Style
	Key         lipgloss.Style
	Modal       lipgloss.Style
	ModalTitle  lipgloss.Style
}

func NewTheme() Theme {
	return Theme{
		Text:        lipgloss.NewStyle().Foreground(lipgloss.Color("7")),
		Muted:       lipgloss.NewStyle().Foreground(lipgloss.Color("8")),
		Accent:      lipgloss.NewStyle().Foreground(lipgloss.Color("6")).Bold(true),
		Danger:      lipgloss.NewStyle().Foreground(lipgloss.Color("1")),
		DangerBold:  lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Bold(true),
		Success:     lipgloss.NewStyle().Foreground(lipgloss.Color("2")),
		Warn:        lipgloss.NewStyle().Foreground(lipgloss.Color("3")),
		Selected:    lipgloss.NewStyle().Foreground(lipgloss.Color("15")).Background(lipgloss.Color("4")).Bold(true),
		Border:      lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("8")),
		BorderFocus: lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("6")),
		Title:       lipgloss.NewStyle().Foreground(lipgloss.Color("6")).Bold(true),
		Key:         lipgloss.NewStyle().Foreground(lipgloss.Color("6")),
		Modal: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("6")).
			Padding(1, 2),
		ModalTitle: lipgloss.NewStyle().Foreground(lipgloss.Color("6")).Bold(true),
	}
}

// Panel draws a bordered panel with a title line.
func (t Theme) Panel(width, height int, title string, focused bool, body string) string {
	if width <= 0 || height <= 0 {
		return ""
	}
	if width < 6 || height < 4 {
		return fitBlock(body, width, height)
	}
	innerW, innerH := width-2, height-2
	titleStyle := t.Title
	border := t.Border
	if focused {
		border = t.BorderFocus
	} else {
		titleStyle = t.Muted
	}
	head := fit(" "+titleStyle.Render(title), innerW)
	content := head + "\n" + fitBlock(body, innerW, innerH-1)
	return border.Render(content)
}

// fit trims or pads a single line to exactly w cells, keeping ANSI sequences.
func fit(s string, w int) string {
	if w <= 0 {
		return ""
	}
	return lipgloss.NewStyle().Width(w).MaxWidth(w).Inline(true).Render(s)
}

// fitBlock trims or pads a block to exactly w columns and h lines.
func fitBlock(s string, w, h int) string {
	if w <= 0 || h <= 0 {
		return ""
	}
	lines := strings.Split(s, "\n")
	if len(lines) > h {
		lines = lines[:h]
	}
	out := make([]string, 0, h)
	for _, line := range lines {
		out = append(out, fit(line, w))
	}
	for len(out) < h {
		out = append(out, strings.Repeat(" ", w))
	}
	return strings.Join(out, "\n")
}

// wrapText word-wraps text to width w.
func wrapText(s string, w int) string {
	if w <= 0 {
		return s
	}
	return lipgloss.NewStyle().Width(w).Render(s)
}
