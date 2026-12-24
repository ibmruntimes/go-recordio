# IFAUSAGE example

This example demonstrates the IFAUSAGE wrapper in `utils`. It sends
`REQUEST=STATUS`, registers a sample product with `IfausageRegister`, prints the
return code and the 8-byte product token, and sends `REQUEST=DEREGISTER` with
the token when registration succeeds.

The wrapper allocates the 104-byte parameter block and the product token in
31-bit storage with `utils.Malloc31`, converts the character fields to EBCDIC
and calls `IfausageX`. `IfausageX` checks the SMF data collection state through
`CVT` -> `SMCA` byte 196 bit `0x04` before it invokes `SVC 109` with router
subcode 25. A return code of 16 means that SMF data collection or IFAUSAGE is
not active.

## Prerequisites

* SMF data collection and IFAUSAGE usage tracking must be enabled and the user
  must be authorized to call IFAUSAGE. On a system without usage tracking the
  example prints a non-zero return code and does not deregister.

## Build and run

```bash
go build
./example-ifausage
```
