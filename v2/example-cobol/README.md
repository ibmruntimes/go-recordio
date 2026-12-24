# COBOL DLL example

This example calls the 64-bit COBOL DLL `XDDLL` from Go without cgo. It loads
the DLL with `utils.Dll`, resolves `XDUMP` and calls it with `utils.Cfunc` while
the thread runs in EBCDIC mode. `XDUMP` prints a hex dump with the ASCII and
EBCDIC interpretation of each 16-byte line.

## Prerequisites

* The z/OS COBOL compiler driver `cob2`, or the precompiled objects in
  `../cobol-objs`.
* COBOL must run in EBCDIC mode and Go must run in ASCII mode.

## Build and run

```bash
./dotest
```

The script finds a COBOL installation under `/usr/lpp/IBM/cobol`, compiles
`xd.cbl` and links `XDDLL`, then builds and runs `example-cobol`. When `cob2`
is not available, the script calls `../cobol-objs/extract.sh` and uses the
precompiled DLL.

`example-cobol` takes an optional DLL name as its first argument. The default
name is `./XDDLL`.
