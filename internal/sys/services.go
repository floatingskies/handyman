package sys

import (
	"fmt"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Service is a service unit as listed by the active init system.
type Service struct {
	Name        string
	Load        string
	Active      string
	Sub         string
	Description string
	Scope       string // "system" or "user"
}

// Failed reports whether the unit is in a failed state.
func (s Service) Failed() bool {
	return strings.EqualFold(s.Active, "failed") || strings.EqualFold(s.Sub, "failed")
}

// State returns a short state label used by the UI.
func (s Service) State() string {
	switch {
	case s.Failed():
		return "failed"
	case s.Sub == "running":
		return "running"
	case s.Active == "active":
		return "active"
	case s.Active == "":
		return "unknown"
	default:
		return s.Active
	}
}

// ShortName is the unit name without the .service suffix.
func (s Service) ShortName() string {
	return strings.TrimSuffix(s.Name, ".service")
}

// Key identifies a unit together with its scope.
func (s Service) Key() string {
	return s.Scope + "/" + s.Name
}

var serviceNameRe = regexp.MustCompile(`^[A-Za-z0-9@._:+\\][A-Za-z0-9@._:+\\-]*$`)

// ValidServiceName rejects names that could be parsed as options or shell
// metacharacters before they reach a privileged command.
func ValidServiceName(name string) bool {
	if name == "" || len(name) > 200 || strings.Contains(name, "..") {
		return false
	}
	return serviceNameRe.MatchString(name)
}

type servicesResult struct {
	units []Service
	warn  string
}

// ListServices lists services from the active init system. Failed units are
// sorted first.
func ListServices() ([]Service, []string) {
	init := Init()
	var all []Service
	var warns []string
	if init == InitSystemd {
		all, warns = listSystemd()
	} else {
		units, warn := listBackend(init)
		all = units
		if warn != "" {
			warns = append(warns, warn)
		}
	}
	sortServices(all)
	return all, warns
}

func sortServices(all []Service) {
	sort.SliceStable(all, func(i, j int) bool {
		a, b := all[i], all[j]
		if a.Failed() != b.Failed() {
			return a.Failed()
		}
		ar, br := a.State() == "running", b.State() == "running"
		if ar != br {
			return ar
		}
		aa, ba := a.Active == "active", b.Active == "active"
		if aa != ba {
			return aa
		}
		return strings.ToLower(a.ShortName()) < strings.ToLower(b.ShortName())
	})
}

func listSystemd() ([]Service, []string) {
	ch := make(chan servicesResult, 2)
	go func() {
		units, warn := listSystemdScope("system")
		ch <- servicesResult{units: units, warn: warn}
	}()
	go func() {
		units, warn := listSystemdScope("user")
		ch <- servicesResult{units: units, warn: warn}
	}()

	var all []Service
	var warns []string
	for i := 0; i < 2; i++ {
		res := <-ch
		all = append(all, res.units...)
		if res.warn != "" {
			warns = append(warns, res.warn)
		}
	}
	return all, warns
}

func listSystemdScope(scope string) ([]Service, string) {
	args := []string{"list-units", "--type=service", "--all", "--no-pager", "--plain", "--no-legend"}
	if scope == "user" {
		args = append([]string{"--user"}, args...)
	}
	out, err := Run(8*time.Second, "systemctl", args...)
	if err != nil {
		if scope == "user" {
			return nil, "user systemd is not available in this session"
		}
		return nil, err.Error()
	}
	return parseSystemdUnits(out, scope), ""
}

func parseSystemdUnits(out, scope string) []Service {
	units := make([]Service, 0, 128)
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		units = append(units, Service{
			Name:        fields[0],
			Load:        fields[1],
			Active:      fields[2],
			Sub:         fields[3],
			Description: strings.Join(fields[4:], " "),
			Scope:       scope,
		})
	}
	return units
}

// ServiceLogs returns the last n log lines for a service.
func ServiceLogs(s Service, n int) (string, error) {
	if !ValidServiceName(s.Name) {
		return "", fmt.Errorf("invalid service name %q", s.Name)
	}
	if n <= 0 {
		n = 50
	}
	init := Init()
	if init == InitSystemd {
		return systemdLogs(s, n)
	}
	return backendLogs(init, s, n)
}

func systemdLogs(s Service, n int) (string, error) {
	args := []string{"-u", s.Name}
	if s.Scope == "user" {
		args = []string{"--user-unit", s.Name}
	}
	args = append(args, "-n", fmt.Sprint(n), "--no-pager", "--no-hostname", "-o", "short-iso")

	out, err := Run(10*time.Second, "journalctl", args...)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(out) == "" {
		return "(no journal entries for this unit)", nil
	}
	return out, nil
}

// ServiceActionCmd builds the start/stop/restart/enable/disable/reload command.
func ServiceActionCmd(s Service, action string) (*exec.Cmd, error) {
	switch action {
	case "start", "stop", "restart", "enable", "disable", "reload":
	default:
		return nil, fmt.Errorf("unsupported action %q", action)
	}
	if !ValidServiceName(s.Name) {
		return nil, fmt.Errorf("invalid service name %q", s.Name)
	}
	init := Init()
	if init == InitSystemd {
		return systemdActionCmd(s, action)
	}
	return backendActionCmd(init, s, action)
}

func systemdActionCmd(s Service, action string) (*exec.Cmd, error) {
	if s.Scope == "user" {
		if !Exists("systemctl") {
			return nil, ErrNotFound
		}
		return exec.Command("systemctl", "--user", action, s.Name), nil
	}
	return Privileged("systemctl", action, s.Name)
}

// ServiceEnabled reports the raw enablement state of a service.
func ServiceEnabled(s Service) (string, error) {
	if !ValidServiceName(s.Name) {
		return "", fmt.Errorf("invalid service name %q", s.Name)
	}
	init := Init()
	if init == InitSystemd {
		return systemdEnabled(s)
	}
	return backendEnabled(init, s)
}

func systemdEnabled(s Service) (string, error) {
	args := []string{"is-enabled", s.Name}
	if s.Scope == "user" {
		args = append([]string{"--user"}, args...)
	}
	out, _ := Run(6*time.Second, "systemctl", args...)
	state := strings.TrimSpace(out)
	if state == "" {
		state = "disabled"
	}
	return state, nil
}
