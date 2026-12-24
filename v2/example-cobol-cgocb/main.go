package main

/*
#cgo LDFLAGS: XD2DLL.x
#include <stdlib.h>
#include <stdio.h>

typedef void (*callback_t)(char*, int);
extern int XDUMP2C(callback_t cb, char* str, int len);
extern void CblCallback(char * str, int len);

*/
import "C"

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/ibmruntimes/go-recordio/v2/utils"
)

//export CblCallback
func CblCallback(cstr *C.char, length C.int) {
	utils.ThreadAsciiMode()
	defer utils.ThreadEbcdicMode()
	str := C.GoStringN(cstr, length)
	fmt.Printf("Call from COBOL (%d bytes): %q\n", int(length), str)
	runtime.HexDump(uintptr(unsafe.Pointer(cstr)), uintptr(length))
}

func main() {
	str := "hello world"
	cstr := C.CString(str)
	defer C.free(unsafe.Pointer(cstr))
	cb := unsafe.Pointer(C.CblCallback)
	runtime.LockOSThread() // lock thread
	defer runtime.UnlockOSThread()
	utils.ThreadEbcdicMode() // COBOL must run in EBCDIC
	defer utils.ThreadAsciiMode()
	ret := C.XDUMP2C((C.callback_t)(cb), cstr, C.int(len(str)))
	fmt.Printf("Call COBOL XDUMP2C returns %d\n", ret)
}
