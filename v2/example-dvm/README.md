# DVM example

This example calls a DVM server module with Go. It allocates a 31-bit parameter
list with `utils.Malloc31`, loads the module `AVZCLIEN` with `utils.LoadMod`,
builds a `DVCB` control block and sends the requests `OPEN`, `SEND`, `RECV` and
`CLOS` for the query `SELECT * FROM DVSQL.STAFFVS LIMIT 10`. The result rows
arrive in the receive area with an SQLDA that describes the columns, and
`parseAndPrintOutput` prints them.

## Prerequisites

* A DVM server installation with the load module `AVZCLIEN` available through
  the normal module search order or STEPLIB.
* A DVM subsystem named `AVZ1` and the table `DVSQL.STAFFVS`.
* All parameters passed to the module must reside below 2 GB. The example
  allocates the complete parameter block with `utils.Malloc31`.

## Build and run

```bash
go build
./example-dvm
```

The subsystem ID (`AVZ1`), the query and the column formatting are hard coded in
`main.go` and `fillDVCB`. Change them for your system. The example was
contributed against a DVM environment on z/OS; the SQL type constants
`SQL_INTEGER` and `SQL_SMALLINT` are marked as unverified in the source.
