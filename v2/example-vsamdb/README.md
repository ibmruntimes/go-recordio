# EzNoSQL (JSON VSAMDB) example

This example uses the `eznosql` package to work with a JSON VSAMDB. A JSON
VSAMDB is a VSAM KSDS data set defined with `DATABASE(JSON)` on z/OS 2.4 or
later and accessed through VSAM Record Level Sharing (RLS).

The program:

1. creates a database and a secondary (alternate) index over the `Author` key,
2. opens a connection and builds the index,
3. writes three JSON documents with `encoding/json` structs,
4. reads one document back by its primary key `_id`,
5. scans the database through the secondary index until end of data,
6. updates a document by primary key and through a result set,
7. deletes the document and reports the connection statistics.

JSON documents, key names and key values are UTF-8, the form stored in the
data set. No code page conversion is needed for them. Data set names, index
names, path names and SMS class names are EBCDIC, and the package converts
them.

## Prerequisites

* z/OS 2.4 or later with SMSVSAM running on every LPAR that shares the
  database.
* An SMS storage class with a VSAM RLS CACHESET, passed as `-storclas` (the
  only required flag).
* Read and write access for the user to the database data set name (`-dsn`),
  its alternate index cluster (`-dsn.AIX`) and its path (`-dsn.PATH`).
* The EzNoSQL C API DLL `libigwznsqd64.so` (shipped with z/OS) in the program's
  link or STEPLIB concatenation. `eznosql.Load` resolves the `znsq_*` entry
  points from it.

Reason codes `X'34'`, `X'35'` and `X'36'` are informational. The document or
write result is valid and the caller continues. The example checks for
`RsnMoreDuplicateKeys` and accepts the document. On a system where SMSVSAM is
down, `znsq_create` can succeed but index creation fails with reason code
`X'79'`. IBM's own sample fails the same way in that environment.

## Build and run

```bash
go build
./example-vsamdb -storclas YOURCACHESET [-dsn HLQ.NOSQLDB] [-primary _id]
```

Flags:

* `-storclas NAME`: SMS storage class with a VSAM RLS CACHESET (required).
* `-dsn NAME`: database data set name, default `HLQ.NOSQLDB`.
* `-primary KEY`: primary JSON key name, default `_id`.
* `-alternate KEY`: alternate JSON key name, default `Author`.
* `-maxspace MB`: maximum database size in megabytes, default 5.
* `-keep`: keep the database instead of destroying it at the end.

The program destroys an existing database with the same name at startup and
ignores the result. Add `-keep` to inspect the database with the IBM
`igwvznsq` sample programs instead of destroying it when the program ends.
