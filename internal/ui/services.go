package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/floatingskies/arch-ops-services/internal/sys"
)

type servicesLoadedMsg struct {
	services []sys.Service
	warns    []string
	seq      int
}

type serviceLogsMsg struct {
	key  string
	text string
	err  error
	seq  int
}

type serviceEnabledMsg struct {
	svc   sys.Service
	state string
}

type serviceActionDoneMsg struct {
	action string
	unit   string
	err    error
}

type servicesView struct {
	app *App

	all      []sys.Service
	filtered []sys.Service
	idx      int
	offset   int
	filter   filter

	logs        viewport.Model
	logsContent string
	logsWidth   int
	logTail     bool
	logText     string
	logErr      error
	logKey      string

	loading bool
	warn    string
	loadSeq int
	logsSeq int
}

func newServicesView(a *App) servicesView {
	return servicesView{
		app:    a,
		filter: newFilter("name, state, description"),
		logs:   viewport.New(20, 8),
	}
}

func (t *servicesView) Init() tea.Cmd {
	return t.reload()
}

func (t *servicesView) reload() tea.Cmd {
	t.loading = true
	t.loadSeq++
	seq := t.loadSeq
	return func() tea.Msg {
		units, warns := sys.ListServices()
		return servicesLoadedMsg{services: units, warns: warns, seq: seq}
	}
}

func (t *servicesView) handleMsg(msg tea.Msg) tea.Cmd {
	switch m := msg.(type) {
	case servicesLoadedMsg:
		if m.seq != t.loadSeq {
			return nil
		}
		t.loading = false
		t.all = m.services
		t.warn = strings.Join(m.warns, "; ")
		t.logKey = ""
		t.applyFilter()
		return t.logsCmd()

	case serviceLogsMsg:
		if m.seq != t.logsSeq {
			return nil
		}
		if m.key != t.logKey || t.logText == "" || t.logs.AtBottom() {
			t.logTail = true
		}
		t.logKey = m.key
		t.logText = m.text
		t.logErr = m.err
		return nil

	case serviceEnabledMsg:
		return t.confirmEnable(m)

	case serviceActionDoneMsg:
		if m.err != nil {
			return t.app.setStatus(fmt.Sprintf("%s %s: %v", m.action, m.unit, m.err), true)
		}
		t.logKey = ""
		return tea.Batch(
			t.app.setStatus(fmt.Sprintf("%s %s: ok", m.action, m.unit), false),
			t.reload(),
		)
	}
	return nil
}

func (t *servicesView) selected() (sys.Service, bool) {
	if t.idx < 0 || t.idx >= len(t.filtered) {
		return sys.Service{}, false
	}
	return t.filtered[t.idx], true
}

func (t *servicesView) applyFilter() {
	prev := ""
	if svc, ok := t.selected(); ok {
		prev = svc.Key()
	}

	t.filtered = t.filtered[:0]
	for _, svc := range t.all {
		if t.filter.matches(svc.Name, svc.State(), svc.Active, svc.Sub, svc.Load, svc.Description, svc.Scope) {
			t.filtered = append(t.filtered, svc)
		}
	}

	t.idx = 0
	for i, svc := range t.filtered {
		if prev != "" && svc.Key() == prev {
			t.idx = i
			break
		}
	}
	t.idx = clampIndex(t.idx, len(t.filtered))
	if t.offset > t.idx {
		t.offset = 0
	}
}

// refreshLogs reloads the journal of the selected unit. It keeps the scroll
// position unless the user is already at the bottom.
func (t *servicesView) refreshLogs() tea.Cmd {
	svc, ok := t.selected()
	if !ok {
		return nil
	}
	return t.fetchLogs(svc)
}

func (t *servicesView) fetchLogs(svc sys.Service) tea.Cmd {
	t.logsSeq++
	seq := t.logsSeq
	return func() tea.Msg {
		text, err := sys.ServiceLogs(svc, 50)
		return serviceLogsMsg{key: svc.Key(), text: text, err: err, seq: seq}
	}
}

func (t *servicesView) logsCmd() tea.Cmd {
	svc, ok := t.selected()
	if !ok {
		t.logKey, t.logText, t.logErr = "", "", nil
		return nil
	}
	if svc.Key() == t.logKey && t.logText != "" && t.logErr == nil {
		return nil
	}
	return t.fetchLogs(svc)
}

func (t *servicesView) key(key tea.KeyMsg) tea.Cmd {
	if cmd, handled := t.filter.key(key, t.applyFilter); handled {
		return tea.Batch(cmd, t.logsCmd())
	}

	switch key.String() {
	case "/":
		return t.filter.open()
	case "esc":
		if t.filter.clearIfSet() {
			t.applyFilter()
			return t.logsCmd()
		}
		return nil
	case "j", "down":
		t.idx = clampIndex(t.idx+1, len(t.filtered))
		return t.logsCmd()
	case "k", "up":
		t.idx = clampIndex(t.idx-1, len(t.filtered))
		return t.logsCmd()
	case "g", "home":
		t.idx = 0
		return t.logsCmd()
	case "G", "end":
		t.idx = clampIndex(len(t.filtered)-1, len(t.filtered))
		return t.logsCmd()
	case "ctrl+d", "pgdown":
		t.idx = clampIndex(t.idx+10, len(t.filtered))
		return t.logsCmd()
	case "ctrl+u", "pgup":
		t.idx = clampIndex(t.idx-10, len(t.filtered))
		return t.logsCmd()
	case "J":
		t.logs.ScrollDown(3)
		return nil
	case "K":
		t.logs.ScrollUp(3)
		return nil
	case "R", "ctrl+r":
		return t.reload()
	case "s":
		return t.confirmAction("start", "Start service")
	case "x":
		return t.confirmAction("stop", "Stop service")
	case "r":
		return t.confirmAction("restart", "Restart service")
	case "e":
		return t.checkEnable()
	}
	return nil
}

// runAction hands the terminal to systemctl and reports the result back.
func (t *servicesView) runAction(svc sys.Service, action string) tea.Cmd {
	cmd, err := sys.ServiceActionCmd(svc, action)
	if err != nil {
		return t.app.setStatus(err.Error(), true)
	}
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return serviceActionDoneMsg{action: action, unit: svc.ShortName(), err: err}
	})
}

func (t *servicesView) confirmAction(action, title string) tea.Cmd {
	svc, ok := t.selected()
	if !ok {
		return t.app.setStatus("no service selected", true)
	}
	scope := svc.Scope + " scope"
	if svc.Scope == "system" {
		if tool := sys.ElevationTool(); tool != "" {
			scope += " via " + tool
		}
	}
	body := fmt.Sprintf("%s\n\n%s this unit?\n%s", svc.Name, sentence(action), scope)
	if !svc.Failed() && svc.State() == "running" && action == "start" {
		body = fmt.Sprintf("%s\n\nThis unit is already running.\n%s", svc.Name, scope)
	}
	return t.app.openModal(newConfirm(title, body, func() tea.Cmd {
		return t.runAction(svc, action)
	}))
}

func (t *servicesView) checkEnable() tea.Cmd {
	svc, ok := t.selected()
	if !ok {
		return t.app.setStatus("no service selected", true)
	}
	return func() tea.Msg {
		state, err := sys.ServiceEnabled(svc)
		if err != nil {
			return serviceActionDoneMsg{action: "enable-check", unit: svc.ShortName(), err: err}
		}
		return serviceEnabledMsg{svc: svc, state: state}
	}
}

func (t *servicesView) confirmEnable(m serviceEnabledMsg) tea.Cmd {
	enabled := m.state == "enabled" || m.state == "enabled-runtime"
	action, title := "enable", "Enable service"
	if enabled {
		action, title = "disable", "Disable service"
	}
	if !enabled && (m.state == "static" || m.state == "alias") {
		return t.app.openModal(newInfo("Enable service",
			fmt.Sprintf("%s is %s.\n\nsystemd manages this unit itself, so enable and disable have no effect.", m.svc.Name, m.state)))
	}
	svc := m.svc
	body := fmt.Sprintf("%s\n\nCurrent enablement: %s\n%s this unit at boot?", svc.Name, m.state, sentence(action))
	return t.app.openModal(newConfirm(title, body, func() tea.Cmd {
		return t.runAction(svc, action)
	}))
}

func (t *servicesView) View(w, h int) string {
	listW, listH, logsW, logsH, stacked := splitPanels(w, h, 56, 38, 24, 72)
	if stacked {
		return lipgloss.JoinVertical(lipgloss.Left,
			t.listView(listW, listH),
			"",
			t.logsView(logsW, logsH),
		)
	}
	return lipgloss.JoinHorizontal(lipgloss.Top,
		t.listView(listW, listH),
		" ",
		t.logsView(logsW, logsH),
	)
}

func (t *servicesView) stateLabel(svc sys.Service) (string, lipgloss.Style) {
	th := t.app.th
	switch {
	case svc.Failed():
		return "✕ failed", th.DangerBold
	case svc.Sub == "running":
		return "● running", th.Success
	case svc.Active == "active":
		return "◐ active", th.Warn
	case svc.State() == "inactive":
		return "○ inactive", th.Muted
	default:
		return "· " + svc.State(), th.Muted
	}
}

const serviceStateWidth = 11

func (t *servicesView) hasUserUnits() bool {
	for _, svc := range t.all {
		if svc.Scope == "user" {
			return true
		}
	}
	return false
}

func (t *servicesView) nameWidth(w int) int {
	return min(34, max(14, w/3))
}

func (t *servicesView) listView(w, h int) string {
	title := fmt.Sprintf("Services · %d/%d", len(t.filtered), len(t.all))
	if t.hasUserUnits() {
		title += " · @ user unit"
	}
	if t.warn != "" {
		title += " · " + sys.FirstLine(t.warn)
	}
	focused := !t.filter.on
	innerW, innerH := w-2, h-2
	if innerW < 8 || innerH < 3 {
		return t.app.th.Panel(w, h, title, focused, "")
	}

	lines := make([]string, 0, innerH)
	if t.filter.visible() {
		lines = append(lines, fit(t.filter.view(innerW), innerW))
	}

	nameW := t.nameWidth(innerW)
	descW := max(0, innerW-serviceStateWidth-nameW-2)
	header := fit(t.app.th.Muted.Render("STATE"), serviceStateWidth) + " " +
		fit(t.app.th.Muted.Render("UNIT"), nameW) + " "
	if descW > 0 {
		header += fit(t.app.th.Muted.Render("DESCRIPTION"), descW)
	}
	lines = append(lines, fit(header, innerW))

	rowsH := max(1, innerH-len(lines))
	t.offset = clampIndex(t.offset, len(t.filtered))
	if t.idx < t.offset {
		t.offset = t.idx
	}
	if t.idx >= t.offset+rowsH {
		t.offset = t.idx - rowsH + 1
	}

	switch {
	case len(t.filtered) == 0 && t.loading:
		lines = append(lines, fit(t.app.th.Muted.Render("loading services…"), innerW))
	case len(t.filtered) == 0 && t.filter.value() != "":
		lines = append(lines, fit(t.app.th.Muted.Render("no service matches "+t.filter.text()), innerW))
	case len(t.filtered) == 0:
		lines = append(lines, fit(t.app.th.Muted.Render("no services found"), innerW))
	default:
		end := min(t.offset+rowsH, len(t.filtered))
		for i := t.offset; i < end; i++ {
			lines = append(lines, t.rowLine(t.filtered[i], innerW, i == t.idx))
		}
	}
	return t.app.th.Panel(w, h, title, focused, strings.Join(lines, "\n"))
}

func (t *servicesView) rowLine(svc sys.Service, w int, selected bool) string {
	th := t.app.th
	state, style := t.stateLabel(svc)

	prefix := " "
	if svc.Scope == "user" {
		prefix = "@"
	}
	nameW := t.nameWidth(w)
	descW := max(0, w-serviceStateWidth-nameW-2)

	name := prefix + svc.ShortName()
	nameCell := fit(name, nameW)
	if svc.Failed() {
		nameCell = fit(th.DangerBold.Render(name), nameW)
	}

	line := fit(style.Render(state), serviceStateWidth) + " " + nameCell + " "
	if descW > 0 {
		line += fit(th.Muted.Render(svc.Description), descW)
	}
	line = fit(line, w)
	if !selected {
		return line
	}
	if svc.Failed() {
		return lipgloss.NewStyle().Foreground(lipgloss.Color("15")).Background(lipgloss.Color("1")).Bold(true).Render(line)
	}
	return th.Selected.Render(line)
}

// wrapLogs wraps journal lines with a small hanging indent so the message
// stays readable inside a narrow panel.
func wrapLogs(text string, w int) string {
	if w <= 10 {
		return wrapText(text, w)
	}
	out := make([]string, 0, len(text)/w+1)
	for _, line := range strings.Split(text, "\n") {
		wrapped := strings.Split(wrapText(line, w-2), "\n")
		for i, part := range wrapped {
			part = strings.TrimRight(part, " ")
			if i == 0 {
				out = append(out, part)
			} else if part != "" {
				out = append(out, "  "+part)
			}
		}
	}
	return strings.Join(out, "\n")
}

func (t *servicesView) logsView(w, h int) string {
	if w < 4 || h < 4 {
		return ""
	}
	title := "Logs"
	if svc, ok := t.selected(); ok {
		title = "Logs · " + svc.ShortName()
	}
	innerW, innerH := w-2, h-2
	bodyH := max(1, innerH-1)

	var content string
	switch {
	case t.logErr != nil:
		content = t.app.th.Danger.Render(wrapText(t.logErr.Error(), innerW))
	case t.logText == "" && t.loading:
		content = t.app.th.Muted.Render("reading the journal…")
	case t.logText == "":
		content = t.app.th.Muted.Render("select a service to read its journal")
	default:
		content = t.logText
	}

	if content != t.logsContent || innerW != t.logsWidth {
		t.logsContent = content
		t.logsWidth = innerW
		t.logs.SetContent(wrapLogs(content, innerW))
		if t.logTail {
			t.logs.GotoBottom()
			t.logTail = false
		}
	}
	t.logs.Width = innerW
	t.logs.Height = bodyH

	return t.app.th.Panel(w, h, title, false, t.logs.View())
}
