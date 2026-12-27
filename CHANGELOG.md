# Changelog

All notable changes to this project will be documented in this file.

## [Unreleased]

### Added
- `v2/utils`: SMF real-time interface wrappers for `IFAMQRY`, `IFAMCON`,
  `IFAMGET`, and `IFAMDSC`, using the control-block entry point lookup and
  per-call 31-bit DSA
- `v2/example-smfrt`: query, connect, get, and disconnect example for the SMF
  real-time interface
- `v2/eznosql`: Go bindings for the EzNoSQL (VSAMDB) C API, `znsq_*` entry
  points of `libigwznsqd64.so`, including the full IBM reason code table
- `v2/example-vsamdb`: example program for a JSON VSAMDB (GitHub issue #7):
  create and destroy a database and a secondary index, read by primary key,
  sequential read over a secondary index, update, delete and statistics
- `v2/example-ifausage`: IFAUSAGE wrapper example
- `v2/example-osvrm`: CVT and ECVT VRM extraction example
- `v2/example-db2-driver`: `database/sql` driver named `zos-db2` for DB2 CLI,
  using the DSNAOINI file or data set member passed to `sql.Open`
- `v2/example-recordio/testesds.go`: VSAM ESDS example
- `v2/example-recordio/testpdsdd.go`: read a PDS member through a DD
  allocated with `github.com/ccw-1/go-dynalloc`
- `v2.Fdopen`: create a `RecordStream` from an existing file descriptor

### Changed
- Root `README.md` is a short v2 landing page; the frozen v1 API and
  examples moved to `README-v1.md`
- `v2/README.md`, `v2/utils/README.md` and the example READMEs describe the
  v2 API, package contents and prerequisites
- Example code uses explicit error checks, balanced allocation and cleanup,
  and non-copied wait groups

## [0.0.1] - 2021-10-05

### Added
- Added a changelog

[unreleased]: https://github.com/ibmruntimes/go-recordio/compare/v0.0.1...HEAD
[0.0.1]: https://github.com/ibmruntimes/go-recordio/releases/tag/v0.0.1
