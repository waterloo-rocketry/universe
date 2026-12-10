# goljm

Go wrapper for the [LabJack LJM library](https://labjack.com/support/software/api/ljm),
using [purego](https://github.com/ebitengine/purego) so no cgo is needed.
LJM loads at run time, so a program that never calls into it runs without LJM installed.

```go
device, err := goljm.OpenS("T7", "ANY", goljm.IdentifierAny) // or goljm.DemoMode, without hardware
if err != nil {
	return err
}
defer device.Close()
info, err := device.Info()
```

Calls return Go values and an `error`. LJM's error codes are `goljm.Error` values,
such as `goljm.ErrDeviceNotFound`, so you can match them with `errors.Is`.
Any goroutine may call the library, except for the calls that the package documentation
lists under "Goroutines".

Needs Go 1.27 or newer, and LJM installed to use it. Supports macOS, Linux and Windows.

## Less tested: raw packets and Modbus Feedback

`WriteRaw`, `ReadRaw`, `AddressesToMBFB`, `MBFBComm` and `UpdateValues` are less tested than the rest.
The demo device can't exercise most of them: it returns an empty packet to `MBFBComm`,
and `WriteRaw` and `ReadRaw` fail on it. The tests build a command, parse a hand-made
response and check the arguments. They have not run against a real device. Few programs need
these calls, so check them on your hardware before you rely on them.

## Development

```sh
make        # lint and test
make lint   # gofmt, vet for every OS, gocyclo and gocognit
make test   # go test -race ./...
```

gocyclo and gocognit are Go tools pinned in go.mod (`go tool gocyclo`).
CI fails if any function has a cyclomatic or cognitive complexity over 15.
CI runs the lints and the tests on Linux only; `make lint` vets the macOS and Windows code.

Tests that need LJM run against its simulated demo device and skip when LJM isn't installed.
Set `GOLJM_REQUIRE_LJM=1` to make them fail instead. CI installs LJM on Linux and runs the tests this way.
The demo device can't stream, so the stream tests replace LJM's stream calls with a fake.
An end-to-end stream test needs a T7 on USB: run it with `GOLJM_T7=1`.

`errors_generated.go` comes from the copy of LJM's header in `internal/ljmheader`, and
tests check goljm's other constants against it. `make lint` fails if the generated file is out of date.
To move to a new LJM release, follow `internal/ljmheader/README.md`.
