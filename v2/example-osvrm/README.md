# OS/VRM example

This example extracts the z/OS version, release and modification level by
reading MVS control blocks in memory. It walks the pointers through the PSA,
the CVT and the ECVT:

```text
PSA+16 (0x10)          -> CVT
CVT-40                 -> CVTPRODN (7 characters)
CVT-32                 -> FMID (7 characters)
CVT+140                -> CVTECVT (4-byte pointer to ECVT)
ECVT+496 (16 characters) ECVTPNAM, product name
ECVT+512 (2 characters)  ECVTPVER, version
ECVT+514 (2 characters)  ECVTPREL, release
ECVT+516 (2 characters)  ECVTPMOD, modification level
```

The character fields are EBCDIC, and the example converts the subset used by
the product fields to ASCII. It also checks the `CVTOSLV1` flag for OS/390 R1
or later before it reads the ECVT fields.

## Build and run

```bash
go build
./example-osvrm
```

Example output on z/OS 3.1:

```text
Product name : z/OS
VRM          : 03.01.00
VRM (short)  : V3R1M0
FMID         : HBB77E0 (SP7.3.1)
```

The example only reads storage and needs no special authority.
