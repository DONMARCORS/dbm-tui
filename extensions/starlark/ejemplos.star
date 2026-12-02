# Example Starlark scripts for dbm.
# Copy this file to $CONFIG/dbm/scripts/examples.star and restart dbm.
# Registered commands are invoked with ":" in the TUI.


def saludar():
    log("Hola desde Starlark 👋")


register_command(name="hola", help="Muestra un saludo", fn=saludar)


def resumen():
    rows = query("SELECT COUNT(*) AS total FROM users", max_rows=1)
    log("Filas: " + format(rows[0]["total"]))


register_command(name="resumen", help="Cuenta las filas de users", fn=resumen)


def primeras():
    rows = query("SELECT * FROM users", max_rows=5)
    for row in rows:
        log(format(row))


register_command(name="primeras", help="Muestra las 5 primeras filas", fn=primeras)
