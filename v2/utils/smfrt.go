//go:build zos
// +build zos

package utils

import (
	"encoding/binary"
	"fmt"
	"runtime"
	"strings"
	"unsafe"
)

// SMF real-time interface service offsets in the entry point descriptor
// obtained from CVT -> SMCA -> vector tables. See the control-block call
// method in the IFAMCON, IFAMDSC, IFAMGET, and IFAMQRY documentation.
const (
	SmfrtOffsetIfamcon = 4
	SmfrtOffsetIfamget = 8
	SmfrtOffsetIfamdsc = 12
	SmfrtOffsetIfamqry = 20
)

// Parameter block eye catchers and version.
const (
	SmfrtCnpbCatcher = "CNPB"
	SmfrtGtpbCatcher = "GTPB"
	SmfrtDspbCatcher = "DSPB"
	SmfrtQrpbCatcher = "QRPB"
	SmfrtVersion1    = 1
)

// Parameter block lengths.
const (
	SmfrtCnpbLength = 106
	SmfrtGtpbLength = 64
	SmfrtDspbLength = 24
	SmfrtQrpbLength = 32
)

// Minimum buffer length for IFAMGET.
const SmfrtMinGetBuffer = 32768

// IFAMGET flags (GTPB_FLAGS, first byte of the 4-byte flags field).
const (
	SmfrtGtpbMultiRec    byte = 0x80
	SmfrtGtpbEarly30Sub5 byte = 0x20
	SmfrtGtpbNonBlocking byte = 0x10
)

// IFAMQRY flags (QRPB_FLAGS1, a 2-byte bit field; bit 0 is the high bit).
const SmfrtQrpbExtendedTypes uint16 = 0x8000

// SMF real-time return and reason codes from the IFARCINM macro and the
// z/OS MVS Callable Services for High-Level Languages manual.
const (
	SmfrtRetOK    = 0x00000000
	SmfrtRsnOK    = 0x00000000
	SmfrtRetWarn  = 0x00000004
	SmfrtRetError = 0x00000008
	SmfrtRetEnv   = 0x0000000C
	SmfrtRetFatal = 0x00000010

	SmfrtRsnMissedData     = 0x00000401
	SmfrtRsnNoMoreData     = 0x00000402
	SmfrtRsnNoMoreDataTmp  = 0x00000403
	SmfrtRsnGetInProgGet   = 0x00000404
	SmfrtRsnGetInProgDsc   = 0x00000405
	SmfrtRsnDscInProgGet   = 0x00000406
	SmfrtRsnDscInProgDsc   = 0x00000407
	SmfrtRsnGetForcedOut   = 0x00000408
	SmfrtRsnBadMode        = 0x00000801
	SmfrtRsnBadParmlist    = 0x00000802
	SmfrtRsnNoConnections  = 0x00000803
	SmfrtRsnBadConToken    = 0x00000804
	SmfrtRsnUnsupported    = 0x00000805
	SmfrtRsnNotEnoughSpace = 0x00000806
	SmfrtRsnNoSuchResource = 0x00000807
	SmfrtRsnNotEnoughQrySp = 0x00000808
	SmfrtRsnSMFNotActive   = 0x00000C02
	SmfrtRsnObtainFailure  = 0x00000C03
)

// SmfrtCNPB is the IFAMCON connection parameter block.
type SmfrtCNPB struct {
	Eyecatcher [4]byte  // EBCDIC "CNPB"
	Length     uint16   // 106
	Unused     byte     // 0
	Version    byte     // 1
	Reserved0  [4]byte  // 0
	NameLength uint16   // Length of Name
	Name       [26]byte // EBCDIC resource name, blank padded
	Reserved1  [16]byte // 0
	Token      [16]byte // Output token for IFAMGET and IFAMDSC
	Reserved2  [34]byte // 0
}

// SmfrtGTPB is the IFAMGET get parameter block.
type SmfrtGTPB struct {
	Eyecatcher     [4]byte        // EBCDIC "GTPB"
	Length         uint16         // 64
	Unused         byte           // 0
	Version        byte           // 1
	Flags          [4]byte        // Flags in byte 0
	Reserved0      [4]byte        // 0
	Token          [16]byte       // Token from IFAMCON
	BufferLength   uint32         // Must be at least 32768
	Reserved1      [16]byte       // 0
	ReturnedLength uint32         // Output length of returned data
	BufferPtr      unsafe.Pointer // Output buffer address
}

// SmfrtDSPB is the IFAMDSC disconnect parameter block.
type SmfrtDSPB struct {
	Eyecatcher [4]byte  // EBCDIC "DSPB"
	Length     uint16   // 24
	Unused     byte     // 0
	Version    byte     // 1
	Token      [16]byte // Token from IFAMCON
}

// SmfrtQRPB is the IFAMQRY query parameter block.
type SmfrtQRPB struct {
	Eyecatcher   [4]byte        // EBCDIC "QRPB"
	Length       uint16         // 32
	Unused       byte           // 0
	Version      byte           // 1
	Flags1       uint16         // Bit 0 requests extended record types
	Reserved0    [2]byte        // 0
	ReturnedIMRs uint32         // Output number of resources
	BufferSize   uint32         // Output buffer length
	Reserved1    [4]byte        // 0
	BufferPtr    unsafe.Pointer // Output buffer address
}

// SmfrtParmlist is the three-address OS parameter list passed to each IFAM
// service: parameter block, return code fullword, and reason code fullword.
type SmfrtParmlist struct {
	ParmBlock unsafe.Pointer
	RetCode   unsafe.Pointer
	RsnCode   unsafe.Pointer
}

// SmfrtResource is one in-memory resource returned by IFAMQRY.
type SmfrtResource struct {
	Name     string
	Extended bool
	Types    []byte // Bit mask: 32 bytes for types 0-255 or 256 bytes for 0-2047
}

// Assembly service caller. It returns nonzero rc/rsn only when the SMF
// control-block lookup fails before the service is called.
//
//go:nosplit
func SmfrtCallX(parmlist *SmfrtParmlist, offset uintptr, dsa unsafe.Pointer) (rc, rsn uintptr)

func smfrtCall(service uintptr, parm unsafe.Pointer) (rc, rsn uint32, err error) {
	var rcVal, rsnVal uint32
	pl := SmfrtParmlist{
		ParmBlock: parm,
		RetCode:   unsafe.Pointer(&rcVal),
		RsnCode:   unsafe.Pointer(&rsnVal),
	}
	dsa := Malloc31(256)
	if dsa == nil {
		return 0, 0, fmt.Errorf("smfrt: failed to allocate 31-bit call save area")
	}
	defer Free(dsa)

	arc, arsn := SmfrtCallX(&pl, service, dsa)
	runtime.KeepAlive(parm)
	runtime.KeepAlive(&rcVal)
	runtime.KeepAlive(&rsnVal)
	runtime.KeepAlive(&pl)
	if arc != 0 || arsn != 0 {
		return uint32(arc), uint32(arsn), nil
	}
	return rcVal, rsnVal, nil
}

// SmfrtIfamcon connects to an SMF in-memory resource.
func SmfrtIfamcon(cnpb *SmfrtCNPB) (rc, rsn uint32, err error) {
	if cnpb == nil {
		return 0, 0, fmt.Errorf("smfrt: nil CNPB")
	}
	return smfrtCall(SmfrtOffsetIfamcon, unsafe.Pointer(cnpb))
}

// SmfrtIfamdsc disconnects from an SMF in-memory resource.
func SmfrtIfamdsc(dspb *SmfrtDSPB) (rc, rsn uint32, err error) {
	if dspb == nil {
		return 0, 0, fmt.Errorf("smfrt: nil DSPB")
	}
	return smfrtCall(SmfrtOffsetIfamdsc, unsafe.Pointer(dspb))
}

// SmfrtIfamget obtains SMF records from an in-memory resource.
func SmfrtIfamget(gtpb *SmfrtGTPB) (rc, rsn uint32, err error) {
	if gtpb == nil {
		return 0, 0, fmt.Errorf("smfrt: nil GTPB")
	}
	return smfrtCall(SmfrtOffsetIfamget, unsafe.Pointer(gtpb))
}

// SmfrtIfamqry queries the SMF in-memory resources available to the caller.
func SmfrtIfamqry(qrpb *SmfrtQRPB) (rc, rsn uint32, err error) {
	if qrpb == nil {
		return 0, 0, fmt.Errorf("smfrt: nil QRPB")
	}
	return smfrtCall(SmfrtOffsetIfamqry, unsafe.Pointer(qrpb))
}

func copySmfrtEBCDIC(dest []byte, text string) int {
	for i := range dest {
		dest[i] = ' '
	}
	n := len(text)
	if n > len(dest) {
		n = len(dest)
	}
	copy(dest, text[:n])
	AtoE(dest)
	return n
}

func copySmfrtID(dest []byte, id string) {
	copy(dest, id)
	AtoE(dest)
}

// SmfrtInitCNPB initializes a connection parameter block. The resource name is
// ASCII and is converted to EBCDIC and padded with blanks.
func SmfrtInitCNPB(cnpb *SmfrtCNPB, resourceName string) {
	*cnpb = SmfrtCNPB{}
	copySmfrtID(cnpb.Eyecatcher[:], SmfrtCnpbCatcher)
	cnpb.Length = SmfrtCnpbLength
	cnpb.Version = SmfrtVersion1
	cnpb.NameLength = uint16(copySmfrtEBCDIC(cnpb.Name[:], resourceName))
}

// SmfrtInitGTPB initializes a get parameter block. buffer must remain valid
// while the block is used.
func SmfrtInitGTPB(gtpb *SmfrtGTPB, token [16]byte, buffer unsafe.Pointer, bufferLength uint32, flags byte) {
	*gtpb = SmfrtGTPB{}
	copySmfrtID(gtpb.Eyecatcher[:], SmfrtGtpbCatcher)
	gtpb.Length = SmfrtGtpbLength
	gtpb.Version = SmfrtVersion1
	gtpb.Flags[0] = flags & (SmfrtGtpbMultiRec | SmfrtGtpbEarly30Sub5 | SmfrtGtpbNonBlocking)
	gtpb.Token = token
	gtpb.BufferLength = bufferLength
	gtpb.BufferPtr = buffer
}

// SmfrtInitDSPB initializes a disconnect parameter block.
func SmfrtInitDSPB(dspb *SmfrtDSPB, token [16]byte) {
	*dspb = SmfrtDSPB{}
	copySmfrtID(dspb.Eyecatcher[:], SmfrtDspbCatcher)
	dspb.Length = SmfrtDspbLength
	dspb.Version = SmfrtVersion1
	dspb.Token = token
}

// SmfrtInitQRPB initializes a query parameter block. buffer must remain valid
// while the block is used.
func SmfrtInitQRPB(qrpb *SmfrtQRPB, buffer unsafe.Pointer, bufferSize uint32, extendedTypes bool) {
	*qrpb = SmfrtQRPB{}
	copySmfrtID(qrpb.Eyecatcher[:], SmfrtQrpbCatcher)
	qrpb.Length = SmfrtQrpbLength
	qrpb.Version = SmfrtVersion1
	if extendedTypes {
		qrpb.Flags1 = SmfrtQrpbExtendedTypes
	}
	qrpb.BufferSize = bufferSize
	qrpb.BufferPtr = buffer
}

// SmfrtParseInMemResources parses the output buffer from IFAMQRY. Each
// standard entry is 68 bytes and each extended entry is 288 bytes.
func SmfrtParseInMemResources(buffer []byte, returnedIMRs uint32, extendedTypes bool) []SmfrtResource {
	entrySize := 68
	typesOffset, typesLen := 28, 32
	if extendedTypes {
		entrySize = 288
		typesOffset, typesLen = 32, 256
	}
	resources := make([]SmfrtResource, 0, returnedIMRs)
	for i := uint32(0); i < returnedIMRs; i++ {
		off := int(i) * entrySize
		if off+entrySize > len(buffer) {
			break
		}
		entry := buffer[off : off+entrySize]
		nameLen := int(binary.BigEndian.Uint16(entry[0:2]))
		if nameLen > 26 {
			nameLen = 26
		}
		name := make([]byte, nameLen)
		copy(name, entry[2:2+nameLen])
		EtoA(name)
		types := make([]byte, typesLen)
		copy(types, entry[typesOffset:typesOffset+typesLen])
		resources = append(resources, SmfrtResource{
			Name:     strings.TrimRight(string(name), " "),
			Extended: extendedTypes,
			Types:    types,
		})
	}
	return resources
}
