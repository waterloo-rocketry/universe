// Auto generated file, do not edit directly

/*
RocketCAN message definitions.

Each msg_type has a plain `MessageSchema` built with `defineMessage`:
- `fields`        : ordered list of Field transcoders for the payload bytes
- `metadataField` : Field used to decode the 8-bit Metadata in the SID (per-msg-type)

`decodeMessage(schema, bs)` walks `fields` and returns a plain object typed as `PayloadOf<fields>`.

See: https://docs.waterloorocketry.com/avionics/rocketcan/packet-format.html
*/

import { BitString } from './bitString.js'
import { ASCII, Bitfield, Enum, Numeric } from './fields.js'
import type { Field } from './fields.js'
import {
    msg_type,
    prio,
    board_type,
    board_inst,
    actuator_id,
    actuator_state,
    altimeter_id,
    alt_arm_state,
    analog_sensor_id,
    dem_2d_sensor_id,
    dem_3d_sensor_id,
    canards_health_severity,
    canards_module_id,
    board_error_bitfield_offset,
    canards_module_error_bitfield_offset,
} from './messageTypes.js'

// SID-level field constants (shared, not per-msg-type)
export const PRIO = new Enum('prio', 2, prio)
export const MESSAGE_TYPE = new Enum('message_type', 7, msg_type)
export const BOARD_TYPE = new Enum('board_type', 6, board_type)
export const BOARD_INST = new Enum('board_inst', 6, board_inst)
export const METADATA = new Numeric('metadata', 8)
export const MESSAGE_SID_LEN =
    PRIO.length +
    MESSAGE_TYPE.length +
    BOARD_TYPE.length +
    BOARD_INST.length +
    METADATA.length

// Shared payload fields
export const MSG_FIELD_TIMESTAMP = new Numeric('timestamp', 16, 1 / 1000, false, true, 's')

// wire layout of one msg_type: ordered payload fields plus the field used to decode SID metadata
export interface MessageSchema<
    F extends readonly Field[] = readonly Field[],
    M extends Field = Field,
> {
    readonly fields: F
    readonly metadataField: M
}

// overloads for defineMessage because metadataField is optional.
// protects against specifying an M that does not match the default METADATA
export function defineMessage<const F extends readonly Field[]>(
    fields: F,
): MessageSchema<F, typeof METADATA>
export function defineMessage<const F extends readonly Field[], M extends Field>(
    fields: F,
    metadataField: M,
): MessageSchema<F, M>
export function defineMessage(
    fields: readonly Field[],
    metadataField: Field = METADATA,
): MessageSchema {
    return { fields, metadataField }
}

// properties corresponding to a decoded set of Fields
export type PayloadOf<F extends readonly Field[]> = {
    [P in F[number] as P['name']]: ReturnType<P['decode']>
}

// decodes payload bits by walking the schema's fields in order, returning a plain typed object
export function decodeMessage<F extends readonly Field[]>(
    schema: MessageSchema<F>,
    bs: BitString,
): PayloadOf<F> {
    const data: Record<string, unknown> = {}
    for (const field of schema.fields) {
        data[field.name] = field.decode(bs.pop(field.length, field.variable_length))
    }
    return data as PayloadOf<F>
}

// One schema per msg_type

export const UNDEFINED = defineMessage([
    MSG_FIELD_TIMESTAMP,
])

export const GENERAL_BOARD_STATUS = defineMessage([
    MSG_FIELD_TIMESTAMP,
    new Bitfield('board_error_bitfield', 32, 'E_NOMINAL', board_error_bitfield_offset),
])

export const RESET_CMD = defineMessage([
    MSG_FIELD_TIMESTAMP,
    new Enum('target_board_type_id', 8, board_type),
    new Enum('target_board_inst_id', 8, board_inst),
])

export const DEBUG_RAW = defineMessage([
    MSG_FIELD_TIMESTAMP,
    new ASCII('raw_data', 48),
])

export const CONFIG_SET = defineMessage([
    MSG_FIELD_TIMESTAMP,
    new Enum('target_board_type_id', 8, board_type),
    new Enum('target_board_inst_id', 8, board_inst),
    new Numeric('config_id', 16, 1, false),
    new Numeric('config_value', 16, 1, false),
])

export const CONFIG_STATUS = defineMessage([
    MSG_FIELD_TIMESTAMP,
    new Numeric('config_id', 16, 1, false),
    new Numeric('config_value', 16, 1, false),
])

export const ACTUATOR_CMD = defineMessage([
    MSG_FIELD_TIMESTAMP,
    new Enum('actuator_cmd_state', 8, actuator_state),
], new Enum('actuator_id', 8, actuator_id))

export const ACTUATOR_STATUS = defineMessage([
    MSG_FIELD_TIMESTAMP,
    new Enum('actuator_cmd_state', 8, actuator_state),
    new Enum('actuator_curr_state', 8, actuator_state),
], new Enum('actuator_id', 8, actuator_id))

export const ALT_ARM_CMD = defineMessage([
    MSG_FIELD_TIMESTAMP,
    new Enum('alt_arm_state', 8, alt_arm_state),
], new Enum('alt_id', 8, altimeter_id))

export const ALT_ARM_STATUS = defineMessage([
    MSG_FIELD_TIMESTAMP,
    new Enum('alt_arm_state', 8, alt_arm_state),
    new Numeric('drogue_v', 16, 1, false),
    new Numeric('main_v', 16, 1, false),
], new Enum('alt_id', 8, altimeter_id))

export const SENSOR_ANALOG16 = defineMessage([
    MSG_FIELD_TIMESTAMP,
    new Numeric('value', 16, 1, false),
], new Enum('sensor_id', 8, analog_sensor_id))

export const SENSOR_ANALOG32 = defineMessage([
    MSG_FIELD_TIMESTAMP,
    new Numeric('value', 32, 1, false),
], new Enum('sensor_id', 8, analog_sensor_id))

export const SENSOR_2D_ANALOG24 = defineMessage([
    MSG_FIELD_TIMESTAMP,
    new Numeric('value_x', 24, 1, false),
    new Numeric('value_y', 24, 1, false),
], new Enum('sensor_id', 8, dem_2d_sensor_id))

export const SENSOR_3D_ANALOG16 = defineMessage([
    MSG_FIELD_TIMESTAMP,
    new Numeric('value_x', 16, 1, false),
    new Numeric('value_y', 16, 1, false),
    new Numeric('value_z', 16, 1, false),
], new Enum('sensor_id', 8, dem_3d_sensor_id))

export const GPS_TIMESTAMP = defineMessage([
    MSG_FIELD_TIMESTAMP,
    new Numeric('utc_hours', 8, 1, false),
    new Numeric('utc_minutes', 8, 1, false),
    new Numeric('utc_seconds', 8, 1, false),
    new Numeric('utc_dseconds', 8, 1, false),
])

export const GPS_LATITUDE = defineMessage([
    MSG_FIELD_TIMESTAMP,
    new Numeric('degrees', 8, 1, false),
    new Numeric('minutes', 8, 1, false),
    new Numeric('dminutes_h', 16, 1, false),
    new ASCII('dir_ns', 8),
])

export const GPS_LONGITUDE = defineMessage([
    MSG_FIELD_TIMESTAMP,
    new Numeric('degrees', 8, 1, false),
    new Numeric('minutes', 8, 1, false),
    new Numeric('dminutes_h', 16, 1, false),
    new ASCII('dir_ew', 8),
])

export const GPS_ALTITUDE = defineMessage([
    MSG_FIELD_TIMESTAMP,
    new Numeric('alt', 32, 1, false),
    new Numeric('dalt', 8, 1, false),
])

export const GPS_INFO = defineMessage([
    MSG_FIELD_TIMESTAMP,
    new Numeric('num_sat', 8, 1, false),
    new Numeric('quality', 8, 1, false),
])

export const STREAM_STATUS = defineMessage([
    MSG_FIELD_TIMESTAMP,
    new Numeric('total_size', 24, 1, false),
    new Numeric('tx_size', 24, 1, false),
])

export const STREAM_DATA = defineMessage([
    MSG_FIELD_TIMESTAMP,
    new ASCII('data', 48),
], new Numeric('seq_id', 8, 1, false))

export const STREAM_RETRY = defineMessage([
    MSG_FIELD_TIMESTAMP,
], new Numeric('seq_id', 8, 1, false))

export const TELEMETRY_INFO = defineMessage([
    MSG_FIELD_TIMESTAMP,
    new Numeric('lqi', 8, 1, false),
    new Numeric('rssi', 8, 1, true),
], new Enum('channel_id', 8, board_inst))

export const TELEMETRY_STATE_SWITCH = defineMessage([
    MSG_FIELD_TIMESTAMP,
], new Enum('channel_id', 8, board_inst))

export const CANARD_FIRMWARE_ERROR = defineMessage([
    MSG_FIELD_TIMESTAMP,
    new Bitfield('error_code', 32, 'CANARDS_MODULE_E_NOMINAL', canards_module_error_bitfield_offset),
    new Enum('severity', 8, canards_health_severity),
], new Enum('module_id', 8, canards_module_id))

export const LEDS_ON = defineMessage([
    MSG_FIELD_TIMESTAMP,
])

export const LEDS_OFF = defineMessage([
    MSG_FIELD_TIMESTAMP,
])

// Registry — exhaustive coverage of msg_type enforced by `satisfies`
export const MESSAGE_SCHEMAS = {
    UNDEFINED,
    GENERAL_BOARD_STATUS,
    RESET_CMD,
    DEBUG_RAW,
    CONFIG_SET,
    CONFIG_STATUS,
    ACTUATOR_CMD,
    ACTUATOR_STATUS,
    ALT_ARM_CMD,
    ALT_ARM_STATUS,
    SENSOR_ANALOG16,
    SENSOR_ANALOG32,
    SENSOR_2D_ANALOG24,
    SENSOR_3D_ANALOG16,
    GPS_TIMESTAMP,
    GPS_LATITUDE,
    GPS_LONGITUDE,
    GPS_ALTITUDE,
    GPS_INFO,
    STREAM_STATUS,
    STREAM_DATA,
    STREAM_RETRY,
    TELEMETRY_INFO,
    TELEMETRY_STATE_SWITCH,
    CANARD_FIRMWARE_ERROR,
    LEDS_ON,
    LEDS_OFF,
} satisfies Record<keyof typeof msg_type, MessageSchema>

export type MessageSchemaKey = keyof typeof MESSAGE_SCHEMAS

// schema registered for msg_type K
type SchemaOfMessage<K extends MessageSchemaKey> = (typeof MESSAGE_SCHEMAS)[K]

// decoded payload for msg_type K; `{}` when the schema has no fields
export type MessagePayload<K extends MessageSchemaKey> = PayloadOf<SchemaOfMessage<K>['fields']>

// decoded SID metadata for msg_type K; enum metadata falls back to the raw number on a miss
export type MessageMetadata<K extends MessageSchemaKey> =
    ReturnType<SchemaOfMessage<K>['metadataField']['decode']> | number

// Unknown SID enum values are represented as hexadecimal strings.
type SidEnumValue<K extends string> = K | `0x${string}`

// one parsed message of type K
type ParsleyMessageEntry<K extends MessageSchemaKey> = {
    prio: SidEnumValue<keyof typeof prio>
    msg_type: K
    board_type: SidEnumValue<keyof typeof board_type>
    board_inst: SidEnumValue<keyof typeof board_inst>
    msg_metadata: MessageMetadata<K>
    data: MessagePayload<K>
}

// discriminated union: narrowing on msg_type narrows msg_metadata and data
export type ParsleyMessage = {
    [K in MessageSchemaKey]: ParsleyMessageEntry<K>
}[MessageSchemaKey]
