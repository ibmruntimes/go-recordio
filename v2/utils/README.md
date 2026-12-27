# utils

`github.com/ibmruntimes/go-recordio/v2/utils` provides z/OS helper functions
for record I/O callers and for direct system access from Go. The package
targets z/OS only and has a `//go:build zos` constraint.

## Package contents

### LE and DLL calls

* `Clib(offset uintptr, parms ...uintptr) uintptr`
  Calls an LE library vector entry. Pass the raw offset from
  `libvec_zos.go`. `Clib` shifts the offset by 4 before it adds the offset to
  `runtime.XplinkLibvec`.
* `Cfunc(funcptr uintptr, parms ...uintptr) uintptr`
  Calls a function pointer with the LE XPLINK calling convention.
* `CfuncEbcdic(funcptr uintptr, parms ...uintptr) uintptr`
  Locks the OS thread, switches the thread to EBCDIC mode, calls the function,
  restores ASCII mode and unlocks the thread.
* `ThreadAsciiMode()` and `ThreadEbcdicMode()`
  Set the LE execution mode for the current OS thread. Callers that switch
  modes manually must lock the goroutine to its thread with
  `runtime.LockOSThread`.
* `ToCStringPointer(str string) uintptr`
  Returns a pointer to a null-terminated temporary copy of a Go string. Use it
  only for the duration of a call.

`runtime.CallLeFuncByPtr(runtime.XplinkLibvec+offset<<4, ...)` is the direct
form used by `v2/record.go`. `utils.Clib` expects the unshifted raw offset.

### Storage

* `Malloc24(size int) unsafe.Pointer`
  Allocates zero-filled storage below 16 MB.
* `Malloc31(size int) unsafe.Pointer`
  Allocates zero-filled storage below 2 GB.
* `Malloc64(size int) unsafe.Pointer`
  Allocates zero-filled storage on the normal heap.
* `Free(ptr unsafe.Pointer)`
  Frees storage allocated by one of the `Malloc` functions.

Check the returned pointer before use. The allocation functions return `nil`
when the allocation fails.

### Code page conversion

* `EtoA(record []byte)`
  Converts a byte slice in place from EBCDIC to ASCII.
* `AtoE(record []byte)`
  Converts a byte slice in place from ASCII to EBCDIC.

`EtoA` and `AtoE` are package variables that default to the LE `__e2a_l` and
`__a2e_l` functions. A program can replace them with custom conversion
functions, as `example-codepage` shows. Replacement affects all callers in the
process, so do not swap the tables while other goroutines convert data.

### Struct and slice helpers

* `ConvertStringToSlice(s string, bi []byte) []byte`
  Copies `s` into `bi` and appends a null terminator. It returns an empty slice
  when `bi` is too small.
* `ConvertTypeToSlice[T any](i T) []byte`
  Returns a byte slice that shares storage with the object that `i` points to.
  The slice length is the size of the pointed-to type.
* `ConvertSliceToType[T any](bi []byte) (*T, int)`
  Returns a pointer of type `*T` that shares storage with `bi`, and the size of
  `T`.
* `ConvertSliceToTypes[T1, T2 any](bi []byte) (*T1, *T2)`
  Overlays two types contiguously on `bi`.
* `ConvertSliceToTypes3[T1, T2, T3 any](bi []byte) (*T1, *T2, *T3)`
  Overlays three types contiguously on `bi`.

The overlay helpers do not copy data and do not check that the slice is large
enough. Keep the slice alive while the pointers are in use.

### System calls and assembly wrappers

* `Bpxcall(plist []unsafe.Pointer, bpx_offset int64)`
  Calls a USS assembler service through the BPX vector table.
* `Iefssreq(parm unsafe.Pointer, dsa unsafe.Pointer) uintptr`
  Calls the IEFSSREQ macro with a parameter list and a work area.
* `Pc31(pcno uintptr, parm unsafe.Pointer) (rc uintptr, rn uintptr)`
  Calls an AMODE 31 PC routine such as CSVDYNL.
* `Svc8(r0 unsafe.Pointer, r1 uintptr) (rr0 unsafe.Pointer, rr1 uintptr, rr15 uintptr)`
  Calls SVC 8 to load a module.
* `Svc9(EntryPointName unsafe.Pointer) uintptr`
  Calls SVC 9 to delete a load module.
* `Deref(ptr uintptr) (value uintptr, error uintptr)`
  Reads a fullword from storage and returns an error code when the address is
  not accessible.
* `Perror()`
  Prints the current errno message with `perror`.
* `Dup2(oldfd uintptr, newfd uintptr) uintptr`
  Duplicates a file descriptor with `dup2`.

### Load modules

* `LoadMod(name string) *ModuleInfo`
  Loads a load module with SVC 8. It returns `nil` when the load fails.
* `ModuleInfo.Call(plist uintptr) uintptr`
  Calls the loaded module with the AMODE recorded at load time and returns the
  module return code.
* `ModuleInfo.Free()`
  Deletes the module with SVC 9 and frees its `ModuleInfo`.

The `Amode24`, `Amode31` and `Amode64` constants identify the module AMODE.
`Thunk24` builds the AMODE switch stub for 24-bit modules. Set `Trace` to true
to print load, call and free details.

### DLL loader

```go
type Dll struct {
    Dllname  string
    Handle   uintptr
    Count    uint32
    TablePtr uintptr
    Symbols  map[string]uintptr
    Valid    bool
}
```

* `Open(name string) error`
  Loads a DLL with `dlopen_a` and reads its export table.
* `Close() error`
  Closes the DLL with `dlclose`.
* `Sym(fn string) (uintptr, error)`
  Resolves one function with `dlsym_a`.
* `ResolveAll() error`
  Enumerates every exported function name into `Symbols`.
* `Error() string`
  Returns the current `dlerror` message.
* `LeFuncName(funcptr uintptr) string`
  Decodes a function name from an LE function descriptor.

Use `Cfunc` to call a resolved function pointer. Call `CfuncEbcdic` instead
when the DLL requires an EBCDIC execution mode.

### IFAUSAGE

The IFAUSAGE wrappers invoke the IFAUSAGE macro through `SVC 109` with router
subcode 25. `IfausageX` first checks the SMF data collection state through
`CVT` -> `SMCA` byte 196 bit `0x04`. `NewIfausageWorkArea` allocates the
104-byte parameter block and the product token in 31-bit storage.

* `IfausageStatus() (uintptr, error)`
  Sends `REQUEST=STATUS`.
* `IfausageRegister(opts IfausageOptions) (uintptr, [8]byte, error)`
  Sends `REQUEST=REGISTER` and returns the product token when the return code
  is zero.
* `IfausageDeregister(prtoken [8]byte) (uintptr, error)`
  Sends `REQUEST=DEREGISTER` with the saved product token.
* `Ifausage(opts IfausageOptions) (uintptr, [8]byte, error)`
  Sends any request selected by `IfausageOptions.Request`.

The option constants cover the request types, domains, scopes, data formats,
unauthorized service levels and flags. Character fields are padded and
converted to EBCDIC before the call.

### SMF real-time interface

The `Smfrt*` functions call the four SMF real-time interface services:
`IFAMQRY`, `IFAMCON`, `IFAMGET`, and `IFAMDSC`. `SmfrtCallX` locates each
AMODE 64 entry point through CVT, SMCA, the vector table, and the entry point
descriptor, then calls it with a three-address parameter list. It uses a
per-call 31-bit DSA in R13 and restores the Go register state afterward.

Parameter blocks:

* `SmfrtCNPB` (106 bytes) is the IFAMCON connection parameter block.
  `SmfrtInitCNPB` converts the resource name to EBCDIC and pads it with blanks.
* `SmfrtGTPB` (64 bytes) is the IFAMGET get parameter block. The buffer must be
  at least 32,768 bytes. Flags are `SmfrtGtpbMultiRec` (`0x80`),
  `SmfrtGtpbEarly30Sub5` (`0x20`), and `SmfrtGtpbNonBlocking` (`0x10`).
* `SmfrtDSPB` (24 bytes) is the IFAMDSC disconnect parameter block.
* `SmfrtQRPB` (32 bytes) is the IFAMQRY query parameter block.
  `SmfrtQrpbExtendedTypes` (`0x8000`) requests the 288-byte extended resource
  entries. Standard entries are 68 bytes.

Functions:

* `SmfrtIfamqry(qrpb *SmfrtQRPB) (rc, rsn uint32, err error)`
* `SmfrtIfamcon(cnpb *SmfrtCNPB) (rc, rsn uint32, err error)`
* `SmfrtIfamget(gtpb *SmfrtGTPB) (rc, rsn uint32, err error)`
* `SmfrtIfamdsc(dspb *SmfrtDSPB) (rc, rsn uint32, err error)`
* `SmfrtParseInMemResources(buffer []byte, returnedIMRs uint32, extendedTypes bool) []SmfrtResource`
  decodes the IFAMQRY output and converts resource names from EBCDIC to ASCII.

Return and reason code constants use the `SmfrtRet*` and `SmfrtRsn*` prefix.

## Regenerating libvec offsets

`libvec_zos.go` contains the LE library vector offsets used by this package and
by `v2/record.go`. The offsets depend on the z/OS release. Run the generator on
the target z/OS system:

```bash
go run mklibvec.go
```

The generator reads `//'CEE.SCEELIB(CELQS003)'` and writes `libvec_zos.go`.
To run the generator on another system, save the member as a text file and use:

```bash
go run mklibvec.go -i CELQS003.txt -o libvec_zos.go
```
