# SMF real-time interface example

This program calls the four SMF real-time interface services through the
`v2/utils` SMF bindings:

1. `IFAMQRY` lists the SMF in-memory resources visible to the caller.
2. `IFAMCON` connects to one resource and returns a 16-byte token.
3. `IFAMGET` reads SMF records in a loop with a 32,768-byte buffer and the
   multi-record and non-blocking flags.
4. `IFAMDSC` disconnects using the token.

The control-block call method resolves each service through CVT, SMCA, and the
entry point descriptor. The caller supplies 64-bit addresses in the
three-entry OS parameter list, and the assembly layer provides a per-call DSA
in R13.

Run on z/OS:

```sh
cd v2
go build -o /tmp/example-smfrt ./example-smfrt
/tmp/example-smfrt
/tmp/example-smfrt YOUR.RESOURCE.NAME
```

If SMFPRMxx defines in-memory resources, the program uses the first resource
returned by `IFAMQRY` unless a name is given on the command line. Otherwise it
tries `IFASMF.INMEM`.
