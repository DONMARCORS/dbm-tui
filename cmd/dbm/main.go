package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/DONMARCORS/dbm-tui/internal/adapter"
	_ "github.com/DONMARCORS/dbm-tui/internal/adapter/mysql"
	_ "github.com/DONMARCORS/dbm-tui/internal/adapter/postgres"
	_ "github.com/DONMARCORS/dbm-tui/internal/adapter/sqlite"
	"github.com/DONMARCORS/dbm-tui/internal/config"
	"github.com/DONMARCORS/dbm-tui/internal/i18n"
	"github.com/DONMARCORS/dbm-tui/internal/plugin"
	"github.com/DONMARCORS/dbm-tui/internal/ui"
	"github.com/DONMARCORS/dbm-tui/internal/wasm"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

// Injected at build time with -ldflags (see Makefile / .goreleaser.yaml).
var (
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)

func versionString() string {
	return fmt.Sprintf("%s (commit %s, built %s)", version, commit, date)
}

func main() {
	var configPath, scriptPath, langFlag string

	root := &cobra.Command{
		Use:   "dbm",
		Short: "Universal database TUI (PostgreSQL, MySQL, SQLite)",
		Long: `dbm es una herramienta de bases de datos universal en terminal.
Explora esquemas, ejecuta querys y gestiona connections desde una TUI.

Ejemplos:
  dbm                            abre la TUI con las connections guardadas
  dbm --file querys.sql       abre un script SQL
  dbm --config ./connections.yml  use another configuration
  dbm drivers                    lista los motores soportados`,
		Version:       versionString(),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if configPath != "" {
				os.Setenv("DBM_CONFIG", configPath)
			}
			file, err := config.Load()
			if err != nil {
				return err
			}
			path, err := config.Path()
			if err != nil {
				return err
			}
			baseDir := filepath.Dir(path)
			i18n.Load(filepath.Join(baseDir, "locales"))
			lang := langFlag
			if lang == "" {
				lang = i18n.Detect()
			}
			i18n.SetLanguage(lang)

			pluginsDir := filepath.Join(baseDir, "plugins")
			plugin.Discover(pluginsDir)
			wasm.Discover(pluginsDir)
			model := ui.New(file, path, scriptPath)
			model.LoadScripts(filepath.Join(filepath.Dir(path), "scripts"))
			program := tea.NewProgram(model, tea.WithAltScreen())
			_, err = program.Run()
			return err
		},
	}

	root.Flags().StringVarP(&configPath, "config", "c", "", "path to connections.yml")
	root.Flags().StringVarP(&scriptPath, "file", "f", "", "open a .sql file in script mode")
	root.Flags().StringVar(&langFlag, "lang", "", "force UI language (e.g. en, es)")

	root.AddCommand(&cobra.Command{
		Use:   "drivers",
		Short: "Lista los motores de base de datos soportados",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println(strings.Join(adapter.Supported(), "\n"))
		},
	})

	root.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Show the dbm version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("dbm %s\n", versionString())
		},
	})

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "dbm:", err)
		os.Exit(1)
	}
}
