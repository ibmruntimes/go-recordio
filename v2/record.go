// Copyright 2021 The Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build zos
// +build zos

// Package zosrecordio provides record I/O for VSAM data sets, PDS members and
// sequential data sets on z/OS. It calls the LE C stdio record interface
// (fopen, fread, fwrite, fupdate, fdelrec, flocate) without cgo.
package zosrecordio

import (
	"runtime"
	"syscall"
	"unsafe"

	"github.com/ibmruntimes/go-recordio/v2/utils"
)

const EOF = -1

type LocOptions int // Flocate Options

const (
	Loc_RBA_EQ LocOptions = iota
	Loc_KEY_FIRST
	Loc_KEY_LAST
	Loc_KEY_EQ
	Loc_KEY_EQ_BWD
	Loc_KEY_GE
	Loc_RBA_EQ_BWD
)

type sigset uint64

// sigblock_SIGURG is a sigset with only SIGURG specified.
var sigblock_SIGURG sigset = sigset(1<<63) >> (syscall.SIGURG - 1)

const (
	SIG_BLOCK   = 0
	SIG_UNBLOCK = 1
	SIG_SETMASK = 2
)

// RecordStream holds a stream identifier
type RecordStream struct {
	s uintptr
}

// Nil reports whether the stream has no valid file pointer.
func (rs RecordStream) Nil() bool {
	return rs.s == 0
}

// Fopen opens fname with the given mode and returns a RecordStream.
// Both strings are null terminated before the call to fopen_a.
func Fopen(fname string, mode string) (rs RecordStream) {
	fnameBytes := []byte(fname + "\x00")
	modeBytes := []byte(mode + "\x00")
	cleanup := disableAsyncPreempt()
	defer cleanup()
	ret := runtime.CallLeFuncByPtr(runtime.XplinkLibvec+utils.SYS___FOPEN_A<<4, //fopen
		[]uintptr{uintptr(unsafe.Pointer(&fnameBytes[0])),
			uintptr(unsafe.Pointer(&modeBytes[0]))})
	rs.s = ret
	return rs
}

// Freopen behaves the same as Fopen, but reuses a previously used
// RecordStream.
func Freopen(fname string, mode string, rs RecordStream) (rso RecordStream) {
	fnameBytes := []byte(fname + "\x00")
	modeBytes := []byte(mode + "\x00")
	cleanup := disableAsyncPreempt()
	defer cleanup()
	ret := runtime.CallLeFuncByPtr(runtime.XplinkLibvec+utils.SYS___FREOPEN_A<<4, //freopen
		[]uintptr{uintptr(unsafe.Pointer(&fnameBytes[0])),
			uintptr(unsafe.Pointer(&modeBytes[0])),
			rs.s})
	rso.s = ret
	return rso
}

// Fdopen creates a RecordStream from an open file descriptor, using the same
// mode syntax as Fopen (for example "rb,type=record").
func Fdopen(fd uintptr, mode string) (rs RecordStream) {
	modeBytes := []byte(mode + "\x00")
	cleanup := disableAsyncPreempt()
	defer cleanup()
	ret := runtime.CallLeFuncByPtr(runtime.XplinkLibvec+utils.SYS___FDOPEN_A<<4,
		[]uintptr{fd, uintptr(unsafe.Pointer(&modeBytes[0]))})
	rs.s = ret
	return rs
}

// Flocate locates a record by key using the given LocOptions.
// It returns 0 on success and a non-zero value otherwise.
func (rs RecordStream) Flocate(key []byte, options LocOptions) int {
	cleanup := disableAsyncPreempt()
	defer cleanup()
	ret := runtime.CallLeFuncByPtr(runtime.XplinkLibvec+utils.SYS_FLOCATE<<4, //flocate
		[]uintptr{rs.s,
			uintptr(unsafe.Pointer(&key[0])),
			uintptr(len(key)), uintptr(options)})
	return int(ret)
}

// Fread reads a record.
// If the buffer is not big enough, the record is truncated.
// The actual number of bytes read is returned.
func (rs RecordStream) Fread(buffer []byte) int {
	cleanup := disableAsyncPreempt()
	defer cleanup()
	ret := runtime.CallLeFuncByPtr(runtime.XplinkLibvec+utils.SYS___FREAD_A<<4, //fread
		[]uintptr{uintptr(unsafe.Pointer(&buffer[0])),
			uintptr(1),
			uintptr(len(buffer)),
			rs.s})
	return int(ret)
}

// Fdelrec deletes the last read record.
// It returns 0 on success and a non-zero value otherwise.
// Delete is supported for KSDS and RRDS, not for ESDS.
func (rs RecordStream) Fdelrec() int {
	cleanup := disableAsyncPreempt()
	defer cleanup()
	ret := runtime.CallLeFuncByPtr(runtime.XplinkLibvec+utils.SYS_FDELREC<<4, //fdelrec
		[]uintptr{rs.s})
	return int(ret)
}

// Feof reports whether the EOF indicator is set for the stream.
func (rs RecordStream) Feof() bool {
	cleanup := disableAsyncPreempt()
	defer cleanup()
	ret := runtime.CallLeFuncByPtr(runtime.XplinkLibvec+utils.SYS_FEOF<<4, //feof
		[]uintptr{rs.s})
	return int(ret) != 0
}

// Ferror returns the current error status of the stream, or nil.
func (rs RecordStream) Ferror() error {
	cleanup := disableAsyncPreempt()
	defer cleanup()
	ret := runtime.CallLeFuncByPtr(runtime.XplinkLibvec+utils.SYS_FERROR<<4, //feerror
		[]uintptr{rs.s})
	if int(ret) == 0 {
		return nil
	} else {
		return syscall.Errno(ret)
	}
}

// Fupdate updates the last read record with the contents of buffer.
// It returns the size of the updated record.
func (rs RecordStream) Fupdate(buffer []byte) int {
	cleanup := disableAsyncPreempt()
	defer cleanup()
	ret := runtime.CallLeFuncByPtr(runtime.XplinkLibvec+utils.SYS_FUPDATE<<4, //fupdate
		[]uintptr{uintptr(unsafe.Pointer(&buffer[0])),
			uintptr(len(buffer)),
			rs.s})
	return int(ret)
}

// Fwrite writes one record contained in buffer to the rs stream.
// It returns the number of bytes written.
// The size of the record is the size of the slice.
func (rs RecordStream) Fwrite(buffer []byte) int {
	cleanup := disableAsyncPreempt()
	defer cleanup()
	ret := runtime.CallLeFuncByPtr(runtime.XplinkLibvec+utils.SYS___FWRITE_A<<4, //fwrite
		[]uintptr{uintptr(unsafe.Pointer(&buffer[0])),
			uintptr(1),
			uintptr(len(buffer)),
			rs.s})
	return int(ret)
}

// Fclose closes the stream. Returns 0 if successful, otherwise EOF.
func (rs RecordStream) Fclose() int {
	cleanup := disableAsyncPreempt()
	defer cleanup()
	ret := runtime.CallLeFuncByPtr(runtime.XplinkLibvec+utils.SYS_FCLOSE<<4, //fclose
		[]uintptr{rs.s})
	return int(ret)
}

// Stdin returns a RecordStream for standard input.
func Stdin() (rs RecordStream) {
	rs.s = stdio_filep(0)
	return rs
}

// Stdout returns a RecordStream for standard output.
func Stdout() (rs RecordStream) {
	rs.s = stdio_filep(1)
	return rs
}

// Stderr returns a RecordStream for standard error.
func Stderr() (rs RecordStream) {
	rs.s = stdio_filep(2)
	return rs
}

func stdio_filep(fd int32) uintptr {
	return uintptr(*(*uint64)(unsafe.Pointer(uintptr(*(*uint64)(
		unsafe.Pointer(uintptr(*(*uint64)(unsafe.Pointer(uintptr(
			uint64(*(*uint32)(unsafe.Pointer(uintptr(1208)))) + 80))) +
			uint64((fd+2)<<3))))))))
}

// disableAsyncPreempt locks OS thread and blocks SIGURG signal on the current thread to prevent from receiving asynchronous preemption signal.
// Returns a function which should be called after the critical section is finished (usually via [defer]).
func disableAsyncPreempt() func() {
	runtime.LockOSThread()
	var origset sigset
	runtime.EnterSyscall()
	runtime.CallLeFuncByPtr(runtime.XplinkLibvec+syscall.SYS_PTHREAD_SIGMASK<<4, []uintptr{uintptr(SIG_BLOCK), uintptr(unsafe.Pointer(&sigblock_SIGURG)), uintptr(unsafe.Pointer(&origset))})
	runtime.ExitSyscall()
	return func() {
		runtime.EnterSyscall()
		runtime.CallLeFuncByPtr(runtime.XplinkLibvec+syscall.SYS_PTHREAD_SIGMASK<<4, []uintptr{uintptr(SIG_SETMASK), uintptr(unsafe.Pointer(&origset)), uintptr(unsafe.Pointer(nil))})
		runtime.ExitSyscall()
		runtime.UnlockOSThread()
	}
}
