from collections.abc import Iterable
from pathlib import Path
from string import Template
from typing import Any

from gen_parsley.models import RocketCAN
from gen_parsley.utils import snake_to_title_case

_TEMPLATES_DIR = Path(__file__).parent / "templates"
_FILE_TMPL_PATH = _TEMPLATES_DIR / "messageTypes" / "file.ts"
_TYPE_BLOCK_TMPL_PATH = _TEMPLATES_DIR / "messageTypes" / "typeBlock.ts"


def render(data: RocketCAN) -> str:
    # load templates
    with open(_FILE_TMPL_PATH, "r", encoding="utf8") as f:
        FILE_TMPL = Template(f.read())
    with open(_TYPE_BLOCK_TMPL_PATH, "r", encoding="utf8") as f:
        TYPE_BLOCK_TMPL = Template(f.read())

    blocks: list[dict] = []

    # message types
    blocks.append(
        {
            "title": "Message Types",
            "name": "msg_type",
            "entries": _hex_entries([(m.name, m.id) for m in data.messages]),
        }
    )

    for enum in data.enums:
        blocks.append(
            {
                "title": snake_to_title_case(enum.name),
                "name": enum.name,
                "entries": _hex_entries(
                    (f"{enum.prefix}_{v.name}", v.value) for v in enum.members
                ),
            }
        )

    for bitfield in data.bitfields:
        blocks.append(
            {
                "title": f"{snake_to_title_case(bitfield.name)} Offset (bitfield positions)",
                "name": f"{bitfield.name}_offset",
                "entries": _hex_entries(
                    (f"{bitfield.prefix}_{v.name}", v.bit) for v in bitfield.bits
                ),
            }
        )

    type_blocks = "\n".join(TYPE_BLOCK_TMPL.substitute(b) for b in blocks)
    return FILE_TMPL.substitute(type_blocks=type_blocks)


def _obj_entries(items: Iterable[tuple[Any, Any]]) -> str:
    return "\n".join(f"    {name}: {val}," for name, val in items)


def _hex_entries(items: Iterable[tuple[str, int]]) -> str:
    return _obj_entries((name, f"0x{val:02X}") for name, val in items)
