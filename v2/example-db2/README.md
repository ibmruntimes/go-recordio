# DB2 ODBC CLI example

This example loads the 64-bit DB2 ODBC CLI DLL `DSNAO64C` with `utils.Dll` and
calls the CLI functions with `utils.CfuncEbcdic`. It allocates an environment,
a connection and a statement, opens a connection, runs a query, describes and
binds the result columns, fetches rows and prints them.

## Prerequisites

* A DB2 client installation with `DSNAO64C` in the STEPLIB concatenation.
* A DB2 subsystem and a valid user ID and password. The example environment is
  configured on z/OS with DB2 CLI on pok2b.
* The DB2 CLI environment from `setupenv`.

## Setup

Customize `setupenv` for your DB2 installation and user ID, then source it:

```bash
. ./setupenv
```

The script sets `IBM_DB_HOME`, `STEPLIB`, `DSNAOINI`, `IBM_DB_UID`,
`IBM_DB_PWD`, `IBM_DB_HOSTNAME`, `IBM_DB_PORT` and `IBM_DB_DBNAME`. It also
creates `odbc.ini` and tags it as text.

## Build and run

```bash
go build
./example-db2
./example-db2 -inifile
./example-db2 "SELECT CURRENT DATE FROM SYSIBM.SYSDUMMY1"
```

By default the program connects with `SQLDriverConnectW` and a UTF-16
connection string. Use `-inifile` to call `SQLConnect` with the settings from
`DSNAOINI` instead. The optional positional argument replaces the default query
`SELECT * FROM DSN81210.EMP`.
