# CSVDYNL example

This example uses the MVS macro CSVDYNL to retrieve the current LNKLST
concatenation. `utils.Pc31` calls the CSVDYNL PC routine with a 31-bit
parameter list and an answer area. The example prints the LNKLST name and each
data set with its volume, AFP flag and SMS flag.

CSVDYNL is described in the IBM documentation:
https://www.ibm.com/docs/en/zos/3.1.0?topic=services-requestlist-option-csvdynl

## Build and run

```bash
go build
./example-csvdynl
```

If the answer area is too small, CSVDYNL returns RC 4 and reason code X'403'
with the required length. The example reallocates the answer area and retries.
