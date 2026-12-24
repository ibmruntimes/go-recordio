# RACF API example

This example loads the AMODE 31 RACF service module `IRRSIM00` with
`utils.LoadMod` and calls the usermap function (`FUNC=3`) for the user ID
`IBMUSER`. It prints the SAF return code, the RACF return code and the RACF
reason code.

Without the required authority you will likely see SAF return code 8, RACF
return code 8 and a reason code such as 16 or 20. See the IBM documentation:

https://www.ibm.com/docs/en/zos/2.5.0?topic=descriptions-r-usermap-irrsim00-map-application-user

All arguments for an AMODE 31 module must reside below 2 GB. The example
allocates the complete parameter list with `utils.Malloc31`, sets up the
standard OS parameter list of 4-byte pointers with the high bit on the last
pointer, converts the user ID to EBCDIC, calls `IRRSIM00` with
`ModuleInfo.Call`, checks the return code, unloads the module and frees the
storage.

## Build and run

```bash
go build -o racfapi
./racfapi
```
