// Copyright 2021 The Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// batch2 redirects Go standard output and standard error to pipes and copies
// the captured lines to SYSPRINT and SYSTERM with record I/O. Build it, copy
// it into a PDSE and run it with a job like gobatch.jcl with PGM=BATCH2.
package main

import (
	"bufio"
	"fmt"
	"os"
	"sync"
	"syscall"

	"github.com/ibmruntimes/go-recordio/v2"
	"github.com/ibmruntimes/go-recordio/v2/utils"
)

func readPipe(wg *sync.WaitGroup, r *os.File, out zosrecordio.RecordStream) {
	defer wg.Done()
	defer r.Close()
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		data := []byte(scanner.Text() + "\n")
		utils.AtoE(data)
		out.Fwrite(data)
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("pipe read error:", err)
	}
}

func redirect(wg *sync.WaitGroup, target int, out zosrecordio.RecordStream) error {
	r, w, err := os.Pipe()
	if err != nil {
		return err
	}
	if err := syscall.Close(target); err != nil {
		r.Close()
		w.Close()
		return err
	}
	nfd := utils.Dup2(w.Fd(), uintptr(target))
	if nfd != uintptr(target) {
		r.Close()
		w.Close()
		return fmt.Errorf("dup2 to fd %d failed, got %d", target, nfd)
	}
	// Close our copy of the write end; the duplicated descriptor keeps the
	// pipe open until it is closed in main.
	w.Close()
	wg.Add(1)
	go readPipe(wg, r, out)
	return nil
}

func main() {
	// Save the original stdout and stderr before redirecting the descriptors,
	// so the reader goroutines can write captured lines to SYSPRINT/SYSTERM.
	savedOut, err := syscall.Dup(1)
	if err != nil {
		fmt.Println("dup stdout:", err)
		os.Exit(1)
	}
	savedErr, err := syscall.Dup(2)
	if err != nil {
		fmt.Println("dup stderr:", err)
		os.Exit(1)
	}
	outStream := zosrecordio.Fdopen(uintptr(savedOut), "wb,type=record")
	errStream := zosrecordio.Fdopen(uintptr(savedErr), "wb,type=record")
	if outStream.Nil() || errStream.Nil() {
		utils.Perror()
		fmt.Println("Fdopen of saved stdout/stderr failed")
		os.Exit(1)
	}

	var wg sync.WaitGroup
	if err := redirect(&wg, 2, errStream); err != nil {
		fmt.Println("redirect stderr:", err)
		os.Exit(1)
	}
	if err := redirect(&wg, 1, outStream); err != nil {
		fmt.Println("redirect stdout:", err)
		os.Exit(1)
	}

	println("Hello World")
	println("Redirecting Go output to SYSPRINT and SYSTERM")

	// Close the redirected descriptors so the readers see EOF, wait for the
	// lines to be copied, then close the record streams.
	syscall.Close(2)
	syscall.Close(1)
	wg.Wait()
	outStream.Fclose()
	errStream.Fclose()
}
