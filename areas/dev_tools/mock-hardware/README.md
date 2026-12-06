# mock-hardware

Fake ground hardware on fake serial ports, so Orion can be tested without a rocket.
Each mock is its own process that creates a pseudo-terminal (pty), links it at a fixed
path, and talks over it the way the real board does.

**Status:** one mock is built, the USB debug board. The LTT radio mock
(`mock:/tmp/mock-ltt-radio`) isn't built yet.

## Prerequisites

- **Mac or Linux.** The mocks use `os.openpty()`, which native Windows doesn't have. On
  Windows, use WSL.
- **uv** (see the [root README](../../../README.md)). It installs Python and the
  dependencies.

No hardware is needed.

## Setup

```sh
uv sync
uv run pytest
```

Run every command below from `areas/dev_tools/mock-hardware`.

## Mock USB debug board

A fake USB debug board, or an umbilical support board (same format). It sends the
cold-flow frames from the spec's `mock-can` table (section 2.7) and answers valve
commands.

```sh
uv run mock-usb-debug
# /tmp/mock-usb-debug
```

It prints the link path and keeps running. Ctrl-C stops it and removes the link, so Orion
sees the port go down.

To look at what it sends, read the port from a second terminal:

```sh
cat -v /tmp/mock-usb-debug
```

To check that Orion accepts the config for it:

```sh
cd ../../apps/orion
go run ./cmd/orion can configs/mock.toml --verify-config
# configs/mock.toml: ok (orion can)
```

### What it sends

| Message | Rate |
| --- | --- |
| `SENSOR_ANALOG16`, PT channel 1: ramps 0 to 1000 counts over 60 s (pt-ox-tank x 4/3, 5 ms lag, +/-2 psi noise) | 100 Hz |
| `SENSOR_ANALOG16`, PT channel 2: holds at 660 counts | 100 Hz |
| `ACTUATOR_STATUS` for the OX injector valve | 1 Hz, and on change |
| `GENERAL_BOARD_STATUS` | 1 Hz |

Each line on the port is `$<SID>:<data bytes>`, in hex, the way a USB debug board prints a
CAN frame. The SID and data come from Parsley's `encode_data`.

### Commands

An `ACTUATOR_CMD` for `ACTUATOR_OX_INJECTOR_VALVE`, written to the port as
`m<SID>,<bytes>;<crc>`, is answered with an `ACTUATOR_STATUS` 150 ms later. The reply's
`cmd_state` changes at once and `curr_state` 150 ms later, so for 150 ms the two differ.

The CRC is CRC-8 over the 4-byte SID plus the data bytes. Commands with a bad CRC are
dropped, and a line saying so is printed.

### Config

[`areas/apps/orion/configs/mock.toml`](../../apps/orion/configs/mock.toml) is a CAN source
in test mode on `mock:/tmp/mock-usb-debug`. One CAN link is one file, so the LTT radio
source will be a second file once its mock exists.

## Check

CI runs these two commands ([`.github/workflows/ci.yml`](.github/workflows/ci.yml)). There
is no linter or formatter configured for this project.

```sh
uv sync
uv run pytest
```

Run pytest from this folder. From the repo root it tries to collect every project's tests
and fails on their missing dependencies.

The tests cover every frame decoding with Parsley, the spec's signal values, command
parsing (good, bad CRC, split and merged reads) and the valve's command and reply logic.
They don't start the pty or measure the 150 ms delay. Check those by hand with the steps
above.

## Layout

| Path | What it holds |
| --- | --- |
| `mock_hardware/fake_rocket_data.py` | What the fake rocket sends: the messages, their rates, and the valve's state. No I/O, so other mocks import it |
| `mock_hardware/usb_debug_board.py` | How it goes over the wire: the pty and link, the line format, and command handling |
| `tests/` | One test file per source file |

## Common problems

- **`error: Failed to spawn: mock-usb-debug`**: run `uv sync` in this folder first. The
  command is installed from `pyproject.toml`.
- **`cat /tmp/mock-usb-debug`: no such file**: the mock isn't running, or it was stopped.
  Start it again.
- **The link is left behind after `kill -9`**: that signal can't be caught. The next start
  removes the old link.
- **Frames stop after a few seconds with no reader**: expected. The pty buffer fills and the
  mock drops frames instead of blocking.
- **`DeprecationWarning` for `parse`**: Parsley has deprecated `parsley.parse`. The mock still
  uses it, and the test output shows the warning.
- **`warning: Failed to hardlink files`** when the repo is on `/mnt/c` in WSL: harmless. Set
  `UV_LINK_MODE=copy` to silence it.