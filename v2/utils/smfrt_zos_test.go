//go:build zos
// +build zos

package utils

import (
	"encoding/binary"
	"testing"
	"unsafe"
)

func TestSmfrtParamBlockSizes(t *testing.T) {
	if got := unsafe.Sizeof(SmfrtCNPB{}); got != SmfrtCnpbLength {
		t.Fatalf("CNPB size = %d, want %d", got, SmfrtCnpbLength)
	}
	if got := unsafe.Sizeof(SmfrtGTPB{}); got != SmfrtGtpbLength {
		t.Fatalf("GTPB size = %d, want %d", got, SmfrtGtpbLength)
	}
	if got := unsafe.Sizeof(SmfrtDSPB{}); got != SmfrtDspbLength {
		t.Fatalf("DSPB size = %d, want %d", got, SmfrtDspbLength)
	}
	if got := unsafe.Sizeof(SmfrtQRPB{}); got != SmfrtQrpbLength {
		t.Fatalf("QRPB size = %d, want %d", got, SmfrtQrpbLength)
	}
	if got := unsafe.Sizeof(SmfrtParmlist{}); got != 24 {
		t.Fatalf("Parmlist size = %d, want 24", got)
	}
}

func TestSmfrtInitBlocks(t *testing.T) {
	var cnpb SmfrtCNPB
	SmfrtInitCNPB(&cnpb, "IFASMF.INMEM")
	if cnpb.Length != SmfrtCnpbLength || cnpb.Version != SmfrtVersion1 {
		t.Fatalf("CNPB length=%d version=%d", cnpb.Length, cnpb.Version)
	}
	if cnpb.NameLength != 12 {
		t.Fatalf("CNPB name length = %d, want 12", cnpb.NameLength)
	}
	if string(cnpb.Eyecatcher[:]) == SmfrtCnpbCatcher {
		t.Fatal("CNPB eyecatcher was not converted to EBCDIC")
	}

	var token [16]byte
	for i := range token {
		token[i] = byte(i)
	}
	var dspb SmfrtDSPB
	SmfrtInitDSPB(&dspb, token)
	if dspb.Length != SmfrtDspbLength || dspb.Version != SmfrtVersion1 || dspb.Token != token {
		t.Fatalf("DSPB not initialized: %+v", dspb)
	}

	var qrpb SmfrtQRPB
	buf := make([]byte, 64)
	SmfrtInitQRPB(&qrpb, unsafe.Pointer(&buf[0]), uint32(len(buf)), true)
	if qrpb.Flags1 != SmfrtQrpbExtendedTypes {
		t.Fatalf("QRPB Flags1 = %#x, want %#x", qrpb.Flags1, SmfrtQrpbExtendedTypes)
	}

	var gtpb SmfrtGTPB
	SmfrtInitGTPB(&gtpb, token, unsafe.Pointer(&buf[0]), uint32(len(buf)),
		SmfrtGtpbMultiRec|SmfrtGtpbNonBlocking)
	if gtpb.Flags[0] != (SmfrtGtpbMultiRec | SmfrtGtpbNonBlocking) {
		t.Fatalf("GTPB flags = %#x", gtpb.Flags[0])
	}
}

func TestSmfrtParseInMemResources(t *testing.T) {
	name := []byte("TEST1   ")
	AtoE(name)
	std := make([]byte, 68)
	binary.BigEndian.PutUint16(std[0:2], 5)
	copy(std[2:], name)
	std[28] = 0xAA
	got := SmfrtParseInMemResources(std, 1, false)
	if len(got) != 1 || got[0].Name != "TEST1" || got[0].Extended || len(got[0].Types) != 32 || got[0].Types[0] != 0xAA {
		t.Fatalf("standard parse = %+v", got)
	}

	ext := make([]byte, 288)
	binary.BigEndian.PutUint16(ext[0:2], 5)
	copy(ext[2:], name)
	ext[32] = 0x55
	got = SmfrtParseInMemResources(ext, 1, true)
	if len(got) != 1 || got[0].Name != "TEST1" || !got[0].Extended || len(got[0].Types) != 256 || got[0].Types[0] != 0x55 {
		t.Fatalf("extended parse = %+v", got)
	}
}
