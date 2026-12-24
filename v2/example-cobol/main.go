package main

import (
	"fmt"
	"log"
	"os"
	"runtime"
	"unsafe"

	"github.com/ibmruntimes/go-recordio/v2/utils"
)

func foo() {
	var dll utils.Dll
	var e error
	if len(os.Args) > 1 {
		e = dll.Open(os.Args[1])
	} else {
		e = dll.Open("./XDDLL")
	}
	if e != nil {
		pc, fn, line, _ := runtime.Caller(1)
		log.Fatalf("[FATAL] %s [%s:%s:%d]", e, runtime.FuncForPC(pc).Name(), fn, line)
	}
	defer func() {
		dll.Close()
	}()
	dll.ResolveAll()
	fmt.Printf("The list of functions we found in the DLL\n")
	for k, v := range dll.Symbols {
		fmt.Printf("%s -> @%x\n", k, v)
	}
	fn, e := dll.Sym("XDUMP")
	if e != nil {
		pc, fn, line, _ := runtime.Caller(1)
		log.Fatalf("[FATAL] %s [%s:%s:%d]", e, runtime.FuncForPC(pc).Name(), fn, line)
	}
	// Data to pass to COBOL. XDUMP displays the bytes, so they are left in
	// ASCII. Keep data alive across the call because data is passed as a uintptr.
	data := []byte("Hello World")

	runtime.LockOSThread() // lock thread
	defer runtime.UnlockOSThread()
	utils.ThreadEbcdicMode() // COBOL must run in EBCDIC
	defer utils.ThreadAsciiMode()
	ret := utils.Cfunc(fn, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)))
	runtime.KeepAlive(data)
	fmt.Printf("Call COBOL XDUMP returns %d\n", ret)
}
func main() {
	foo()
}
