package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/erl/one-ssh/internal/config"
)

type formModel struct {
	inputs         []textinput.Model
	focusIndex     int
	forwardAgent   bool
	identitiesOnly bool
	editing        bool
	originalName   string
	width          int
}

const (
	fieldName = iota
	fieldHost
	fieldUser
	fieldPort
	fieldKey
	fieldCount
)

var fieldLabels = []string{
	"Name (Host alias)",
	"HostName (IP or domain)",
	"User",
	"Port",
	"IdentityFile (optional)",
}

func newFormModel(existing *config.Connection) formModel {
	inputs := make([]textinput.Model, fieldCount)
	for i := range inputs {
		inputs[i] = textinput.New()
		inputs[i].CharLimit = 256
		inputs[i].Width = 40
	}

	inputs[fieldName].Placeholder = "connection-alias"
	inputs[fieldHost].Placeholder = "example.com"
	inputs[fieldUser].Placeholder = "ssh-user"
	inputs[fieldPort].Placeholder = "22"
	inputs[fieldKey].Placeholder = "~/.ssh/id_rsa"

	f := formModel{inputs: inputs}

	if existing != nil {
		f.editing = true
		f.originalName = existing.Name
		f.inputs[fieldName].SetValue(existing.Name)
		f.inputs[fieldHost].SetValue(existing.HostName)
		f.inputs[fieldUser].SetValue(existing.User)
		if existing.Port != 0 {
			f.inputs[fieldPort].SetValue(strconv.Itoa(int(existing.Port)))
		}
		f.inputs[fieldKey].SetValue(config.CollapseTilde(existing.IdentityFile))
		f.forwardAgent = existing.ForwardAgent
		f.identitiesOnly = existing.IdentitiesOnly
		if f.editing {
			f.inputs[fieldName].Blur()
		}
	}

	f = f.setWidth(0)

	return f
}

func (f formModel) setWidth(width int) formModel {
	f.width = width

	maxLabelWidth := 0
	for _, label := range fieldLabels {
		w := len(label) + 1 // include trailing colon
		if w > maxLabelWidth {
			maxLabelWidth = w
		}
	}

	inputWidth := 40
	if width > 0 {
		// Leave room for label column, one spacer, and slight left padding.
		inputWidth = width - maxLabelWidth - 6
	}
	if inputWidth < 16 {
		inputWidth = 16
	}
	if inputWidth > 60 {
		inputWidth = 60
	}

	for i := range f.inputs {
		f.inputs[i].Width = inputWidth
	}

	return f
}

func (f formModel) focusFirst() tea.Cmd {
	f.focusIndex = 0
	return f.inputs[0].Focus()
}

func (f formModel) update(msg tea.Msg) (formModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "down":
			f.focusIndex = (f.focusIndex + 1) % (fieldCount + 2)
			return f, f.updateFocus()
		case "shift+tab", "up":
			f.focusIndex = (f.focusIndex - 1)
			if f.focusIndex < 0 {
				f.focusIndex = fieldCount + 1
			}
			return f, f.updateFocus()
		case " ":
			if f.focusIndex == fieldCount {
				f.forwardAgent = !f.forwardAgent
				return f, nil
			}
			if f.focusIndex == fieldCount+1 {
				f.identitiesOnly = !f.identitiesOnly
				return f, nil
			}
		}
	}

	if f.focusIndex < fieldCount {
		var cmd tea.Cmd
		f.inputs[f.focusIndex], cmd = f.inputs[f.focusIndex].Update(msg)
		return f, cmd
	}
	return f, nil
}

func (f formModel) updateFocus() tea.Cmd {
	cmds := make([]tea.Cmd, len(f.inputs))
	for i := range f.inputs {
		if i == f.focusIndex {
			cmds[i] = f.inputs[i].Focus()
		} else {
			f.inputs[i].Blur()
		}
	}
	return tea.Batch(cmds...)
}

func (f formModel) connection() (config.Connection, error) {
	name := strings.TrimSpace(f.inputs[fieldName].Value())
	host := strings.TrimSpace(f.inputs[fieldHost].Value())
	user := strings.TrimSpace(f.inputs[fieldUser].Value())
	portStr := strings.TrimSpace(f.inputs[fieldPort].Value())
	key := strings.TrimSpace(f.inputs[fieldKey].Value())

	if name == "" {
		return config.Connection{}, fmt.Errorf("connection name is required")
	}
	if host == "" {
		return config.Connection{}, fmt.Errorf("hostname is required")
	}

	var port uint16 = 22
	if portStr != "" {
		p, err := strconv.ParseUint(portStr, 10, 16)
		if err != nil {
			return config.Connection{}, fmt.Errorf("invalid port: %s", portStr)
		}
		port = uint16(p)
	}

	if key != "" {
		key = config.ExpandTilde(key)
	}

	return config.Connection{
		Name:           name,
		HostName:       host,
		User:           user,
		Port:           port,
		IdentityFile:   key,
		ForwardAgent:   f.forwardAgent,
		IdentitiesOnly: f.identitiesOnly,
	}, nil
}

func (f formModel) view() string {
	var b strings.Builder
	title := "Add connection"
	if f.editing {
		title = "Edit connection"
	}
	b.WriteString(titleStyle.Render(title))
	b.WriteString("\n\n")

	maxLabelWidth := 0
	for _, label := range fieldLabels {
		w := len(label) + 1 // include trailing colon
		if w > maxLabelWidth {
			maxLabelWidth = w
		}
	}

	for i, label := range fieldLabels {
		style := labelStyle
		input := f.inputs[i].View()
		if i == f.focusIndex {
			style = focusedLabelStyle
		}
		prefix := style.Render(fmt.Sprintf("%-*s", maxLabelWidth, label+":")) + " "
		if i == fieldName && f.editing {
			b.WriteString(prefix)
			b.WriteString(f.inputs[i].Value())
			b.WriteString("\n")
			continue
		}
		b.WriteString(prefix)
		b.WriteString(input)
		b.WriteString("\n")
	}

	toggles := []struct {
		label string
		on    bool
		idx   int
	}{
		{"ForwardAgent", f.forwardAgent, fieldCount},
		{"IdentitiesOnly", f.identitiesOnly, fieldCount + 1},
	}

	for _, t := range toggles {
		style := labelStyle
		if f.focusIndex == t.idx {
			style = focusedLabelStyle
		}
		check := "[ ]"
		if t.on {
			check = "[x]"
		}
		b.WriteString(style.Render(fmt.Sprintf("  %s %s", check, t.label)))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(helpStyle.Render("tab next · space toggle · ctrl+s save · esc cancel"))
	return b.String()
}

var (
	labelStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	focusedLabelStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86"))
)
