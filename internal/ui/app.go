package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/erl/one-ssh/internal/config"
	"github.com/erl/one-ssh/internal/keys"
)

type screen int

const (
	screenMenu screen = iota
	screenForm
	screenKeyDoctor
	screenAgentKeys
	screenConfirmDelete
	screenFlash
)

type connItem struct {
	conn config.Connection
}

func (i connItem) Title() string       { return i.conn.Name }
func (i connItem) Description() string { return describeConn(i.conn) }
func (i connItem) FilterValue() string { return i.conn.Name }

type Model = model

func (m model) ConnectHost() string {
	return m.connectHost
}

type model struct {
	screen         screen
	list           list.Model
	form           formModel
	keyDoctor      textinput.Model
	agentKeyInput  textinput.Model
	agentKeys      string
	confirmName    string
	flash          string
	flashErr       bool
	connectHost    string
	width          int
	height         int
	quitting       bool
}

type flashMsg struct {
	text string
	err  bool
}

type keyDoctorDoneMsg struct {
	result *keys.DoctorResult
	err    error
}

type agentKeysDoneMsg struct {
	text string
	err  error
}

type agentAddDoneMsg struct {
	text string
	err  error
}

type menuKeyMap struct {
	Up, Down, Enter, Quit key.Binding
	Add, Edit, Delete     key.Binding
	Doctor                key.Binding
	Agent                 key.Binding
	Help                  key.Binding
}

var menuKeys = menuKeyMap{
	Up:     key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
	Down:   key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
	Enter:  key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "connect")),
	Add:    key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "add")),
	Edit:   key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "edit")),
	Delete: key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "delete")),
	Doctor: key.NewBinding(key.WithKeys("k"), key.WithHelp("k", "key doctor")),
	Agent:  key.NewBinding(key.WithKeys("l"), key.WithHelp("l", "agent keys")),
	Quit:   key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	Help:   key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
}

func New() Model {
	delegate := list.NewDefaultDelegate()
	delegate.ShowDescription = true

	l := list.New([]list.Item{}, delegate, 0, 0)
	l.Title = "SSH Connections"
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.Styles.Title = titleStyle
	l.DisableQuitKeybindings()

	ki := textinput.New()
	ki.Placeholder = "~/.ssh/my-key.pem"
	ki.CharLimit = 512
	ki.Width = 50
	ki.Prompt = "Key: "

	ai := textinput.New()
	ai.Placeholder = "~/.ssh/your-git-key"
	ai.CharLimit = 512
	ai.Width = 50
	ai.Prompt = "Add key: "

	m := model{
		screen:        screenMenu,
		list:          l,
		form:          newFormModel(nil),
		keyDoctor:     ki,
		agentKeyInput: ai,
	}
	m.refreshList(nil)
	return m
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.list.SetWidth(msg.Width - 4)
		m.list.SetHeight(msg.Height - 6)
		m.form = m.form.setWidth(msg.Width)
		return m, nil

	case tea.KeyMsg:
		switch m.screen {
		case screenMenu:
			return m.updateMenu(msg)
		case screenForm:
			return m.updateForm(msg)
		case screenKeyDoctor:
			return m.updateKeyDoctor(msg)
		case screenAgentKeys:
			return m.updateAgentKeys(msg)
		case screenConfirmDelete:
			return m.updateConfirmDelete(msg)
		case screenFlash:
			return m.updateFlash(msg)
		}

	case flashMsg:
		m.screen = screenFlash
		m.flash = msg.text
		m.flashErr = msg.err
		return m, nil

	case keyDoctorDoneMsg:
		if msg.err != nil {
			return m, func() tea.Msg { return flashMsg{text: msg.err.Error(), err: true} }
		}
		text := fmt.Sprintf("%s\n  → %s", msg.result.Message, msg.result.Path)
		return m, func() tea.Msg { return flashMsg{text: text, err: false} }

	case agentKeysDoneMsg:
		if msg.err != nil {
			return m, func() tea.Msg { return flashMsg{text: msg.err.Error(), err: true} }
		}
		m.agentKeys = msg.text
		return m, nil

	case agentAddDoneMsg:
		if msg.err != nil {
			return m, func() tea.Msg { return flashMsg{text: msg.err.Error(), err: true} }
		}
		m.agentKeyInput.SetValue("")
		m.agentKeys = msg.text
		return m, refreshAgentKeys()

	case saveDoneMsg:
		if msg.err != nil {
			return m, func() tea.Msg { return flashMsg{text: msg.err.Error(), err: true} }
		}
		m.refreshList(nil)
		m.screen = screenMenu
		return m, func() tea.Msg {
			return flashMsg{text: "Connection saved to ~/.ssh/config", err: false}
		}

	case deleteDoneMsg:
		if msg.err != nil {
			return m, func() tea.Msg { return flashMsg{text: msg.err.Error(), err: true} }
		}
		m.refreshList(nil)
		m.screen = screenMenu
		return m, func() tea.Msg {
			return flashMsg{text: "Connection removed", err: false}
		}
	}

	var cmd tea.Cmd
	switch m.screen {
	case screenForm:
		m.form, cmd = m.form.update(msg)
	case screenKeyDoctor:
		m.keyDoctor, cmd = m.keyDoctor.Update(msg)
	case screenAgentKeys:
		m.agentKeyInput, cmd = m.agentKeyInput.Update(msg)
	default:
		var listCmd tea.Cmd
		m.list, listCmd = m.list.Update(msg)
		cmd = listCmd
	}
	return m, cmd
}

func (m model) updateMenu(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, menuKeys.Quit):
		m.quitting = true
		return m, tea.Quit

	case key.Matches(msg, menuKeys.Add):
		m.form = newFormModel(nil)
		m.form = m.form.setWidth(m.width)
		m.screen = screenForm
		return m, m.form.focusFirst()

	case key.Matches(msg, menuKeys.Edit):
		if item, ok := m.list.SelectedItem().(connItem); ok {
			c := item.conn
			m.form = newFormModel(&c)
			m.form = m.form.setWidth(m.width)
			m.screen = screenForm
			return m, m.form.focusFirst()
		}

	case key.Matches(msg, menuKeys.Delete):
		if item, ok := m.list.SelectedItem().(connItem); ok {
			m.confirmName = item.conn.Name
			m.screen = screenConfirmDelete
		}

	case key.Matches(msg, menuKeys.Doctor):
		m.keyDoctor.SetValue("")
		m.screen = screenKeyDoctor
		return m, m.keyDoctor.Focus()

	case key.Matches(msg, menuKeys.Agent):
		m.agentKeyInput.SetValue("")
		m.screen = screenAgentKeys
		return m, tea.Batch(m.agentKeyInput.Focus(), refreshAgentKeys())

	case key.Matches(msg, menuKeys.Enter):
		if item, ok := m.list.SelectedItem().(connItem); ok {
			m.connectHost = item.conn.Name
			m.quitting = true
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m model) updateForm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "esc" {
		m.screen = screenMenu
		return m, nil
	}
	if msg.String() == "ctrl+s" {
		conn, err := m.form.connection()
		if err != nil {
			return m, func() tea.Msg { return flashMsg{text: err.Error(), err: true} }
		}
		return m, saveConnection(conn, m.form.originalName)
	}
	updated, cmd := m.form.update(msg)
	m.form = updated
	return m, cmd
}

func (m model) updateKeyDoctor(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.screen = screenMenu
		return m, nil
	case "enter":
		path := strings.TrimSpace(m.keyDoctor.Value())
		if path == "" {
			return m, func() tea.Msg { return flashMsg{text: "Enter a key file path", err: true} }
		}
		return m, runKeyDoctor(path)
	}
	var cmd tea.Cmd
	m.keyDoctor, cmd = m.keyDoctor.Update(msg)
	return m, cmd
}

func (m model) updateAgentKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.screen = screenMenu
		return m, nil
	case "r":
		return m, refreshAgentKeys()
	case "enter":
		path := strings.TrimSpace(m.agentKeyInput.Value())
		if path == "" {
			return m, refreshAgentKeys()
		}
		return m, addAgentKey(path)
	}
	var cmd tea.Cmd
	m.agentKeyInput, cmd = m.agentKeyInput.Update(msg)
	return m, cmd
}

func (m model) updateConfirmDelete(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y":
		name := m.confirmName
		m.screen = screenMenu
		return m, deleteConnection(name)
	case "n", "esc", "q":
		m.screen = screenMenu
	}
	return m, nil
}

func (m model) updateFlash(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	m.screen = screenMenu
	return m, nil
}

func (m *model) refreshList(err error) {
	items := []list.Item{}
	if err == nil {
		conns, listErr := config.ListConnections()
		if listErr == nil {
			for _, c := range conns {
				items = append(items, connItem{conn: c})
			}
		}
	}
	m.list.SetItems(items)
}

func (m model) View() string {
	if m.quitting && m.connectHost == "" {
		return ""
	}

	var b strings.Builder

	switch m.screen {
	case screenMenu:
		b.WriteString(titleStyle.Render("one-ssh"))
		b.WriteString("\n")
		b.WriteString(subtleStyle.Render("Manage ~/.ssh/config — minimal typing, arrow keys + Enter"))
		b.WriteString("\n\n")
		b.WriteString(m.list.View())
		b.WriteString("\n")
		b.WriteString(helpStyle.Render("enter connect · a add · e edit · d delete · k key doctor · l agent keys · / filter · q quit"))

	case screenForm:
		b.WriteString(m.form.view())

	case screenKeyDoctor:
		b.WriteString(titleStyle.Render("Key Doctor"))
		b.WriteString("\n\n")
		b.WriteString(subtleStyle.Render("Fix permissions, line endings, convert .ppk, validate with ssh-keygen"))
		b.WriteString("\n\n")
		b.WriteString(m.keyDoctor.View())
		b.WriteString("\n\n")
		b.WriteString(helpStyle.Render("enter run · esc back"))

	case screenAgentKeys:
		b.WriteString(titleStyle.Render("SSH Agent Keys"))
		b.WriteString("\n\n")
		b.WriteString(subtleStyle.Render("View loaded keys and add a key to your local SSH agent"))
		b.WriteString("\n\n")
		b.WriteString(labelStyle.Render("Loaded keys:"))
		b.WriteString("\n")
		if strings.TrimSpace(m.agentKeys) == "" {
			b.WriteString(subtleStyle.Render("(loading...)"))
		} else {
			b.WriteString(m.agentKeys)
		}
		b.WriteString("\n\n")
		b.WriteString(m.agentKeyInput.View())
		b.WriteString("\n\n")
		b.WriteString(helpStyle.Render("enter add/refresh · r refresh · esc back"))

	case screenConfirmDelete:
		b.WriteString(titleStyle.Render("Delete connection?"))
		b.WriteString("\n\n")
		b.WriteString(fmt.Sprintf("Remove %q from ~/.ssh/config?\n\n", m.confirmName))
		b.WriteString(helpStyle.Render("y confirm · n cancel"))

	case screenFlash:
		style := okStyle
		if m.flashErr {
			style = errStyle
		}
		b.WriteString(titleStyle.Render("one-ssh"))
		b.WriteString("\n\n")
		b.WriteString(style.Render(m.flash))
		b.WriteString("\n\n")
		b.WriteString(helpStyle.Render("any key to continue"))
	}

	return b.String()
}

func describeConn(c config.Connection) string {
	addr := c.HostName
	if c.User != "" {
		addr = c.User + "@" + c.HostName
	}
	parts := []string{addr}
	if c.Port != 0 && c.Port != 22 {
		parts = append(parts, fmt.Sprintf("port %d", c.Port))
	}
	if c.IdentityFile != "" {
		parts = append(parts, config.CollapseTilde(c.IdentityFile))
	}
	flags := []string{}
	if c.ForwardAgent {
		flags = append(flags, "agent")
	}
	if c.IdentitiesOnly {
		flags = append(flags, "identities-only")
	}
	desc := strings.Join(parts, " · ")
	if len(flags) > 0 {
		desc += " [" + strings.Join(flags, ", ") + "]"
	}
	return desc
}

type saveDoneMsg struct{ err error }
type deleteDoneMsg struct{ err error }

func saveConnection(conn config.Connection, replaceName string) tea.Cmd {
	return func() tea.Msg {
		return saveDoneMsg{err: config.SaveConnection(conn, replaceName)}
	}
}

func deleteConnection(name string) tea.Cmd {
	return func() tea.Msg {
		return deleteDoneMsg{err: config.DeleteConnection(name)}
	}
}

func runKeyDoctor(path string) tea.Cmd {
	return func() tea.Msg {
		result, err := keys.Doctor(path)
		return keyDoctorDoneMsg{result: result, err: err}
	}
}

func refreshAgentKeys() tea.Cmd {
	return func() tea.Msg {
		text, err := keys.ListAgentKeys()
		return agentKeysDoneMsg{text: text, err: err}
	}
}

func addAgentKey(path string) tea.Cmd {
	return func() tea.Msg {
		text, err := keys.AddToAgent(path)
		return agentAddDoneMsg{text: text, err: err}
	}
}

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86"))
	subtleStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	helpStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	okStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	errStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
)
