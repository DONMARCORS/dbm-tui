# AGENTS.md — guide for AI agents and contributors

This file describes the project for people **and coding agents**.
Read it before changing code.

## What dbm is

A universal database TUI in Go. A single static binary for Linux, macOS and
Windows. Supports PostgreSQL, MySQL/MariaDB and SQLite, with external plugins
(JSON-RPC and WASM) and Starlark scripts. All user-facing text is English;
translations live in `internal/i18n` and external locale JSON files.

## Repository map

```
cmd/dbm/                 entrypoint (cobra): --config, --file, --lang, drivers, version, completion
pkg/adapter/             public API: types and Factory (import from outside)
pkg/pluginapi/           shared JSON/WASM protocol types
pkg/adaptertest/         conformance suite for adapters
internal/adapter/        native adapter implementations
internal/tunnel/         local port forwarding over SSH
internal/config/         platform paths, connections.yml, ${VAR}
internal/i18n/           translation layer and locale loading
internal/query/          execution with row limit and timing
internal/export/         CSV/JSON serialization of result sets
internal/highlight/      SQL syntax highlighting (chroma)
internal/plugin/         JSON-RPC plugins over stdio
internal/wasm/           WASM plugins (wazero)
internal/script/         Starlark engine
internal/ui/             Bubble Tea model, forms and help
extensions/              example plugins and scripts
aur/                     AUR PKGBUILDs (dbm-bin and dbm-git)
scripts/                 release helpers (update-aur.sh)
docs/                    architecture, protocols and contribution guides
```

## Golden rules

1. **The UI never knows concrete drivers**. Everything goes through `adapter.Adapter`.
2. **`internal/` cannot be imported from outside the module**. The public API is in `pkg/`.
3. **Raw secrets are never expanded when saving**. `config.Load()` returns `${VAR}`
   untouched; `config.Expand()` is used only when connecting.
4. **No CGO**. New dependencies must be pure Go to keep the binary static and
   cross-compilation working.
5. **The TUI frame must measure exactly `w × h`**. Use `fitLines` and
   `panelView`; never let a component grow and scroll the terminal.
6. **All user-facing strings must be English** and wrapped in `i18n.T(...)`.
   Identifiers stay in English; data values (auth modes, config keys) must not
   be translated.

## Common commands

```bash
scripts/prepare-branch.sh feature/vX.Y.0   # clean branch from main + checks
make build          # build ./dbm with version injected
make test           # go test ./...
make vet            # go vet ./...
make cross          # 5 binaries in dist/
make completions    # generate completions in dist/completions/
make check-i18n     # fail on residual non-English strings
goreleaser check    # validate .goreleaser.yaml
```

## Adding a database engine

1. Create a package under `internal/adapter/<engine>/` implementing
   `adapter.Adapter` and call `adapter.Register("name", factory)` from `init()`.
2. Add a blank import in `cmd/dbm/main.go`.
3. Run `pkg/adaptertest.Run` in a test with a real or temporary database.
4. Document the configuration fields in `connections.example.yml`.

## Adding an extension

- JSON-RPC: implement the `pkg/pluginapi` methods and place the executable in
  `$CONFIG/dbm/plugins/`. See `docs/PLUGIN_PROTOCOL.md`.
- WASM: export `alloc`, `dealloc` and `invoke` per `docs/WASM_ABI.md`.
- Scripts: write `*.star` files in `$CONFIG/dbm/scripts/`. See `docs/SCRIPTING.md`.

## Style

- `gofmt` is mandatory; `go vet` and `go test ./...` must pass before opening a PR.
- Code comments, UI messages and documentation are in English.
- Errors go to `stderr`; never print to `stdout` except normal CLI output.
- Add tests for every behavior change; UI changes need geometry tests and,
  when applicable, pty smoke tests.

## Before finishing

Run `make vet && make test && make build`. If you touched releases, also run
`goreleaser check`; if you touched user-facing text, run `make check-i18n`.
