# Process tree example

This example calls the USS assembler service BPX4GTH through `utils.Bpxcall`
and prints the process list as a tree with PID, parent PID and command line.
It uses the `Pgtha`, `Pgthb`, `Pgthc` and `Pgthf` DSECT layouts for the input
parameter area and the returned output area.

BPX4GTH is one of the USS assembler callable services described in:
https://www.ibm.com/docs/en/zos/2.5.0?topic=64-bpx4gth-getthent-example

The USS assembler services are AMODE 64. The example needs no below-the-bar
storage or save area. Each BPX4GTH call returns the next process in the output
area. The example extracts the PGTHC process information and the PGTHF command
text, converts the command from EBCDIC and draws the tree.

## Build and run

```bash
go build -o pstree
./pstree
./pstree -A
```

By default the tree uses Unicode box drawing characters. The `-A` flag selects
ASCII box characters.
