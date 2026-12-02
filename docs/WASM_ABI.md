# WASM plugin ABI

WASM plugins are discovered as `*.wasm` files in `$CONFIG/dbm/plugins/` and are
registered under the name returned by `initialize`, as `wasm:<name>`.
wazero (pure Go) is used, so dbm stays static and cross-platform.

## Required exports

| Export | Signature | Description |
|---|---|---|
| `memory` | linear memory | Must be exported; used to pass JSON. |
| `alloc` | `(i32) -> i32` | Allocates `size` bytes and returns a pointer. |
| `dealloc` | `(i32, i32)` | Frees a `(pointer, size)` block. May be a no-op with a bump allocator. |
| `invoke` | `(i32, i32) -> i64` | Receives `(pointer, length)` of the request and returns the packed result. |

`invoke` returns an `i64` with the **pointer in the high 32 bits** and the
**length in the low 32 bits**: `(ptr << 32) | len`.

## Messages

The request is a `pluginapi.Request` in JSON; the response is a
`pluginapi.Response` with the same `id`. Methods and structures are identical
to the JSON-RPC protocol (`docs/PLUGIN_PROTOCOL.md`).

## Minimal example

`extensions/wasm/fake.wat` responds to `initialize` and `describe` with a fixed
name, ignoring the request. It is compiled as `internal/wasm/testdata/fake.wasm`
and used in tests:

```bash
wat2wasm extensions/wasm/fake.wat -o plugin.wasm
```

A real plugin must read the incoming JSON, dispatch on `method` and return the
matching JSON response in memory, using `alloc` for the output buffer.

## Usage in connections.yml

```yaml
connections:
  - name: my-db
    type: plugin
    plugin: my-wasm-plugin
```

The `plugin` field first looks for a JSON-RPC plugin, then for a WASM one.

## Limitations

- The module runs in an isolated runtime with no network or file access unless
  host functions are added explicitly (not included in v1).
- Each connection instantiates its own module; `Close()` releases the runtime.
- The initialize/describe timeout is 5 seconds.
