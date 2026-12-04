"""Write parsley-go's golden fixtures from Python Parsley.

Run from areas/sw_libs/parsley; see the README for details.
"""

import argparse
import json
from pathlib import Path
from typing import Any

from strictyaml import load as strict_yaml_load

from parsley import fields as parsley_fields
from parsley import message_types as mt
from parsley.bitstring import BitString
from parsley.message_definitions import (
    BOARD_INST_ID,
    BOARD_TYPE_ID,
    CAN_MESSAGE,
    MESSAGE_METADATA,
    MESSAGE_PRIO,
    MESSAGE_TYPE,
    TIMESTAMP_2,
)
from parsley.parse_to_object import USBDebugParser
from parsley.parsley_message import ParsleyObject


PROJECT_DIR = Path(__file__).resolve().parent
YAML_PATH = PROJECT_DIR.parents[1] / "apis" / "rocketcan" / "rocketcan.yaml"
FIXTURE_PATH = PROJECT_DIR.parent / "parsley-go" / "fixtures" / "frames.json"


FIELD_RENAMES: dict[str, dict[str, str]] = {
    "GENERAL_BOARD_STATUS": {"board_error_bitfield": "BOARD_ERROR_BITFIELD"},
    "RESET_CMD": {
        "target_board_type_id": "TARGET_BOARD_TYPE_ID",
        "target_board_inst_id": "TARGET_BOARD_INST_ID",
    },
    "DEBUG_RAW": {"string": "RAW_DATA"},
    "CONFIG_SET": {
        "target_board_type_id": "TARGET_BOARD_TYPE_ID",
        "target_board_inst_id": "TARGET_BOARD_INST_ID",
        "config_id": "CONFIG_ID",
        "config_value": "CONFIG_VALUE",
    },
    "CONFIG_STATUS": {"config_id": "CONFIG_ID", "config_value": "CONFIG_VALUE"},
    "ACTUATOR_CMD": {"cmd_state": "ACTUATOR_CMD_STATE"},
    "ACTUATOR_STATUS": {
        "cmd_state": "ACTUATOR_CMD_STATE",
        "curr_state": "ACTUATOR_CURR_STATE",
    },
    "ALT_ARM_CMD": {"alt_arm_state": "ALT_ARM_STATE"},
    "ALT_ARM_STATUS": {
        "alt_arm_state": "ALT_ARM_STATE",
        "drogue_v": "DROGUE_V",
        "main_v": "MAIN_V",
    },
    "SENSOR_ANALOG16": {"value": "VALUE"},
    "SENSOR_ANALOG32": {"value": "VALUE"},
    "SENSOR_2D_ANALOG24": {"value_x": "VALUE_X", "value_y": "VALUE_Y"},
    "SENSOR_3D_ANALOG16": {
        "value_x": "VALUE_X",
        "value_y": "VALUE_Y",
        "value_z": "VALUE_Z",
    },
    "GPS_TIMESTAMP": {
        "hrs": "UTC_HOURS",
        "mins": "UTC_MINUTES",
        "secs": "UTC_SECONDS",
        "dsecs": "UTC_DSECONDS",
    },
    "GPS_LATITUDE": {
        "degs": "DEGREES",
        "mins": "MINUTES",
        "dmins": "DMINUTES_H",
        "direction": "DIR_NS",
    },
    "GPS_LONGITUDE": {
        "degs": "DEGREES",
        "mins": "MINUTES",
        "dmins": "DMINUTES_H",
        "direction": "DIR_EW",
    },
    "GPS_ALTITUDE": {"altitude": "ALT", "daltitude": "DALT"},
    "GPS_INFO": {"num_sats": "NUM_SAT", "quality": "QUALITY"},
    "STREAM_STATUS": {"total_size": "TOTAL_SIZE", "tx_size": "TX_SIZE"},
    "STREAM_DATA": {"data": "DATA"},
    "STREAM_RETRY": {},
    "TELEMETRY_INFO": {"lqi": "LQI", "rssi": "RSSI"},
    "TELEMETRY_STATE_SWITCH": {},
    "CANARD_FIRMWARE_ERROR": {
        "error_bitfield": "ERROR_CODE",
        "severity": "SEVERITY",
    },
    "LEDS_ON": {},
    "LEDS_OFF": {},
}


BOARD_INST_RENAMES = {
    "GROUND_1": "TELEMETRY_GROUND_1",
    "GROUND_2": "TELEMETRY_GROUND_2",
    "GROUND_3": "TELEMETRY_GROUND_3",
    "GROUND_4": "TELEMETRY_GROUND_4",
    "SIDE_LOOKING": "CAMERA_SIDE_LOOKING",
    "DOWN_LOOKING": "CAMERA_DOWN_LOOKING",
    "RECOVERY": "CAMERA_RECOVERY",
    "RA_RAVEN": "ARMING_RA_RAVEN",
    "RA_STRATOLOGGER": "ARMING_RA_STRATOLOGGER",
}


def load_yaml_layout(yaml_path: Path) -> dict[str, dict[str, int]]:
    if not yaml_path.is_file():
        raise SystemExit(
            f"rocketcan.yaml not found at {yaml_path}; pass --yaml PATH"
        )
    with yaml_path.open("r", encoding="utf-8") as yaml_file:
        data = strict_yaml_load(yaml_file.read()).data

    layouts: dict[str, dict[str, int]] = {}
    for message in data["messages"]:
        name = message["name"]
        widths: dict[str, int] = {}
        if "timestamp" in message:
            widths["time"] = int(message["timestamp"]) * 8
        for field in message.get("field", []):
            widths[field["name"]] = int(field["width"]) * 8
        layouts[name] = widths
    return layouts


def strip_enum_prefix(value: Any) -> Any:
    if not isinstance(value, str):
        return value

    prefixes = (
        "CANARDS_HEALTH_SEVERITY_",
        "CANARDS_MODULE_ID_",
        "CANARDS_MODULE_E_",
        "DEM_2D_SENSOR_",
        "DEM_3D_SENSOR_",
        "ALT_ARM_STATE_",
        "ACT_STATE_",
        "ALTIMETER_",
        "ACTUATOR_",
        "SENSOR_",
        "E_",
    )
    for prefix in prefixes:
        if value.startswith(prefix):
            return value[len(prefix):]
    return value


def is_board_inst_enum(field: Any) -> bool:
    return (
        isinstance(field, parsley_fields.Enum)
        and field.map_key_val is mt.board_inst_id
    )


def rename_board_inst(value: Any) -> Any:
    return BOARD_INST_RENAMES.get(value, value)


def encode_sid(
    prio: str,
    msg_type: str,
    board_type: str,
    board_inst: str,
    metadata: int | str,
) -> bytes:
    sid = (
        (mt.msg_prio[prio] << 27)
        | (mt.msg_type[msg_type] << 20)
        | (mt.board_type_id[board_type] << 14)
        | (mt.board_inst_id[board_inst] << 8)
    )

    metadata_field = CAN_MESSAGE.get_fields(msg_type)[3]
    if isinstance(metadata_field, parsley_fields.Enum) and isinstance(metadata, str):
        metadata_value = metadata_field.map_key_val[metadata]
    else:
        metadata_value = int(metadata)
    if not 0 <= metadata_value <= 0xFF:
        raise RuntimeError(f"{msg_type} metadata out of range: {metadata_value}")

    sid |= metadata_value
    if not 0 <= sid < (1 << 29):
        raise RuntimeError(f"SID does not fit in 29 bits: 0x{sid:X}")
    return sid.to_bytes(4, "big")


def sid_from_parts(
    prio: str,
    msg_type: int,
    board_type: int,
    board_inst: int,
    metadata: int = 0,
) -> bytes:
    sid = (
        (mt.msg_prio[prio] << 27)
        | (msg_type << 20)
        | (board_type << 14)
        | (board_inst << 8)
        | metadata
    )
    if not 0 <= sid < (1 << 29):
        raise RuntimeError(f"SID does not fit in 29 bits: 0x{sid:X}")
    return sid.to_bytes(4, "big")


def encode_payload(
    msg_type: str,
    time_ms: int,
    values: dict[str, Any],
) -> bytes:
    bits = BitString()
    if msg_type not in {"LEDS_ON", "LEDS_OFF", "UNDEFINED"}:
        bits.push(*TIMESTAMP_2.encode(time_ms / 1000))

    if msg_type not in {"LEDS_ON", "LEDS_OFF", "UNDEFINED"}:
        for field in CAN_MESSAGE.get_fields(msg_type)[4:]:
            if field.name in values:
                bits.push(*field.encode(values[field.name]))
    return bytes(bits.pop(bits.length))


def input_object(sid: bytes, data: bytes) -> dict[str, str]:
    return {"sid": sid.hex().upper(), "data": data.hex().upper()}


def validate_layouts(layouts: dict[str, dict[str, int]]) -> None:
    for msg_type in mt.msg_type:
        if msg_type == "UNDEFINED":
            continue
        renames = FIELD_RENAMES.get(msg_type)
        if renames is None:
            raise RuntimeError(f"Unmapped Python message {msg_type!r}")

        if msg_type not in layouts:
            raise RuntimeError(f"Python message {msg_type!r} missing from YAML")

        yaml_timestamp_width = layouts[msg_type].get("time")
        if yaml_timestamp_width is not None:
            if TIMESTAMP_2.length != yaml_timestamp_width:
                raise RuntimeError(
                    f"{msg_type}.time: Python width {TIMESTAMP_2.length} "
                    f"!= YAML width {yaml_timestamp_width}"
                )

        for python_field in CAN_MESSAGE.get_fields(msg_type)[4:]:
            if python_field.name == "time":
                continue
            if python_field.name not in renames:
                raise RuntimeError(
                    f"Unmapped Python field {python_field.name!r} "
                    f"in {msg_type}"
                )
            yaml_name = renames[python_field.name]
            yaml_width = layouts[msg_type].get(yaml_name)
            if yaml_width is not None and python_field.length != yaml_width:
                raise RuntimeError(
                    f"{msg_type}.{python_field.name}: Python width "
                    f"{python_field.length} != YAML width {yaml_width}"
                )


def normalize(
    parsed: dict[str, Any],
    layouts: dict[str, dict[str, int]],
) -> dict[str, Any]:
    msg_type = parsed["msg_type"]
    renames = FIELD_RENAMES.get(msg_type)
    if renames is None:
        raise RuntimeError(f"Unmapped Python message {msg_type!r}")

    fields: dict[str, Any] = {}
    python_fields = CAN_MESSAGE.get_fields(msg_type)[4:]
    for python_name, value in parsed["data"].items():
        if python_name == "time":
            continue
        if python_name not in renames:
            raise RuntimeError(
                f"Unmapped Python field {python_name!r} in {msg_type}"
            )

        yaml_name = renames[python_name]
        python_field = next(
            (field for field in python_fields if field.name == python_name),
            None,
        )
        if python_field is None:
            raise RuntimeError(
                f"Python field {python_name!r} missing from {msg_type}"
            )

        yaml_width = layouts.get(msg_type, {}).get(yaml_name)
        if yaml_width is not None and python_field.length != yaml_width:
            raise RuntimeError(
                f"{msg_type}.{python_name}: Python width "
                f"{python_field.length} != YAML width {yaml_width}"
            )
        if is_board_inst_enum(python_field):
            value = rename_board_inst(value)
        fields[yaml_name] = strip_enum_prefix(value)

    yaml_timestamp_width = layouts.get(msg_type, {}).get("time")
    if yaml_timestamp_width is not None and TIMESTAMP_2.length != yaml_timestamp_width:
        raise RuntimeError(
            f"{msg_type}.time: Python width {TIMESTAMP_2.length} "
            f"!= YAML width {yaml_timestamp_width}"
        )

    board_inst = rename_board_inst(parsed["board_inst_id"])
    metadata = parsed["msg_metadata"]
    if is_board_inst_enum(CAN_MESSAGE.get_fields(msg_type)[3]):
        metadata = rename_board_inst(metadata)
    return {
        "prio": parsed["msg_prio"],
        "msg_type": msg_type,
        "board_type": parsed["board_type_id"],
        "board_inst": board_inst,
        "metadata": strip_enum_prefix(metadata),
        "time_ms": round(parsed["data"].get("time", 0) * 1000),
        "fields": fields,
        "issues": [],
    }


def format_line(expect: dict[str, Any]) -> str:
    prio_len = max(len(value) for value in mt.msg_prio)
    type_len = max(len(value) for value in mt.msg_type)
    board_type_len = max(len(value) for value in mt.board_type_id)
    board_inst_len = max(len(value) for value in mt.board_inst_id)
    metadata_len = max(
        (
            len(name)
            for fields in CAN_MESSAGE.map_key_enum.values()
            if isinstance(fields[3], parsley_fields.Enum)
            for name in fields[3].map_key_val
        ),
        default=0,
    )

    line = (
        f"[ {expect['prio']:<{prio_len}} "
        f"{expect['msg_type']:<{type_len}} "
        f"{expect['board_type']:<{board_type_len}} "
        f"{expect['board_inst']:<{board_inst_len}} "
        f"{str(expect['metadata']):<{metadata_len}} ]"
    )
    line += f" time: {expect['time_ms'] / 1000:.3f}"
    for name, value in expect["fields"].items():
        formatted = f"{value:.3f}" if isinstance(value, float) else str(value)
        line += f" {name}: {formatted}"
    return line


def parse_fixture(
    sid: bytes,
    data: bytes,
    layouts: dict[str, dict[str, int]],
) -> dict[str, Any]:
    usb_data = ",".join(f"{byte:02X}" for byte in data)
    line = f"${sid.hex().upper()}" + (f":{usb_data}" if usb_data else "")
    result = USBDebugParser().parse(line)
    entry: dict[str, Any] = {"input": input_object(sid, data)}
    if isinstance(result, ParsleyObject):
        expect = normalize(result.model_dump(mode="json"), layouts)
        entry["expect"] = expect
        entry["format_line"] = format_line(expect)
    else:
        entry["expect"] = {
            "error": getattr(result, "error", "Python Parsley error"),
            "issues": [],
        }
        entry["format_line"] = None
    return entry


def good_frame(
    layouts: dict[str, dict[str, int]],
    msg_type: str,
    prio: str,
    board_type: str,
    board_inst: str,
    metadata: int | str,
    time_ms: int,
    values: dict[str, Any],
) -> dict[str, Any]:
    sid = encode_sid(prio, msg_type, board_type, board_inst, metadata)
    data = encode_payload(msg_type, time_ms, values)
    return parse_fixture(sid, data, layouts)


def build_fixtures(yaml_path: Path) -> list[dict[str, Any]]:
    layouts = load_yaml_layout(yaml_path)
    validate_layouts(layouts)
    fixtures: list[dict[str, Any]] = []

    good = [
        ("GENERAL_BOARD_STATUS", "HIGH", "RLCS_RELAY", "ROCKET", 0, 1234,
         {"board_error_bitfield": "E_5V_OVER_VOLT"}),
        ("RESET_CMD", "HIGH", "POWER", "ROCKET", 0, 300,
         {"target_board_type_id": "CAMERA", "target_board_inst_id": "SIDE_LOOKING"}),
        ("CONFIG_SET", "MEDIUM", "LOGGER", "ROCKET", 7, 500,
         {"target_board_type_id": "PAYLOAD", "target_board_inst_id": "GROUND",
          "config_id": 0x1234, "config_value": 0x5678}),
        ("CONFIG_STATUS", "MEDIUM", "LOGGER", "ROCKET", 0, 600,
         {"config_id": 0x1234, "config_value": 0x5678}),
        ("ACTUATOR_CMD", "MEDIUM", "INJECTOR", "ROCKET",
         "ACTUATOR_FUEL_INJECTOR_VALVE", 2000, {"cmd_state": "ACT_STATE_ON"}),
        ("ACTUATOR_STATUS", "MEDIUM", "INJECTOR", "ROCKET",
         "ACTUATOR_FUEL_INJECTOR_VALVE", 2500,
         {"cmd_state": "ACT_STATE_OFF", "curr_state": "ACT_STATE_ON"}),
        ("ALT_ARM_CMD", "HIGH", "ALTIMETER", "ROCKET",
         "ALTIMETER_RAVEN", 700, {"alt_arm_state": "ALT_ARM_STATE_ARMED"}),
        ("ALT_ARM_STATUS", "HIGH", "ALTIMETER", "ROCKET",
         "ALTIMETER_RAVEN", 800,
         {"alt_arm_state": "ALT_ARM_STATE_ARMED",
          "drogue_v": 1200, "main_v": 2400}),
        ("SENSOR_ANALOG16", "LOW", "INJECTOR", "ROCKET",
         "SENSOR_PT_CHANNEL_1", 37595, {"value": 800}),
        ("SENSOR_ANALOG32", "LOW", "PAYLOAD", "ROCKET",
         "SENSOR_BATT_VOLT", 900, {"value": 123456}),
        ("SENSOR_2D_ANALOG24", "LOW", "CANARD", "ROCKET",
         "DEM_2D_SENSOR_CANARD_NAV_VEL_ANGLE_VEL_X", 1000,
         {"value_x": 12345, "value_y": 23456}),
        ("SENSOR_3D_ANALOG16", "LOW", "CANARD", "ROCKET",
         "DEM_3D_SENSOR_CANARD_NAV_ORI_QX_QY_QZ", 1100,
         {"value_x": 100, "value_y": 200, "value_z": 300}),
        ("GPS_TIMESTAMP", "MEDIUM", "GPS", "ROCKET", 0, 1200,
         {"hrs": 12, "mins": 34, "secs": 56, "dsecs": 7}),
        ("GPS_LATITUDE", "MEDIUM", "GPS", "ROCKET", 0, 1300,
         {"degs": 43, "mins": 28, "dmins": 1234, "direction": "N"}),
        ("GPS_LONGITUDE", "MEDIUM", "GPS", "ROCKET", 0, 1400,
         {"degs": 80, "mins": 32, "dmins": 5678, "direction": "W"}),
        ("GPS_ALTITUDE", "MEDIUM", "GPS", "ROCKET", 0, 1500,
         {"altitude": 10000, "daltitude": 25}),
        ("GPS_INFO", "MEDIUM", "GPS", "ROCKET", 0, 1600,
         {"num_sats": 12, "quality": 3}),
        ("STREAM_STATUS", "LOW", "LOGGER", "ROCKET", 0, 1700,
         {"total_size": 100000, "tx_size": 64000}),
        ("STREAM_RETRY", "LOW", "LOGGER", "ROCKET", 42, 1900, {}),
        ("TELEMETRY_INFO", "LOW", "TELEMETRY", "GROUND_1",
         "GROUND_1", 2000, {"lqi": 200, "rssi": -75}),
        ("TELEMETRY_STATE_SWITCH", "LOW", "TELEMETRY", "GROUND_1",
         "GROUND_1", 2100, {}),
        ("CANARD_FIRMWARE_ERROR", "MEDIUM", "CANARD", "ROCKET",
         "CANARDS_MODULE_ID_CONTROLLER", 2200,
         {"error_bitfield": "CANARDS_MODULE_E_BAT1_FAULT",
          "severity": "CANARDS_HEALTH_SEVERITY_HEALTH_ERROR"}),
    ]
    for args in good:
        fixtures.append(good_frame(layouts, *args))

    debug_sid = encode_sid("LOW", "DEBUG_RAW", "GPS", "ROCKET", 0)
    debug_payload = (1234).to_bytes(2, "big") + bytes.fromhex("92DB0320ABCD")
    fixtures.append({
        "input": input_object(debug_sid, debug_payload),
        "expect": {
            "prio": "LOW",
            "msg_type": "DEBUG_RAW",
            "board_type": "GPS",
            "board_inst": "ROCKET",
            "metadata": 0,
            "time_ms": 1234,
            "fields": {"RAW_DATA": "92DB0320ABCD"},
            "issues": [],
        },
        "format_line": format_line({
            "prio": "LOW", "msg_type": "DEBUG_RAW", "board_type": "GPS",
            "board_inst": "ROCKET", "metadata": 0, "time_ms": 1234,
            "fields": {"RAW_DATA": "92DB0320ABCD"}, "issues": [],
        }),
        "divergence": "DEBUG_RAW: raw bytes, not Python ASCII",
    })

    stream_sid = encode_sid("LOW", "STREAM_DATA", "LOGGER", "ROCKET", 42)
    stream_payload = (1800).to_bytes(2, "big") + bytes.fromhex("92DB0320ABCD")
    fixtures.append({
        "input": input_object(stream_sid, stream_payload),
        "expect": {
            "prio": "LOW",
            "msg_type": "STREAM_DATA",
            "board_type": "LOGGER",
            "board_inst": "ROCKET",
            "metadata": 42,
            "time_ms": 1800,
            "fields": {"DATA": "92DB0320ABCD"},
            "issues": [],
        },
        "format_line": format_line({
            "prio": "LOW", "msg_type": "STREAM_DATA", "board_type": "LOGGER",
            "board_inst": "ROCKET", "metadata": 42, "time_ms": 1800,
            "fields": {"DATA": "92DB0320ABCD"}, "issues": [],
        }),
        "divergence": "STREAM_DATA: raw bytes, not Python ASCII",
    })

    for msg_type, time_ms in (("LEDS_ON", 1234), ("LEDS_OFF", 5678)):
        sid = encode_sid("LOW", msg_type, "LOGGER", "ROCKET", 0)
        payload = time_ms.to_bytes(2, "big")
        expect = {
            "prio": "LOW",
            "msg_type": msg_type,
            "board_type": "LOGGER",
            "board_inst": "ROCKET",
            "metadata": 0,
            "time_ms": time_ms,
            "fields": {},
            "issues": [],
        }
        fixtures.append({
            "input": input_object(sid, payload),
            "expect": expect,
            "format_line": format_line(expect),
            "divergence": f"{msg_type}: 2027 YAML adds a timestamp",
        })

    undefined_sid = sid_from_parts(
        "LOW",
        mt.msg_type["UNDEFINED"],
        mt.board_type_id["ANY"],
        mt.board_inst_id["ANY"],
        0,
    )
    fixtures.append({
        "input": input_object(undefined_sid, b""),
        "expect": {
            "prio": "LOW",
            "msg_type": "UNDEFINED",
            "board_type": "ANY",
            "board_inst": "ANY",
            "metadata": 0,
            "time_ms": 0,
            "fields": {},
            "issues": [],
        },
        "format_line": None,
        "divergence": "UNDEFINED: missing from Python",
    })

    unknown_type = sid_from_parts(
        "LOW", 0x7F,
        mt.board_type_id["INJECTOR"],
        mt.board_inst_id["ROCKET"],
    )
    fixtures.append({
        "input": input_object(unknown_type, b""),
        "expect": {"error": "unknown message type", "issues": []},
        "format_line": None,
    })

    too_short_sid = encode_sid(
        "LOW", "ALT_ARM_STATUS", "ALTIMETER", "ROCKET", "ALTIMETER_RAVEN"
    )
    fixtures.append({
        "input": input_object(too_short_sid, b"\x00\x00\x00"),
        "expect": {"error": "too short", "issues": []},
        "format_line": None,
    })

    extra_sid = encode_sid("LOW", "STREAM_RETRY", "LOGGER", "ROCKET", 42)
    fixtures.append({
        "input": input_object(extra_sid, b"\x01\x02\x03\x04\x05\x06\x07\x08"),
        "expect": {"error": "extra data bytes", "issues": []},
        "format_line": None,
        "divergence": "STREAM_RETRY: Python ignores extra bytes; Go errors",
    })

    fixtures.append({
        "input": {"sid": "20000000", "data": ""},
        "expect": {"error": "SID over 29 bits", "issues": []},
        "format_line": None,
    })

    unknown_board = sid_from_parts(
        "LOW", mt.msg_type["LEDS_ON"],
        0x3F, mt.board_inst_id["ROCKET"],
    )
    fixtures.append({
        "input": input_object(unknown_board, (1234).to_bytes(2, "big")),
        "expect": {
            "prio": "LOW",
            "msg_type": "LEDS_ON",
            "board_type": "0x3F",
            "board_inst": "ROCKET",
            "metadata": 0,
            "time_ms": 1234,
            "fields": {},
            "issues": ["unknown board type"],
        },
        "format_line": None,
        "divergence": "unknown board type: Python uses a hex string; Go reports an issue",
    })

    unknown_inst = sid_from_parts(
        "LOW", mt.msg_type["LEDS_ON"],
        mt.board_type_id["GPS"], 0x3F,
    )
    fixtures.append({
        "input": input_object(unknown_inst, (1234).to_bytes(2, "big")),
        "expect": {
            "prio": "LOW",
            "msg_type": "LEDS_ON",
            "board_type": "GPS",
            "board_inst": "0x3F",
            "metadata": 0,
            "time_ms": 1234,
            "fields": {},
            "issues": ["unknown board inst"],
        },
        "format_line": None,
        "divergence": "unknown board inst: Python uses a hex string; Go reports an issue",
    })

    unknown_metadata_sid = encode_sid(
        "LOW", "SENSOR_ANALOG16", "INJECTOR", "ROCKET", 0xFF
    )
    fixtures.append({
        "input": input_object(unknown_metadata_sid, b"\x00\x00\x03\x20"),
        "expect": {
            "prio": "LOW",
            "msg_type": "SENSOR_ANALOG16",
            "board_type": "INJECTOR",
            "board_inst": "ROCKET",
            "metadata": 255,
            "time_ms": 0,
            "fields": {"VALUE": 800},
            "issues": ["unknown metadata"],
        },
        "format_line": None,
        "divergence": "unknown metadata: Python falls back to a number; Go reports an issue",
    })

    unknown_enum_sid = encode_sid(
        "LOW", "ACTUATOR_CMD", "INJECTOR", "ROCKET",
        "ACTUATOR_FUEL_INJECTOR_VALVE",
    )
    fixtures.append({
        "input": input_object(
            unknown_enum_sid, (1234).to_bytes(2, "big") + b"\xFF"
        ),
        "expect": {
            "prio": "LOW",
            "msg_type": "ACTUATOR_CMD",
            "board_type": "INJECTOR",
            "board_inst": "ROCKET",
            "metadata": "FUEL_INJECTOR_VALVE",
            "time_ms": 1234,
            "fields": {},
            "issues": ["unknown field enum value"],
        },
        "format_line": None,
        "divergence": "unknown field enum: Python errors; Go reports an issue",
    })

    unnamed_sid = encode_sid(
        "LOW", "GENERAL_BOARD_STATUS", "PAYLOAD", "ROCKET", 0
    )
    unnamed_payload = (1234).to_bytes(2, "big") + (1 << 31).to_bytes(4, "big")
    fixtures.append({
        "input": input_object(unnamed_sid, unnamed_payload),
        "expect": {
            "prio": "LOW",
            "msg_type": "GENERAL_BOARD_STATUS",
            "board_type": "PAYLOAD",
            "board_inst": "ROCKET",
            "metadata": 0,
            "time_ms": 1234,
            "fields": {},
            "issues": ["unnamed bitfield bit"],
        },
        "format_line": None,
        "divergence": "unnamed bitfield bit: Python adds UNKNOWN(...); Go reports an issue",
    })

    short_stream_sid = encode_sid("LOW", "STREAM_DATA", "LOGGER", "ROCKET", 42)
    fixtures.append({
        "input": input_object(
            short_stream_sid, (1234).to_bytes(2, "big") + b"A"
        ),
        "expect": {
            "prio": "LOW",
            "msg_type": "STREAM_DATA",
            "board_type": "LOGGER",
            "board_inst": "ROCKET",
            "metadata": 42,
            "time_ms": 1234,
            "fields": {"DATA": "41"},
            "issues": ["short last field"],
        },
        "format_line": None,
    })

    short_gps_sid = encode_sid("MEDIUM", "GPS_LATITUDE", "GPS", "ROCKET", 0)
    fixtures.append({
        "input": input_object(
            short_gps_sid,
            (1234).to_bytes(2, "big") + bytes([43, 28]) + (1234).to_bytes(2, "big"),
        ),
        "expect": {
            "prio": "MEDIUM",
            "msg_type": "GPS_LATITUDE",
            "board_type": "GPS",
            "board_inst": "ROCKET",
            "metadata": 0,
            "time_ms": 1234,
            "fields": {
                "DEGREES": 43,
                "MINUTES": 28,
                "DMINUTES_H": 1234,
            },
            "issues": ["short last field"],
        },
        "format_line": None,
    })

    return fixtures


def validate(fixtures: list[dict[str, Any]]) -> None:
    seen: set[tuple[str, str]] = set()
    good_types: set[str] = set()

    for fixture in fixtures:
        key = (fixture["input"]["sid"], fixture["input"]["data"])
        if key in seen:
            raise RuntimeError(f"Duplicate fixture: {key}")
        seen.add(key)

        expect = fixture["expect"]
        if (
            "error" not in expect
            and "issues" in expect
            and not expect["issues"]
            and "msg_type" in expect
        ):
            good_types.add(expect["msg_type"])

    required = set(mt.msg_type)
    missing = sorted(required - good_types)
    if missing:
        raise RuntimeError(
            f"No valid good fixture for message types: {', '.join(missing)}"
        )


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--yaml",
        type=Path,
        default=YAML_PATH,
        help="path to the 2027-overhaul rocketcan.yaml",
    )
    args = parser.parse_args()
    fixtures = build_fixtures(args.yaml.resolve())
    validate(fixtures)
    FIXTURE_PATH.parent.mkdir(parents=True, exist_ok=True)
    FIXTURE_PATH.write_text(
        json.dumps(fixtures, indent=2) + "\n",
        encoding="utf-8",
    )
    print(f"Wrote {len(fixtures)} fixtures to {FIXTURE_PATH}")


if __name__ == "__main__":
    main()
