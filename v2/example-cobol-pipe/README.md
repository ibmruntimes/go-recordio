# AMODE 31 COBOL program over pipes

This example runs an AMODE 31 COBOL calculator (`pfix`) as a child process and
talks to it with stdin and stdout pipes. The Go program parses infix arithmetic
expressions, converts them to postfix tokens and sends the tokens to COBOL,
which evaluates them with decimal arithmetic and returns the result.

## Prerequisites

* The z/OS COBOL compiler driver `cob2`. The `dotest` script compiles `pfix`
  with `-q32` for AMODE 31.
* Go's `os/exec` support on z/OS.

## Build and run

```bash
./dotest
```

The script builds `pfix` and `gocal`, then feeds three sample expressions to
`gocal`. To run it interactively:

```bash
./gocal
```

Enter an expression such as `200.6 + (232.34/3.1)` and press Enter. Enter
`Ctrl+D` to exit.
