# Custom code page conversion

This example shows how to replace `utils.EtoA` and `utils.AtoE` with custom
conversion tables. The built-in functions call the LE conversion routines. The
example installs tables for CCSID 037 and prints the full 256-byte table before
and after conversion with both the default and the custom tables.

## Build and run

```bash
go build
./example-codepage
```

The first conversion uses the default LE mapping, which is CCSID 1047 to 819
on a typical z/OS system. The second conversion uses the example tables for
CCSID 037 to 819.

Replacing `utils.EtoA` and `utils.AtoE` changes the conversion for all callers
in the process. Do not replace them while other goroutines convert data.
