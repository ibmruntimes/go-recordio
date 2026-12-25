# go-recordio

Record I/O for z/OS in Go, and low-level wrappers for z/OS system macros and the
EzNoSQL JSON VSAMDB API.

Use v2 for all new code. Active development happens in [v2/](v2/).

* Module: `github.com/ibmruntimes/go-recordio/v2`
* Source: [v2/](v2/), with [v2/record.go](v2/record.go), [v2/utils/](v2/utils/),
  [v2/eznosql/](v2/eznosql/) and `v2/example-*/`
* Documentation: [v2/README.md](v2/README.md) and
  [v2/utils/README.md](v2/utils/README.md)

## Installation

```bash
go get github.com/ibmruntimes/go-recordio/v2
```

```go
import zosrecordio "github.com/ibmruntimes/go-recordio/v2"
```

See [v2/README.md](v2/README.md), [v2/utils/README.md](v2/utils/README.md)
and [v2/example-recordio/](v2/example-recordio/) for the current API and
examples.

Go modules require the major version suffix in the module path for versions
above v1, so v2 has its own `go.mod`:

```text
module github.com/ibmruntimes/go-recordio/v2
```

## Legacy v1 module

The repository root holds the old module `github.com/ibmruntimes/go-recordio`
(`record.go`, `utils/`, `example/`). It is frozen and receives no new features.
See [README-v1.md](README-v1.md) for the v1 API, its utility functions and the v1 examples.

## Tools

`godsect` creates Go structures from an HLASM ADATA file:

```bash
go install github.com/IBM/godsect@latest
```
