package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type modalKind int

const (
	modalConfirm modalKind = iota
	modalInfo
)

type modal struct {
	kind    modalKind
	title   string
	body    string
	hint    string
	vp      viewport.Model
	confirm func() tea.Cmd
}

func newConfirm(title, body string, confirm func() tea.Cmd) *modal {
	return &modal{
		kind:    modalConfirm,
		title:   title,
		body:    body,
		hint:    "y / enter confirm · n / esc cancel",
		confirm: confirm,
	}
}

func newInfo(title, body string) *modal {
	return &modal{
		kind:  modalInfo,
		title: title,
		body:  body,
		hint:  "esc close · j/k scroll",
		vp:    viewport.New(40, 8),
	}
}

// update handles one message. The bool reports that the modal must close.
func (m *modal) update(msg tea.Msg) (tea.Cmd, bool) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return nil, false
	}
	switch m.kind {
	case modalConfirm:
		switch key.String() {
		case "y", "Y", "enter":
			if m.confirm != nil {
				return m.confirm(), true
			}
			return nil, true
		case "n", "N", "esc", "q":
			return nil, true
		}
	case modalInfo:
		switch key.String() {
		case "esc", "q", "enter":
			return nil, true
		case "j", "down":
			m.vp.ScrollDown(1)
		case "k", "up":
			m.vp.ScrollUp(1)
		case "g", "home":
			m.vp.GotoTop()
		case "G", "end":
			m.vp.GotoBottom()
		case "ctrl+d", "pgdown":
			m.vp.PageDown()
		case "ctrl+u", "pgup":
			m.vp.PageUp()
		}
	}
	return nil, false
}

func (a *App) openModal(m *modal) tea.Cmd {
	a.modal = m
	if m != nil && m.kind == modalInfo {
		m.vp.SetContent(m.body)
	}
	return nil
}

func (a *App) modalView(w, h int) string {
	m := a.modal
	if w < 20 || h < 6 {
		return fitBlock(m.title, w, h)
	}
	boxW := min(88, w-8)
	if boxW < 30 {
		boxW = w - 2
	}
	innerW := boxW - 4

	title := fit(a.th.ModalTitle.Render(m.title), innerW)

	var content string
	switch m.kind {
	case modalConfirm:
		bodyLines := max(1, h-11)
		wrapped := strings.Split(wrapText(m.body, innerW), "\n")
		if len(wrapped) > bodyLines {
			wrapped = wrapped[:bodyLines]
		}
		content = lipgloss.JoinVertical(lipgloss.Left,
			title, "",
			strings.Join(wrapped, "\n"),
			"",
			fit(a.th.Muted.Render(m.hint), innerW),
		)
	case modalInfo:
		vpH := min(18, max(2, h-11))
		if m.vp.Width != innerW || m.vp.Height != vpH {
			m.vp.Width = innerW
			m.vp.Height = vpH
			m.vp.SetContent(m.body)
		}
		content = lipgloss.JoinVertical(lipgloss.Left,
			title, "",
			m.vp.View(),
			"",
			fit(a.th.Muted.Render(m.hint), innerW),
		)
	}

	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, a.th.Modal.Width(innerW).Render(content))
}
