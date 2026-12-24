# GSKCMS64 example

This example loads the 64-bit GSKCMS API DLL `GSKCMS64` with `utils.Dll`. It
opens the keyring `*AUTH*/*`, gets the record labels in the keyring, exports
each certificate as base64 DER and prints the result. The example maps common
GSK return codes to names with the `errmap` table.

## Prerequisites

* The `GSKCMS64` DLL.
* Permission to open the keyring. Without access you may see SAF or RACF
  failures, or a GSK error such as `0x03353017 CMSERR_ACCESS_DENIED`.

You may need to permit access like this:

```text
RDEFINE CSFSERV profile-name UACC(NONE)
PERMIT profile-name CLASS(CSFSERV) ID(your-userid) ACCESS(READ)
```

## Build and run

```bash
go build
./example-gskcms64
```

The expected output is a list of CA certificate labels on the system, with the
base64 encoded certificate after each label.
