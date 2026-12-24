# COBOL DLL example with a Go callback

This example calls a 64-bit COBOL DLL that invokes a Go callback. `CblCallback`
is exported with cgo and passed to COBOL as a function pointer. COBOL calls it
through `CALL fp USING BY value p, cnt`. The callback switches the thread to
ASCII mode, prints and dumps the bytes, then restores EBCDIC mode before it
returns to COBOL.

## Prerequisites

* The z/OS COBOL compiler driver `cob2`, or the precompiled objects in
  `../cobol-objs`.
* COBOL must run in EBCDIC mode and Go must run in ASCII mode.

## Build and run

```bash
./dotest
```

The script compiles `xd2c.cbl`, links `XD2DLL`, then builds and runs
`example-cobol-cgocb`. When `cob2` is not available, the script extracts the
precompiled objects from `../cobol-objs`.
