package sys

import (
	"os"
	"runtime"
	"strings"
)

// Distro describes the running Linux distribution from /etc/os-release.
type Distro struct {
	ID      string
	Name    string
	Version string
	IDLike  string
}

// Label returns a short human-readable distro name.
func (d Distro) Label() string {
	if d.Name != "" {
		return d.Name
	}
	if d.ID != "" {
		return d.ID
	}
	return "unknown"
}

// DetectDistro reads /etc/os-release.
func DetectDistro() Distro {
	return DetectDistroFrom("/etc/os-release")
}

// DetectDistroFrom parses an os-release file. Missing files return an empty
// Distro instead of an error so the app still starts.
func DetectDistroFrom(path string) Distro {
	data, err := os.ReadFile(path)
	if err != nil {
		return Distro{}
	}
	return parseOSRelease(string(data))
}

func parseOSRelease(text string) Distro {
	values := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
			value = value[1 : len(value)-1]
		}
		values[key] = value
	}
	return Distro{
		ID:      strings.ToLower(values["ID"]),
		Name:    values["NAME"],
		Version: values["VERSION_ID"],
		IDLike:  strings.ToLower(values["ID_LIKE"]),
	}
}

// InitSystem identifies the service manager on the machine.
type InitSystem string

// Supported init systems.
const (
	InitSystemd InitSystem = "systemd"
	InitOpenRC  InitSystem = "openrc"
	InitRunit   InitSystem = "runit"
	InitDinit   InitSystem = "dinit"
	InitS6      InitSystem = "s6"
	InitSysV    InitSystem = "sysvinit"
	InitLaunchd InitSystem = "launchd"
	InitUnknown InitSystem = "unknown"
)

// Label returns a display name for the init system.
func (i InitSystem) Label() string {
	switch i {
	case InitSystemd:
		return "systemd"
	case InitOpenRC:
		return "OpenRC"
	case InitRunit:
		return "runit"
	case InitDinit:
		return "dinit"
	case InitS6:
		return "s6-rc"
	case InitSysV:
		return "SysVinit"
	case InitLaunchd:
		return "launchd"
	default:
		return "unknown init"
	}
}

var initOverride string

// ValidInit reports whether name is a supported init backend.
func ValidInit(name string) bool {
	switch InitSystem(strings.ToLower(strings.TrimSpace(name))) {
	case InitSystemd, InitOpenRC, InitRunit, InitDinit, InitS6, InitSysV, InitLaunchd:
		return true
	}
	return false
}

// SetInitOverride forces an init backend. An empty value restores detection.
func SetInitOverride(name string) {
	initOverride = strings.ToLower(strings.TrimSpace(name))
}

// Init returns the active init backend, honoring an override.
func Init() InitSystem {
	if initOverride != "" {
		return InitSystem(initOverride)
	}
	return DetectInit()
}

// DetectInit inspects the system for the init system in use.
func DetectInit() InitSystem {
	if runtime.GOOS == "darwin" {
		return InitLaunchd
	}
	if fileExists("/run/systemd/system") && Exists("systemctl") {
		return InitSystemd
	}
	if Exists("rc-service") || fileExists("/sbin/openrc") || fileExists("/run/openrc") {
		return InitOpenRC
	}
	if Exists("dinitctl") || fileExists("/run/dinit") {
		return InitDinit
	}
	if Exists("s6-rc") || fileExists("/run/s6-rc") {
		return InitS6
	}
	if Exists("sv") && (fileExists("/run/runit") || fileExists("/etc/runit") || fileExists("/var/service")) {
		return InitRunit
	}
	if Exists("launchctl") {
		return InitLaunchd
	}
	if Exists("service") || fileExists("/etc/init.d") {
		return InitSysV
	}
	return InitUnknown
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
