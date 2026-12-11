# goljm

Go wrapper for the [LabJack LJM library](https://labjack.com/support/software/api/ljm),
using [purego](https://github.com/ebitengine/purego) so no cgo is needed.
LJM loads at run time, so a program that never calls into it runs without LJM installed.

Needs Go 1.27 or newer, and LJM installed to use it. Supports macOS, Linux and Windows.

## Development

```sh
make        # lint and test
make lint   # gofmt, vet for every OS, gocyclo and gocognit
make test   # go test -race ./...
```

gocyclo and gocognit are Go tools pinned in go.mod (`go tool gocyclo`).
CI fails if any function has a cyclomatic or cognitive complexity over 15.
CI runs the lints and the tests on Linux only; `make lint` vets the macOS and Windows code.

Tests that need LJM skip when LJM isn't installed.
Set `GOLJM_REQUIRE_LJM=1` to make them fail instead.

`errors_generated.go` comes from the copy of LJM's header in `internal/ljmheader`, and
tests check goljm's other constants against it. `make lint` fails if the generated file is out of date.
To move to a new LJM release, follow `internal/ljmheader/README.md`.
