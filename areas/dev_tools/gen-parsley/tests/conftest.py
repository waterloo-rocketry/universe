import pytest

# Pytest skips this directory during recursive discovery and honors explicit paths into it.
collect_ignore = ["integration"]


def pytest_addoption(parser):
    parser.addoption(
        "--rocketcan",
        metavar="PATH",
        help="RocketCAN YAML for the parsley-ts integration checks",
    )


@pytest.fixture
def rocketcan_yaml() -> str:
    return """\
sid:
  fields:
    - name: prio
      index: 1
      bits: 2
      type: enum
      enum: STATE
    - name: message_type
      index: 2
      bits: 7
      type: message_type
    - name: board_type
      index: 3
      bits: 6
      type: enum
      enum: STATE
    - name: board_inst
      index: 4
      bits: 6
      type: enum
      enum: STATE
    - name: metadata
      index: 5
      bits: 8
      type: metadata
message-fields:
  - id: ts
    name: state
    type: enum
    enum: STATE
    bytes: 1
messages:
  - name: LEDS_OFF
    desc: turn off
    id: 0x20
    metadata:
      name: ts
      type: uint
      bytes: 1
    fields:
      - name: state
        index: 1
        type: enum
        enum: STATE
        bytes: 1
      - ref: ts
        index: 2
enums:
  - name: STATE
    prefix: S
    members:
      - name: OFF
        value: 0
        doc-link: http://x
bitfields:
  - name: FLAGS
    prefix: F
    bits:
      - name: B0
        bit: 0
"""


@pytest.fixture
def rocketcan_doc():
    return {
        "sid": {"fields": [
            {"name": "prio", "index": "1", "bits": "2", "type": "enum", "enum": "STATE"},
            {"name": "message_type", "index": "2", "bits": "7", "type": "message_type"},
            {"name": "board_type", "index": "3", "bits": "6", "type": "enum", "enum": "STATE"},
            {"name": "board_inst", "index": "4", "bits": "6", "type": "enum", "enum": "STATE"},
            {"name": "metadata", "index": "5", "bits": "8", "type": "metadata"},
        ]},
        "message_fields": [{"id": "ts", "name": "state", "type": "enum", "enum": "STATE", "bytes": "1"}],
        "messages": [
            {
                "name": "LEDS_OFF",
                "desc": "turn off",
                "id": "0x20",
                "metadata": {"name": "ts", "type": "uint", "bytes": "1"},
                "fields": [
                    {"name": "state", "type": "enum", "enum": "STATE", "bytes": "1", "index": "1"},
                    {"ref": "ts", "index": "2"},
                ],
            }
        ],
        "enums": [
            {
                "name": "STATE",
                "prefix": "S",
                "members": [{"name": "OFF", "value": "0", "doc_link": "http://x"}],
            }
        ],
        "bitfields": [{"name": "FLAGS", "prefix": "F", "bits": [{"name": "B0", "bit": "0"}]}],
    }
