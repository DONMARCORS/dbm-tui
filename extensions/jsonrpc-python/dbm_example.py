#!/usr/bin/env python3
"""Example plugin for dbm: SQLite over JSON-RPC (no dependencies).

Usage:
  chmod +x dbm_example.py
  mkdir -p ~/.config/dbm/plugins
  cp dbm_example.py ~/.config/dbm/plugins/dbm-example
  # in connections.yml:
  #   - name: demo
  #     type: plugin
  #     plugin: dbm-example
  #     path: /tmp/demo.db
"""

import json
import sqlite3
import sys

PROTOCOL = 1
connection = None
config = {}


def initialize(params):
    return {
        "protocol": PROTOCOL,
        "name": "dbm-example",
        "kind": "sqlite",
        "capabilities": ["query", "catalog"],
    }


def describe(params):
    return {"name": "dbm-example", "kind": "sqlite"}


def connect(params):
    global connection, config
    config = params.get("config", {})
    path = config.get("path") or ":memory:"
    connection = sqlite3.connect(path, check_same_thread=False)
    return {}


def query(params):
    sql = params.get("sql", "")
    max_rows = params.get("max_rows") or 0
    cursor = connection.execute(sql)
    columns = [
        {"name": description[0], "type": ""}
        for description in (cursor.description or [])
    ]
    rows = cursor.fetchmany(max_rows) if max_rows else cursor.fetchall()
    return {"columns": columns, "rows": [list(row) for row in rows]}


def list_schemas(params):
    return {"items": ["main"]}


def list_tables(params):
    cursor = connection.execute(
        "SELECT name FROM sqlite_master WHERE type='table' "
        "AND name NOT LIKE 'sqlite_%' ORDER BY name"
    )
    return {"items": [row[0] for row in cursor.fetchall()]}


def list_columns(params):
    schema = params.get("schema") or "main"
    table = params.get("table", "")
    cursor = connection.execute(f'PRAGMA {schema}.table_info("{table}")')
    columns = []
    for row in cursor.fetchall():
        columns.append({
            "name": row[1],
            "type": row[2] or "",
            "nullable": row[3] == 0,
            "primary_key": row[5] != 0,
        })
    return {"columns": columns}


def info(params):
    return {
        "engine": "SQLite (plugin)",
        "version": sqlite3.sqlite_version,
        "database": config.get("path", ":memory:"),
        "user": "local",
        "host": "archivo local",
        "port": 0,
        "details": {},
    }


def close(params):
    global connection
    if connection is not None:
        connection.close()
        connection = None
    return {}


METHODS = {
    "initialize": initialize,
    "describe": describe,
    "connect": connect,
    "query": query,
    "list_schemas": list_schemas,
    "list_tables": list_tables,
    "list_columns": list_columns,
    "info": info,
    "close": close,
    "shutdown": close,
}


def main():
    for line in sys.stdin:
        try:
            request = json.loads(line)
        except json.JSONDecodeError:
            continue

        response = {"jsonrpc": "2.0", "id": request.get("id", 0)}
        method = request.get("method", "")
        handler = METHODS.get(method)
        if handler is None:
            response["error"] = {"code": -32601, "message": f"unknown method: {method}"}
        else:
            try:
                response["result"] = handler(request.get("params") or {})
            except Exception as exc:  # noqa: BLE001 - el plugin debe seguir vivo
                response["error"] = {"code": 1, "message": str(exc)}
        sys.stdout.write(json.dumps(response) + "\n")
        sys.stdout.flush()


if __name__ == "__main__":
    main()
