"""Writes a local file onto a card in the on-card chunk format."""

from __future__ import annotations

import re
from pathlib import Path
from typing import BinaryIO

from .chunk import Chunk, encode_chunk
from .config import STARTUP_COUNTER, FormatConfig
from .export import ScanResult, scan

# Export names files like "00001.TXT".
NAME_PATTERN = re.compile(r"([0-9]{5})(\.[A-Za-z0-9]+)")


def parse_filename(path: str | Path, config: FormatConfig) -> tuple[int, int]:
    """Return (startup counter, data type id) from a file's name."""
    name = Path(path).name
    match = NAME_PATTERN.fullmatch(name)
    if match is None:
        raise ValueError(f"{name!r} is not named like 00001.TXT")

    counter = int(match.group(1))
    limit = config.values[STARTUP_COUNTER].max
    if counter > limit:
        raise ValueError(f"startup counter {counter} is over {limit}")

    ext = match.group(2).upper()
    for number, data_type in config.types.items():
        if data_type.ext.upper() == ext:
            return counter, number
    raise ValueError(f"unknown file extension {ext}")


def next_free_slot(result: ScanResult) -> int:
    """The slot after the last used one (valid, duplicate or corrupt)."""
    used = [chunk.slot for record in result.files.values()
            for chunk in record.chunks]
    used += [chunk.slot for chunk in result.duplicates]
    used += [slot for slot, _ in result.corrupt]
    return max(used, default=-1) + 1


def import_file(card: BinaryIO, path: str | Path,
                config: FormatConfig) -> tuple[int, int]:
    """Append a file to the card. Return (first slot, number of chunks).

    Every check happens before the first write.
    """
    counter, data_type = parse_filename(path, config)
    data = Path(path).read_bytes()
    if not data:
        raise ValueError("the file is empty")

    card.seek(0)
    result = scan(card, config)
    if result.files:
        generation = max(key[0] for key in result.files)
        last = max(key[1] for key in result.files if key[0] == generation)
        if counter < last:
            raise ValueError(
                f"startup counter {counter} is older than {last} on the card")
        if (generation, counter, data_type) in result.files:
            raise ValueError("that file is already on the card")

    size = config.data_size
    pieces = [data[i:i + size] for i in range(0, len(data), size)]
    first = next_free_slot(result)
    if first + len(pieces) > result.slots:
        raise ValueError("not enough free slots on the card")

    card.seek(first * config.slot_size)
    for segment, piece in enumerate(pieces):
        chunk = Chunk(counter, data_type, segment, piece)
        card.write(encode_chunk(chunk, config))
    card.flush()
    return first, len(pieces)
