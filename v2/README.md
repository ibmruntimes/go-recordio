# go-recordio v2

Package `github.com/ibmruntimes/go-recordio/v2` provides record I/O for z/OS and
low-level access to z/OS system services from Go. All active development
happens in `v2/`. The root module is legacy and frozen. See `../README.md` for the v2 quick
start and `../README-v1.md` for the frozen v1 module.

The package targets z/OS only. It uses `//go:build zos`, and its source files
do not build on Linux, Windows or other operating systems.

## Installation

```bash
go get github.com/ibmruntimes/go-recordio/v2
```

```go
import zosrecordio "github.com/ibmruntimes/go-recordio/v2"
```

The package needs Go 1.25 or later.
It calls LE C functions through `runtime.CallLeFuncByPtr` and needs no cgo.

## Record I/O

`Fopen` opens a data set in record mode. Names and modes are Go strings, and
the package adds the null terminator before calling `fopen_a`. Records are byte
slices. The package does no code page conversion; use `utils.EtoA` and
`utils.AtoE` when a record contains EBCDIC or ASCII text.

```go
stream := zosrecordio.Fopen("//'HLQ.TEST.KSDS'", "rb+,type=record")
if stream.Nil() {
    utils.Perror()
    return
}
defer stream.Fclose()

var record [80]byte
for {
    n := stream.Fread(record[:])
    if n <= 0 {
        break
    }
    utils.EtoA(record[:n])
    fmt.Println(string(record[:n]))
}
if err := stream.Ferror(); err != nil {
    log.Println("read error:", err)
}
```

Common modes are `"rb,type=record"`, `"rb+,type=record"` and
`"wb,type=record"`. Sequential data sets and PDS members can also specify DCB
attributes, for example `"rb, lrecl=80, blksize=80, recfm=fb, type=record"`.

### Types and constants

```go
const EOF = -1

type LocOptions int

const (
    Loc_RBA_EQ      LocOptions = iota // locate by RBA
    Loc_KEY_FIRST                     // first record
    Loc_KEY_LAST                      // last record
    Loc_KEY_EQ                        // key equal, forward
    Loc_KEY_EQ_BWD                    // key equal, backward
    Loc_KEY_GE                        // key greater than or equal
    Loc_RBA_EQ_BWD                    // locate by RBA, backward
)

type RecordStream struct {
    // contains an unexported file pointer
}
```

### Functions

```go
func Fopen(fname string, mode string) RecordStream
func Freopen(fname string, mode string, rs RecordStream) RecordStream
func Fdopen(fd uintptr, mode string) RecordStream
func Stdin() RecordStream
func Stdout() RecordStream
func Stderr() RecordStream
```

`Fopen` opens a data set. `Freopen` reuses a `RecordStream` and opens another
name or mode. `Fdopen` wraps an existing file descriptor with the same mode
syntax as `Fopen`. `Stdin`, `Stdout` and `Stderr` return streams for the LE
standard streams.

### Methods

```go
func (rs RecordStream) Nil() bool
func (rs RecordStream) Flocate(key []byte, options LocOptions) int
func (rs RecordStream) Fread(buffer []byte) int
func (rs RecordStream) Fwrite(buffer []byte) int
func (rs RecordStream) Fupdate(buffer []byte) int
func (rs RecordStream) Fdelrec() int
func (rs RecordStream) Feof() bool
func (rs RecordStream) Ferror() error
func (rs RecordStream) Fclose() int
```

* `Nil` reports whether the stream has no valid file pointer.
* `Fread` reads one record and returns the number of bytes read. A short buffer
  truncates the record. Check `Feof` and `Ferror` after the loop because a zero
  return can mean EOF or an error.
* `Fwrite` writes one record. The record size is the length of the slice.
* `Fupdate` replaces the last record read with the contents of the buffer and
  returns the updated record size.
* `Fdelrec` deletes the last record read. Deletion works for KSDS and RRDS.
  ESDS does not support deletion and returns an error.
* `Flocate` positions the stream by key or RBA according to `LocOptions`. It
  returns 0 on success.
* `Feof` reports the EOF indicator, and `Ferror` returns the current error as a
  `syscall.Errno` or `nil`.
* `Fclose` closes the stream and returns 0 on success.

### ESDS notes

A VSAM ESDS (entry-sequenced data set) behaves like a sequential data set with
record I/O. `Fwrite` appends records, `Fread` reads records in order, and
`Flocate(rba, Loc_RBA_EQ)` positions by relative byte address. Pass the RBA as a
right-justified binary value of 4 or 8 bytes. Define the cluster with
`NONINDEXED` in IDCAMS, because `DEFINE CLUSTER` defaults to a KSDS. See
`example-recordio/README.md` and `example-recordio/testesds.go`.

### Async preemption guard

Every record I/O call blocks SIGURG on the calling OS thread while it runs.
This prevents the Go asynchronous preemption signal from interrupting an LE C
call, which could otherwise cause a SIGILL or ABEND on z/OS. The guard is
internal to the package.

## Utility package

`github.com/ibmruntimes/go-recordio/v2/utils` provides the helpers that the
examples use for direct z/OS system calls, DLL loading, AMODE handling and
EBCDIC conversion. It is z/OS only as well. See `utils/README.md` for the full
API reference. The main groups are:

* `Clib`, `Cfunc` and `CfuncEbcdic` call LE library functions and DLL functions.
* `Malloc24`, `Malloc31`, `Malloc64` and `Free` manage storage for AMODE 24 and
  31 callers.
* `LoadMod`, `ModuleInfo.Call` and `ModuleInfo.Free` invoke load modules.
* `utils.Dll` loads DLLs with `dlopen`, resolves symbols and enumerates the
  exported function table.
* `Bpxcall`, `Iefssreq`, the `Ifausage*` functions and the `Smfrt*` SMF
  real-time interface wrappers invoke z/OS assembly and supervisor services.
* `ConvertTypeToSlice`, `ConvertSliceToType` and the related generics overlay
  Go structs on byte slices.
* `EtoA` and `AtoE` convert bytes in place between EBCDIC and ASCII.

## EzNoSQL package

`github.com/ibmruntimes/go-recordio/v2/eznosql` binds the znsq C API of
`libigwznsqd64.so` for JSON VSAMDB databases on z/OS 2.4 or later. Data set
names and SMS class names are EBCDIC. JSON documents, key names and key values
are UTF-8. Reason codes `X'34'`, `X'35'` and `X'36'` are informational and
arrive with valid data. See `eznosql` package documentation and
`example-vsamdb/README.md`.

## Examples

Each directory contains a standalone example. Some examples need extra z/OS
components, so read the README in the directory before running it.

| Directory | Shows |
|---|---|
| `example-cobol` | Calls a 64-bit COBOL DLL with `utils.Dll` and `utils.Cfunc`. |
| `example-cobol-cgo` | Calls the same COBOL DLL with cgo. |
| `example-cobol-cgocb` | Passes a Go callback to a COBOL DLL. |
| `example-cobol-pipe` | Drives an AMODE 31 COBOL calculator over pipes. |
| `example-codepage` | Overrides `utils.EtoA` and `utils.AtoE` with CCSID 037 tables. |
| `example-csvdynl` | Calls CSVDYNL with `utils.Pc31` and lists the current LNKLST. |
| `example-db2` | Loads the DB2 ODBC CLI DLL and runs a query. |
| `example-db2-driver` | Implements a `database/sql` driver named `zos-db2` for DB2 CLI. |
| `example-dvm` | Calls the DVM server module `AVZCLIEN` with a 31-bit parameter list. |
| `example-gskcms64` | Loads GSKCMS64 and exports certificates from a keyring. |
| `example-ieantrt` | Calls the AMODE 31 module IEANTRT to check syslogd. |
| `example-iefssreq` | Calls the IEFSSREQ macro through Go assembly. |
| `example-ifausage` | Uses the IFAUSAGE wrapper (`SVC 109`). |
| `example-smfrt` | Queries, connects, gets, and disconnects SMF in-memory resources with IFAMQRY, IFAMCON, IFAMGET, and IFAMDSC. |
| `example-loaddll` | Loads the CDA DWARF DLL and lists its sections. |
| `example-loadmod` | Loads and calls AMODE 24, 31 and 64 load modules. |
| `example-osvrm` | Reads CVT and ECVT control blocks to print the z/OS VRM. |
| `example-pstree` | Calls BPX4GTH to print a process tree. |
| `example-racfapi` | Calls the AMODE 31 module IRRSIM00. |
| `example-recordio` | Record I/O examples for VSAM, PDS, ESDS and batch mode. |
| `example-vsamdb` | Uses the EzNoSQL JSON VSAMDB API. |

Build a single example from `v2/`:

```bash
go build ./example-osvrm
```

`example-recordio` contains several programs that share one directory, so build
each file on its own:

```bash
cd example-recordio
go build test.go
go build testpds.go
go build testpdsdd.go
go build testesds.go
```

The cgo COBOL examples need the COBOL DLLs from their `dotest` scripts. The
`example-recordio` batch programs are meant to run as JCL jobs and need the
JCL from `gobatch.jcl`.

Run the package test on z/OS:

```bash
go test .
```

## Batch mode

Batch execution of Go programs is not officially supported. The `batch1.go`
and `batch2.go` examples show how to read SYSIN and write SYSPRINT with record
I/O from a z/OS batch job. They are demonstrations, not a supported runtime
mode.

## License

BSD style. See `LICENSE` in this directory.
