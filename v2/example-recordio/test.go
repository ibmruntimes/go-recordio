// Copyright 2021 The Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"fmt"
	"log"
	"os"

	"github.com/ibmruntimes/go-recordio/v2"
	"github.com/ibmruntimes/go-recordio/v2/utils"
)

const FIXED_PRODID_SIZE = 4
const FIXED_KEY_SIZE = 16
const FIXED_VAL_SIZE = 16

type FixedHeader_T struct {
	inactive      byte
	reserved      byte
	prodID        [FIXED_PRODID_SIZE]byte
	key           [FIXED_KEY_SIZE]byte
	val           [FIXED_VAL_SIZE]byte
	prodIDXOffset uint16
	prodIDXLen    uint16
	keyXOffset    uint16
	keyXLen       uint16
	valXOffset    uint16
	valXLen       uint16
	filterXOffset uint16
	filterXLen    uint16
}

func mustStream(stream zosrecordio.RecordStream) zosrecordio.RecordStream {
	if stream.Nil() {
		utils.Perror()
		log.Fatal("Fopen returned a null stream")
	}
	return stream
}

func main() {
	var num int
	log.SetFlags(log.Lshortfile)

	var buff FixedHeader_T
	buffbytes := utils.ConvertTypeToSlice(&buff)

	if len(os.Args) < 2 {
		fmt.Println("Provide an argument of the form \"//'HLQ.DBNAME'\"")
		return
	}
	Dname := os.Args[1]

	stream := mustStream(zosrecordio.Fopen(Dname, "rb+,type=record"))
	stream = mustStream(zosrecordio.Freopen(Dname, "rb+,type=record", stream))

	copy(buff.key[:], "KEY")
	copy(buff.val[:], "qrt")
	if n := stream.Fwrite(buffbytes); n <= 0 {
		log.Fatalf("Fwrite failed: n=%d err=%v", n, stream.Ferror())
	}
	stream.Fclose()

	stream = mustStream(zosrecordio.Fopen(Dname, "rb+,type=record"))
	num = stream.Fread(buffbytes)
	eofp := stream.Feof()
	err := stream.Ferror()
	fmt.Println("--", num, string(buff.key[:]), string(buff.val[:]), eofp, err)

	myBigSlice := make([]byte, 100, 100)
	buffp, buffSize := utils.ConvertSliceToType[FixedHeader_T](myBigSlice)
	fmt.Println("The size of the struct is", buffSize)
	copy(buffp.key[:], "KEY_AWAY")
	copy(buffp.val[:], "qrs")
	if n := stream.Fwrite(myBigSlice[:buffSize]); n <= 0 {
		log.Fatalf("Fwrite failed: n=%d err=%v", n, stream.Ferror())
	}
	stream.Fclose()

	stream = mustStream(zosrecordio.Fopen(Dname, "rb+,type=record"))
	for {
		num = stream.Fread(myBigSlice)
		if num <= 0 {
			break
		}
		fmt.Println("--", num, string(buffp.key[:]), string(buffp.val[:]))
	}

	fl := stream.Flocate([]byte("KEY_AWAY"), zosrecordio.Loc_KEY_EQ)
	fmt.Println("zosrecordio.Flocate:", fl)
	if fl == 0 {
		fmt.Println("good flocate")
	}
	num = stream.Fread(buffbytes)
	fmt.Println("read located record:", num)
	buff.val[0] = 'Y'
	buff.val[1] = 'X'
	nu := stream.Fupdate(buffbytes)
	if nu <= 0 {
		log.Fatalf("Fupdate failed: n=%d err=%v", nu, stream.Ferror())
	}
	fmt.Println("Fupdate:", nu)
	fmt.Println("close:", stream.Fclose())

	stream = mustStream(zosrecordio.Fopen(Dname, "rb+,type=record"))
	for {
		num = stream.Fread(myBigSlice)
		if num <= 0 {
			break
		}
		fmt.Println("--", num, string(buffp.key[:]), string(buffp.val[:]))
	}
	stream.Fclose()
}
