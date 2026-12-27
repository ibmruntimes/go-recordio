// Copyright 2026 The Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// testpdsdd allocates a PDS to a DD name with the go-dynalloc package and
// reads a member through that DD with record I/O. The LE fopen DD path is
// //DD:ddname(member).
package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/ccw-1/go-dynalloc"
	zosrecordio "github.com/ibmruntimes/go-recordio/v2"
	"github.com/ibmruntimes/go-recordio/v2/utils"
)

func run() error {
	dd := flag.String("dd", "PDSDD", "ddname to allocate")
	dsn := flag.String("d", "SYS1.MACLIB", "PDS data set name")
	member := flag.String("m", "EXCP", "PDS member name")
	options := flag.String("t", "rb, lrecl=80, blksize=80, recfm=fb, type=record", "fopen options")
	flag.Parse()

	cmd := fmt.Sprintf("alloc fi(%s) da('%s') shr", *dd, *dsn)
	res, err := dynalloc.DD(cmd)
	if err != nil {
		return fmt.Errorf("allocate %s: %w", *dsn, err)
	}
	defer func() {
		if _, err := dynalloc.DD("free fi(" + res.DDName + ")"); err != nil {
			fmt.Fprintln(os.Stderr, "free:", err)
		}
	}()
	fmt.Fprintf(os.Stderr, "allocated DD %s to %s\n", res.DDName, res.DSName)

	path := fmt.Sprintf("//DD:%s(%s)", res.DDName, *member)
	fh := zosrecordio.Fopen(path, *options)
	if fh.Nil() {
		utils.Perror()
		return fmt.Errorf("Fopen(%q) failed", path)
	}
	defer fh.Fclose()

	var line [32768]byte
	for {
		n := fh.Fread(line[:])
		if n <= 0 {
			break
		}
		data := line[:n]
		utils.EtoA(data)
		fmt.Printf("%s\n", string(data))
	}
	if err := fh.Ferror(); err != nil {
		return fmt.Errorf("read error: %w", err)
	}
	return nil
}

func main() {
	// Ignore async I/O signals so record I/O is not interrupted by SIGIOERR.
	signal.Ignore(syscall.SIGIOERR)
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
