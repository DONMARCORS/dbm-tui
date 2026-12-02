package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/DONMARCORS/dbm-tui/internal/adapter"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

import "github.com/DONMARCORS/dbm-tui/internal/i18n"

type formAction int

const (
	formNone formAction = iota
	formCancel
	formSave
	formTest
	formAdvanced
)

type formEntry struct {
	key    string
	label  string
	input  textinput.Model
	button bool
}

type connectionForm struct {
	editing  bool
	base     adapter.Config
	entries  []formEntry
	cursor   int
	feedback string
	errMsg   string
}

var connectionKinds = []string{i18n.T("postgres"), "mysql", "mariadb", "sqlite"}

func newConnectionForm(cfg adapter.Config, editing bool) *connectionForm {
	f := &connectionForm{editing: editing, base: cfg}
	f.entries = []formEntry{
		{key: "name", label: i18n.T("Name"), input: newFormInput(cfg.Name, i18n.T("my-connection"), false)},
		{key: "type", label: "Tipo", input: newFormInput(cfg.Type, i18n.T("postgres"), false)},
		{key: "host", label: i18n.T("Host"), input: newFormInput(cfg.Host, i18n.T("localhost"), false)},
		{key: "port", label: i18n.T("Port"), input: newFormInput(formatPort(cfg.Port), "5432", false)},
		{key: "database", label: i18n.T("Database"), input: newFormInput(cfg.Database, i18n.T("postgres"), false)},
		{key: "user", label: i18n.T("User"), input: newFormInput(cfg.User, i18n.T("postgres"), false)},
		{key: "password", label: i18n.T("Password"), input: newFormInput(cfg.Password, "${DB_PASSWORD}", true)},
		{key: "path", label: "File .db", input: newFormInput(cfg.Path, "./datos.db", false)},
		{key: "sslmode", label: i18n.T("SSL mode"), input: newFormInput(cfg.Options["sslmode"], "disable", false)},
		{key: "dsn", label: "DSN (advanced)", input: newFormInput(cfg.Options["dsn"], "postgres://...", false)},
		{key: "save", label: i18n.T("Save"), button: true},
		{key: "test", label: i18n.T("Test"), button: true},
		{key: "advanced", label: i18n.T("Advanced"), button: true},
		{key: "cancel", label: i18n.T("Cancel"), button: true},
	}
	if f.entries[1].input.Value() == "" {
		f.entries[1].input.SetValue(i18n.T("postgres"))
	}
	f.focusCurrent()
	return f
}

func newFormInput(value, placeholder string, masked bool) textinput.Model {
	input := textinput.New()
	input.SetValue(value)
	input.Placeholder = placeholder
	input.CharLimit = 256
	input.Width = 38
	if masked {
		input.EchoMode = textinput.EchoPassword
		input.EchoCharacter = '•'
	}
	return input
}

func formatPort(port int) string {
	if port == 0 {
		return ""
	}
	return strconv.Itoa(port)
}

func (f *connectionForm) kind() string {
	return f.entries[1].input.Value()
}

func (f *connectionForm) isNetwork() bool {
	switch f.kind() {
	case i18n.T("postgres"), "mysql", "mariadb":
		return true
	default:
		return false
	}
}

func (f *connectionForm) visible() []int {
	var out []int
	for i, entry := range f.entries {
		switch entry.key {
		case "host", "port", "database", "user", "password", "dsn":
			if !f.isNetwork() {
				continue
			}
		case "path":
			if f.kind() != "sqlite" {
				continue
			}
		case "sslmode":
			if f.kind() != i18n.T("postgres") {
				continue
			}
		}
		out = append(out, i)
	}
	return out
}

func (f *connectionForm) focusCurrent() {
	visible := f.visible()
	if f.cursor >= len(visible) {
		f.cursor = len(visible) - 1
	}
	if f.cursor < 0 {
		f.cursor = 0
	}
	for i := range f.entries {
		if f.entries[i].button || f.entries[i].input.Focused() {
			f.entries[i].input.Blur()
		}
	}
	if f.cursor < len(visible) {
		entry := &f.entries[visible[f.cursor]]
		if !entry.button {
			entry.input.Focus()
		}
	}
}

func (f *connectionForm) move(delta int) {
	visible := f.visible()
	f.cursor = (f.cursor + delta + len(visible)) % len(visible)
	f.focusCurrent()
}

func (f *connectionForm) cycleKind(delta int) {
	current := f.kind()
	idx := 0
	for i, kind := range connectionKinds {
		if kind == current {
			idx = i
			break
		}
	}
	idx = (idx + delta + len(connectionKinds)) % len(connectionKinds)
	f.entries[1].input.SetValue(connectionKinds[idx])
	f.feedback = ""
	f.focusCurrent()
}

func (f *connectionForm) Update(msg tea.KeyMsg) (tea.Cmd, formAction) {
	f.errMsg = ""
	switch msg.String() {
	case "esc":
		return nil, formCancel
	case "tab":
		f.move(1)
		return nil, formNone
	case "shift+tab":
		f.move(-1)
		return nil, formNone
	case "enter":
		visible := f.visible()
		entry := &f.entries[visible[f.cursor]]
		switch entry.key {
		case "save":
			return nil, formSave
		case "test":
			return nil, formTest
		case "advanced":
			return nil, formAdvanced
		case "cancel":
			return nil, formCancel
		default:
			f.move(1)
			return nil, formNone
		}
	}

	visible := f.visible()
	entry := &f.entries[visible[f.cursor]]
	if entry.key == "type" && (msg.String() == "left" || msg.String() == "right") {
		delta := 1
		if msg.String() == "left" {
			delta = -1
		}
		f.cycleKind(delta)
		return nil, formNone
	}
	if entry.button || key.Matches(msg, keys.Execute) {
		return nil, formNone
	}

	var cmd tea.Cmd
	entry.input, cmd = entry.input.Update(msg)
	f.feedback = ""
	return cmd, formNone
}

func (f *connectionForm) config() (adapter.Config, error) {
	value := func(key string) string {
		for _, entry := range f.entries {
			if entry.key == key {
				return strings.TrimSpace(entry.input.Value())
			}
		}
		return ""
	}

	cfg := f.base
	cfg.Name = value("name")
	cfg.Type = value("type")
	cfg.Host = value("host")
	cfg.Database = value("database")
	cfg.User = value("user")
	cfg.Password = value("password")
	cfg.Path = value("path")
	if cfg.Name == "" {
		return cfg, fmt.Errorf("%s", i18n.T("name is required"))
	}
	validType := false
	for _, kind := range connectionKinds {
		if cfg.Type == kind {
			validType = true
		}
	}
	if !validType {
		return cfg, fmt.Errorf("tipo invalid: %s", cfg.Type)
	}
	if port := value("port"); port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return cfg, fmt.Errorf("%s", fmt.Sprintf(i18n.T("invalid port: %s"), port))
		}
		cfg.Port = n
	}
	if cfg.Type == "sqlite" && cfg.Path == "" {
		return cfg, fmt.Errorf("%s", i18n.T("SQLite requires a file path"))
	}
	if f.isNetwork() && cfg.Host == "" {
		return cfg, fmt.Errorf("%s", i18n.T("host is required"))
	}

	options := make(map[string]string)
	if ssl := value("sslmode"); ssl != "" {
		options["sslmode"] = ssl
	}
	if dsn := value("dsn"); dsn != "" {
		options["dsn"] = dsn
	}
	if len(options) > 0 {
		cfg.Options = options
	}
	return cfg, nil
}

// applyConfig copies an advanced-edited config back into the basic form,
// including fields that are not displayed there (SSH, Advanced).
func (f *connectionForm) applyConfig(cfg adapter.Config) {
	f.base = cfg
	set := func(key, value string) {
		for i := range f.entries {
			if f.entries[i].key == key {
				f.entries[i].input.SetValue(value)
			}
		}
	}
	set("name", cfg.Name)
	set("type", cfg.Type)
	set("host", cfg.Host)
	set("port", formatPort(cfg.Port))
	set("database", cfg.Database)
	set("user", cfg.User)
	set("password", cfg.Password)
	set("path", cfg.Path)
	set("sslmode", cfg.Options["sslmode"])
	set("dsn", cfg.Options["dsn"])
	f.feedback = i18n.T("Advanced options applied")
	f.focusCurrent()
}

func (f *connectionForm) setFeedback(message string) {
	f.feedback = message
}

func (f *connectionForm) setError(err error) {
	f.errMsg = err.Error()
}

func (f *connectionForm) View(w, h int) string {
	title := i18n.T("NEW CONNECTION")
	if f.editing {
		title = i18n.T("EDIT CONNECTION")
	}
	lines := []string{accentStyle.Render(title), "", mutedStyle.Render(i18n.T(" Tab fields · ←/→ type · Enter button · Esc cancel")), ""}

	visible := f.visible()
	for pos, index := range visible {
		entry := &f.entries[index]
		line := "  " + mutedStyle.Render(padRight(entry.label, 16))
		if entry.button {
			button := fmt.Sprintf("[ %s ]", entry.label)
			if pos == f.cursor {
				line += selectedStyle.Render(button)
			} else {
				line += button
			}
		} else if entry.key == "type" {
			value := lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Render(entry.input.Value())
			if pos == f.cursor {
				line += selectedStyle.Render("◀ " + value + " ▶")
			} else {
				line += "  " + value
			}
		} else {
			line += entry.input.View()
		}
		lines = append(lines, line)
	}

	lines = append(lines, "")
	switch {
	case f.errMsg != "":
		lines = append(lines, errorStyle.Render("  ✗ "+f.errMsg))
	case f.feedback != "":
		lines = append(lines, accentStyle.Render("  "+f.feedback))
	}

	box := modalStyle.Width(w - 6).Render(fitLines(strings.Join(lines, "\n"), w-10, h-6))
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, box)
}
