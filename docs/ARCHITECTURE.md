# Architecture

## Layers

```
cmd/dbm                CLI (cobra) and Bubble Tea startup
internal/ui            Presentation: tree, editor, results, status bar, modals
internal/query         Execution with row limit, timing and cancellation
internal/adapter       Contract and native adapters (pgx, mysql, sqlite)
internal/plugin        External adapters via JSON-RPC over stdio
internal/wasm          External adapters via WASM (wazero)
internal/script        Starlark engine and command registration
internal/i18n          Translation layer (English source strings as keys)
internal/tunnel        Local port forwarding over SSH
internal/config        Platform paths and connections.yml persistence
pkg/*                  Public API for external contributors
```

Dependencies point downwards: the UI talks to `adapter.Adapter` and imports no
concrete driver. Native adapters register with `adapter.Register` from `init()`
and are blank-imported from `cmd/dbm`. External plugins register the same way,
but their factory delegates to a JSON-RPC client or a WASM module.

## Query flow

1. The user presses `Ctrl+E`; `Model.startQuery` gets the SQL from the editor
   (or the statement under the cursor in script mode).
2. A cancelable `context` is created and `query.Execute` runs in a `tea.Cmd`.
3. The adapter executes the statement with a cap of `MaxRows` (1000).
4. A `queryDoneMsg` arrives; the model updates the table, status bar and query count.

## TUI geometry

`panelView` and `fitLines` guarantee that each panel measures exactly `w × h`.
This prevents the terminal from scrolling when the editor grows. Every frame
passes through `fitLines(frame, width, height)` before returning to Bubble Tea.

## Configuration

`config.Path()` chooses the path by `runtime.GOOS`: XDG on Linux, `~/.config`
on macOS and `%APPDATA%` on Windows. `DBM_CONFIG` and `--config` override it.
`Load()` keeps `${VAR}` unexpanded; `Expand()` produces a copy for connecting.
Files are written with `0600` permissions on Unix.

## Internationalization

`internal/i18n.T(message, args...)` uses the English source string as the key.
If no translation exists, English is returned. Locale files are JSON maps
loaded from `$CONFIG/dbm/locales/<lang>.json`. UI strings must be wrapped in
`i18n.T`; configuration values and protocol identifiers must not be translated.

## Extensions

See `docs/PLUGIN_PROTOCOL.md`, `docs/SCRIPTING.md` and `docs/WASM_ABI.md`.
All mechanisms share the types in `pkg/pluginapi`.
