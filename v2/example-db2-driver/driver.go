// Copyright 2026 The Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements a database/sql driver for the z/OS DB2 CLI DLL
// DSNAO64C. Register the driver with the name "zos-db2" and pass the DSNAOINI
// value to sql.Open:
//
//	db, err := sql.Open("zos-db2", "/path/to/odbc.ini")
//
// The value uses the DSNAOINI forms from the Db2 for z/OS ODBC Guide and
// Reference:
//
//	/u/user1/db2odbc/odbcini    HFS file, absolute path
//	./db2odbc/odbcini           HFS file, relative path
//	USER1.DB2ODBC.DATA(MEMBER)  PDS member
//	USER1.ODBCINI               sequential data set
//	//DD:MYDD                    previously allocated DD
//
// The initialization file contains EBCDIC text. For a USS file, tag it
// IBM-1047. The driver accepts the MVS fopen form "//'USER1.DATA(MEMBER)'"
// as well and strips the //” wrapper before it sets DSNAOINI.
package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"runtime"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/ibmruntimes/go-recordio/v2/utils"
)

const (
	driverName = "zos-db2"
	db2DllName = "DSNAO64C"
)

func init() {
	sql.Register(driverName, &db2Driver{})
}

var (
	db2LoadOnce sync.Once
	db2LoadErr  error
	db2Dll      utils.Dll
	db2Funcs    map[string]uintptr
	envMu       sync.Mutex
)

var db2FunctionNames = []string{
	"SQLAllocHandle",
	"SQLFreeHandle",
	"SQLConnect",
	"SQLDisconnect",
	"SQLPrepare",
	"SQLBindParameter",
	"SQLExecute",
	"SQLNumResultCols",
	"SQLDescribeCol",
	"SQLBindCol",
	"SQLFetch",
	"SQLRowCount",
	"SQLGetDiagRec",
	"SQLFreeStmt",
	"SQLSetConnectAttr",
	"SQLEndTran",
	"SQLNumParams",
}

func loadDB2() error {
	db2LoadOnce.Do(func() {
		if err := db2Dll.Open(db2DllName); err != nil {
			db2LoadErr = fmt.Errorf("zos-db2: open %s: %w", db2DllName, err)
			return
		}
		db2Funcs = make(map[string]uintptr, len(db2FunctionNames))
		for _, name := range db2FunctionNames {
			fn, err := db2Dll.Sym(name)
			if err != nil {
				db2LoadErr = fmt.Errorf("zos-db2: resolve %s: %w", name, err)
				return
			}
			db2Funcs[name] = fn
		}
	})
	return db2LoadErr
}

func db2Call(name string, args ...uintptr) SQLRETURN {
	return SQLRETURN(utils.CfuncEbcdic(db2Funcs[name], args...))
}

func normalizeDSN(name string) string {
	name = strings.TrimSpace(name)
	if strings.HasPrefix(name, "//'") && strings.HasSuffix(name, "'") && len(name) > 4 {
		return name[3 : len(name)-1]
	}
	return name
}

func setDsnaoini(path string) error {
	name := append([]byte("DSNAOINI"), 0)
	value := append([]byte(path), 0)
	rc := runtime.CallLeFuncByPtr(runtime.XplinkLibvec+utils.SYS___SETENV_A<<4,
		[]uintptr{
			uintptr(unsafe.Pointer(&name[0])),
			uintptr(unsafe.Pointer(&value[0])),
			1,
		})
	runtime.KeepAlive(name)
	runtime.KeepAlive(value)
	if int32(rc) != 0 {
		return fmt.Errorf("zos-db2: setenv DSNAOINI failed with return code %d", int32(rc))
	}
	return nil
}

type db2Error struct {
	Function    string
	SQLState    string
	NativeError int32
	Message     string
	RC          SQLRETURN
}

func (e *db2Error) Error() string {
	if e.SQLState != "" {
		return fmt.Sprintf("zos-db2: %s: SQLSTATE %s, native error %d: %s",
			e.Function, e.SQLState, e.NativeError, e.Message)
	}
	return fmt.Sprintf("zos-db2: %s: SQL return code %d", e.Function, e.RC)
}

func db2Diag(fn string, rc SQLRETURN, handleType SQLSMALLINT, handle SQLHANDLE) error {
	if handle == 0 || db2Funcs == nil || db2Funcs["SQLGetDiagRec"] == 0 {
		return &db2Error{Function: fn, RC: rc}
	}
	var first *db2Error
	var messages []string
	for rec := 1; rec <= 64; rec++ {
		var sqlstate [6]byte
		var nativeError SQLINTEGER
		var msgbuf [SQL_MAX_MESSAGE_LENGTH]byte
		var msglen SQLSMALLINT
		drc := db2Call("SQLGetDiagRec",
			uintptr(handleType), uintptr(handle), uintptr(rec),
			uintptr(unsafe.Pointer(&sqlstate[0])),
			uintptr(unsafe.Pointer(&nativeError)),
			uintptr(unsafe.Pointer(&msgbuf[0])),
			uintptr(len(msgbuf)),
			uintptr(unsafe.Pointer(&msglen)))
		if drc != SQL_SUCCESS && drc != SQL_SUCCESS_WITH_INFO {
			break
		}
		n := int(msglen)
		if n < 0 || n > len(msgbuf) {
			n = 0
		}
		stateBytes := append([]byte(nil), sqlstate[:5]...)
		msgBytes := append([]byte(nil), msgbuf[:n]...)
		// Some early CLI errors occur before CURRENTAPPENSCH=ASCII takes
		// effect and come back in EBCDIC. Convert both fields when the
		// SQLSTATE is not ASCII alphanumeric.
		if !isASCIIState(stateBytes) {
			utils.EtoA(stateBytes)
			utils.EtoA(msgBytes)
		}
		msg := strings.TrimRight(string(msgBytes), "\x00 \t\r\n")
		if rec == 1 {
			first = &db2Error{
				Function:    fn,
				SQLState:    strings.TrimRight(string(stateBytes), "\x00 "),
				NativeError: int32(nativeError),
				RC:          rc,
			}
		}
		if msg != "" {
			messages = append(messages, msg)
		}
	}
	if first == nil {
		return &db2Error{Function: fn, RC: rc}
	}
	first.Message = strings.Join(messages, "; ")
	return first
}

func isASCIIState(b []byte) bool {
	for _, c := range b {
		if !((c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z')) {
			return false
		}
	}
	return len(b) == 5
}

func checkDB2(fn string, rc SQLRETURN, handleType SQLSMALLINT, handle SQLHANDLE) error {
	if rc == SQL_SUCCESS || rc == SQL_SUCCESS_WITH_INFO || rc == SQL_NO_DATA {
		return nil
	}
	return db2Diag(fn, rc, handleType, handle)
}

func freeHandle(handleType SQLSMALLINT, handle SQLHANDLE) {
	if handle != 0 {
		db2Call("SQLFreeHandle", uintptr(handleType), uintptr(handle))
	}
}

// db2Driver implements driver.Driver.
type db2Driver struct{}

// Open connects to DB2 CLI using the given DSNAOINI file. The file name is
// put in the process environment as DSNAOINI before SQLConnect is called.
func (d *db2Driver) Open(name string) (driver.Conn, error) {
	if err := loadDB2(); err != nil {
		return nil, err
	}
	name = normalizeDSN(name)
	if name == "" {
		return nil, errors.New("zos-db2: connection string must be a DSNAOINI file or data set name")
	}

	// DSNAOINI is process-wide. Serialize connection setup while it is
	// replaced and SQLConnect reads it. A DSNAOINI DD allocated by JCL takes
	// precedence over the environment variable in Db2 ODBC.
	envMu.Lock()
	defer envMu.Unlock()
	if err := setDsnaoini(name); err != nil {
		return nil, err
	}

	var henv SQLHENV
	rc := db2Call("SQLAllocHandle", uintptr(SQL_HANDLE_ENV), uintptr(SQL_NULL_HANDLE), uintptr(unsafe.Pointer(&henv)))
	if err := checkDB2("SQLAllocHandle(ENV)", rc, SQL_HANDLE_ENV, SQLHANDLE(henv)); err != nil {
		return nil, err
	}
	var hdbc SQLHDBC
	rc = db2Call("SQLAllocHandle", uintptr(SQL_HANDLE_DBC), uintptr(henv), uintptr(unsafe.Pointer(&hdbc)))
	if err := checkDB2("SQLAllocHandle(DBC)", rc, SQL_HANDLE_ENV, SQLHANDLE(henv)); err != nil {
		freeHandle(SQL_HANDLE_ENV, SQLHANDLE(henv))
		return nil, err
	}
	// SQLConnect with null server, user and password uses the entries in the
	// DSNAOINI file selected above.
	rc = db2Call("SQLConnect", uintptr(hdbc), 0, 0, 0, 0, 0, 0)
	if err := checkDB2("SQLConnect", rc, SQL_HANDLE_DBC, SQLHANDLE(hdbc)); err != nil {
		freeHandle(SQL_HANDLE_DBC, SQLHANDLE(hdbc))
		freeHandle(SQL_HANDLE_ENV, SQLHANDLE(henv))
		return nil, err
	}
	return &db2Conn{henv: henv, hdbc: hdbc}, nil
}

// db2Conn implements driver.Conn and the optional context and ping interfaces.
type db2Conn struct {
	mu     sync.Mutex
	henv   SQLHENV
	hdbc   SQLHDBC
	closed bool
}

func (c *db2Conn) checkOpen() error {
	c.mu.Lock()
	closed := c.closed
	c.mu.Unlock()
	if closed {
		return driver.ErrBadConn
	}
	return nil
}

func (c *db2Conn) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	hdbc, henv := c.hdbc, c.henv
	c.mu.Unlock()

	var firstErr error
	if hdbc != 0 {
		if err := checkDB2("SQLDisconnect", db2Call("SQLDisconnect", uintptr(hdbc)), SQL_HANDLE_DBC, SQLHANDLE(hdbc)); err != nil {
			firstErr = err
		}
		freeHandle(SQL_HANDLE_DBC, SQLHANDLE(hdbc))
	}
	if henv != 0 {
		freeHandle(SQL_HANDLE_ENV, SQLHANDLE(henv))
	}
	return firstErr
}

func (c *db2Conn) Prepare(query string) (driver.Stmt, error) {
	if err := c.checkOpen(); err != nil {
		return nil, err
	}
	numInput, err := c.validateQuery(query)
	if err != nil {
		return nil, err
	}
	return &db2Stmt{conn: c, query: query, numInput: numInput}, nil
}

func (c *db2Conn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return c.Prepare(query)
}

func (c *db2Conn) validateQuery(query string) (int, error) {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return 0, driver.ErrBadConn
	}
	hdbc := c.hdbc
	c.mu.Unlock()

	var hstmt SQLHSTMT
	rc := db2Call("SQLAllocHandle", uintptr(SQL_HANDLE_STMT), uintptr(hdbc), uintptr(unsafe.Pointer(&hstmt)))
	if err := checkDB2("SQLAllocHandle(STMT)", rc, SQL_HANDLE_DBC, SQLHANDLE(hdbc)); err != nil {
		return 0, err
	}
	defer freeHandle(SQL_HANDLE_STMT, SQLHANDLE(hstmt))

	queryBytes := append([]byte(query), 0)
	rc = db2Call("SQLPrepare", uintptr(hstmt), uintptr(unsafe.Pointer(&queryBytes[0])), uintptr(len(query)))
	runtime.KeepAlive(queryBytes)
	if err := checkDB2("SQLPrepare", rc, SQL_HANDLE_STMT, SQLHANDLE(hstmt)); err != nil {
		return 0, err
	}
	var params SQLSMALLINT
	rc = db2Call("SQLNumParams", uintptr(hstmt), uintptr(unsafe.Pointer(&params)))
	if rc == SQL_SUCCESS || rc == SQL_SUCCESS_WITH_INFO {
		return int(params), nil
	}
	return -1, nil
}

func (c *db2Conn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

func (c *db2Conn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if opts.ReadOnly {
		return nil, errors.New("zos-db2: read-only transactions are not supported")
	}
	if opts.Isolation != 0 {
		return nil, fmt.Errorf("zos-db2: isolation level %d is not supported", opts.Isolation)
	}
	if err := c.checkOpen(); err != nil {
		return nil, err
	}
	if err := c.setAutoCommit(false); err != nil {
		return nil, err
	}
	return &db2Tx{conn: c}, nil
}

func (c *db2Conn) setAutoCommit(on bool) error {
	value := uintptr(SQL_AUTOCOMMIT_OFF)
	if on {
		value = uintptr(SQL_AUTOCOMMIT_ON)
	}
	c.mu.Lock()
	hdbc := c.hdbc
	c.mu.Unlock()
	if hdbc == 0 {
		return driver.ErrBadConn
	}
	rc := db2Call("SQLSetConnectAttr", uintptr(hdbc), uintptr(SQL_ATTR_AUTOCOMMIT), value, 0)
	return checkDB2("SQLSetConnectAttr(AUTOCOMMIT)", rc, SQL_HANDLE_DBC, SQLHANDLE(hdbc))
}

func (c *db2Conn) endTx(completion SQLSMALLINT) error {
	c.mu.Lock()
	hdbc := c.hdbc
	c.mu.Unlock()
	if hdbc == 0 {
		return driver.ErrBadConn
	}
	rc := db2Call("SQLEndTran", uintptr(SQL_HANDLE_DBC), uintptr(hdbc), uintptr(completion))
	txErr := checkDB2("SQLEndTran", rc, SQL_HANDLE_DBC, SQLHANDLE(hdbc))
	if err := c.setAutoCommit(true); err != nil && txErr == nil {
		txErr = err
	}
	return txErr
}

func (c *db2Conn) Ping(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	hstmt, err := c.prepareExec(ctx, "SELECT 1 FROM SYSIBM.SYSDUMMY1", nil)
	if err != nil {
		return err
	}
	freeHandle(SQL_HANDLE_STMT, SQLHANDLE(hstmt))
	return nil
}

func namedValuesToValues(args []driver.NamedValue) ([]driver.Value, error) {
	values := make([]driver.Value, len(args))
	for i, arg := range args {
		if arg.Name != "" {
			return nil, fmt.Errorf("zos-db2: named parameter %q is not supported", arg.Name)
		}
		values[i] = arg.Value
	}
	return values, nil
}

func (c *db2Conn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	values, err := namedValuesToValues(args)
	if err != nil {
		return nil, err
	}
	return c.execValues(ctx, query, values)
}

func (c *db2Conn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	values, err := namedValuesToValues(args)
	if err != nil {
		return nil, err
	}
	return c.queryValues(ctx, query, values)
}

type boundParam struct {
	data []byte
	i64  int64
	f64  float64
	ind  SQLLEN
}

func bindParams(hstmt SQLHSTMT, args []driver.Value) ([]boundParam, error) {
	params := make([]boundParam, len(args))
	for i, arg := range args {
		var data []byte
		var ind SQLLEN
		cType := SQLSMALLINT(SQL_C_CHAR)
		pType := SQLSMALLINT(SQL_VARCHAR)
		var colSize SQLULEN = 1
		var valuePtr unsafe.Pointer
		var bufLen int

		switch v := arg.(type) {
		case nil:
			data = []byte{0}
			ind = SQL_NULL_DATA
		case string:
			data = append([]byte(v), 0)
			ind = SQLLEN(len(v))
			colSize = SQLULEN(len(v))
			if colSize == 0 {
				colSize = 1
			}
			if len(v) > 32672 {
				pType = SQLSMALLINT(SQL_LONGVARCHAR)
			}
		case []byte:
			data = append(append([]byte(nil), v...), 0)
			cType = SQLSMALLINT(SQL_C_BINARY)
			pType = SQLSMALLINT(SQL_VARBINARY)
			if len(v) > 32672 {
				pType = SQLSMALLINT(SQL_LONGVARBINARY)
			}
			ind = SQLLEN(len(v))
			colSize = SQLULEN(len(v))
			if colSize == 0 {
				colSize = 1
			}
		case int64:
			params[i].i64 = v
			cType = SQLSMALLINT(SQL_C_SBIGINT)
			pType = SQLSMALLINT(SQL_BIGINT)
			colSize = 19
			ind = 0
			valuePtr = unsafe.Pointer(&params[i].i64)
			bufLen = 8
		case float64:
			params[i].f64 = v
			cType = SQLSMALLINT(SQL_C_DOUBLE)
			pType = SQLSMALLINT(SQL_DOUBLE)
			colSize = 15
			ind = 0
			valuePtr = unsafe.Pointer(&params[i].f64)
			bufLen = 8
		case bool:
			s := "0"
			if v {
				s = "1"
			}
			data = append([]byte(s), 0)
			ind = SQLLEN(len(s))
			colSize = SQLULEN(len(s))
		case time.Time:
			s := v.Format("2006-01-02 15:04:05.999999999")
			data = append([]byte(s), 0)
			ind = SQLLEN(len(s))
			colSize = SQLULEN(len(s))
		default:
			return nil, fmt.Errorf("zos-db2: unsupported parameter type %T", arg)
		}

		params[i].data = data
		params[i].ind = ind
		if valuePtr == nil {
			valuePtr = unsafe.Pointer(&params[i].data[0])
			bufLen = len(data)
		}
		rc := db2Call("SQLBindParameter",
			uintptr(hstmt), uintptr(i+1),
			uintptr(SQL_PARAM_INPUT),
			uintptr(cType), uintptr(pType),
			uintptr(colSize), 0,
			uintptr(valuePtr),
			uintptr(bufLen),
			uintptr(unsafe.Pointer(&params[i].ind)))
		if rc != SQL_SUCCESS && rc != SQL_SUCCESS_WITH_INFO {
			return nil, db2Diag("SQLBindParameter", rc, SQL_HANDLE_STMT, SQLHANDLE(hstmt))
		}
	}
	return params, nil
}

func (c *db2Conn) prepareExec(ctx context.Context, query string, args []driver.Value) (SQLHSTMT, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if err := c.checkOpen(); err != nil {
		return 0, err
	}
	c.mu.Lock()
	hdbc := c.hdbc
	c.mu.Unlock()

	var hstmt SQLHSTMT
	rc := db2Call("SQLAllocHandle", uintptr(SQL_HANDLE_STMT), uintptr(hdbc), uintptr(unsafe.Pointer(&hstmt)))
	if err := checkDB2("SQLAllocHandle(STMT)", rc, SQL_HANDLE_DBC, SQLHANDLE(hdbc)); err != nil {
		return 0, err
	}
	fail := func(err error) (SQLHSTMT, error) {
		freeHandle(SQL_HANDLE_STMT, SQLHANDLE(hstmt))
		return 0, err
	}

	queryBytes := append([]byte(query), 0)
	rc = db2Call("SQLPrepare", uintptr(hstmt), uintptr(unsafe.Pointer(&queryBytes[0])), uintptr(len(query)))
	runtime.KeepAlive(queryBytes)
	if err := checkDB2("SQLPrepare", rc, SQL_HANDLE_STMT, SQLHANDLE(hstmt)); err != nil {
		return fail(err)
	}
	params, err := bindParams(hstmt, args)
	if err != nil {
		return fail(err)
	}
	rc = db2Call("SQLExecute", uintptr(hstmt))
	runtime.KeepAlive(params)
	if rc != SQL_SUCCESS && rc != SQL_SUCCESS_WITH_INFO && rc != SQL_NO_DATA {
		return fail(db2Diag("SQLExecute", rc, SQL_HANDLE_STMT, SQLHANDLE(hstmt)))
	}
	return hstmt, nil
}

func (c *db2Conn) execValues(ctx context.Context, query string, args []driver.Value) (driver.Result, error) {
	hstmt, err := c.prepareExec(ctx, query, args)
	if err != nil {
		return nil, err
	}
	defer freeHandle(SQL_HANDLE_STMT, SQLHANDLE(hstmt))

	var count SQLLEN
	rc := db2Call("SQLRowCount", uintptr(hstmt), uintptr(unsafe.Pointer(&count)))
	if err := checkDB2("SQLRowCount", rc, SQL_HANDLE_STMT, SQLHANDLE(hstmt)); err != nil {
		return nil, err
	}
	return &db2Result{rowsAffected: int64(count)}, nil
}

func (c *db2Conn) queryValues(ctx context.Context, query string, args []driver.Value) (driver.Rows, error) {
	hstmt, err := c.prepareExec(ctx, query, args)
	if err != nil {
		return nil, err
	}
	rows, err := newDB2Rows(c, hstmt)
	if err != nil {
		freeHandle(SQL_HANDLE_STMT, SQLHANDLE(hstmt))
		return nil, err
	}
	return rows, nil
}

// db2Stmt implements driver.Stmt and the optional context statement interfaces.
// Each execution allocates and prepares a fresh statement handle, which keeps
// concurrent use of a Stmt simple and safe.
type db2Stmt struct {
	conn     *db2Conn
	query    string
	numInput int
	mu       sync.Mutex
	closed   bool
}

func (s *db2Stmt) Close() error {
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
	return nil
}

func (s *db2Stmt) NumInput() int {
	return s.numInput
}

func (s *db2Stmt) checkOpen() error {
	s.mu.Lock()
	closed := s.closed
	s.mu.Unlock()
	if closed {
		return errors.New("zos-db2: statement is closed")
	}
	return s.conn.checkOpen()
}

func (s *db2Stmt) Exec(args []driver.Value) (driver.Result, error) {
	if err := s.checkOpen(); err != nil {
		return nil, err
	}
	return s.conn.execValues(context.Background(), s.query, args)
}

func (s *db2Stmt) Query(args []driver.Value) (driver.Rows, error) {
	if err := s.checkOpen(); err != nil {
		return nil, err
	}
	return s.conn.queryValues(context.Background(), s.query, args)
}

func (s *db2Stmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	if err := s.checkOpen(); err != nil {
		return nil, err
	}
	values, err := namedValuesToValues(args)
	if err != nil {
		return nil, err
	}
	return s.conn.execValues(ctx, s.query, values)
}

func (s *db2Stmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	if err := s.checkOpen(); err != nil {
		return nil, err
	}
	values, err := namedValuesToValues(args)
	if err != nil {
		return nil, err
	}
	return s.conn.queryValues(ctx, s.query, values)
}

// db2Result implements driver.Result.
type db2Result struct {
	rowsAffected int64
}

func (r *db2Result) LastInsertId() (int64, error) {
	return 0, errors.New("zos-db2: LastInsertId is not supported")
}

func (r *db2Result) RowsAffected() (int64, error) {
	return r.rowsAffected, nil
}

// db2Tx implements driver.Tx.
type db2Tx struct {
	conn *db2Conn
	done bool
}

func (t *db2Tx) Commit() error {
	if t.done {
		return errors.New("zos-db2: transaction is already complete")
	}
	t.done = true
	return t.conn.endTx(SQL_COMMIT)
}

func (t *db2Tx) Rollback() error {
	if t.done {
		return errors.New("zos-db2: transaction is already complete")
	}
	t.done = true
	return t.conn.endTx(SQL_ROLLBACK)
}

type db2Column struct {
	name   string
	ctype  SQLSMALLINT
	coltyp SQLSMALLINT
	data   []byte
	length SQLLEN
}

// db2Rows implements driver.Rows.
type db2Rows struct {
	conn   *db2Conn
	hstmt  SQLHSTMT
	cols   []db2Column
	closed bool
}

const maxColumnBuffer = 1 << 20

func isBinaryType(t SQLSMALLINT) bool {
	switch t {
	case SQL_BINARY, SQL_VARBINARY, SQL_LONGVARBINARY, SQL_BLOB:
		return true
	}
	return false
}

func newDB2Rows(c *db2Conn, hstmt SQLHSTMT) (*db2Rows, error) {
	var ncols SQLSMALLINT
	rc := db2Call("SQLNumResultCols", uintptr(hstmt), uintptr(unsafe.Pointer(&ncols)))
	if err := checkDB2("SQLNumResultCols", rc, SQL_HANDLE_STMT, SQLHANDLE(hstmt)); err != nil {
		return nil, err
	}
	rows := &db2Rows{conn: c, hstmt: hstmt, cols: make([]db2Column, int(ncols))}
	for i := 0; i < int(ncols); i++ {
		var nameBuf [512]byte
		var nameLen SQLSMALLINT
		var colType SQLSMALLINT
		var colSize SQLULEN
		var decimalDigits SQLSMALLINT
		var nullable SQLSMALLINT
		rc = db2Call("SQLDescribeCol",
			uintptr(hstmt), uintptr(i+1),
			uintptr(unsafe.Pointer(&nameBuf[0])), uintptr(len(nameBuf)),
			uintptr(unsafe.Pointer(&nameLen)),
			uintptr(unsafe.Pointer(&colType)),
			uintptr(unsafe.Pointer(&colSize)),
			uintptr(unsafe.Pointer(&decimalDigits)),
			uintptr(unsafe.Pointer(&nullable)))
		if err := checkDB2("SQLDescribeCol", rc, SQL_HANDLE_STMT, SQLHANDLE(hstmt)); err != nil {
			return nil, err
		}
		nlen := int(nameLen)
		if nlen < 0 || nlen > len(nameBuf) {
			nlen = len(nameBuf)
		}
		col := &rows.cols[i]
		col.name = strings.TrimRight(string(nameBuf[:nlen]), "\x00")
		col.coltyp = colType
		col.ctype = SQLSMALLINT(SQL_C_CHAR)
		if isBinaryType(colType) {
			col.ctype = SQLSMALLINT(SQL_C_BINARY)
		}
		bufSize := int(colSize)
		if bufSize < 256 {
			bufSize = 256
		}
		if bufSize > maxColumnBuffer {
			bufSize = maxColumnBuffer
		}
		col.data = make([]byte, bufSize+1)
		rc = db2Call("SQLBindCol",
			uintptr(hstmt), uintptr(i+1), uintptr(col.ctype),
			uintptr(unsafe.Pointer(&col.data[0])),
			uintptr(len(col.data)),
			uintptr(unsafe.Pointer(&col.length)))
		if err := checkDB2("SQLBindCol", rc, SQL_HANDLE_STMT, SQLHANDLE(hstmt)); err != nil {
			return nil, err
		}
	}
	return rows, nil
}

func (r *db2Rows) Columns() []string {
	names := make([]string, len(r.cols))
	for i := range r.cols {
		names[i] = r.cols[i].name
	}
	return names
}

func (r *db2Rows) Close() error {
	if r.closed {
		return nil
	}
	r.closed = true
	if r.hstmt == 0 {
		return nil
	}
	rc := db2Call("SQLFreeHandle", uintptr(SQL_HANDLE_STMT), uintptr(r.hstmt))
	r.hstmt = 0
	return checkDB2("SQLFreeHandle(STMT)", rc, SQL_HANDLE_DBC, SQLHANDLE(r.conn.hdbc))
}

func (r *db2Rows) Next(dest []driver.Value) error {
	if r.closed {
		return io.EOF
	}
	rc := db2Call("SQLFetch", uintptr(r.hstmt))
	if rc == SQL_NO_DATA {
		return io.EOF
	}
	if rc != SQL_SUCCESS && rc != SQL_SUCCESS_WITH_INFO {
		return db2Diag("SQLFetch", rc, SQL_HANDLE_STMT, SQLHANDLE(r.hstmt))
	}
	if len(dest) < len(r.cols) {
		return fmt.Errorf("zos-db2: destination has %d columns, result has %d", len(dest), len(r.cols))
	}
	for i := range r.cols {
		c := &r.cols[i]
		if c.length == SQL_NULL_DATA {
			dest[i] = nil
			continue
		}
		if c.length < 0 {
			return fmt.Errorf("zos-db2: invalid length %d for column %s", c.length, c.name)
		}
		n := int(c.length)
		if n > len(c.data) {
			return fmt.Errorf("zos-db2: column %s is truncated at %d bytes", c.name, n)
		}
		if c.ctype == SQL_C_CHAR && n >= len(c.data) {
			return fmt.Errorf("zos-db2: column %s is truncated at %d bytes", c.name, n)
		}
		if c.ctype == SQL_C_BINARY {
			b := make([]byte, n)
			copy(b, c.data[:n])
			dest[i] = b
		} else {
			dest[i] = string(c.data[:n])
		}
	}
	return nil
}

func sqlTypeName(t SQLSMALLINT) string {
	switch t {
	case SQL_CHAR:
		return "CHAR"
	case SQL_VARCHAR:
		return "VARCHAR"
	case SQL_LONGVARCHAR:
		return "LONG VARCHAR"
	case SQL_DECIMAL:
		return "DECIMAL"
	case SQL_NUMERIC:
		return "NUMERIC"
	case SQL_SMALLINT:
		return "SMALLINT"
	case SQL_INTEGER:
		return "INTEGER"
	case SQL_BIGINT:
		return "BIGINT"
	case SQL_REAL:
		return "REAL"
	case SQL_FLOAT:
		return "FLOAT"
	case SQL_DOUBLE:
		return "DOUBLE"
	case SQL_DATE:
		return "DATE"
	case SQL_TIME:
		return "TIME"
	case SQL_TIMESTAMP:
		return "TIMESTAMP"
	case SQL_BINARY:
		return "BINARY"
	case SQL_VARBINARY:
		return "VARBINARY"
	case SQL_LONGVARBINARY:
		return "LONG VARBINARY"
	case SQL_BLOB:
		return "BLOB"
	case SQL_CLOB:
		return "CLOB"
	default:
		return fmt.Sprintf("SQL_TYPE_%d", int(t))
	}
}

func (r *db2Rows) ColumnTypeDatabaseTypeName(index int) string {
	if index < 0 || index >= len(r.cols) {
		return ""
	}
	return sqlTypeName(r.cols[index].coltyp)
}

var (
	_ driver.Driver                         = (*db2Driver)(nil)
	_ driver.Conn                           = (*db2Conn)(nil)
	_ driver.ConnPrepareContext             = (*db2Conn)(nil)
	_ driver.ConnBeginTx                    = (*db2Conn)(nil)
	_ driver.Pinger                         = (*db2Conn)(nil)
	_ driver.ExecerContext                  = (*db2Conn)(nil)
	_ driver.QueryerContext                 = (*db2Conn)(nil)
	_ driver.Stmt                           = (*db2Stmt)(nil)
	_ driver.StmtExecContext                = (*db2Stmt)(nil)
	_ driver.StmtQueryContext               = (*db2Stmt)(nil)
	_ driver.Result                         = (*db2Result)(nil)
	_ driver.Tx                             = (*db2Tx)(nil)
	_ driver.Rows                           = (*db2Rows)(nil)
	_ driver.RowsColumnTypeDatabaseTypeName = (*db2Rows)(nil)
)
