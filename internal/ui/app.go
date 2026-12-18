package ui

import (
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/floatingskies/handyman/internal/sys"
)

type clearStatusMsg struct{ seq int }

type logsTickMsg struct{}

func logsTick() tea.Cmd {
	return tea.Tick(5*time.Second, func(time.Time) tea.Msg { return logsTickMsg{} })
}

// App is the root Bubble Tea model.
type App struct {
	th        Theme
	w         int
	h         int
	sp        spinner.Model
	svc       servicesView
	initLabel string

	modal     *modal
	status    string
	statusErr bool
	statusSeq int
}

// New builds the application model.
func New() *App {
	a := &App{th: NewTheme(), w: 100, h: 30}
	a.initLabel = sys.Init().Label()
	a.sp = spinner.New(spinner.WithSpinner(spinner.MiniDot), spinner.WithStyle(a.th.Accent))
	a.svc = newServicesView(a)
	return a
}

func (a *App) Init() tea.Cmd {
	return tea.Batch(a.sp.Tick, a.svc.Init(), logsTick())
}

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.w, a.h = msg.Width, msg.Height
		return a, nil
	case tea.KeyMsg:
		return a, a.handleKey(msg)
	case spinner.TickMsg:
		var cmd tea.Cmd
		a.sp, cmd = a.sp.Update(msg)
		return a, cmd
	case logsTickMsg:
		var cmd tea.Cmd
		if a.modal == nil && !a.svc.filter.on && !a.svc.loading {
			cmd = a.svc.refreshLogs()
		}
		return a, tea.Batch(cmd, logsTick())
	}
	return a, a.route(msg)
}

func (a *App) route(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case clearStatusMsg:
		if msg.seq == a.statusSeq {
			a.status = ""
			a.statusErr = false
		}
		return nil
	case servicesLoadedMsg, serviceLogsMsg, serviceEnabledMsg, serviceActionDoneMsg:
		return a.svc.handleMsg(msg)
	}
	if a.modal != nil {
		cmd, _ := a.modal.update(msg)
		return cmd
	}
	return nil
}

func (a *App) handleKey(key tea.KeyMsg) tea.Cmd {
	if key.String() == "ctrl+c" {
		return tea.Quit
	}
	if a.modal != nil {
		cmd, done := a.modal.update(key)
		if done {
			a.modal = nil
		}
		return cmd
	}
	if a.svc.filter.on {
		return a.svc.key(key)
	}
	switch key.String() {
	case "q":
		return tea.Quit
	case "?":
		return a.openModal(newInfo("Keys", globalHelp))
	}
	return a.svc.key(key)
}

// setStatus shows a transient message in the status bar.
func (a *App) setStatus(text string, isErr bool) tea.Cmd {
	a.status = text
	a.statusErr = isErr
	a.statusSeq++
	seq := a.statusSeq
	return tea.Tick(5*time.Second, func(time.Time) tea.Msg {
		return clearStatusMsg{seq: seq}
	})
}

// sentence capitalizes the first letter of a short word.
func sentence(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// keyHints renders "key action · key action" pairs.
func (a *App) keyHints(pairs ...string) string {
	parts := make([]string, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		parts = append(parts, a.th.Key.Render(pairs[i])+" "+a.th.Muted.Render(pairs[i+1]))
	}
	return strings.Join(parts, a.th.Muted.Render(" · "))
}

func (a *App) View() string {
	w, h := a.w, a.h
	if w < 40 {
		w = 40
	}
	if h < 12 {
		h = 12
	}
	contentH := h - 3
	content := fitBlock(a.svc.View(w, contentH), w, contentH)
	if a.modal != nil {
		content = a.modalView(w, contentH)
	}
	return lipgloss.JoinVertical(lipgloss.Left,
		a.header(w),
		content,
		a.statusBar(w),
		a.helpBar(w),
	)
}

func (a *App) header(w int) string {
	left := a.th.Accent.Render(" handyman ")
	right := a.th.Muted.Render(a.initLabel + " · ? help ")
	if a.svc.loading {
		right = a.sp.View() + " " + right
	}
	if lipgloss.Width(left)+lipgloss.Width(right)+2 > w {
		right = a.th.Muted.Render("? help ")
	}
	if lipgloss.Width(left)+lipgloss.Width(right)+2 > w {
		right = ""
	}
	gap := max(1, w-lipgloss.Width(left)-lipgloss.Width(right))
	return fit(left+strings.Repeat(" ", gap)+right, w)
}

func (a *App) statusBar(w int) string {
	if a.status == "" {
		return fit("", w)
	}
	style := a.th.Success
	if a.statusErr {
		style = a.th.Danger
	}
	return fit(" "+style.Render("• "+a.status), w)
}

func (a *App) helpBar(w int) string {
	help := a.keyHints("s", "start", "x", "stop", "r", "restart", "e", "enable", "/", "filter", "J/K", "logs", "R", "reload", "q", "quit")
	return fit(" "+help, w)
}

const globalHelp = `handyman — keys

 s / x / r         start / stop / restart the service
 e                 enable or disable it at boot
 j / k, arrows     move the selection
 g / G             first / last service
 /                 filter by name, state or description
 J / K             scroll the logs
 R                 reload the service list
 y / n             accept / cancel a confirmation
 q / ctrl+c        quit

handyman detects systemd, OpenRC, runit, dinit, s6-rc,
SysVinit and launchd. System actions use pkexec, sudo,
doas or run0. The terminal is handed over for the password
prompt, then the list comes back.

Use --doctor to inspect the detected distro and init system.`
