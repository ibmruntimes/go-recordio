# zos-db2 database/sql driver example

This directory implements a Go `database/sql` driver named `zos-db2` for the
z/OS DB2 CLI DLL `DSNAO64C`. The driver is in `driver.go`, and `main.go` is a
small program that exercises it.

The connection string passed to `sql.Open` is the DSNAOINI value:

```go
db, err := sql.Open("zos-db2", "/path/to/odbc.ini")
```

The driver sets `DSNAOINI` in the process environment with `__setenv_a` before
it calls `SQLConnect` with null server, user and password. The settings in the
initialization file then select the subsystem and attachment type. The value
follows the Db2 for z/OS ODBC Guide and Reference forms:

| Form | Meaning |
|---|---|
| `/u/user1/db2odbc/odbcini` | HFS file, absolute path |
| `./db2odbc/odbcini` | HFS file, relative to the current directory |
| `USER1.DB2ODBC.DATA(MEMBER)` | PDS member |
| `USER1.ODBCINI` | Sequential data set |
| `//DD:MYDD` | Previously allocated DD |

For an HFS file, the value must start with `/` or `./`. Any other value is
treated by Db2 ODBC as a z/OS data set name. The driver also accepts the MVS
fopen form `//'USER1.DB2ODBC.DATA(MEMBER)'` and strips the `//'` wrapper before
setting `DSNAOINI`. The initialization file contains EBCDIC text; tag a USS
file as IBM-1047. A DSNAOINI DD allocated in JCL takes precedence over the
environment variable.

The example uses the `CURRENTAPPENSCH=ASCII` setting from `setupenv` so
`SQL_C_CHAR` binds and results use ASCII character data. Keep that setting when
you create another initialization file for this driver.

## Files

* `driver.go`: the `driver.Driver`, `driver.Conn`, `driver.Stmt`, `driver.Rows`,
  `driver.Result` and `driver.Tx` implementations, plus the optional context
  and ping interfaces and column type names.
* `main.go`: opens a connection, pings it, runs a query, runs a parameterized
  prepared query, and starts and rolls back a transaction.
* `ztypes.go`: DB2 CLI constants and types.
* `setupenv`: creates `odbc.ini` and exports the DB2 environment for pok2b.

## Environment setup on pok2b

The example uses the `DB2C` subsystem and `SHARE.DSN.V12R1M0` on pok2b. Source
`setupenv` in the shell before running the program:

```bash
. ./setupenv
go build -o example-db2-driver .
./example-db2-driver -dsn "$(pwd)/odbc.ini"
```

`setupenv` deletes and recreates `odbc.ini`, writes it with `cat2 -e`, and
tags it as IBM-1047. The driver also accepts another DSNAOINI file:

```bash
./example-db2-driver -dsn "/path/to/another.ini"
./example-db2-driver -dsn "./odbc.ini"
./example-db2-driver -dsn "USER1.DB2ODBC.DATA(MEMBER)"
```

## Driver behavior

* `sql.Open("zos-db2", dsn)` loads `DSNAO64C` once, sets `DSNAOINI` to `dsn`
  with `__setenv_a`, and opens an environment and connection handle with
  `SQLConnect`.
* `Prepare` validates the SQL with `SQLPrepare` and reads the parameter count
  with `SQLNumParams`. Each `Exec` or `Query` allocates a fresh statement
  handle, prepares the SQL, binds arguments with `SQLBindParameter` and
  executes it. This keeps repeated and concurrent uses of a `Stmt` independent.
* Arguments bind as character data for strings, binary for `[]byte`, signed
  64-bit integer for `int64`, double for `float64`, `0` or `1` for `bool`, and
  timestamp text for `time.Time`. `nil` binds as SQL NULL.
* Query results bind columns with `SQLBindCol` and return character values as
  strings, binary columns as `[]byte`, and SQL NULL as `nil`. Column buffers
  are sized from `SQLDescribeCol` up to 1 MiB.
* `BeginTx` turns autocommit off, and `Commit` or `Rollback` calls `SQLEndTran`
  and turns autocommit back on.
* `LastInsertId` is not supported. `RowsAffected` returns `SQLRowCount`.
* `Ping`, context cancellation checks, `ExecContext`, `QueryContext`,
  `PrepareContext`, `StmtExecContext` and `StmtQueryContext` are implemented.
* `DSNAOINI` is process-wide, so connection setup is serialized while the
  variable is replaced and `SQLConnect` reads it.

## Verified on pok2b

Built and ran with `DB2C` and `SHARE.DSN.V12R1M0`. Verified `Ping`, simple
queries, string, `int64`, `float64` and `nil` parameters, prepared statement
reuse, `DECLARE GLOBAL TEMPORARY TABLE`, `INSERT`, `UPDATE`, `DELETE`,
`RowsAffected`, `BeginTx` with rollback, and `SELECT COUNT(*)`. The driver also
works after `unset DSNAOINI`, because it sets the variable from the `dsn`
argument.

Documentation used: *Db2 for z/OS: ODBC Guide and Reference*, DSNAOINI
initialization file and SQLBindParameter sections, and *Db2 for z/OS:
Application Programming and SQL Guide*.
