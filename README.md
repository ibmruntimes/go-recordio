# go-recordio

Record I/O in Go for z/OS. The module calls the LE C stdio record interface
directly, so a Go program can read and write VSAM data sets, PDS members and
sequential data sets without cgo. It also provides low-level wrappers for z/OS
system macros and the EzNoSQL JSON VSAMDB API.

## Which version should I use?

Use v2 for all new code. Active development happens in `v2/`.

* Current module: `github.com/ibmruntimes/go-recordio/v2`, source in `v2/`,
  documentation in `v2/README.md`, examples in `v2/example-*/`.
* Legacy module: `github.com/ibmruntimes/go-recordio`, source in the repository
  root (`record.go`, `utils/`, `example/`). It is frozen and receives no new
  features.

Go modules require the major version suffix in the module path for versions
above v1. The root module keeps the old path for existing users, and `v2/`
has its own `go.mod`:

```text
module github.com/ibmruntimes/go-recordio
module github.com/ibmruntimes/go-recordio/v2
```

### Installation

For new code:

```bash
go get github.com/ibmruntimes/go-recordio/v2
```

```go
import zosrecordio "github.com/ibmruntimes/go-recordio/v2"
```

See `v2/README.md`, `v2/utils/README.md` and `v2/example-recordio/` for the
current API and examples.

For existing v1 code:

```go
import zosrecordio "github.com/ibmruntimes/go-recordio"
```

## Repository layout

* `v2/record.go`, `v2/utils/`, `v2/eznosql/`, `v2/record_test.go`: current code
* `v2/example-*/`: current examples for record I/O, COBOL, DB2, DVM, GSKCMS64,
  IFAUSAGE, load modules, EzNoSQL and other z/OS services
* `v2/README.md`, `v2/utils/README.md`: current documentation
* `v2/LICENSE`, `v2/CONTRIBUTING.md`, `v2/MAINTAINERS.md`: v2 legal and project
  files
* `record.go`, `utils/`, `example/`: legacy v1 code, frozen

## Tools

`godsect` creates Go structures from an HLASM ADATA file:

```bash
go install github.com/IBM/godsect@latest
```

## Appendix: legacy v1 API (frozen)

The following interfaces are defined in the root `record.go`:

```go
// Fopen takes a name and mode as strings and returns a RecordStream.
func Fopen(fname string, mode string) (rs RecordStream)

// Freopen behaves the same as Fopen, but takes a previously used RecordStream.
func Freopen(fname string, mode string, rs RecordStream) (rso RecordStream)

// Flocate locates a record by key, received as a byte slice.
// It returns 0 if successful, otherwise EOF.
func (rs RecordStream) Flocate(key []byte, options LocOptions) int

// Fread reads a record.
// If the buffer is not big enough, the record is truncated.
// The actual number of bytes read is returned.
func (rs RecordStream) Fread(buffer []byte) int

// Fdelrec deletes the last record read.
// It returns 0 if successful, otherwise non-zero.
func (rs RecordStream) Fdelrec() int

// Feof returns the last EOF flag value.
func (rs RecordStream) Feof() bool

// Ferror returns the last error value.
func (rs RecordStream) Ferror() error

// Fupdate updates the last record read to the new record value in buffer.
// It returns the size of the updated record.
func (rs RecordStream) Fupdate(buffer []byte) int

// Fwrite writes one record contained in buffer to the rs stream.
// It returns the number of bytes written.
// The size of the record is the size of the slice.
func (rs RecordStream) Fwrite(buffer []byte) int

// Fclose closes the stream. It returns 0 if successful, otherwise EOF.
func (rs RecordStream) Fclose() int
```

### Utility functions

Record I/O usually uses a language structure to represent a record. In C a
program casts the struct to and from a byte array. Go does not provide that
cast, so v1 provides these conversion functions:

```go
// ConvertStringToSlice copies the string into the given slice.
// It always includes a null terminator in the copy.
// It returns a new empty slice if the string does not fit.
func ConvertStringToSlice(s string, bi []byte) (bo []byte)

// ConvertStructToSlice returns a byte slice that shares storage with the
// incoming struct. The length of the slice is the size of the struct.
func ConvertStructToSlice(i interface{}) (slice []byte)

// ConvertSliceToStruct returns an interface that can be type asserted to the
// same type as the incoming pointer to struct i.
// The resulting pointer shares storage with the incoming byte slice bi.
// The struct size is the second returned value.
// If bi is not big enough, it returns <nil, 0>.
func ConvertSliceToStruct(i interface{}, bi []byte) (interface{}, int)
```

Example use:

```go
var buffp *FixedHeader_T
buffp_, buffSize := zosrecordio.ConvertSliceToStruct(buffp, myBigSlice)
buffp = buffp_.(*FixedHeader_T)
```

### Example (legacy v1)

The `example/` directory contains a program that builds with `go build
test.go`. It exercises most of the v1 interfaces with a struct inspired by the
blog "VSAM: The no-charge z/OS DB" by Mike Fulton
(https://makingdeveloperslivesbetter.wordpress.com/2021/03/17/vsam-the-no-charge-z-os-db/).
Pass the name of the KEY.PATH data set for a VSAM cluster. For a cluster named
`HLQ.TESTDB`, run:

```bash
./test "//'HLQ.TESTDB.KEY.PATH'"
```

The source repository for the sample VSAM database is
`git@github.com:MikeFultonDev/samples.git`, branch `Xsysvar`. The script needs Z
Open Automation Utilities (ZOAU).

For current examples, see `v2/example-recordio/` and the other `v2/example-*/`
directories.
