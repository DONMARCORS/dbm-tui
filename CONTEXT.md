# Project context

Last updated: 2026-12-04. This file is a handoff note: it captures where the
project stands and what is still pending. See `AGENTS.md` for contribution
rules and `docs/ARCHITECTURE.md` for the design.

## What dbm is

A universal database TUI in Go. One static binary for Linux, macOS and
Windows. Supports PostgreSQL, MySQL/MariaDB and SQLite, plus JSON-RPC and
WASM plugins and Starlark scripts. GitHub repository:
`https://github.com/DONMARCORS/dbm-tui`.

## Current state

| Item | Status |
|---|---|
| Latest release | **v0.2.0**, published 2026-12-02 with 13 assets |
| Default branch | `main`, at the merge commit for v0.2.0 |
| Feature branch | `feature/v0.2.0` (merged, can be deleted) |
| AUR | **Paused** locally. `dbm-bin` checksums are filled for v0.1.0 only; nothing was pushed to AUR |
| Working tree | Clean |
| CI | ubuntu/windows success; macOS runner was queued on the last tag run |

## Releases published

- **v0.1.0**: first release, CI/release workflows and source tarball added.
- **v0.2.0**: CSV/JSON export, result tabs and pagination, SQL syntax
  highlighting with visible cursor and line numbers, full connection type
  labels and status, configurable `max_rows`, plus the panic fix for tabs
  with different column counts.

Assets in each release: binaries for linux/amd64, linux/arm64, darwin/amd64,
darwin/arm64, windows/amd64; `.deb`/`.rpm`/`.apk` for both Linux arches;
`dbm_<version>_source.tar.gz` (with `vendor/`); `checksums.txt`.

## Environment notes

- `go.mod` requires **Go 1.26.0**.
- Go **1.27.4** is installed locally at `~/.local/go` (symlink to
  `~/.local/go1.27.4`). It is **not** in the default PATH yet. To fix:
  ```bash
  echo 'export PATH="$HOME/.local/go/bin:$HOME/go/bin:$PATH"' >> ~/.bashrc
  source ~/.bashrc
  ```
- GoReleaser is installed at `~/go/bin/goreleaser`; add that dir to PATH too.
- `vendor/` is gitignored. It survives branch switches and can become stale:
  run `go mod vendor` after switching branches. `scripts/prepare-branch.sh`
  already does this.

## Important implementation notes

- The UI never imports concrete drivers; everything goes through
  `adapter.Adapter`. Native drivers register via `adapter.Register`.
- `config.Load()` keeps `${VAR}` placeholders; `config.Expand()` is used only
  when connecting. Never save expanded secrets.
- All user-facing strings are English and wrapped in `i18n.T(...)`.
  Locale files go in `$CONFIG/dbm/locales/<lang>.json`. English is the fallback.
- Type names, auth modes and config keys are identifiers: do not translate them.
- `fitLines`/`panelView` must keep every TUI frame at exactly `w × h`.
- In `showActiveTab`, clear rows with `SetRows(nil)` **before** `SetColumns`:
  bubbles/table iterates row values and indexes the column slice, so stale
  rows with more values than columns cause an out-of-range panic.
- SQL highlighting is a custom render: the textarea owns the buffer and keys,
  `renderHighlightedEditor` draws chroma output plus an inverse-video cursor
  and a line-number gutter. `F2` toggles back to the plain textarea view.
- Releases are triggered by pushing an annotated `v*` tag. GitHub Actions
  runs GoReleaser; no manual upload is needed.

## Common commands

```bash
scripts/prepare-branch.sh feature/vX.Y.0   # clean branch + checks
make check-i18n && make vet && make test && make build && make cross
goreleaser check
make source                 # offline source tarball with vendor/
```

## Release checklist

1. Work in a feature branch; run the checks above.
2. Update README, `AGENTS.md`, `man/dbm.1` and `connections.example.yml`.
3. Merge into `main` and push.
4. `git tag -a vX.Y.Z -m "Release vX.Y.Z" && git push origin vX.Y.Z`.
5. Verify the release assets via the GitHub API.
6. When AUR is active again: `scripts/update-aur.sh X.Y.Z`, regenerate
   `.SRCINFO` on an Arch machine, validate with `makepkg`/`namcap`, then push
   to the AUR repos.

## Pending / next steps

- Add the GitHub *About* description and topics:
  `go cli tui database postgresql mysql sqlite sql terminal bubbletea ssh-tunnel starlark wasm`.
- Optionally delete the merged `feature/v0.2.0` branch.
- Resume AUR publication when the service is active again.
- Future roadmap items: autocomplete and query history, row editing, more
  engines (SQL Server, ClickHouse), Homebrew/Windows package manifests.
