// Copyright 2021 The Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// batch1 copies SYSIN records to SYSPRINT in batch mode. Build it, copy it
// into a PDSE and run it with a job like gobatch.jcl.
package main

import (
	"fmt"

	"github.com/ibmruntimes/go-recordio/v2"
)

func main() {
	var line [132]byte
	in := zosrecordio.Stdin()
	out := zosrecordio.Stdout()
	for {
		n := in.Fread(line[:])
		if n <= 0 {
			break
		}
		out.Fwrite(line[:n])
		out.Fwrite([]byte{0x15}) // EBCDIC newline ends the SYSPRINT record
	}
	if err := in.Ferror(); err != nil {
		fmt.Println("SYSIN read error:", err)
	}
	if err := out.Ferror(); err != nil {
		fmt.Println("SYSPRINT write error:", err)
	}
}
