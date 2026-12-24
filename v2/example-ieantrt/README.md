# IEANTRT example

This example loads the AMODE 31 module `IEANTRT` with `utils.LoadMod` and calls
it to determine whether `syslogd` is active. It builds an IEANT token parameter
list with the token name `EZBSYSLOGD`, calls the module with `ModuleInfo.Call`,
checks the return code and the token return code, then unloads the module.

All arguments passed to an AMODE 31 module must reside below 2 GB. The example
allocates the complete parameter block with `utils.Malloc31`, converts character
arguments to EBCDIC and sets the high bit on the last pointer in the OS
parameter list.

## Build and run

```bash
go build -o ieantrt
./ieantrt
```

The output reports the token value as hex bytes and prints `SYSLOGD is ACTIVE`
or `SYSLOGD is NOT ACTIVE`.
