package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"
	"unicode/utf16"
	"unsafe"

	"github.com/ibmruntimes/go-recordio/v2/utils"
)

const (
	MAX_COL_NAME_LEN = 256
	MAX_DATA_LEN     = 1024
)

var useinifile = flag.Bool("inifile", false, "connect with SQLConnect using the odbc.ini file from DSNAOINI")

func getFunc(dll *utils.Dll, str string) uintptr {
	fp, e := dll.Sym(str)
	if e != nil {
		pc, fn, line, _ := runtime.Caller(1)
		log.Fatalf("[FATAL] %s [%s:%s:%d]", e, runtime.FuncForPC(pc).Name(), fn, line)
	}
	return fp
}

func max(a int, b int) int {
	if a > b {
		return a
	}
	return b
}

func foo() {
	var dll utils.Dll
	var e error
	sqlstmt := []byte("SELECT * FROM DSN81210.EMP")
	if flag.NArg() > 0 {
		sqlstmt = []byte(flag.Arg(0))
	}
	e = dll.Open("DSNAO64C")
	if e != nil {
		fmt.Fprintf(os.Stderr, "Failed to load DLL DSNAO64C: %v\n", e)
		os.Exit(1)
	}
	defer func() {
		dll.Close()
	}()
	fmt.Printf("Load successful\n")

	var henv SQLHENV

	SQLAllocHandle := getFunc(&dll, "SQLAllocHandle")
	SQLFreeHandle := getFunc(&dll, "SQLFreeHandle")
	rc := SQLRETURN(utils.CfuncEbcdic(SQLAllocHandle, SQL_HANDLE_ENV, 0, uintptr(unsafe.Pointer(&henv))))
	showSqlError(&dll, rc, "SQLAllocHandle", SQLHANDLE(henv), SQL_HANDLE_ENV)
	fmt.Printf("SQLAllocHandle SQL_HANDLE_ENV,0,&henv:  rc %d henv %+v\n", rc, henv)
	if rc == SQL_SUCCESS || rc == SQL_SUCCESS_WITH_INFO {
		defer utils.CfuncEbcdic(SQLFreeHandle, SQL_HANDLE_ENV, uintptr(henv))
	} else {
		return
	}

	var hdbc SQLHDBC
	rc = SQLRETURN(utils.CfuncEbcdic(SQLAllocHandle, SQL_HANDLE_DBC, uintptr(henv), uintptr(unsafe.Pointer(&hdbc))))
	showSqlError(&dll, rc, "SQLAllocHandle", SQLHANDLE(henv), SQL_HANDLE_ENV)
	fmt.Printf("SQLAllocHandle SQL_HANDLE_DBC,henv,&hdbc:  rc %d hdbc %+v\n", rc, hdbc)
	if rc == SQL_SUCCESS || rc == SQL_SUCCESS_WITH_INFO {
		defer utils.CfuncEbcdic(SQLFreeHandle, SQL_HANDLE_DBC, uintptr(hdbc))
	} else {
		return
	}

	if *useinifile {
		// SQLConnect takes the connection details from DSNAOINI.
		rc = SQLRETURN(utils.CfuncEbcdic(getFunc(&dll, "SQLConnect"), uintptr(hdbc), 0, 0, 0, 0, 0, 0))
		showSqlError(&dll, rc, "SQLConnect", SQLHANDLE(hdbc), SQL_HANDLE_DBC)
		fmt.Fprintf(os.Stderr, "SQLConnect rc %d\n", rc)
	} else {
		cstr := "dsn=DB2C;PWD=;bitdata=2;optimizefornrows=30;CURRENTAPPENSCH=ASCII;FLOAT=IEEE;THREADSAFE=1;PLANNAME=DSNACLI;MVSATTACHTYPE=RRSAF"
		// Use the wide-character entry point with a UTF-16 connection string.
		fmt.Println("using UTF-16 SQLDriverConnectW")
		connectstring := utf16.Encode([]rune(cstr))
		var outstring [SQL_MAX_OPTION_STRING_LENGTH]byte
		outlen := SQLUSMALLINT(len(outstring))
		rc = SQLRETURN(utils.CfuncEbcdic(getFunc(&dll, "SQLDriverConnectW"), uintptr(hdbc), 0, uintptr(unsafe.Pointer(&connectstring[0])), uintptr(2*len(connectstring)), uintptr(unsafe.Pointer(&outstring[0])), uintptr(unsafe.Pointer(&outlen)), SQL_DRIVER_NOPROMPT))
		showSqlError(&dll, rc, "SQLDriverConnectW", SQLHANDLE(hdbc), SQL_HANDLE_DBC)
		fmt.Fprintf(os.Stderr, "SQLDriverConnectW rc %d\n", rc)
	}
	if rc != SQL_SUCCESS && rc != SQL_SUCCESS_WITH_INFO && rc != SQL_NO_DATA {
		return
	}

	var hstmt SQLHSTMT
	rc = SQLRETURN(utils.CfuncEbcdic(SQLAllocHandle, SQL_HANDLE_STMT, uintptr(hdbc), uintptr(unsafe.Pointer(&hstmt))))
	showSqlError(&dll, rc, "SQLAllocHandle", SQLHANDLE(hdbc), SQL_HANDLE_DBC)
	fmt.Printf("SQLAllocHandle SQL_HANDLE_STMT,hdbc,&hstmt:  rc %d hstmt %+v\n", rc, hstmt)
	if rc == SQL_SUCCESS || rc == SQL_SUCCESS_WITH_INFO {
		defer utils.CfuncEbcdic(SQLFreeHandle, SQL_HANDLE_STMT, uintptr(hstmt))
	} else {
		return
	}
	sqlstmtsz := uintptr(len(sqlstmt))
	rc = SQLRETURN(utils.CfuncEbcdic(getFunc(&dll, "SQLExecDirect"), uintptr(hstmt), uintptr(unsafe.Pointer(&sqlstmt[0])), sqlstmtsz))
	showSqlError(&dll, rc, "SQLExecDirect", SQLHANDLE(hstmt), SQL_HANDLE_STMT)
	fmt.Printf("SQLExecDirect sqlstmt:  rc %d\n", rc)
	if rc != SQL_SUCCESS && rc != SQL_SUCCESS_WITH_INFO {
		return
	}

	var cols SQLSMALLINT
	rc = SQLRETURN(utils.CfuncEbcdic(getFunc(&dll, "SQLNumResultCols"), uintptr(hstmt), uintptr(unsafe.Pointer(&cols))))
	showSqlError(&dll, rc, "SQLNumResultCols", SQLHANDLE(hstmt), SQL_HANDLE_STMT)
	fmt.Printf("SQLNumResultCols:  rc %d cols %d\n", rc, cols)
	if rc != SQL_SUCCESS && rc != SQL_SUCCESS_WITH_INFO {
		return
	}

	SQLDescribeCol := getFunc(&dll, "SQLDescribeCol")
	SQLBindCol := getFunc(&dll, "SQLBindCol")
	SQLFetch := getFunc(&dll, "SQLFetch")
	type column_t struct {
		colname      [MAX_COL_NAME_LEN]byte
		pcbcolname   SQLSMALLINT
		coltype      SQLSMALLINT
		coldef       SQLULEN
		scale        SQLSMALLINT
		nullable     SQLSMALLINT
		length       SQLLEN
		data         [MAX_DATA_LEN]byte
		format_width int
	}
	c := make([]column_t, cols, cols)

	for i := 0; i < int(cols); i++ {
		rc = SQLRETURN(utils.CfuncEbcdic(SQLDescribeCol, uintptr(hstmt), uintptr(i+1),
			uintptr(unsafe.Pointer(&c[i].colname[0])), uintptr(len(c[i].colname)),
			uintptr(unsafe.Pointer(&c[i].pcbcolname)),
			uintptr(unsafe.Pointer(&c[i].coltype)),
			uintptr(unsafe.Pointer(&c[i].coldef)),
			uintptr(unsafe.Pointer(&c[i].scale)),
			uintptr(unsafe.Pointer(&c[i].nullable))))
		showSqlError(&dll, rc, "SQLDescribeCol", SQLHANDLE(hstmt), SQL_HANDLE_STMT)
		if rc != SQL_SUCCESS {
			return
		}
		rc1 := SQLRETURN(utils.CfuncEbcdic(SQLBindCol, uintptr(hstmt), uintptr(i+1),
			uintptr(SQL_C_CHAR),
			uintptr(unsafe.Pointer(&c[i].data[0])),
			uintptr(len(c[i].data)),
			uintptr(unsafe.Pointer(&c[i].length))))
		showSqlError(&dll, rc1, "SQLBindCol", SQLHANDLE(hstmt), SQL_HANDLE_STMT)
		if rc1 != SQL_SUCCESS {
			return
		}
		c[i].format_width = max(int(c[i].coldef), int(c[i].pcbcolname)) + 1
	}

	fmt.Printf("\nQuery %s\n", sqlstmt)
	for i := 0; i < int(cols); i++ {
		fmt.Printf("%s%s", string(c[i].colname[:c[i].pcbcolname]), strings.Repeat(" ", max(1, c[i].format_width-int(c[i].pcbcolname))))
	}
	fmt.Printf("\n")
	for i := 0; i < int(cols); i++ {
		fmt.Printf("%s ", strings.Repeat("=", max(1, c[i].format_width-1)))
	}
	fmt.Printf("\n")

	rc = SQLRETURN(utils.CfuncEbcdic(SQLFetch, uintptr(hstmt)))
	showSqlError(&dll, rc, "SQLFetch", SQLHANDLE(hstmt), SQL_HANDLE_STMT)
	for rc != SQL_NO_DATA {
		for i := 0; i < int(cols); i++ {
			fmt.Printf("%s%s", string(c[i].data[:c[i].length]), strings.Repeat(" ", max(1, c[i].format_width-int(c[i].length))))
		}
		fmt.Printf("\n")
		rc = SQLRETURN(utils.CfuncEbcdic(SQLFetch, uintptr(hstmt)))
		showSqlError(&dll, rc, "SQLFetch", SQLHANDLE(hstmt), SQL_HANDLE_STMT)
	}
}

func showSqlError(dll *utils.Dll, er SQLRETURN, message string, h SQLHANDLE, typ SQLSMALLINT) {
	if er == SQL_SUCCESS || er == SQL_SUCCESS_WITH_INFO || er == SQL_NO_DATA {
		return
	}
	SQLGetDiagRec := getFunc(dll, "SQLGetDiagRec")
	fmt.Fprintf(os.Stderr, "Error: %s\n", message)
	for rec := SQLSMALLINT(1); ; rec++ {
		var sqlstate [6]byte
		var nativeError SQLINTEGER
		var msg [SQL_MAX_MESSAGE_LENGTH]byte
		var msglen SQLSMALLINT
		rc := SQLRETURN(utils.CfuncEbcdic(SQLGetDiagRec, uintptr(typ), uintptr(h), uintptr(rec),
			uintptr(unsafe.Pointer(&sqlstate)),
			uintptr(unsafe.Pointer(&nativeError)),
			uintptr(unsafe.Pointer(&msg[0])),
			uintptr(len(msg)),
			uintptr(unsafe.Pointer(&msglen))))
		if rc != SQL_SUCCESS && rc != SQL_SUCCESS_WITH_INFO {
			break
		}
		msgLen := int(msglen)
		if msgLen < 0 || msgLen > len(msg) {
			msgLen = 0
		}
		fmt.Fprintf(os.Stderr, "SQLSTATE: %s\n", string(sqlstate[:5]))
		fmt.Fprintf(os.Stderr, "error: %d\n", int(nativeError))
		fmt.Fprintf(os.Stderr, "%s\n", string(msg[:msgLen]))
	}
}

func main() {
	flag.Parse()
	foo()
}
