"""
How the fake rocket goes over the wire: a pty that looks like a USB debug board.

Run with `uv run mock-usb-debug`.
"""
from __future__ import annotations

import heapq
import os
import re
import select
import signal
import time
import tty

import crc8
import parsley
from parsley.parse_to_object import _ParsleyParseInternal

from mock_hardware.fake_rocket_data import (
    PERIODIC,
    VALVE_DELAY_S,
    RocketState,
    ox_valve_accept_command,
    ox_valve_complete_command,
)

LINK = "/tmp/mock-usb-debug"

# m + 8 hex SID + optional ",XX" data bytes + ; + 2 hex CRC (no terminator on the wire)
CMD_RE = re.compile(rb"m([0-9A-F]{8})((?:,[0-9A-F]{2})*);([0-9A-F]{2})")


# ---- dict -> the text line a USB debug board sends ----
def encode_line(msg: dict) -> bytes:
    # Parsley has no public encoder; this is the call its deprecation notice names.
    sid, data = _ParsleyParseInternal.encode_data(msg)
    line = f"{sid:03X}"
    if data:
        line += ":" + ",".join(f"{b:02X}" for b in data)
    return f"${line} \0\r\n".encode()


# ---- write to the port ----
def send(master: int, payload: bytes) -> None:
    try:
        os.write(master, payload)
    except BlockingIOError:
        pass  # nobody is reading and the buffer is full: drop the frame


# ---- find commands in incoming bytes ----
def crc_hex(sid: int, data: bytes) -> bytes:
    sid_bytes = sid.to_bytes(4, "big")      # SID as 4 bytes, most significant first
    checksum = crc8.crc8(sid_bytes + data)  # CRC-8 over SID bytes + data bytes
    text = checksum.hexdigest().upper()     # e.g. "7f" -> "7F"
    return text.encode()                    # bytes, to compare with the regex match


def extract_commands(buf: bytearray) -> list[tuple[int, bytes]]:
    """Remove complete commands from buf and return the valid ones as (sid, data)."""
    out = []
    while True:
        m = CMD_RE.search(buf)
        if not m:
            i = buf.rfind(b"m")  # keep a possible partial command for the next read
            del buf[: i if i != -1 else len(buf)]
            return out
        sid = int(m.group(1), 16)
        data = bytes.fromhex(m.group(2).decode().replace(",", ""))
        if crc_hex(sid, data) == m.group(3):
            out.append((sid, data))
        else:
            print("bad CRC, dropped:", m.group(0))
        del buf[: m.end()]


# ---- decode a command ----
def decode_command(sid: int, data: bytes) -> dict:
    """parsley.parse nests the payload under 'data'; flatten it so cmd['cmd_state'] works."""
    # TODO: parsley.parse is deprecated (2026.2). Its replacement, USBDebugParser, returns a
    # ParsleyObject instead of a dict, so migrating also changes how the valve reads commands.
    res = parsley.parse(sid, data)
    return {**res, **res.get("data", {})}


# ---- the main loop ----
def run(master: int) -> None:
    state = RocketState()
    start = time.monotonic()
    next_due = [start] * len(PERIODIC)  # when each periodic message is next due
    replies: list[float] = []           # when each pending valve completion is due
    buf = bytearray()

    while True:
        now = time.monotonic()
        t = now - start

        # send every periodic message that is due
        for i, p in enumerate(PERIODIC):
            if now >= next_due[i]:
                send(master, encode_line(p.make(t, state)))
                next_due[i] = max(next_due[i] + p.period_s, now)

        # send valve completions whose 150 ms has passed
        while replies and replies[0] <= now:
            heapq.heappop(replies)
            t_reply = time.monotonic() - start
            send(master, encode_line(ox_valve_complete_command(state, t_reply)))

        # sleep until the next thing is due, or until a command arrives
        wake = min(next_due + replies[:1])
        timeout = max(0.0, wake - time.monotonic())
        readable, _, _ = select.select([master], [], [], timeout)
        if not readable:
            continue

        # read and handle commands
        try:
            buf += os.read(master, 4096)
        except BlockingIOError:
            continue
        for sid, data in extract_commands(buf):
            try:
                cmd = decode_command(sid, data)
            except Exception as e:  # noqa: BLE001
                print(f"could not decode command {sid:08X}: {e}")
                continue
            if ox_valve_accept_command(cmd, state):
                heapq.heappush(replies, time.monotonic() + VALVE_DELAY_S)


# ---- make the port, clean up ----
def _exit(signum, frame):
    raise SystemExit(0)  # lets the finally block run when killed with SIGTERM


def main() -> None:
    master, slave = os.openpty()
    tty.setraw(slave)  # pass bytes through untouched
    os.set_blocking(master, False)

    if os.path.lexists(LINK):
        os.remove(LINK)  # leftover from a crashed run
    os.symlink(os.ttyname(slave), LINK)
    print(LINK, flush=True)

    signal.signal(signal.SIGTERM, _exit)
    try:
        run(master)
    except KeyboardInterrupt:
        pass
    finally:
        if os.path.islink(LINK):
            os.remove(LINK)  # the port disappears, so Orion sees the link go down
        os.close(master)