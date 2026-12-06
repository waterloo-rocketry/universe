import parsley
from parsley.parse_to_object import _ParsleyParseInternal

from mock_hardware.fake_rocket_data import (
    RocketState,
    ox_valve_accept_command,
    ox_valve_complete_command,
    ox_valve_status,
)
from mock_hardware.usb_debug_board import (
    crc_hex,
    decode_command,
    encode_line,
    extract_commands,
)

OX_VALVE = "ACTUATOR_OX_INJECTOR_VALVE"


def make_cmd_line(actuator: str, cmd_state: str, bad_crc: bool = False) -> bytes:
    """Build a command the way Omnibus's receive_commands does."""
    sid, data = _ParsleyParseInternal.encode_data({
        "board_type_id": "INJECTOR",
        "board_inst_id": "ROCKET",
        "msg_prio": "HIGH",
        "msg_type": "ACTUATOR_CMD",
        "msg_metadata": actuator,
        "time": 0,
        "cmd_state": cmd_state,
    })
    data = bytes(data)
    text = f"m{sid:08X}"
    if data:
        text += "," + ",".join(f"{b:02X}" for b in data)
    crc = crc_hex(sid, data).decode()
    if bad_crc:
        crc = "00" if crc != "00" else "01"
    return (text + ";" + crc).encode()


# ---- encode_line ----

def test_encode_line_format():
    line = encode_line(ox_valve_status(1.0, RocketState()))
    assert line.startswith(b"$")
    assert line.endswith(b" \0\r\n")


# ---- extract_commands ----

def test_extract_good_command():
    buf = bytearray(make_cmd_line(OX_VALVE, "ACT_STATE_ON"))
    assert len(extract_commands(buf)) == 1
    assert len(buf) == 0


def test_extract_drops_bad_crc():
    buf = bytearray(make_cmd_line(OX_VALVE, "ACT_STATE_ON", bad_crc=True))
    assert extract_commands(buf) == []


def test_extract_split_delivery():
    line = make_cmd_line(OX_VALVE, "ACT_STATE_ON")
    buf = bytearray(line[:5])
    assert extract_commands(buf) == []          # partial: nothing yet
    buf += line[5:]
    assert len(extract_commands(buf)) == 1      # completed on the next read


def test_extract_two_commands_in_one_read():
    buf = bytearray(
        make_cmd_line(OX_VALVE, "ACT_STATE_ON") + make_cmd_line(OX_VALVE, "ACT_STATE_OFF")
    )
    assert len(extract_commands(buf)) == 2


# ---- decode_command + the full command path ----

def test_decoded_command_is_accepted_by_the_valve():
    state = RocketState()
    buf = bytearray(make_cmd_line(OX_VALVE, "ACT_STATE_ON"))
    (sid, data), = extract_commands(buf)
    cmd = decode_command(sid, data)

    assert ox_valve_accept_command(cmd, state)
    assert state.ox_valve_commanded == "ACT_STATE_ON"


def test_status_reply_decodes_with_on_state():
    state = RocketState(ox_valve_commanded="ACT_STATE_ON")
    status = ox_valve_complete_command(state, 1.0)
    sid, data = _ParsleyParseInternal.encode_data(status)
    res = decode_command(sid, bytes(data))
    assert res["msg_type"] == "ACTUATOR_STATUS"
    assert res["curr_state"] == "ACT_STATE_ON"