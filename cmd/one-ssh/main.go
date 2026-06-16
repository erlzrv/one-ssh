package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/erl/one-ssh/internal/config"
	"github.com/erl/one-ssh/internal/keys"
	"github.com/erl/one-ssh/internal/sshconnect"
	"github.com/erl/one-ssh/internal/ui"
)

func main() {
	if len(os.Args) > 1 {
		if err := runCLI(os.Args[1:]); err != nil {
			fmt.Fprintf(os.Stderr, "one-ssh: %v\n", err)
			os.Exit(1)
		}
		return
	}
	runTUI()
}

func runCLI(args []string) error {
	switch args[0] {
	case "connect":
		if len(args) < 2 {
			return fmt.Errorf("usage: one-ssh connect <name>")
		}
		return sshconnect.Connect(args[1])

	case "doctor":
		if len(args) < 2 {
			return fmt.Errorf("usage: one-ssh doctor <key-path>")
		}
		result, err := keys.Doctor(args[1])
		if err != nil {
			return err
		}
		fmt.Println(result.Message)
		fmt.Println(result.Path)
		return nil

	case "list":
		conns, err := config.ListConnections()
		if err != nil {
			return err
		}
		for _, c := range conns {
			fmt.Println(c.Name)
		}
		return nil

	case "help", "-h", "--help":
		printHelp()
		return nil

	default:
		return fmt.Errorf("unknown command %q (try: one-ssh help)", args[0])
	}
}

func printHelp() {
	fmt.Println(`one-ssh — lightweight SSH config manager

Usage:
  one-ssh                 Interactive TUI (default)
  one-ssh connect <name>  SSH to a saved host
  one-ssh doctor <path>   Fix key permissions, line endings, .ppk
  one-ssh list            List saved connection names
  one-ssh help            Show this help

Install:
  go install ./cmd/one-ssh`)
}

func runTUI() {
	m := ui.New()
	p := tea.NewProgram(m, tea.WithAltScreen())
	finalModel, err := p.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "one-ssh: %v\n", err)
		os.Exit(1)
	}

	if fm, ok := finalModel.(ui.Model); ok && fm.ConnectHost() != "" {
		if err := sshconnect.Connect(fm.ConnectHost()); err != nil {
			fmt.Fprintf(os.Stderr, "one-ssh: %v\n", err)
			os.Exit(1)
		}
	}
}
