"""
What the fake rocket sends: mock-can channels (spec section 2.7).

Pure data and pure functions. No I/O, no sleeping, no pty. Other mocks import this.
"""
from __future__ import annotations

import random
from dataclasses import dataclass
from typing import Callable

Msg = dict[str, str | int | float]

# Names Parsley accepts. Each variable name equals its string value, so a typo in a
# variable name raises NameError instead of failing silently inside a string.
ACTUATOR_OX_INJECTOR_VALVE = "ACTUATOR_OX_INJECTOR_VALVE"
ACT_STATE_ON = "ACT_STATE_ON"
ACT_STATE_OFF = "ACT_STATE_OFF"
E_NOMINAL = "E_NOMINAL"

# Spec section 2.7 numbers
PT_RATE_HZ = 100  # the spec's rate table says ~400 frames/s; its channel table gives 2 x 100 Hz
PT_PERIOD_S = 1 / PT_RATE_HZ
RAMP_S = 60.0
OX_TANK_PEAK_PSI = 750.0
COUNTS_PER_PSI = 4 / 3  # pt-channel-1 = pt-ox-tank x 4/3
PT_LAG_S = 0.005
PT2_HOLD_COUNTS = 660
VALVE_DELAY_S = 0.150


def can_time(t: float) -> float:
    """Seconds since start -> the 16-bit-ms wrapped time field Omnibus uses."""
    return ((t * 1000) % 65536) / 1000


@dataclass
class RocketState:
    ox_valve_commanded: str = ACT_STATE_OFF  # ox-injector-valve/commanded-state
    ox_valve_current: str = ACT_STATE_OFF    # ox-injector-valve/state
    board_error: str = E_NOMINAL             # mock-faults will change this


def pt_ox_tank_psi(t: float) -> float:
    ramp = OX_TANK_PEAK_PSI * min(max(t, 0.0) / RAMP_S, 1.0)
    return ramp + random.uniform(-2.0, 2.0)


def pt_channel_1(t: float, state: RocketState) -> Msg:
    counts = pt_ox_tank_psi(t - PT_LAG_S) * COUNTS_PER_PSI
    return {
        "board_type_id": "INJECTOR",
        "board_inst_id": "ROCKET",
        "msg_prio": "HIGH",
        "msg_type": "SENSOR_ANALOG16",
        "msg_metadata": "SENSOR_PT_CHANNEL_1",
        "time": can_time(t),
        "value": max(0, min(65535, round(counts))),  # noise can go below 0 near t = 0
    }


def pt_channel_2(t: float, state: RocketState) -> Msg:
    return {
        "board_type_id": "INJECTOR",
        "board_inst_id": "ROCKET",
        "msg_prio": "HIGH",
        "msg_type": "SENSOR_ANALOG16",
        "msg_metadata": "SENSOR_PT_CHANNEL_2",
        "time": can_time(t),
        "value": PT2_HOLD_COUNTS,
    }


def ox_valve_status(t: float, state: RocketState) -> Msg:
    """One frame feeds both channels: cmd_state is commanded-state, curr_state is state."""
    return {
        "board_type_id": "INJECTOR",
        "board_inst_id": "ROCKET",
        "msg_prio": "LOW",  # GUESS: valid in Parsley, not checked against firmware
        "msg_type": "ACTUATOR_STATUS",
        "msg_metadata": ACTUATOR_OX_INJECTOR_VALVE,
        "time": can_time(t),
        "cmd_state": state.ox_valve_commanded,
        "curr_state": state.ox_valve_current,
    }


def board_status(t: float, state: RocketState) -> Msg:
    return {
        "board_type_id": "INJECTOR",
        "board_inst_id": "ROCKET",
        "msg_prio": "HIGH",
        "msg_type": "GENERAL_BOARD_STATUS",
        "msg_metadata": 0,  # GUESS: copied from Parsley's tests, not checked against the board
        "time": can_time(t),
        "board_error_bitfield": state.board_error,
    }


@dataclass(frozen=True)
class Periodic:
    name: str
    period_s: float
    make: Callable[[float, RocketState], Msg]


PERIODIC: list[Periodic] = [
    Periodic("pt_channel_1", PT_PERIOD_S, pt_channel_1),
    Periodic("pt_channel_2", PT_PERIOD_S, pt_channel_2),
    Periodic("ox_valve_status", 1.0, ox_valve_status),
    Periodic("board_status", 1.0, board_status),
]


def ox_valve_accept_command(cmd: dict, state: RocketState) -> bool:
    """A decoded ACTUATOR_CMD for the OX valve sets the commanded state at once."""
    if cmd.get("msg_type") != "ACTUATOR_CMD":
        return False
    if cmd.get("msg_metadata") != ACTUATOR_OX_INJECTOR_VALVE:
        return False
    state.ox_valve_commanded = cmd["cmd_state"]
    return True


def ox_valve_complete_command(state: RocketState, t: float) -> Msg:
    """The valve has moved: update the current state, return the on-change status."""
    state.ox_valve_current = state.ox_valve_commanded
    return ox_valve_status(t, state)