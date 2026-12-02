// Package script embeds Starlark scripts for lightweight customization.
// Scripts have no filesystem or network access; they can only use the
// builtins explicitly provided here and are limited in execution steps.
package script

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"go.starlark.net/starlark"
)

const maxExecutionSteps = 1_000_000

// QueryFunc is supplied by the UI: it runs SQL on the active connection.
type QueryFunc func(sql string, maxRows int) ([]map[string]any, error)

type Command struct {
	Name string
	Help string
	fn   starlark.Value
}

// Engine loads scripts and executes their registered commands.
type Engine struct {
	commands map[string]*Command
	query    QueryFunc
	files    []string
}

func New(query QueryFunc) *Engine {
	return &Engine{commands: make(map[string]*Command), query: query}
}

// LoadDir loads every *.star file in dir. A missing directory is not an error.
func (e *Engine) LoadDir(dir string) []error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var errs []error
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".star") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if err := e.LoadString(entry.Name(), string(data)); err != nil {
			errs = append(errs, err)
			continue
		}
		e.files = append(e.files, entry.Name())
	}
	return errs
}

// LoadString evaluates a script and registers its commands.
func (e *Engine) LoadString(name, source string) error {
	thread := &starlark.Thread{Name: "load:" + name}
	thread.SetMaxExecutionSteps(maxExecutionSteps)

	var output bytes.Buffer
	thread.SetLocal("output", &output)
	predeclared := starlark.StringDict{
		"register_command": starlark.NewBuiltin("register_command", e.builtinRegister()),
		"log":              builtinLog(),
		"query":            e.builtinQuery(),
		"format":           builtinFormat(),
	}
	_, err := starlark.ExecFile(thread, name, source, predeclared)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func (e *Engine) builtinRegister() func(*starlark.Thread, *starlark.Builtin, starlark.Tuple, []starlark.Tuple) (starlark.Value, error) {
	return func(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
		var name, help string
		var fn starlark.Value
		if err := starlark.UnpackArgs(b.Name(), args, kwargs,
			"name", &name, "help", &help, "fn", &fn); err != nil {
			return nil, err
		}
		if name == "" {
			return nil, fmt.Errorf("register_command: name cannot be empty")
		}
		e.commands[name] = &Command{Name: name, Help: help, fn: fn}
		return starlark.None, nil
	}
}

func builtinLog() *starlark.Builtin {
	return starlark.NewBuiltin("log", func(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
		var message string
		if err := starlark.UnpackArgs(b.Name(), args, kwargs, "message", &message); err != nil {
			return nil, err
		}
		if output, ok := thread.Local("output").(*bytes.Buffer); ok {
			output.WriteString(message)
			output.WriteByte('\n')
		}
		return starlark.None, nil
	})
}

// CommandNames returns registered command names, sorted.
func (e *Engine) CommandNames() []string {
	names := make([]string, 0, len(e.commands))
	for name := range e.commands {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// HelpFor returns the help text of a command.
func (e *Engine) HelpFor(name string) string {
	if command, ok := e.commands[name]; ok {
		return command.Help
	}
	return ""
}

// Matches returns command names starting with prefix.
func (e *Engine) Matches(prefix string) []string {
	var out []string
	for _, name := range e.CommandNames() {
		if strings.HasPrefix(name, prefix) {
			out = append(out, name)
		}
	}
	return out
}

// Run executes a registered command and returns its log output.
func (e *Engine) Run(name string) (string, error) {
	command, ok := e.commands[name]
	if !ok {
		return "", fmt.Errorf("comando desconocido: %s", name)
	}

	thread := &starlark.Thread{Name: "cmd:" + name}
	thread.SetMaxExecutionSteps(maxExecutionSteps)
	var output bytes.Buffer
	thread.SetLocal("output", &output)

	result, err := starlark.Call(thread, command.fn, nil, nil)
	if err != nil {
		return output.String(), err
	}
	if text := strings.TrimSpace(result.String()); text != "" && text != "None" {
		output.WriteString(text)
	}
	return strings.TrimSpace(output.String()), nil
}

func (e *Engine) builtinQuery() *starlark.Builtin {
	return starlark.NewBuiltin("query", func(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
		var sql string
		maxRows := 100
		if err := starlark.UnpackArgs(b.Name(), args, kwargs, "sql", &sql, "max_rows?", &maxRows); err != nil {
			return nil, err
		}
		if e.query == nil {
			return nil, fmt.Errorf("there are no connection activa")
		}
		rows, err := e.query(sql, maxRows)
		if err != nil {
			return nil, err
		}
		list := make([]starlark.Value, 0, len(rows))
		for _, row := range rows {
			dict := starlark.NewDict(len(row))
			for key, value := range row {
				_ = dict.SetKey(starlark.String(key), starlark.String(fmt.Sprint(value)))
			}
			list = append(list, dict)
		}
		return starlark.NewList(list), nil
	})
}

func builtinFormat() *starlark.Builtin {
	return starlark.NewBuiltin("format", func(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
		var value starlark.Value
		if err := starlark.UnpackArgs(b.Name(), args, kwargs, "value", &value); err != nil {
			return nil, err
		}
		return starlark.String(value.String()), nil
	})
}
