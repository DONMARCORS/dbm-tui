# JSON-RPC plugin protocol

A plugin is an **executable** that reads JSON-RPC 2.0 requests from stdin
(one per line) and writes one response per line to stdout. It can be written
in any language. Do not print anything else to stdout: diagnostics go to stderr.

## Discovery

Place the executable in `$CONFIG/dbm/plugins/` (next to `connections.yml`):

- Linux/macOS: it must be executable.
- Windows: it must be named `*.exe`.

dbm starts it, calls `initialize` and registers the returned name as
`plugin:<name>`. To use it, add to the connection:

```yaml
connections:
  - name: my-db
    type: plugin
    plugin: my-plugin
    host: ...
```

The `plugin` field takes precedence over `type`. dbm expands `${VAR}` in the
configuration before sending it to the plugin in `connect`.

## Requests

```json
{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}
```

## Responses

```json
{"jsonrpc":"2.0","id":1,"result":{...}}
```

On error:

```json
{"jsonrpc":"2.0","id":1,"error":{"code":1,"message":"..."}}
```

## Methods

| Method | Parameters | Result |
|---|---|---|
| `initialize` | — | `{protocol, name, kind, capabilities}` |
| `describe` | — | `{name, kind}` |
| `connect` | `{config: {...}}` | `{}` |
| `query` | `{sql, max_rows}` | `{columns:[{name,type}], rows:[[...]]}` |
| `list_schemas` | — | `{items:[...]}` |
| `list_tables` | `{schema}` | `{items:[...]}` |
| `list_columns` | `{schema, table}` | `{columns:[{name,type,nullable,primary_key}]}` |
| `info` | — | `{engine,version,database,user,host,port,details}` |
| `close` | — | `{}` |
| `shutdown` | — | `{}` |

`protocol` must be `1` (`pluginapi.ProtocolVersion`). The Go types are in
`pkg/pluginapi` and can be imported from external modules:

```go
import "github.com/DONMARCORS/dbm-tui/pkg/pluginapi"
```

## Rules

- Respond with **exactly one** response per request, with the same `id`.
- Respect `max_rows`: never return more rows than requested.
- `connect` must validate the connection (equivalent to a ping).
- `close` must release resources; it may be called more than once.
- The child process is terminated when the connection closes or dbm exits.

## Example

See `extensions/jsonrpc-python/dbm_example.py`: a dependency-free SQLite plugin
you can copy and adapt.
