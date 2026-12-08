package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
)

// version is set from the release tag at build time (release.yml: -ldflags "-X main.version=…"),
// and release.yml checks that the built binary reports the tag. It used to be a constant edited by
// hand, and it drifted: v0.31.2 and v0.31.3 reported 0.31.1, and v0.32.1 reports 0.32.0.
// A build without the flag (go build, go run) says "dev".
var version = "dev"

func main() {
	// kcp-dashboard --version — print the version and exit
	if len(os.Args) == 2 && (os.Args[1] == "--version" || os.Args[1] == "version") {
		fmt.Println(version)
		return
	}

	// kcp-dashboard serve [-port N] — start hook daemon (no TUI)
	if len(os.Args) >= 2 && os.Args[1] == "serve" {
		serveFlags := flag.NewFlagSet("serve", flag.ExitOnError)
		port := serveFlags.Int("port", hookPort, "Port to listen on")
		serveFlags.Parse(os.Args[2:])
		runServe(*port)
		return
	}

	days    := flag.Int("days", 30, "Days to include (1, 7, 30, 90, 365)")
	project := flag.String("project", "", "Filter by project name")
	flag.Parse()

	dbPath := filepath.Join(os.Getenv("HOME"), ".kcp", "usage.db")
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		fmt.Fprintln(os.Stderr, "No usage data found at", dbPath)
		fmt.Fprintln(os.Stderr, "Install kcp-commands v0.20.0+ and/or kcp-memory v0.20.0+ to populate usage.db.")
		os.Exit(1)
	}

	m := newModel(dbPath, *days, *project)
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
