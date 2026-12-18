package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/floatingskies/handyman/internal/sys"
	"github.com/floatingskies/handyman/internal/ui"
)

var version = "dev"

func main() {
	initFlag := flag.String("init", "", "init system override: systemd, openrc, runit, dinit, s6, sysvinit, launchd")
	showVersion := flag.Bool("version", false, "print version and exit")
	list := flag.Bool("list", false, "list services and exit")
	doctor := flag.Bool("doctor", false, "show detected distro, init system and tools")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "handyman %s — service manager TUI\n\nUsage: handyman [flags]\n\nFlags:\n", version)
		flag.PrintDefaults()
	}
	flag.Parse()

	if *initFlag != "" {
		if !sys.ValidInit(*initFlag) {
			fmt.Fprintf(os.Stderr, "handyman: unknown init %q (use systemd, openrc, runit, dinit, s6, sysvinit or launchd)\n", *initFlag)
			os.Exit(2)
		}
		sys.SetInitOverride(*initFlag)
	}
	if *showVersion {
		fmt.Printf("handyman %s\n", version)
		return
	}
	if *doctor {
		runDoctor()
		return
	}
	if *list {
		runList()
		return
	}

	program := tea.NewProgram(ui.New(), tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "handyman:", err)
		os.Exit(1)
	}
}

func runList() {
	units, warns := sys.ListServices()
	for _, w := range warns {
		fmt.Fprintln(os.Stderr, "warning:", w)
	}
	for _, s := range units {
		fmt.Printf("%-10s %-8s %s\n", s.State(), s.Scope, s.Name)
	}
}

func runDoctor() {
	d := sys.DetectDistro()
	init := sys.Init()
	fmt.Printf("handyman %s\n", version)
	fmt.Printf("distro: %s (%s)\n", d.Label(), d.ID)
	fmt.Printf("init: %s\n", init.Label())
	tool := sys.ElevationTool()
	if tool == "" {
		tool = "none"
	}
	fmt.Printf("elevation: %s\n", tool)
	fmt.Println("tools:")
	for _, name := range []string{
		"systemctl", "journalctl", "rc-service", "rc-status", "rc-update",
		"sv", "dinitctl", "s6-rc", "service", "update-rc.d", "chkconfig",
		"launchctl", "pkexec", "sudo", "doas", "run0",
	} {
		mark := "missing"
		if sys.Exists(name) {
			mark = "ok"
		}
		fmt.Printf("  %-12s %s\n", name, mark)
	}
	fmt.Println("supported init: systemd, openrc, runit, dinit, s6, sysvinit, launchd")
}
