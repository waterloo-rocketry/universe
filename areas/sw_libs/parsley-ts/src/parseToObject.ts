/*
Top-level CAN message parser.

Mirrors Python `parse_to_object.py`: SID decoded incrementally, board ids softened
(hexify fallback on enum miss), msg_type/payload hard-fail to ParsleyError, empty
payloads return data={}.

Wire format spec: https://docs.waterloorocketry.com/avionics/rocketcan/index.html
*/

import { BitString } from './bitString.js'
import { Enum } from './fields.js'
import {
    BOARD_INST,
    BOARD_TYPE,
    METADATA,
    PRIO,
    MESSAGE_SID_LEN,
    MESSAGE_TYPE,
    MESSAGE_SCHEMAS,
    decodeMessage,
} from './messageDefs.js'
import type { MessageSchemaKey, MessageSchema, ParsleyMessage } from './messageDefs.js'
import type { ParsleyError } from './schemas.js'

// SID is exactly 29 bits, transported in 4 bytes (3 leading pad bits).
export const MESSAGE_SID_BYTES = Math.ceil(MESSAGE_SID_LEN / 8)

// Helpers

function hexify(bytes: Uint8Array): string {
    if (bytes.length === 0) return '0x'
    return (
        '0x' +
        Array.from(bytes, (b) => b.toString(16).toUpperCase().padStart(2, '0')).join('')
    )
}

function safeDecode<K extends string>(field: Enum<string, K>, raw: bigint): K | `0x${string}` {
    try {
        return field.decode(raw)
    } catch {
        // Render the raw bits as hex (length rounded up to the nearest nibble).
        const nibbles = Math.ceil(field.length / 4)
        return `0x${raw.toString(16).toUpperCase().padStart(nibbles, '0')}`
    }
}

// Main entry point

// Coerce a SID input (raw bytes, bigint, or number) into the canonical 4-byte big-endian form.
// For numeric inputs, missing high bits are implicitly zero (the docs' "pad bits 31:29").
function coerceSid(sid: Uint8Array | bigint | number): Uint8Array {
    if (sid instanceof Uint8Array) return sid
    let v: bigint
    if (typeof sid === 'number') {
        if (!Number.isInteger(sid) || sid < 0) {
            throw new Error(`SID number must be a non-negative integer, got ${sid}`)
        }
        v = BigInt(sid)
    } else if (typeof sid === 'bigint') {
        if (sid < 0n) throw new Error(`SID bigint must be non-negative, got ${sid}`)
        v = sid
    } else {
        throw new Error(`SID must be Uint8Array, number, or bigint`)
    }
    if (v >> BigInt(MESSAGE_SID_BYTES * 8) !== 0n) {
        throw new Error(`SID exceeds ${MESSAGE_SID_BYTES} bytes`)
    }
    const out = new Uint8Array(MESSAGE_SID_BYTES)
    for (let i = MESSAGE_SID_BYTES - 1; i >= 0; i--) {
        out[i] = Number(v & 0xffn)
        v >>= 8n
    }
    return out
}

function coerceData(data: Uint8Array | number[]): Uint8Array {
    if (data instanceof Uint8Array) return data
    if (!Array.isArray(data)) throw new Error(`msgData must be Uint8Array or number[]`)
    return Uint8Array.from(data)
}

export function parseToObject(
    msgSidIn: Uint8Array | bigint | number,
    msgDataIn: Uint8Array | number[],
): ParsleyMessage | ParsleyError {
    let msgSid: Uint8Array
    let msgData: Uint8Array
    try {
        msgSid = coerceSid(msgSidIn)
        msgData = coerceData(msgDataIn)
    } catch (err) {
        // Coercion failed before we have canonical bytes — render inputs best-effort.
        const sidRepr = msgSidIn instanceof Uint8Array ? hexify(msgSidIn) : String(msgSidIn)
        const dataRepr = msgDataIn instanceof Uint8Array ? hexify(msgDataIn) : String(msgDataIn)
        return {
            prio: '',
            board_type: sidRepr,
            board_inst: sidRepr,
            msg_type: sidRepr,
            msg_metadata: 0,
            msg_data: dataRepr,
            error: `error: ${(err as Error).message}`,
        }
    }

    // Catch-all error builder for early SID failures (prio not yet known).
    const earlyError = (err: unknown): ParsleyError => ({
        prio: '',
        board_type: hexify(msgSid),
        board_inst: hexify(msgSid),
        msg_type: hexify(msgSid),
        msg_metadata: 0,
        msg_data: hexify(msgData),
        error: `error: ${(err as Error).message}`,
    })

    // SID must be at least 29 bits (4 bytes). Reject short/empty SID before BitString
    // silently zero-pads the high bits (which would otherwise decode as UNDEFINED).
    if (msgSid.length < MESSAGE_SID_BYTES) {
        return earlyError(
            new Error(`SID must be at least ${MESSAGE_SID_LEN} bits (${MESSAGE_SID_BYTES} bytes), got ${msgSid.length} bytes`),
        )
    }

    let sidBits: BitString
    let prioRaw: bigint
    let typeRaw: bigint
    let btypeRaw: bigint
    let binstRaw: bigint
    let metaRaw: bigint
    try {
        sidBits = new BitString(msgSid, MESSAGE_SID_LEN)
        prioRaw  = sidBits.pop(PRIO.length)
        typeRaw  = sidBits.pop(MESSAGE_TYPE.length)
        btypeRaw = sidBits.pop(BOARD_TYPE.length)
        binstRaw = sidBits.pop(BOARD_INST.length)
        metaRaw  = sidBits.pop(METADATA.length)
    } catch (err) {
        return earlyError(err)
    }

    // These three never throw out — they hexify on enum miss.
    const prio      = safeDecode(PRIO, prioRaw)
    const board_type = safeDecode(BOARD_TYPE, btypeRaw)
    const board_inst = safeDecode(BOARD_INST, binstRaw)

    // Numeric metadata is the default fallback shown when msg_type decode fails too.
    const metadataNumeric = Number(metaRaw)

    let msg_type: MessageSchemaKey
    let msgSchema: MessageSchema
    try {
        msg_type = MESSAGE_TYPE.decode(typeRaw)
        msgSchema = MESSAGE_SCHEMAS[msg_type] // guarenteed to have a key in MESSAGE_TYPE (enforced by satisfies)
    } catch (err) {
        return {
            prio,
            board_type,
            board_inst,
            msg_type: hexify(new Uint8Array(typeRawToBytes(typeRaw))),
            msg_metadata: metadataNumeric,
            msg_data: hexify(msgData),
            error: `error: ${(err as Error).message}`,
        }
    }

    // Per-msg-type metadata typing; fall back to numeric on enum miss.
    let msg_metadata: string | number
    try {
        msg_metadata = msgSchema.metadataField.decode(metaRaw) as string | number
    } catch {
        msg_metadata = metadataNumeric
    }

    let data: Record<string, unknown>
    try {
        data = decodeMessage(msgSchema, new BitString(msgData))
    } catch (err) {
        return {
            prio,
            board_type,
            board_inst,
            msg_type,
            msg_metadata,
            msg_data: hexify(msgData),
            error: `error: ${(err as Error).message}`,
        }
    }

    return {
        prio,
        msg_type,
        board_type,
        board_inst,
        msg_metadata,
        data,
    } as ParsleyMessage
}

// Render a partially-decoded msg_type bigint back as hex bytes, padded to the field width.
function typeRawToBytes(raw: bigint): number[] {
    const byteCount = Math.ceil(MESSAGE_TYPE.length / 8)
    const bytes: number[] = []
    let v = raw
    for (let i = 0; i < byteCount; i++) {
        bytes.unshift(Number(v & 0xffn))
        v >>= 8n
    }
    return bytes
}

// formatLine — pretty-print a parsed message (mirrors Python format_line)

const PRIO_LEN          = Math.max(...Object.keys(PRIO.map_key_val).map((k) => k.length))
const MSG_TYPE_LEN      = Math.max(...Object.keys(MESSAGE_TYPE.map_key_val).map((k) => k.length))
const BOARD_TYPE_LEN = Math.max(...Object.keys(BOARD_TYPE.map_key_val).map((k) => k.length))
const BOARD_INST_LEN = Math.max(...Object.keys(BOARD_INST.map_key_val).map((k) => k.length))
const MSG_METADATA_LEN = Math.max(
    0,
    ...Object.values(MESSAGE_SCHEMAS).flatMap(({ metadataField }) =>
        metadataField instanceof Enum ? metadataField.get_keys().map((k) => k.length) : [],
    ),
)

function padRight(s: string, len: number): string {
    return s.length >= len ? s : s + ' '.repeat(len - s.length)
}

export function formatLine(parsed: ParsleyMessage): string {
    const header =
        `[ ${padRight(parsed.prio, PRIO_LEN)}` +
        ` ${padRight(parsed.msg_type, MSG_TYPE_LEN)}` +
        ` ${padRight(parsed.board_type, BOARD_TYPE_LEN)}` +
        ` ${padRight(parsed.board_inst, BOARD_INST_LEN)}` +
        ` ${padRight(String(parsed.msg_metadata), MSG_METADATA_LEN)} ]`

    let body = ''
    for (const [k, v] of Object.entries(parsed.data)) {
        // Match Python's `{v:.3f}` for floats — JS doesn't distinguish int from float,
        // so format any non-integer number to 3 decimals.
        const formatted =
            typeof v === 'number' && !Number.isInteger(v) ? v.toFixed(3) : String(v)
        body += ` ${k}: ${formatted}`
    }
    return header + body
}

// encodeData — reverse direction: parsed object -> (sid, msgData)

export interface ParsedMessageLike
    extends Pick<ParsleyMessage, 'prio' | 'msg_type' | 'board_type' | 'board_inst'> {
    msg_metadata: string | number
    data: Record<string, unknown>
}

function encodeSidEnum(field: Enum, value: string): [bigint, number] {
    if (Object.hasOwn(field.map_key_val, value) || !/^0x[0-9a-fA-F]+$/.test(value)) {
        return field.encode(value)
    }

    // Unknown SID enum values decode as hex strings. Preserve their original bits.
    const raw = BigInt(value)
    if (raw >= (1n << BigInt(field.length))) {
        throw new Error(`Value "${value}" does not fit in ${field.length} bits for "${field.name}"`)
    }
    return [raw, field.length]
}

export function encodeData(parsed: ParsedMessageLike): { sid: bigint; data: Uint8Array } {
    // Widened to MessageSchema: `parsed.data` is runtime input, so fields encode through the
    // base `Field.encode(unknown)` and validate their own values. The guard catches untyped JS callers.
    const msgSchema: MessageSchema | undefined = MESSAGE_SCHEMAS[parsed.msg_type]
    if (!msgSchema) throw new Error(`Unknown msg_type "${String(parsed.msg_type)}"`)

    // ---- Build SID ----
    const sidBits = new BitString()
    sidBits.push(...encodeSidEnum(PRIO, parsed.prio))
    sidBits.push(...MESSAGE_TYPE.encode(parsed.msg_type))
    sidBits.push(...encodeSidEnum(BOARD_TYPE, parsed.board_type))
    sidBits.push(...encodeSidEnum(BOARD_INST, parsed.board_inst))
    // If the metadata field is an Enum but the caller passed a raw int, fall back
    // to the 8-bit numeric METADATA encoding — mirrors parsley PR #66.
    if (msgSchema.metadataField instanceof Enum && typeof parsed.msg_metadata === 'number') {
        sidBits.push(...METADATA.encode(parsed.msg_metadata))
    } else {
        sidBits.push(...msgSchema.metadataField.encode(parsed.msg_metadata))
    }
    const sid = sidBits.pop(MESSAGE_SID_LEN)

    // ---- Build payload data ----
    const dataBits = new BitString()
    let totalBits = 0
    for (const field of msgSchema.fields) {
        const value = parsed.data[field.name]
        const [bits, len] = field.encode(value)
        dataBits.push(bits, len)
        totalBits += len
    }

    const byteCount = Math.ceil(totalBits / 8)
    const dataBytes = new Uint8Array(byteCount)
    if (totalBits > 0) {
        let v = dataBits.pop(totalBits)
        for (let i = byteCount - 1; i >= 0; i--) {
            dataBytes[i] = Number(v & 0xffn)
            v >>= 8n
        }
    }

    return { sid, data: dataBytes }
}
