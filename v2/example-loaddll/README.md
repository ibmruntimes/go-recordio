# DWARF DLL example

This example loads the 64-bit CDA DWARF DLL `CDAEQED` with `utils.Dll`. It
resolves all exported functions with `ResolveAll`, lists them, then opens the
current executable as a GOFF module with `dwarf_goff_init_with_PO_filename`. It
walks the DWARF sections with `dwarf_debug_section` and prints the compile unit
headers with `dwarf_next_unit_header`.

## Build and run

```bash
go build
./example-loaddll
./example-loaddll ANOTHER_DLL
```

The optional argument selects a different DLL name. Without it the example
loads `CDAEQED`. The example executable must be a GOFF object that the CDA
DWARF DLL can read, and `CDAEQED` must be available in the DLL search path.
