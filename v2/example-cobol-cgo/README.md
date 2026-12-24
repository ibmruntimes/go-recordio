# COBOL DLL example with cgo

This example calls the 64-bit COBOL DLL `XDDLL` with cgo. The cgo preamble
declares `XDUMP` and links `XDDLL.x`. The Go code locks the OS thread, switches
it to EBCDIC mode, calls `C.XDUMP`, and restores ASCII mode.

## Prerequisites

* The z/OS COBOL compiler driver `cob2`, or the precompiled objects in
  `../cobol-objs`.
* COBOL must run in EBCDIC mode.

## Build and run

```bash
./dotest
```

The script builds `XDDLL` with `cob2`, then builds and runs `example-cobol-cgo`.
When `cob2` is not available, the script calls `../cobol-objs/extract.sh` and
uses the precompiled DLL. The Go link step needs `XDDLL.x` from the COBOL link.
