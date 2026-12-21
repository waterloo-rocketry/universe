# goljm

Go wrapper for the [LabJack LJM library](https://labjack.com/support/software/api/ljm),
using [purego](https://github.com/ebitengine/purego) so no cgo is needed.
Just a skeleton for now: it only loads the library.

```sh
make        # lint and test
make lint   # gofmt, vet for every OS, gocyclo and gocognit
make test   # go test -race ./...
```

gocyclo and gocognit are Go tools pinned in go.mod (`go tool gocyclo`).
CI fails if any function has a cyclomatic or cognitive complexity over 15.
CI runs the lints and the tests on Linux only; `make lint` vets the macOS and Windows code.

Needs Go 1.27 or newer. Using it also needs LJM installed. Tests that need LJM skip without it; set `GOLJM_REQUIRE_LJM=1` to make them fail instead. Supports macOS, Linux and Windows.
