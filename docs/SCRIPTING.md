# Starlark scripts

dbm can run embedded Starlark scripts (`go.starlark.net`) to customize behavior
without recompiling the binary.

## Installation

Copy `*.star` files to:

```
$CONFIG/dbm/scripts/        # the same base directory as connections.yml
```

They are loaded at startup. If a script has errors, dbm keeps working and shows
the error in the status bar. Restart dbm to reload scripts.

## Available functions

| Function | Description |
|---|---|
| `register_command(name, help, fn)` | Registers `fn` as an invokable command. |
| `query(sql, max_rows=100)` | Runs SQL on the active connection and returns a list of dictionaries. |
| `format(value)` | Converts a value to text. |
| `log(message)` | Writes a line to the command output. |

There is **no** `open`, `os`, `subprocess` or network access: scripts are limited
to these builtins and to 1,000,000 execution steps.

## Running commands

Press `:` at any time, type a name (or prefix) and press `Enter`. `Tab` completes
when there is a single match. `Esc` cancels.

The output of the last command is shown in the status bar.

## Example

```python
def summary():
    rows = query("SELECT COUNT(*) AS total FROM users", max_rows=1)
    log("Rows: " + format(rows[0]["total"]))

register_command(name="summary", help="Count rows", fn=summary)
```

See `extensions/starlark/ejemplos.star` for more cases.

## Tips

- Always use `max_rows`: avoid loading too many rows into memory.
- Values from `query` arrive as strings to simplify formatting.
- With no active connection, `query` returns an error shown in the UI.
