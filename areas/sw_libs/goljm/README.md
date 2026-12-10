# goljm

Go wrapper for the [LabJack LJM library](https://labjack.com/support/software/api/ljm),
using [purego](https://github.com/ebitengine/purego) so no cgo is needed.
Just a skeleton for now: it only loads the library.

```sh
go test ./...
go run github.com/fzipp/gocyclo/cmd/gocyclo@v0.6.0 -over 15 .
go run github.com/uudashr/gocognit/cmd/gocognit@v1.3.0 -over 15 .
```

CI fails if any function has a cyclomatic or cognitive complexity over 15.

Needs Go 1.27 or newer. Using it also needs LJM installed. Tests that need LJM skip without it; set `GOLJM_REQUIRE_LJM=1` to make them fail instead. Supports macOS, Linux and Windows.
