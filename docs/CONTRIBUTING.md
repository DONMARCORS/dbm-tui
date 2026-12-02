# Contributing to dbm

Thanks for contributing. Before you start, read `AGENTS.md` in the repository root.

## Setting up

You need Go 1.26 or newer. No CGO or system tools are required.

```bash
git clone https://github.com/DONMARCORS/dbm-tui.git
cd dbm-tui
make test
make build
./dbm --version
```

To start a new version from a clean `main`, use the helper script. It updates
`main`, creates the branch and runs the standard checks:

```bash
scripts/prepare-branch.sh feature/v0.3.0
```

## Before opening a pull request

```bash
gofmt -w ./cmd ./internal ./pkg
make vet
make test
make build
make check-i18n
```

If you changed releases or packaging, also run `goreleaser check`.

## Where code belongs

| Change | Location |
|---|---|
| New native database engine | `internal/adapter/<engine>/` + blank import in `cmd/dbm/main.go` |
| JSON-RPC plugin | `internal/plugin/` (core) or `extensions/jsonrpc-*/` (example) |
| WASM plugin | `internal/wasm/` (core) or `extensions/wasm/` (example) |
| Starlark scripts | `internal/script/` (core) or `extensions/starlark/` (example) |
| TUI changes | `internal/ui/` |
| Public API | `pkg/` (never break compatibility without notice) |

## Tests

- Every adapter must pass `pkg/adaptertest.Run`.
- Visual changes need geometry tests (`fitLines`, `panelView`).
- Example plugins are validated with `make test-plugins` and `make test-scripts`.

## Conventions

- UI messages, comments and documentation are in English. All user-facing
  strings must be wrapped in `i18n.T(...)`.
- No CGO: new dependencies must be pure Go.
- Secrets are never written to `connections.yml` in expanded form.
- Print errors to `stderr`, never to `stdout` except normal CLI output.

## Reporting bugs

Include your OS, `dbm --version`, the database engine and reproduction steps.
For visual issues, add a screenshot or the terminal dimensions.
