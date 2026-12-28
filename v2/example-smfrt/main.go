//go:build zos
// +build zos

package main

import (
	"encoding/binary"
	"fmt"
	"log"
	"os"
	"unsafe"

	"github.com/ibmruntimes/go-recordio/v2/utils"
)

const (
	defaultResourceName = "IFASMF.INMEM"
	defaultQueryBuffer  = 64 * 1024
	defaultGetBuffer    = utils.SmfrtMinGetBuffer
	maxGetAttempts      = 10
)

func main() {
	fmt.Println("=== SMF Real-Time Interface Example ===")

	resources, err := queryResources()
	if err != nil {
		log.Fatalf("IFAMQRY failed: %v", err)
	}
	fmt.Printf("Available in-memory resources: %d\n", len(resources))
	for i, r := range resources {
		fmt.Printf("  [%d] %s (extended=%v, types mask=%d bytes)\n",
			i, r.Name, r.Extended, len(r.Types))
	}

	resourceName := defaultResourceName
	if len(os.Args) > 1 {
		resourceName = os.Args[1]
	} else if len(resources) > 0 {
		resourceName = resources[0].Name
	}
	fmt.Printf("Using resource: %s\n", resourceName)

	var cnpb utils.SmfrtCNPB
	utils.SmfrtInitCNPB(&cnpb, resourceName)
	rc, rsn, err := utils.SmfrtIfamcon(&cnpb)
	if err != nil {
		log.Fatalf("IFAMCON failed: %v", err)
	}
	fmt.Printf("IFAMCON  RC=%d RSN=0x%08X\n", rc, rsn)
	if rc != utils.SmfrtRetOK {
		printSmfrtError("IFAMCON", rc, rsn)
		return
	}
	token := cnpb.Token
	fmt.Printf("Token: % X\n", token[:8])

	buffer := make([]byte, defaultGetBuffer)
	var gtpb utils.SmfrtGTPB
	utils.SmfrtInitGTPB(&gtpb, token, unsafe.Pointer(&buffer[0]),
		uint32(len(buffer)), utils.SmfrtGtpbMultiRec|utils.SmfrtGtpbNonBlocking)

	fmt.Println("--- IFAMGET ---")
	for attempt := 0; attempt < maxGetAttempts; attempt++ {
		gtpb.ReturnedLength = 0
		rc, rsn, err = utils.SmfrtIfamget(&gtpb)
		if err != nil {
			log.Printf("IFAMGET call error: %v", err)
			break
		}
		fmt.Printf("GET %d: RC=%d RSN=0x%08X Length=%d\n",
			attempt+1, rc, rsn, gtpb.ReturnedLength)
		if rc == utils.SmfrtRetOK {
			if gtpb.ReturnedLength > 0 {
				printSMFRecords(buffer[:gtpb.ReturnedLength])
			}
			continue
		}
		if rc == utils.SmfrtRetWarn {
			switch rsn {
			case utils.SmfrtRsnNoMoreDataTmp:
				fmt.Println("  no data currently available")
			case utils.SmfrtRsnMissedData:
				fmt.Println("  some records were missed due to buffer wrap")
				continue
			case utils.SmfrtRsnNoMoreData, utils.SmfrtRsnGetForcedOut:
				fmt.Println("  no more data for this connection")
			default:
				printSmfrtWarning(rc, rsn)
			}
			break
		}
		printSmfrtError("IFAMGET", rc, rsn)
		break
	}

	var dspb utils.SmfrtDSPB
	utils.SmfrtInitDSPB(&dspb, token)
	rc, rsn, err = utils.SmfrtIfamdsc(&dspb)
	if err != nil {
		log.Fatalf("IFAMDSC failed: %v", err)
	}
	fmt.Printf("IFAMDSC  RC=%d RSN=0x%08X\n", rc, rsn)
	if rc != utils.SmfrtRetOK {
		printSmfrtError("IFAMDSC", rc, rsn)
		return
	}
	fmt.Println("Disconnected.")
}

func queryResources() ([]utils.SmfrtResource, error) {
	buffer := make([]byte, defaultQueryBuffer)
	var qrpb utils.SmfrtQRPB
	utils.SmfrtInitQRPB(&qrpb, unsafe.Pointer(&buffer[0]), uint32(len(buffer)), true)
	rc, rsn, err := utils.SmfrtIfamqry(&qrpb)
	if err != nil {
		return nil, err
	}
	fmt.Printf("IFAMQRY  RC=%d RSN=0x%08X ReturnedIMRs=%d\n",
		rc, rsn, qrpb.ReturnedIMRs)
	if rc != utils.SmfrtRetOK {
		printSmfrtError("IFAMQRY", rc, rsn)
		return nil, fmt.Errorf("RC=%d RSN=0x%08X", rc, rsn)
	}
	return utils.SmfrtParseInMemResources(buffer, qrpb.ReturnedIMRs, true), nil
}

func printSMFRecords(data []byte) {
	offset := 0
	recordNum := 0
	for offset+4 <= len(data) {
		recLen := int(binary.BigEndian.Uint16(data[offset : offset+2]))
		if recLen < 18 || offset+recLen > len(data) {
			fmt.Printf("  invalid record length %d at offset %d\n", recLen, offset)
			return
		}
		rec := data[offset : offset+recLen]
		recType := rec[5]
		fmt.Printf("  record %d: type=%d length=%d\n", recordNum, recType, recLen)
		offset += recLen
		recordNum++
	}
}

func printSmfrtError(op string, rc, rsn uint32) {
	fmt.Printf("%s error: RC=%d RSN=0x%08X\n", op, rc, rsn)
	switch rsn {
	case utils.SmfrtRsnSMFNotActive:
		fmt.Println("  SMF is not active or real-time support is unavailable")
	case utils.SmfrtRsnObtainFailure:
		fmt.Println("  SMF could not obtain storage for in-memory data")
	case utils.SmfrtRsnBadMode:
		fmt.Println("  caller is not in task mode, is in cross-memory mode, or holds a lock")
	case utils.SmfrtRsnBadParmlist:
		fmt.Println("  parameter block is not accessible or has an invalid format")
	case utils.SmfrtRsnNoConnections:
		fmt.Println("  no connections are available")
	case utils.SmfrtRsnBadConToken:
		fmt.Println("  the connection token is invalid")
	case utils.SmfrtRsnUnsupported:
		fmt.Println("  unsupported options in the parameter block")
	case utils.SmfrtRsnNotEnoughSpace:
		fmt.Println("  the IFAMGET output buffer is too small")
	case utils.SmfrtRsnNoSuchResource:
		fmt.Println("  the in-memory resource does not exist or is not authorized")
	case utils.SmfrtRsnNotEnoughQrySp:
		fmt.Println("  the IFAMQRY output buffer is too small")
	default:
		fmt.Printf("  unknown reason code 0x%08X\n", rsn)
	}
}

func printSmfrtWarning(rc, rsn uint32) {
	fmt.Printf("IFAMGET warning: RC=%d RSN=0x%08X\n", rc, rsn)
}
