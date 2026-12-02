# dbm

A universal database tool for the terminal (like DBeaver or DataGrip, but a TUI), written in Go.

## Features

- Saved connections for **PostgreSQL**, **MySQL/MariaDB** and **SQLite**.
- Full-screen TUI with a schema/table/column explorer, SQL editor and results grid.
- Asynchronous query execution with `Ctrl+C` cancellation and a 1000-row cap.
- Secrets via `${VARIABLE}` in the configuration file (never written back expanded).
- **Contextual status bar**: `[CONSOLE]` / `[SCRIPT file.sql]` mode, engine, database, user and cursor `Ln/Col`.
- Built-in **help** with `?` and connection details (version, host, port, uptime) with `F1`.
- **Script mode**: open a `.sql` file with `--file` or `Ctrl+O`; `Ctrl+E` runs only the statement under the cursor (quotes and comments are respected).
- **Connection management from the TUI**: `A` new, `E` edit, `D` delete with confirmation. The form has a **Test** button; saving connects automatically.
- **Advanced options** (Advanced button): **SSH tunnel** with key/passphrase, password or `ssh-agent` (`auto` mode), strict `known_hosts` verification with an `insecure` option for tests, timeouts, TLS and `application_name`. The status bar shows `[SSH]` when the active connection uses a tunnel.
- **Multiple result tabs** with display pagination and a configurable `max_rows` per connection.
- **Export results** to CSV or JSON with `Ctrl+S`.
- **SQL syntax highlighting** preview with `F2`.
- **Connection types shown in full** in the sidebar plus a connection status indicator.
- **Extensibility**: JSON-RPC plugins, WASM plugins and Starlark scripts.

## Installation

`dbm` is a **single static binary** (no CGO). No system libraries or external runtime are needed.

### From a release (recommended)

Download the archive for your system from the Releases page and verify the checksum:

```bash
sha256sum -c checksums.txt --ignore-missing
```

| System | Architecture | Archive |
|---|---|---|
| Linux | amd64 / arm64 | `.tar.gz` or `.deb`, `.rpm`, `.apk` |
| macOS | Intel (amd64) / Apple Silicon (arm64) | `.tar.gz` |
| Windows | amd64 | `.zip` |

Example on Linux:

```bash
tar -xzf dbm_*_linux_amd64.tar.gz
sudo install -m 0755 dbm /usr/local/bin/dbm
```

On Windows, extract the `.zip` and add the folder to your `PATH`.

### From source

Requires Go 1.26 or newer.

```bash
make build          # builds ./dbm with version injected
make test
sudo make install   # PREFIX=/usr/local by default; installs binary, man page and completions
```

Customize the installation with `PREFIX` and `DESTDIR`:

```bash
make install PREFIX=/usr DESTDIR=/tmp/staging
make uninstall PREFIX=/usr DESTDIR=/tmp/staging
```

`make install` places the binary in `$(PREFIX)/bin`, the man page in
`$(PREFIX)/share/man/man1` and shell completions in their standard locations.
Run `make completions` to generate them without installing.

### Cross-compilation and releases

```bash
make cross                   # 5 binaries in dist/
goreleaser release --clean   # requires a v* tag
```

GitHub Actions runs `go vet` and `go test` on Linux, macOS and Windows, and
publishes releases with GoReleaser when a `v*` tag is pushed.

For Arch Linux, `aur/dbm-bin` and `aur/dbm-git` are ready to publish. See
`docs/AUR.md` for the full procedure and `scripts/update-aur.sh` for release
updates. `make source` builds an offline tarball including `vendor/`.

## Configuration

Default paths follow platform conventions:

| Platform | Path |
|---|---|
| Linux | `$XDG_CONFIG_HOME/dbm/connections.yml` or `~/.config/dbm/connections.yml` |
| macOS | `~/.config/dbm/connections.yml` |
| Windows | `%APPDATA%\dbm\connections.yml` |

Override with `dbm --config ./connections.yml` or the `DBM_CONFIG` environment
variable. Copy `connections.example.yml` as a starting point; secrets defined
as `${VARIABLE}` are expanded at connect time and preserved on save.

Translations can be added by dropping `*.json` files into
`$CONFIG/dbm/locales/` (for example `fr.json`). Select one with `--lang fr` or
the `LANG` environment variable. English is always the fallback.

## Usage

```bash
dbm                        # open the TUI
dbm --file queries.sql     # open a SQL script
dbm drivers                # list supported engines
dbm --version              # version, commit and build date
dbm completion bash        # shell completion (also zsh, fish, powershell)
man dbm                    # manual page (when installed with make install)
```

## Extensibility

| Mechanism | Purpose | Documentation |
|---|---|---|
| JSON-RPC plugins (stdio) | Database engines in any language | `docs/PLUGIN_PROTOCOL.md` |
| WASM plugins (wazero) | Sandboxed engines compiled to WASM | `docs/WASM_ABI.md` |
| Starlark scripts | Lightweight commands and formatters | `docs/SCRIPTING.md` |

Place executables/WASM files in `$CONFIG/dbm/plugins/` and `*.star` files in
`$CONFIG/dbm/scripts/`. Use `plugin: name` in the connection. Examples live in
`extensions/`. To contribute code, read `AGENTS.md` and
`docs/CONTRIBUTING.md`; the public API is in `pkg/`.

## Keyboard shortcuts

| Key | Action |
|---|---|
| `Tab` / `Shift+Tab` | Switch panel |
| `↑`/`↓` or `k`/`j` | Move through the explorer |
| `Enter` | Connect / expand schema, table or column |
| `A` | New connection (Save / Test / Advanced / Cancel) |
| `E` | Edit the selected connection |
| `D` | Delete the selected connection (asks `y/n`) |
| `R` | Refresh the catalog |
| `Ctrl+E` or `F5` | Execute query (or statement under cursor in scripts) |
| `Ctrl+O` | Open a `.sql` file from the TUI |
| `Ctrl+S` | Export the active result tab to CSV or JSON |
| `[` / `]` | Previous / next result tab |
| `Ctrl+W` | Close the active result tab |
| `PgUp` / `PgDn` | Change result page |
| `F2` | Toggle SQL syntax highlighting preview |
| `:` | Starlark command palette |
| `?` | Show help and context |
| `F1` | Show connection details |
| `↑`/`↓`/`PgUp`/`PgDn` | Scroll results |
| `Ctrl+C` | Cancel query; if none is running, quit |
| `Ctrl+Q` | Quit |
| `Esc` | Cancel query / clear error / close windows |

## Architecture

```
cmd/dbm/main.go              Entrypoint (cobra)
internal/adapter/            Common interface and drivers (pgx, mysql, sqlite)
internal/config/             Platform paths, connections.yml and ${VAR}
internal/i18n/               Gettext-style translations
internal/query/              Execution, timing and row limit
internal/export/             CSV/JSON serialization
internal/highlight/          SQL syntax highlighting (chroma)
internal/tunnel/             Local port forwarding over SSH
internal/plugin/             JSON-RPC plugins over stdio
internal/wasm/               WASM plugins (wazero)
internal/script/             Starlark engine
internal/ui/                 Bubble Tea model, panels, forms and help
pkg/adapter, pkg/pluginapi, pkg/adaptertest   Public API for contributors
man/dbm.1                    Manual page
.goreleaser.yaml             Cross-platform releases and deb/rpm/apk packages
```

Every engine implements `adapter.Adapter`; the UI never imports concrete drivers.

## Roadmap

- Autocomplete for tables/columns, query history and result tabs.
- SQL syntax highlighting, CSV/JSON export and pagination of large results.
- Row editing, more engines (SQL Server, ClickHouse) and DDL/ERD support.
