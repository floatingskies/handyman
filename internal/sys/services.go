package sys

import (
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Service is a systemd unit as listed by systemctl.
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

type servicesResult struct {
	units []Service
	warn  string
}

// ListServices lists system and user services concurrently. Failed units are
// sorted first.
func ListServices() ([]Service, []string) {
	ch := make(chan servicesResult, 2)
	var wg sync.WaitGroup
	for _, scope := range []string{"system", "user"} {
		scope := scope
		wg.Add(1)
		go func() {
			defer wg.Done()
			units, warn := listScope(scope)
			ch <- servicesResult{units: units, warn: warn}
		}()
	}
	go func() {
		wg.Wait()
		close(ch)
	}()

	var all []Service
	var warns []string
	for res := range ch {
		all = append(all, res.units...)
		if res.warn != "" {
			warns = append(warns, res.warn)
		}
	}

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
	return all, warns
}

func listScope(scope string) ([]Service, string) {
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
	return units, ""
}

// ServiceLogs returns the last n journal lines for a unit.
func ServiceLogs(s Service, n int) (string, error) {
	args := []string{"-u", s.Name}
	if s.Scope == "user" {
		args = []string{"--user-unit", s.Name}
	}
	args = append(args, "-n", strconv.Itoa(n), "--no-pager", "--no-hostname", "-o", "short-iso")

	out, err := Run(10*time.Second, "journalctl", args...)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(out) == "" {
		return "(no journal entries for this unit)", nil
	}
	return out, nil
}

// ServiceActionCmd builds the start/stop/restart/enable/disable command.
func ServiceActionCmd(s Service, action string) (*exec.Cmd, error) {
	switch action {
	case "start", "stop", "restart", "enable", "disable", "reload":
	default:
		return nil, &exec.Error{Name: action, Err: exec.ErrNotFound}
	}
	if s.Scope == "user" {
		if !Exists("systemctl") {
			return nil, ErrNotFound
		}
		return exec.Command("systemctl", "--user", action, s.Name), nil
	}
	return Privileged("systemctl", action, s.Name)
}

// ServiceEnabled reports the raw enablement state of a unit.
func ServiceEnabled(s Service) (string, error) {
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
