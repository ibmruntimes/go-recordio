# Legacy v1 record I/O examples

The files in this directory exercise the frozen v1 module
`github.com/ibmruntimes/go-recordio`. New code should use `v2/` and the
examples in `v2/example-recordio/`.

## Example 1: VSAM record I/O (test.go)

```bash
go build test.go
./test "//'HLQ.TESTDB.KEY.PATH'"
```

Create a VSAM database with the `crtvsamxsysvar` script from
`git@github.com:MikeFultonDev/samples.git`, branch `Xsysvar`. The script needs Z
Open Automation Utilities (ZOAU).

## Example 2: PDS member reader (testpds.go)

```bash
go build testpds.go
./testpds
```

The program reads the PDS member `SYS1.MACLIB(EXCP)` and prints it on the
screen.

## Example 3: Batch SYSIN to SYSPRINT (batch1.go)

```bash
go build batch1.go
cp -X batch1 "//'YOUR.GO.PDSE(BATCH1)'"
```

`gobatch.jcl` contains a sample JCL job. Modify the job card, data set names
and PDSE member. The example copies SYSIN to SYSPRINT.

## Example 4: Batch Go output (batch2.go)

```bash
go build batch2.go
cp -X batch2 "//'YOUR.GO.PDSE(BATCH2)'"
```

`gobatch.jcl` contains a sample JCL job. Modify it for `PGM=BATCH2`. The
example sends Go `print()` output to SYSPRINT.

Batch mode is not officially supported. The batch examples only demonstrate
this package.
