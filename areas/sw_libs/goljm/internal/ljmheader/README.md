# ljmheader

`LabJackM.h` is LabJack's C header for the LJM library, copied here unchanged.
`internal/generrors` generates goljm's error codes from it, and goljm's tests check
the other constants against it.

## Version

- LJM **1.23.4** (`#define LJM_VERSION 1.2304` in the header). `Version` in `ljmheader.go` says the same;
  a test fails if the two differ.
- Source: the Linux installer `LabJack-LJM_2025-05-07.zip`. Its `labjack_ljm_installer.run` holds
  the header at `ljm/include/LabJackM.h`.
  The macOS installer of the same release puts the same file at `/usr/local/include/LabJackM.h`.
- SHA-256: `327b84bd187a8376db0500ef86a7a144cc8b3415135d9e6fc3c46251f8a7a16f`

## License

The header is © LabJack Corporation under the MIT license. See `LICENSE`, copied from the
installer's `license.txt`.

## Updating to a new LJM release

Get the installers from LabJack:

- [LJM software installer downloads](https://support.labjack.com/docs/ljm-software-installer-downloads-t4-t7-t8-digit)
- All released installers, by date: <https://files.labjack.com/installers/LJM/>

Then:

1. Copy `LabJackM.h` from the new release over the one here. The macOS and Linux installers
   put it in `/usr/local/include`. To take it from the Linux zip without installing, unzip it and run
   `sh labjack_ljm_installer.run --tar xf ./ljm/include/LabJackM.h ./ljm/share/license.txt`.
2. Set `Version` in `ljmheader.go`, and update the version, source and SHA-256 above.
3. Check `LICENSE` against the first section of the new release's `ljm/share/license.txt`.
4. In `areas/sw_libs/goljm`, run `go generate ./...` and `make`. Failing header tests name
   each goljm constant whose value changed and each new constant goljm lacks.
5. Pin CI's LJM installer (`.github/workflows/ci.yml`) to the same release and its SHA-256,
   then run `uv run tools/build_ci` from the repository root.
