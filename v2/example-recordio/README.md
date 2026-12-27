# Record I/O examples

This directory contains six standalone programs. Build each file separately
because they are all package `main` in the same directory.

## Example 1: VSAM record I/O (test.go)

```bash
go build test.go
./test "//'HLQ.TESTDB.KEY.PATH'"
```

The program opens a VSAM data set, writes records, reads them back, locates a
record by key with `Flocate`, updates it with `Fupdate` and reads the data set
again. It also shows the struct overlay helpers from `utils`.

Create a VSAM database with the `crtvsamxsysvar` script from
`git@github.com:MikeFultonDev/samples.git`, branch `Xsysvar`. The script needs Z
Open Automation Utilities (ZOAU).

## Example 2: PDS member reader (testpds.go)

```bash
go build testpds.go
./testpds
./testpds -i "//'HLQ.MY.PDS(MEMBER)'" -t "rb, lrecl=80, blksize=80, recfm=fb, type=record"
```

The default reads `SYS1.MACLIB(EXCP)` and prints each record as ASCII. Use `-i`
to select another data set or member and `-t` to change the `fopen` options.

## Example 3: Batch SYSIN to SYSPRINT (batch1.go)

```bash
go build batch1.go
cp -X batch1 "//'YOUR.GO.PDSE(BATCH1)'"
```

Copy `gobatch.jcl` and modify the job card, data set names and PDSE member. The
job runs `PGM=BATCH1` and copies SYSIN records to SYSPRINT with record I/O.

## Example 4: Batch Go output (batch2.go)

```bash
go build batch2.go
cp -X batch2 "//'YOUR.GO.PDSE(BATCH2)'"
```

Run the same job with `PGM=BATCH2`. The program redirects Go standard output
and standard error to pipes, reads the lines and writes them to SYSPRINT and
SYSTERM with record I/O. It uses `zosrecordio.Fdopen` on saved file descriptors
so the reader goroutines write to the original job output.

Batch mode is not officially supported. The batch examples demonstrate the
package in a z/OS batch job and are not a supported Go runtime mode.

## Example 5: VSAM ESDS (testesds.go)

```bash
go build testesds.go
./testesds "//'HLQ.ESDS'"
```

This program reads and writes a VSAM ESDS (entry-sequenced data set). An ESDS
works like a sequential data set: `Fwrite` appends records, `Fread` reads them
in order, and `Flocate(rba, Loc_RBA_EQ)` gives random access by RBA. Pass the RBA
as a right-justified binary value of 4 or 8 bytes. `Fupdate` updates the last
record read in place. `Fdelrec` is not supported for ESDS.

Define the cluster with `NONINDEXED` in IDCAMS. Without it IDCAMS defaults to a
KSDS with `KEYS(64,0)`:

```text
DEFINE CLUSTER (NAME(HLQ.ESDS) NONINDEXED LOG(NONE) UNIQUE -
   TRACKS(1,1) RECSZ(80,80))
```

## Example 6: PDS member through an allocated DD (testpdsdd.go)

```bash
go build testpdsdd.go
./testpdsdd
./testpdsdd -dd MYDD -d SYS1.MACLIB -m EXCP -t "rb, lrecl=80, blksize=80, recfm=fb, type=record"
```

This program allocates the PDS to a DD name with `go-dynalloc`, then opens a
member through that DD with `//DD:ddname(member)` and prints the records. The
default reads `SYS1.MACLIB(EXCP)` through DD `PDSDD`. The `go-dynalloc` package
is declared in `v2/go.mod`.
