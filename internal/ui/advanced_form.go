package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/DONMARCORS/dbm-tui/internal/adapter"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

import "github.com/DONMARCORS/dbm-tui/internal/i18n"

type advancedAction int

const (
	advancedNone advancedAction = iota
	advancedApply
	advancedCancel
)

type advancedEntry struct {
	key    string
	label  string
	input  textinput.Model
	page   int
	toggle bool
	button bool
}

type advancedForm struct {
	cfg     *adapter.Config
	entries []advancedEntry
	page    int
	cursor  int
	errMsg  string
}

var authModes = []string{"auto", "key", "password", "agent"}
var yesNo = []string{"no", "yes"}

func newAdvancedForm(cfg *adapter.Config) *advancedForm {
	ssh := adapter.SSHConfig{}
	if cfg.SSH != nil {
		ssh = *cfg.SSH
	}
	port := ""
	if ssh.Port > 0 {
		port = strconv.Itoa(ssh.Port)
	}
	connectTimeout := ""
	if cfg.Advanced.ConnectTimeout > 0 {
		connectTimeout = strconv.Itoa(cfg.Advanced.ConnectTimeout)
	}
	queryTimeout := ""
	if cfg.Advanced.QueryTimeout > 0 {
		queryTimeout = strconv.Itoa(cfg.Advanced.QueryTimeout)
	}
	maxRowsValue := ""
	if cfg.Advanced.MaxRows > 0 {
		maxRowsValue = strconv.Itoa(cfg.Advanced.MaxRows)
	}

	f := &advancedForm{cfg: cfg}
	f.entries = []advancedEntry{
		{key: "ssh_enabled", label: i18n.T("SSH tunnel"), input: newFormInput(yesNo[boolIndex(ssh.Enabled)], "no", false), page: 0, toggle: true},
		{key: "ssh_host", label: i18n.T("Host SSH"), input: newFormInput(ssh.Host, "bastion.example.com", false), page: 0},
		{key: "ssh_port", label: i18n.T("Port SSH"), input: newFormInput(port, "22", false), page: 0},
		{key: "ssh_user", label: i18n.T("User SSH"), input: newFormInput(ssh.User, "deploy", false), page: 0},
		{key: "ssh_auth", label: i18n.T("Authentication"), input: newFormInput(ssh.Auth, "auto", false), page: 0, toggle: true},
		{key: "ssh_password", label: "SSH password", input: newFormInput(ssh.Password, "${SSH_PASSWORD}", true), page: 0},
		{key: "ssh_key", label: i18n.T("Private key"), input: newFormInput(ssh.KeyPath, "~/.ssh/id_ed25519", false), page: 0},
		{key: "ssh_passphrase", label: i18n.T("Passphrase"), input: newFormInput(ssh.Passphrase, "${SSH_KEY_PASSPHRASE}", true), page: 0},
		{key: "ssh_known_hosts", label: "known_hosts", input: newFormInput(ssh.KnownHosts, "~/.ssh/known_hosts", false), page: 0},
		{key: "ssh_insecure", label: i18n.T("Insecure"), input: newFormInput(yesNo[boolIndex(ssh.Insecure)], "no", false), page: 0, toggle: true},
		{key: "next", label: i18n.T("Next ›"), button: true, page: 0},
		{key: "apply", label: i18n.T("Apply"), button: true, page: 0},
		{key: "cancel", label: i18n.T("Cancel"), button: true, page: 0},

		{key: "prev", label: "‹ Previous", button: true, page: 1},
		{key: "connect_timeout", label: "Connect timeout", input: newFormInput(connectTimeout, "10", false), page: 1},
		{key: "query_timeout", label: "Query timeout", input: newFormInput(queryTimeout, "30", false), page: 1},
		{key: "max_rows", label: "Max rows", input: newFormInput(maxRowsValue, "1000", false), page: 1},
		{key: "next", label: i18n.T("Next ›"), button: true, page: 1},
		{key: "apply", label: i18n.T("Apply"), button: true, page: 1},
		{key: "cancel", label: i18n.T("Cancel"), button: true, page: 1},

		{key: "prev", label: "‹ Previous", button: true, page: 2},
		{key: "tls_mode", label: "TLS mode", input: newFormInput(cfg.Advanced.TLSMode, "disable", false), page: 2},
		{key: "application_name", label: "Application name", input: newFormInput(cfg.Advanced.ApplicationName, "dbm", false), page: 2},
		{key: "plugin", label: i18n.T("External plugin"), input: newFormInput(cfg.Plugin, i18n.T("plugin name"), false), page: 2},
		{key: "apply", label: i18n.T("Apply"), button: true, page: 2},
		{key: "cancel", label: i18n.T("Cancel"), button: true, page: 2},
	}
	if f.entries[4].input.Value() == "" {
		f.entries[4].input.SetValue("auto")
	}
	f.focusCurrent()
	return f
}

func boolIndex(value bool) int {
	if value {
		return 1
	}
	return 0
}

func (f *advancedForm) value(key string) string {
	for i := range f.entries {
		if f.entries[i].key == key {
			return strings.TrimSpace(f.entries[i].input.Value())
		}
	}
	return ""
}

func (f *advancedForm) visible() []int {
	var out []int
	for i, entry := range f.entries {
		if entry.page == f.page {
			out = append(out, i)
		}
	}
	return out
}

func (f *advancedForm) focusCurrent() {
	visible := f.visible()
	if f.cursor >= len(visible) {
		f.cursor = len(visible) - 1
	}
	if f.cursor < 0 {
		f.cursor = 0
	}
	for i := range f.entries {
		f.entries[i].input.Blur()
	}
	if f.cursor < len(visible) {
		entry := &f.entries[visible[f.cursor]]
		if !entry.button {
			entry.input.Focus()
		}
	}
}

func (f *advancedForm) move(delta int) {
	visible := f.visible()
	f.cursor = (f.cursor + delta + len(visible)) % len(visible)
	f.focusCurrent()
}

func (f *advancedForm) changePage(delta int) {
	f.page = (f.page + delta + 3) % 3
	f.cursor = 0
	f.errMsg = ""
	f.focusCurrent()
}

func (f *advancedForm) cycle(entry *advancedEntry, delta int) {
	var values []string
	switch entry.key {
	case "ssh_auth":
		values = authModes
	default:
		values = yesNo
	}
	current := entry.input.Value()
	idx := 0
	for i, value := range values {
		if value == current {
			idx = i
			break
		}
	}
	idx = (idx + delta + len(values)) % len(values)
	entry.input.SetValue(values[idx])
}

func (f *advancedForm) Update(msg tea.KeyMsg) (tea.Cmd, advancedAction) {
	f.errMsg = ""
	switch msg.String() {
	case "esc":
		return nil, advancedCancel
	case "tab":
		f.move(1)
		return nil, advancedNone
	case "shift+tab":
		f.move(-1)
		return nil, advancedNone
	case "enter":
		visible := f.visible()
		entry := &f.entries[visible[f.cursor]]
		switch entry.key {
		case "apply":
			if err := f.apply(); err != nil {
				f.errMsg = err.Error()
				return nil, advancedNone
			}
			return nil, advancedApply
		case "cancel":
			return nil, advancedCancel
		case "next":
			f.changePage(1)
		case "prev":
			f.changePage(-1)
		default:
			f.move(1)
		}
		return nil, advancedNone
	}

	visible := f.visible()
	entry := &f.entries[visible[f.cursor]]
	if entry.toggle && (msg.String() == "left" || msg.String() == "right") {
		delta := 1
		if msg.String() == "left" {
			delta = -1
		}
		f.cycle(entry, delta)
		return nil, advancedNone
	}
	if entry.button {
		return nil, advancedNone
	}
	var cmd tea.Cmd
	entry.input, cmd = entry.input.Update(msg)
	return cmd, advancedNone
}

func parseIntOption(label, value string) (int, error) {
	if value == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("%s invalid: %s", label, value)
	}
	return n, nil
}

func (f *advancedForm) apply() error {
	enabled := f.value("ssh_enabled") == "yes"
	auth := f.value("ssh_auth")
	if auth == "" {
		auth = "auto"
	}

	var ssh *adapter.SSHConfig
	if enabled {
		port, err := parseIntOption(i18n.T("Port SSH"), f.value("ssh_port"))
		if err != nil {
			return err
		}
		if port == 0 {
			port = 22
		}
		if f.value("ssh_host") == "" {
			return fmt.Errorf("%s", i18n.T("SSH host is required when the tunnel is enabled"))
		}
		switch auth {
		case "auto", "key", "password", "agent":
		default:
			return fmt.Errorf("%s", fmt.Sprintf(i18n.T("invalid SSH authentication: %s"), auth))
		}
		if auth == "password" && f.value("ssh_password") == "" {
			return fmt.Errorf("%s", i18n.T("password authentication requires a password"))
		}
		if auth == "key" && f.value("ssh_key") == "" {
			return fmt.Errorf("%s", i18n.T("key authentication requires the key file path"))
		}
		ssh = &adapter.SSHConfig{
			Enabled:    true,
			Host:       f.value("ssh_host"),
			Port:       port,
			User:       f.value("ssh_user"),
			Auth:       auth,
			Password:   f.value("ssh_password"),
			KeyPath:    f.value("ssh_key"),
			Passphrase: f.value("ssh_passphrase"),
			KnownHosts: f.value("ssh_known_hosts"),
			Insecure:   f.value("ssh_insecure") == "yes",
		}
	}

	connectTimeout, err := parseIntOption("Connect timeout", f.value("connect_timeout"))
	if err != nil {
		return err
	}
	queryTimeout, err := parseIntOption("Query timeout", f.value("query_timeout"))
	if err != nil {
		return err
	}
	maxRows, err := parseIntOption("Max rows", f.value("max_rows"))
	if err != nil {
		return err
	}

	f.cfg.SSH = ssh
	f.cfg.Plugin = f.value("plugin")
	f.cfg.Advanced = adapter.AdvancedConfig{
		ConnectTimeout:  connectTimeout,
		QueryTimeout:    queryTimeout,
		MaxRows:         maxRows,
		TLSMode:         f.value("tls_mode"),
		ApplicationName: f.value("application_name"),
	}
	return nil
}

func (f *advancedForm) View(w, h int) string {
	titles := []string{i18n.T("SSH"), i18n.T("PERFORMANCE"), i18n.T("IDENTITY / TLS")}
	lines := []string{
		accentStyle.Render(i18n.T("ADVANCED OPTIONS  ·  ") + titles[f.page]),
		"",
		mutedStyle.Render(i18n.T(" Tab fields · ←/→ options · Enter button · Esc cancel")),
		"",
	}

	visible := f.visible()
	for pos, index := range visible {
		entry := &f.entries[index]
		line := "  " + mutedStyle.Render(padRight(entry.label, 18))
		if entry.button {
			button := fmt.Sprintf("[ %s ]", entry.label)
			if pos == f.cursor {
				line += selectedStyle.Render(button)
			} else {
				line += button
			}
		} else if entry.toggle {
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

	if f.value("ssh_insecure") == "yes" && f.page == 0 {
		lines = append(lines, "", errorStyle.Render(i18n.T("  ⚠ insecure: true disables host key verification")))
	}
	if f.errMsg != "" {
		lines = append(lines, "", errorStyle.Render("  ✗ "+f.errMsg))
	}

	box := modalStyle.Width(w - 6).Render(fitLines(strings.Join(lines, "\n"), w-10, h-6))
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, box)
}
