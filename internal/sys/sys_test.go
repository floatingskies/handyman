package sys

import (
	"strings"
	"testing"
)

func TestParseOSRelease(t *testing.T) {
	d := parseOSRelease(`NAME="Arch Linux"
ID=arch
ID_LIKE="arch"
VERSION_ID="rolling"
PRETTY_NAME="Arch Linux"`)
	if d.ID != "arch" || d.Name != "Arch Linux" || d.Version != "rolling" || d.IDLike != "arch" {
		t.Fatalf("unexpected distro: %+v", d)
	}
	if d.Label() != "Arch Linux" {
		t.Fatalf("label = %q", d.Label())
	}
}

func TestValidInit(t *testing.T) {
	for _, name := range []string{"systemd", "openrc", "runit", "dinit", "s6", "sysvinit", "launchd", " OpenRC "} {
		if !ValidInit(name) {
			t.Errorf("expected valid init: %q", name)
		}
	}
	for _, name := range []string{"", "bogus", "systemd;rm"} {
		if ValidInit(name) {
			t.Errorf("expected invalid init: %q", name)
		}
	}
}

func TestValidServiceName(t *testing.T) {
	good := []string{"sshd", "sshd.service", "getty@tty1", "com.apple.foo", "foo_bar", "foo-bar", "foo:bar", `app-brave\x2dbrowser@autostart.service`}
	for _, name := range good {
		if !ValidServiceName(name) {
			t.Errorf("expected valid: %q", name)
		}
	}
	bad := []string{"", "-rf", "--help", "foo bar", "foo;rm -rf /", "foo/bar", "..", "foo..bar", "foo$(id)"}
	for _, name := range bad {
		if ValidServiceName(name) {
			t.Errorf("expected invalid: %q", name)
		}
	}
}

func TestParseSystemdUnits(t *testing.T) {
	out := "sshd.service loaded active running OpenSSH server\n" +
		"bad.service loaded failed failed Broken unit\n" +
		"short line\n"
	units := parseSystemdUnits(out, "system")
	if len(units) != 2 {
		t.Fatalf("got %d units", len(units))
	}
	if units[0].Name != "sshd.service" || units[0].State() != "running" || units[0].Description != "OpenSSH server" {
		t.Fatalf("unexpected unit: %+v", units[0])
	}
	if !units[1].Failed() {
		t.Fatalf("expected failed unit: %+v", units[1])
	}
}

func TestParseOpenRCStatus(t *testing.T) {
	out := `Runlevel: default
 sshd                                                          [  started  ]
 networking                                                    [  stopped  ]
 broken                                                        [  crashed  ]
Dynamic Runlevel: hotplugged
`
	units := parseOpenRCStatus(out)
	if len(units) != 3 {
		t.Fatalf("got %d units: %+v", len(units), units)
	}
	if units[0].Name != "sshd" || units[0].State() != "running" {
		t.Fatalf("unexpected sshd: %+v", units[0])
	}
	if units[1].State() != "inactive" {
		t.Fatalf("unexpected networking: %+v", units[1])
	}
	if !units[2].Failed() {
		t.Fatalf("unexpected broken: %+v", units[2])
	}
}

func TestParseRunitStatus(t *testing.T) {
	out := "run: /var/service/sshd: (pid 123) 5s; run: log: (pid 124) 5s\n" +
		"down: /var/service/ntpd: 10s\n" +
		"finish: /var/service/broken: 1s\n"
	units := parseRunitStatus(out)
	if len(units) != 3 {
		t.Fatalf("got %d units: %+v", len(units), units)
	}
	if units[0].Name != "sshd" || units[0].State() != "running" {
		t.Fatalf("unexpected sshd: %+v", units[0])
	}
	if units[1].Name != "ntpd" || units[1].State() != "inactive" {
		t.Fatalf("unexpected ntpd: %+v", units[1])
	}
	if !units[2].Failed() {
		t.Fatalf("unexpected broken: %+v", units[2])
	}
}

func TestParseDinitList(t *testing.T) {
	out := "[{+}] boot (pid: 1)\n[{+}] sshd (pid: 42)\n[{-}] ntpd\n"
	units := parseDinitList(out)
	if len(units) != 3 {
		t.Fatalf("got %d units: %+v", len(units), units)
	}
	if units[1].Name != "sshd" || units[1].State() != "running" {
		t.Fatalf("unexpected sshd: %+v", units[1])
	}
	if units[2].State() != "inactive" {
		t.Fatalf("unexpected ntpd: %+v", units[2])
	}
}

func TestParseSysVStatus(t *testing.T) {
	out := " [ + ]  ssh\n [ - ]  cron\n [ ? ]  mystery\n"
	units := parseSysVStatus(out)
	if len(units) != 3 {
		t.Fatalf("got %d units: %+v", len(units), units)
	}
	if units[0].Name != "ssh" || units[0].State() != "running" {
		t.Fatalf("unexpected ssh: %+v", units[0])
	}
	if units[1].State() != "inactive" {
		t.Fatalf("unexpected cron: %+v", units[1])
	}
	if units[2].State() != "unknown" {
		t.Fatalf("unexpected mystery: %+v", units[2])
	}
}

func TestParseLaunchdList(t *testing.T) {
	out := "PID\tStatus\tLabel\n123\t0\tcom.example.agent\n-\t0\tcom.example.idle\n-\t78\tcom.example.broken\n"
	units := parseLaunchdList(out)
	if len(units) != 3 {
		t.Fatalf("got %d units: %+v", len(units), units)
	}
	if units[0].Name != "com.example.agent" || units[0].State() != "running" {
		t.Fatalf("unexpected agent: %+v", units[0])
	}
	if units[1].State() != "inactive" {
		t.Fatalf("unexpected idle: %+v", units[1])
	}
	if !units[2].Failed() {
		t.Fatalf("unexpected broken: %+v", units[2])
	}
}

func TestSortServices(t *testing.T) {
	units := []Service{
		{Name: "b.service", Active: "active", Sub: "running"},
		{Name: "a.service", Active: "failed", Sub: "failed"},
		{Name: "c.service", Active: "inactive", Sub: "dead"},
	}
	sortServices(units)
	if units[0].Name != "a.service" || units[1].Name != "b.service" || units[2].Name != "c.service" {
		t.Fatalf("unexpected order: %+v", units)
	}
}

func TestFilterLines(t *testing.T) {
	out := "sshd started\ncron started\nsshd error\n"
	lines := filterLines(out, "sshd", 1)
	if len(lines) != 1 || !strings.Contains(lines[0], "error") {
		t.Fatalf("unexpected lines: %v", lines)
	}
}
