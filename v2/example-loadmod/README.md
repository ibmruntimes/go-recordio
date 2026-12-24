# Load module example

This example calls user assembly programs with AMODE 24, 31 and 64. The three
assembly programs `a24.asm`, `a31.asm` and `a64.asm` print their arguments and
a separator to the system console with WTO, then return a code.

The Go program loads each module with `utils.LoadMod` and calls it with
`ModuleInfo.Call`. The AMODE 24 and 31 parameter lists are allocated below the
bar with `utils.Malloc24` and `utils.Malloc31`. The AMODE 64 module receives a
parameter list of two 64-bit pointers. The program captures WTO output through
the `_BPXK_JOBLOG` environment variable, which is set to a pipe file descriptor,
and prints the decoded lines.

## Prerequisites

* `as` and `ld` on the z/OS system to assemble and link the `.asm` files.
* `tsocmd` to allocate the PDSE.
* A `STEPLIB` search order that includes the created PDSE.

## Build and run

```bash
./dotest
```

The script builds `loadmod`, assembles and links `a24`, `a31` and `a64`,
allocates `${USER}.GOTEST.PDSE`, copies the modules into the PDSE with
`cp -X`, runs `loadmod` with the PDSE on STEPLIB and deletes the PDSE. Adjust
or remove the PDSE steps in `dotest` if your environment restricts TSO
commands.
