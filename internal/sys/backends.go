package sys

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func listBackend(init InitSystem) ([]Service, string) {
	switch init {
	case InitOpenRC:
		return listOpenRC()
	case InitRunit:
		return listRunit()
	case InitDinit:
		return listDinit()
	case InitS6:
		return listS6()
	case InitSysV:
		return listSysV()
	case InitLaunchd:
		return listLaunchd()
	default:
		return nil, fmt.Sprintf("unsupported init system %q; use --init with systemd, openrc, runit, dinit, s6, sysvinit or launchd", init)
	}
}

func backendLogs(init InitSystem, s Service, n int) (string, error) {
	switch init {
	case InitOpenRC:
		return genericLogs(s, n)
	case InitRunit:
		return runitLogs(s, n)
	case InitLaunchd:
		return launchdLogs(s, n)
	case InitDinit, InitS6, InitSysV:
		return genericLogs(s, n)
	default:
		return "", fmt.Errorf("unsupported init system %q", init)
	}
}

func backendActionCmd(init InitSystem, s Service, action string) (*exec.Cmd, error) {
	switch init {
	case InitOpenRC:
		return openRCActionCmd(s, action)
	case InitRunit:
		return runitActionCmd(s, action)
	case InitDinit:
		return dinitActionCmd(s, action)
	case InitS6:
		return s6ActionCmd(s, action)
	case InitSysV:
		return sysvActionCmd(s, action)
	case InitLaunchd:
		return launchdActionCmd(s, action)
	default:
		return nil, fmt.Errorf("unsupported init system %q", init)
	}
}

func backendEnabled(init InitSystem, s Service) (string, error) {
	switch init {
	case InitOpenRC:
		return openRCEnabled(s)
	case InitRunit:
		return runitEnabled(s)
	case InitDinit:
		return dinitEnabled(s)
	case InitS6:
		return "static", nil
	case InitSysV:
		return sysvEnabled(s)
	case InitLaunchd:
		return launchdEnabled(s)
	default:
		return "", fmt.Errorf("unsupported init system %q", init)
	}
}

// --- OpenRC ---------------------------------------------------------------

func listOpenRC() ([]Service, string) {
	out, err := Run(8*time.Second, "rc-status", "-a")
	if err == nil {
		if units := parseOpenRCStatus(out); len(units) > 0 {
			return units, ""
		}
	}
	if Exists("rc-service") {
		out, err := Run(8*time.Second, "rc-service", "--list")
		if err == nil {
			var units []Service
			for _, line := range strings.Split(out, "\n") {
				fields := strings.Fields(line)
				if len(fields) == 0 {
					continue
				}
				name := fields[len(fields)-1]
				if !ValidServiceName(name) {
					continue
				}
				units = append(units, Service{Name: name, Load: "loaded", Active: "unknown", Scope: "system"})
			}
			return units, ""
		}
	}
	if err != nil {
		return nil, err.Error()
	}
	return nil, ""
}

func parseOpenRCStatus(out string) []Service {
	var units []Service
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "Runlevel:") || strings.HasPrefix(line, "Dynamic Runlevel:") {
			continue
		}
		open := strings.Index(line, "[")
		close := strings.LastIndex(line, "]")
		if open <= 0 || close <= open {
			continue
		}
		nameFields := strings.Fields(line[:open])
		if len(nameFields) == 0 {
			continue
		}
		name := nameFields[0]
		if !ValidServiceName(name) {
			continue
		}
		status := strings.TrimSpace(line[open+1 : close])
		svc := Service{Name: name, Load: "loaded", Scope: "system"}
		switch status {
		case "started":
			svc.Active, svc.Sub = "active", "running"
		case "crashed":
			svc.Active, svc.Sub = "failed", "failed"
		case "stopped":
			svc.Active, svc.Sub = "inactive", "stopped"
		case "starting", "stopping":
			svc.Active, svc.Sub = "activating", status
		default:
			svc.Active, svc.Sub = status, status
		}
		units = append(units, svc)
	}
	return units
}

func openRCActionCmd(s Service, action string) (*exec.Cmd, error) {
	if s.Scope == "user" {
		return nil, errors.New("OpenRC has no user services")
	}
	switch action {
	case "start", "stop", "restart", "reload":
		return Privileged("rc-service", s.Name, action)
	case "enable":
		return Privileged("rc-update", "add", s.Name, "default")
	case "disable":
		return Privileged("rc-update", "del", s.Name, "default")
	}
	return nil, fmt.Errorf("unsupported action %q", action)
}

func openRCEnabled(s Service) (string, error) {
	out, err := Run(6*time.Second, "rc-update", "show")
	if err != nil {
		return "unknown", nil
	}
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] == s.Name {
			return "enabled", nil
		}
	}
	return "disabled", nil
}

// --- runit ----------------------------------------------------------------

func runitServiceDir() string {
	for _, dir := range []string{"/var/service", "/run/runit/service", "/etc/runit/runsvdir/default", "/etc/service"} {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir
		}
	}
	return "/var/service"
}

func listRunit() ([]Service, string) {
	dir := runitServiceDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Sprintf("runit service directory %s: %v", dir, err)
	}
	var dirs []string
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") || name == "log" || !ValidServiceName(name) {
			continue
		}
		dirs = append(dirs, filepath.Join(dir, name))
	}
	if len(dirs) == 0 {
		return nil, ""
	}
	out, err := Run(8*time.Second, "sv", append([]string{"status"}, dirs...)...)
	if err != nil && strings.TrimSpace(out) == "" {
		units := make([]Service, 0, len(dirs))
		for _, path := range dirs {
			units = append(units, Service{Name: filepath.Base(path), Load: "loaded", Active: "unknown", Scope: "system"})
		}
		return units, ""
	}
	return parseRunitStatus(out), ""
}

func parseRunitStatus(out string) []Service {
	var units []Service
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		colon := strings.Index(line, ":")
		if colon <= 0 {
			continue
		}
		state := strings.TrimSpace(line[:colon])
		rest := line[colon+1:]
		path := rest
		if next := strings.Index(rest, ":"); next >= 0 {
			path = rest[:next]
		}
		name := filepath.Base(strings.TrimSpace(path))
		if !ValidServiceName(name) {
			continue
		}
		svc := Service{Name: name, Load: "loaded", Scope: "system"}
		switch state {
		case "run":
			svc.Active, svc.Sub = "active", "running"
		case "down":
			svc.Active, svc.Sub = "inactive", "stopped"
		case "finish":
			svc.Active, svc.Sub = "failed", "failed"
		case "want up":
			svc.Active, svc.Sub = "activating", "starting"
		case "want down":
			svc.Active, svc.Sub = "deactivating", "stopping"
		default:
			svc.Active, svc.Sub = state, state
		}
		units = append(units, svc)
	}
	return units
}

func runitLogs(s Service, n int) (string, error) {
	name := s.ShortName()
	for _, path := range []string{
		filepath.Join("/var/log/sv", name, "current"),
		filepath.Join("/var/log/runit", name, "current"),
		filepath.Join("/var/log", name, "current"),
	} {
		if text, ok := tailFile(path, n); ok && strings.TrimSpace(text) != "" {
			return text, nil
		}
	}
	return genericLogs(s, n)
}

func runitActionCmd(s Service, action string) (*exec.Cmd, error) {
	if s.Scope == "user" {
		return nil, errors.New("runit has no user services")
	}
	dir := runitServiceDir()
	target := filepath.Join(dir, s.Name)
	switch action {
	case "start", "stop", "restart":
		return Privileged("sv", action, target)
	case "reload":
		return Privileged("sv", "restart", target)
	case "enable":
		src := ""
		for _, base := range []string{"/etc/sv", "/etc/runit/sv"} {
			path := filepath.Join(base, s.Name)
			if _, err := os.Stat(path); err == nil {
				src = path
				break
			}
		}
		if src == "" {
			return nil, fmt.Errorf("service %s not found in /etc/sv or /etc/runit/sv", s.Name)
		}
		return PrivilegedShell("ln -sfn " + Quote(src) + " " + Quote(target))
	case "disable":
		return PrivilegedShell("rm -f " + Quote(target))
	}
	return nil, fmt.Errorf("unsupported action %q", action)
}

func runitEnabled(s Service) (string, error) {
	if _, err := os.Lstat(filepath.Join(runitServiceDir(), s.Name)); err == nil {
		return "enabled", nil
	}
	return "disabled", nil
}

// --- dinit ----------------------------------------------------------------

func listDinit() ([]Service, string) {
	out, err := Run(8*time.Second, "dinitctl", "list")
	if err != nil {
		return nil, err.Error()
	}
	return parseDinitList(out), ""
}

func parseDinitList(out string) []Service {
	var units []Service
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "[") {
			continue
		}
		end := strings.Index(line, "]")
		if end < 0 {
			continue
		}
		state := strings.TrimSpace(line[1:end])
		fields := strings.Fields(line[end+1:])
		if len(fields) == 0 {
			continue
		}
		name := fields[0]
		if !ValidServiceName(name) {
			continue
		}
		svc := Service{Name: name, Load: "loaded", Scope: "system"}
		switch {
		case strings.Contains(state, "+"):
			svc.Active, svc.Sub = "active", "running"
		case strings.Contains(state, "-"):
			svc.Active, svc.Sub = "inactive", "stopped"
		default:
			svc.Active = "unknown"
		}
		units = append(units, svc)
	}
	return units
}

func dinitActionCmd(s Service, action string) (*exec.Cmd, error) {
	if s.Scope == "user" {
		return nil, errors.New("dinit has no user services")
	}
	switch action {
	case "start", "stop", "restart":
		return Privileged("dinitctl", action, s.Name)
	case "reload":
		return Privileged("dinitctl", "restart", s.Name)
	case "enable":
		return Privileged("dinitctl", "enable", s.Name)
	case "disable":
		return Privileged("dinitctl", "disable", s.Name)
	}
	return nil, fmt.Errorf("unsupported action %q", action)
}

func dinitEnabled(s Service) (string, error) {
	out, err := Run(6*time.Second, "dinitctl", "is-enabled", s.Name)
	if err != nil {
		return "unknown", nil
	}
	state := strings.ToLower(strings.TrimSpace(out))
	if strings.Contains(state, "enabled") && !strings.Contains(state, "disabled") {
		return "enabled", nil
	}
	if strings.Contains(state, "disabled") {
		return "disabled", nil
	}
	return "unknown", nil
}

// --- s6-rc ----------------------------------------------------------------

func listS6() ([]Service, string) {
	out, err := Run(8*time.Second, "s6-rc", "-a", "list")
	if err != nil {
		return nil, err.Error()
	}
	var units []Service
	for _, line := range strings.Split(out, "\n") {
		name := strings.TrimSpace(line)
		if !ValidServiceName(name) {
			continue
		}
		units = append(units, Service{Name: name, Load: "loaded", Active: "active", Sub: "running", Scope: "system"})
	}
	return units, ""
}

func s6ActionCmd(s Service, action string) (*exec.Cmd, error) {
	if s.Scope == "user" {
		return nil, errors.New("s6-rc has no user services")
	}
	switch action {
	case "start", "restart", "reload":
		return Privileged("s6-rc", "-u", "change", s.Name)
	case "stop":
		return Privileged("s6-rc", "-d", "change", s.Name)
	case "enable", "disable":
		return nil, errors.New("s6-rc services are enabled by the service database")
	}
	return nil, fmt.Errorf("unsupported action %q", action)
}

// --- SysVinit -------------------------------------------------------------

func listSysV() ([]Service, string) {
	if Exists("service") {
		if out, err := Run(8*time.Second, "service", "--status-all"); err == nil {
			if units := parseSysVStatus(out); len(units) > 0 {
				return units, ""
			}
		}
	}
	entries, err := os.ReadDir("/etc/init.d")
	if err != nil {
		return nil, err.Error()
	}
	var units []Service
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") || !ValidServiceName(name) {
			continue
		}
		units = append(units, Service{Name: name, Load: "loaded", Active: "unknown", Scope: "system"})
	}
	return units, ""
}

func parseSysVStatus(out string) []Service {
	var units []Service
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "[") {
			continue
		}
		end := strings.Index(line, "]")
		if end < 0 {
			continue
		}
		mark := strings.TrimSpace(line[1:end])
		fields := strings.Fields(line[end+1:])
		if len(fields) == 0 {
			continue
		}
		name := fields[0]
		if !ValidServiceName(name) {
			continue
		}
		svc := Service{Name: name, Load: "loaded", Scope: "system"}
		switch mark {
		case "+":
			svc.Active, svc.Sub = "active", "running"
		case "-":
			svc.Active, svc.Sub = "inactive", "stopped"
		default:
			svc.Active = "unknown"
		}
		units = append(units, svc)
	}
	return units
}

func sysvActionCmd(s Service, action string) (*exec.Cmd, error) {
	if s.Scope == "user" {
		return nil, errors.New("SysVinit has no user services")
	}
	switch action {
	case "start", "stop", "restart", "reload":
		return Privileged("service", s.Name, action)
	case "enable":
		if Exists("update-rc.d") {
			return Privileged("update-rc.d", s.Name, "enable")
		}
		if Exists("chkconfig") {
			return Privileged("chkconfig", s.Name, "on")
		}
		return nil, errors.New("neither update-rc.d nor chkconfig is available")
	case "disable":
		if Exists("update-rc.d") {
			return Privileged("update-rc.d", s.Name, "disable")
		}
		if Exists("chkconfig") {
			return Privileged("chkconfig", s.Name, "off")
		}
		return nil, errors.New("neither update-rc.d nor chkconfig is available")
	}
	return nil, fmt.Errorf("unsupported action %q", action)
}

func sysvEnabled(s Service) (string, error) {
	if Exists("chkconfig") {
		if out, err := Run(6*time.Second, "chkconfig", "--list", s.Name); err == nil {
			for _, field := range strings.Fields(out) {
				if strings.HasSuffix(field, ":on") {
					return "enabled", nil
				}
			}
			return "disabled", nil
		}
	}
	matches, _ := filepath.Glob("/etc/rc*.d/S*" + s.Name)
	if len(matches) > 0 {
		return "enabled", nil
	}
	return "disabled", nil
}

// --- launchd --------------------------------------------------------------

func listLaunchd() ([]Service, string) {
	out, err := Run(8*time.Second, "launchctl", "list")
	if err != nil {
		return nil, err.Error()
	}
	return parseLaunchdList(out), ""
}

func parseLaunchdList(out string) []Service {
	var units []Service
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "PID") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		pid, status, label := fields[0], fields[1], fields[2]
		if !ValidServiceName(label) {
			continue
		}
		svc := Service{Name: label, Load: "loaded", Scope: "user"}
		switch {
		case pid != "-":
			svc.Active, svc.Sub = "active", "running"
		case status != "0":
			svc.Active, svc.Sub = "failed", "failed"
		default:
			svc.Active, svc.Sub = "inactive", "stopped"
		}
		units = append(units, svc)
	}
	return units
}

func launchdLogs(s Service, n int) (string, error) {
	if Exists("log") {
		out, err := Run(10*time.Second, "log", "show", "--last", "2m", "--style", "compact", "--predicate", fmt.Sprintf("process == %q", s.ShortName()))
		if err == nil && strings.TrimSpace(out) != "" {
			lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
			if len(lines) > n {
				lines = lines[len(lines)-n:]
			}
			return strings.Join(lines, "\n"), nil
		}
	}
	return genericLogs(s, n)
}

func launchdActionCmd(s Service, action string) (*exec.Cmd, error) {
	if !Exists("launchctl") {
		return nil, ErrNotFound
	}
	domain := fmt.Sprintf("gui/%d", os.Getuid())
	switch action {
	case "start":
		return exec.Command("launchctl", "start", s.Name), nil
	case "stop":
		return exec.Command("launchctl", "stop", s.Name), nil
	case "restart", "reload":
		return exec.Command("launchctl", "kickstart", "-k", domain+"/"+s.Name), nil
	case "enable":
		return exec.Command("launchctl", "enable", domain+"/"+s.Name), nil
	case "disable":
		return exec.Command("launchctl", "disable", domain+"/"+s.Name), nil
	}
	return nil, fmt.Errorf("unsupported action %q", action)
}

func launchdEnabled(s Service) (string, error) {
	out, err := Run(6*time.Second, "launchctl", "print-disabled", fmt.Sprintf("gui/%d", os.Getuid()))
	if err != nil {
		return "unknown", nil
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, `"`+s.Name+`"`) && strings.Contains(line, "disabled") {
			return "disabled", nil
		}
	}
	return "enabled", nil
}

// --- shared log helpers ---------------------------------------------------

func genericLogs(s Service, n int) (string, error) {
	name := s.ShortName()
	if Exists("journalctl") {
		out, err := Run(8*time.Second, "journalctl", "-u", s.Name, "-n", strconv.Itoa(n), "--no-pager", "--no-hostname", "-o", "short-iso")
		if err == nil && strings.TrimSpace(out) != "" {
			return out, nil
		}
	}
	for _, path := range []string{"/var/log/messages", "/var/log/syslog"} {
		if lines, ok := tailMatchingFile(path, name, n); ok && len(lines) > 0 {
			return strings.Join(lines, "\n"), nil
		}
	}
	if Exists("logread") {
		if out, err := Run(8*time.Second, "logread"); err == nil {
			if lines := filterLines(out, name, n); len(lines) > 0 {
				return strings.Join(lines, "\n"), nil
			}
		}
	}
	return fmt.Sprintf("(no log source found for %s; checked journalctl, /var/log/messages, /var/log/syslog and logread)", name), nil
}

func filterLines(out, needle string, n int) []string {
	needle = strings.ToLower(needle)
	var matched []string
	for _, line := range strings.Split(out, "\n") {
		if line == "" {
			continue
		}
		if needle == "" || strings.Contains(strings.ToLower(line), needle) {
			matched = append(matched, line)
		}
	}
	if len(matched) > n {
		matched = matched[len(matched)-n:]
	}
	return matched
}

func readTailLines(path string) ([]string, bool) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, false
	}
	const maxRead = 256 * 1024
	start := int64(0)
	if st.Size() > maxRead {
		start = st.Size() - maxRead
	}
	if _, err := f.Seek(start, io.SeekStart); err != nil {
		return nil, false
	}
	data, err := io.ReadAll(io.LimitReader(f, maxRead))
	if err != nil {
		return nil, false
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if start > 0 && len(lines) > 1 {
		lines = lines[1:]
	}
	return lines, true
}

func tailFile(path string, n int) (string, bool) {
	lines, ok := readTailLines(path)
	if !ok {
		return "", false
	}
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n"), true
}

func tailMatchingFile(path, needle string, n int) ([]string, bool) {
	lines, ok := readTailLines(path)
	if !ok {
		return nil, false
	}
	return filterLines(strings.Join(lines, "\n"), needle, n), true
}
