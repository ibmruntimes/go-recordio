# IEFSSREQ example

This example calls the MVS macro IEFSSREQ to request subsystem version
information for the master subsystem. It implements the request through Go
assembly in `utils/utils.s` with `IefssreqX`. `utils.Iefssreq` locates the
IEFSSREQ entry point through the CVT and calls it with `SAM31` and `SAM64`
around the branch.

The macro is AMODE 31 and requires all arguments below the 2 GB bar. The
example puts the SSOB, SSIB, SSVI and DSA work area in one `utils.Malloc31`
block and sets the high bit on the last parameter pointer.

IEFSSREQ is an MVS macro described in:
https://www.ibm.com/docs/en/zos/2.5.0?topic=subsystem-making-request-iefssreq-macro

## Build and run

```bash
go build -o iefssreq
./iefssreq
```

The example requests function 54, subsystem version information, and prints the
version string, FMID and subsystem name.

Implementation steps:

1. Allocate the `PLIST`, SSOB, SSIB and SSVI structures below the bar with
   `utils.Malloc31`.
2. Set the structure identifiers, lengths and function code, and convert the
   character identifiers to EBCDIC.
3. Set up the standard OS parameter list with 4-byte pointers and the high bit
   on the last pointer.
4. Call `utils.Iefssreq`.
5. Check the return code and print the SSVI fields.
