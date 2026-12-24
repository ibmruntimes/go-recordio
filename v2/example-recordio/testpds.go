// Copyright 2021 The Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// testpds reads records from a PDS member, a sequential data set or a
// VSAM data set and prints them in ASCII.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	zosrecordio "github.com/ibmruntimes/go-recordio/v2"
	"github.com/ibmruntimes/go-recordio/v2/utils"
)

func main() {
	// Ignore async I/O signals so record I/O is not interrupted by SIGIOERR.
	signal.Ignore(syscall.SIGIOERR)

	path := flag.String("i", "//'SYS1.MACLIB(EXCP)'", "data set member, for example \"//'SYS1.MACLIB(EXCP)'\"")
	options := flag.String("t", "rb, lrecl=80, blksize=80, recfm=fb, type=record", "fopen options, for example \"rb, lrecl=80, blksize=80, recfm=fb, type=record\"")
	flag.Parse()

	fh := zosrecordio.Fopen(*path, *options)
	if fh.Nil() {
		utils.Perror()
		os.Exit(1)
	}
	defer fh.Fclose()

	var line [32768]byte
	n := fh.Fread(line[:])
	for n > 0 {
		data := line[:n]
		utils.EtoA(data)
		fmt.Printf("%s\n", string(data))
		n = fh.Fread(line[:])
	}
	if err := fh.Ferror(); err != nil {
		fmt.Fprintln(os.Stderr, "read error:", err)
		os.Exit(1)
	}
}
