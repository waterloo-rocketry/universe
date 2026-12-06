import parsley
import pytest
from parsley.parse_to_object import _ParsleyParseInternal

from mock_hardware.fake_rocket_data import (
    PERIODIC,
    RocketState,
    ox_valve_accept_command,
    ox_valve_complete_command,
    pt_channel_1,
    pt_channel_2,
)


# ---- every frame decodes with Parsley ----

@pytest.mark.parametrize("t", [0.0, 1.0, 60.0, 100.0])
@pytest.mark.parametrize("periodic", PERIODIC, ids=lambda p: p.name)
def test_every_periodic_message_round_trips(periodic, t):
    msg = periodic.make(t, RocketState())
    sid, data = _ParsleyParseInternal.encode_data(msg)
    res = parsley.parse(sid, bytes(data))
    assert res["msg_type"] == msg["msg_type"]


def test_board_status_with_fault_round_trips():
    state = RocketState(board_error="E_5V_OVER_VOLT")
    board = next(p for p in PERIODIC if p.name == "board_status")
    sid, data = _ParsleyParseInternal.encode_data(board.make(1.0, state))
    res = parsley.parse(sid, bytes(data))
    assert "E_5V_OVER_VOLT" in res["data"]["board_error_bitfield"]


# ---- signal values from spec section 2.7 ----

def test_pt_channel_2_holds_at_660():
    assert pt_channel_2(5.0, RocketState())["value"] == 660


def test_pt_channel_1_ramps_from_0_to_1000_counts():
    state = RocketState()
    assert pt_channel_1(0.0, state)["value"] <= 5
    assert abs(pt_channel_1(60.0, state)["value"] - 1000) <= 5
    assert abs(pt_channel_1(120.0, state)["value"] - 1000) <= 5  # holds


# ---- valve behaviour (pure state logic, no wire) ----

def test_accept_sets_commanded_but_not_current():
    state = RocketState()
    cmd = {
        "msg_type": "ACTUATOR_CMD",
        "msg_metadata": "ACTUATOR_OX_INJECTOR_VALVE",
        "cmd_state": "ACT_STATE_ON",
    }
    assert ox_valve_accept_command(cmd, state)
    assert state.ox_valve_commanded == "ACT_STATE_ON"
    assert state.ox_valve_current == "ACT_STATE_OFF"   # the 150 ms window


def test_complete_updates_current_and_returns_status():
    state = RocketState(ox_valve_commanded="ACT_STATE_ON")
    msg = ox_valve_complete_command(state, 1.0)
    assert state.ox_valve_current == "ACT_STATE_ON"
    assert msg["msg_type"] == "ACTUATOR_STATUS"
    assert msg["cmd_state"] == "ACT_STATE_ON"
    assert msg["curr_state"] == "ACT_STATE_ON"


def test_other_actuator_is_ignored():
    state = RocketState()
    cmd = {
        "msg_type": "ACTUATOR_CMD",
        "msg_metadata": "ACTUATOR_FUEL_INJECTOR_VALVE",
        "cmd_state": "ACT_STATE_ON",
    }
    assert not ox_valve_accept_command(cmd, state)
    assert state.ox_valve_commanded == "ACT_STATE_OFF"