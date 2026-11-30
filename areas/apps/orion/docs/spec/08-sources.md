# 8. Sources

> [!WARNING]
> **Draft.** This chapter is part of the draft Orion v1 specification. It has not been reviewed or approved, and anything in it may change.

Status: **Draft**

Each source is a driver on the shared runtime ([chapter 7](07-source-runtime.md)). This chapter gives what is specific to each one, including the internals (framing, decoding, naming, LJM, calibration, timing): it's the complete reference, and needs no other document.

## 8.1 CAN source (`orion can`)

**What it does:**

- owns one CAN connection (an umbilical support board, an LTT ground station, or a USB debug board on a desk or laptop);
- frames and splits bytes, and decodes with Parsley-go;
- names devices and channels, and publishes them;
- keeps its own raw log (`.canlog`) in `log_dir`;
- writes commands.

<!-- refs:start -->
**References**

- **Decisions:** [ADR-003](10-decisions.md#adr-003-one-source-per-process), [ADR-005](10-decisions.md#adr-005-ltt-ground-stations-are-radios-plus-usb-debug-boards-two-way-one-source-each), [ADR-008](10-decisions.md#adr-008-usb-debug-connections-are-two-way-under-the-same-rules-as-every-route), [ADR-020](10-decisions.md#adr-020-commands), [ADR-030](10-decisions.md#adr-030-parsley), [ADR-038](10-decisions.md#adr-038-transmitted-frames-are-logged)
- **Requirements:** [ORN-TEL-01](appendix-c-requirements.md#telemetry-operator), [ORN-AV-01](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers), [ORN-AV-02](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers)
- **Related sections:** [§2.1](02-terms.md#21-places-and-hardware), [§6.6](06-configuration.md#66-can-source-orion-can)
- **Tracker issues:** [#130](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/130) CAN Bridge
- **Code (universe):** [`areas/apps/orion/internal/canbridge/config.go`](/areas/apps/orion/internal/canbridge/config.go), [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go), [`areas/apps/orion/internal/canbridge/config_test.go`](/areas/apps/orion/internal/canbridge/config_test.go), [`areas/apps/orion/configs/bench.toml`](/areas/apps/orion/configs/bench.toml)
<!-- refs:end -->

### 8.1.1 Connections

| `connection` | Where | Writes |
| --- | --- | --- |
| `UMBILICAL` | EGSE PC (`can-injector`, `can-upper`) | Commands and named operations (one route each) [ADR-020, ADR-035] |
| `LIVE_TELEMETRY` | Mission Control laptop, one source per ground station (`can-ltt-1`, `can-ltt-2`) | Yes: LTT is two-way; each source is a route, named with `via` [ADR-021] |
| `USB_DEBUG` | A desk or a laptop, in any mode | Yes: two-way, under the same rules as every route; a device it reaches gains it as a route, named with `via` [ADR-008, ADR-021] |

On every connection:

- **In ops:** RLCS-owned actuators (`OX_INJECTOR_VALVE`, `FUEL_INJECTOR_VALVE`, `IGNITION`) MUST NOT be sent, and raw and scripted sends are refused [ADR-006, ADR-042].
- **Every transmitted frame** goes into its `.canlog` before it's written, marked TX with its request and station, with its outcome recorded after the write. It also goes to the CAN log view as a `RawCanFrame` (TX), backfilled like batches, and back to the server in the command's `DispatchResult.written`, which the server journals with the station (§8.1.3) [ADR-038].

LTT ground stations use a USB debug board (this year's respin too), so `format = "usb"` for every connection. The binary live-telemetry format is not in v1; Omnibus keeps its Python support as the fallback. The command line still carries its CRC8.

<!-- refs:start -->
**References**

- **Decisions:** [ADR-005](10-decisions.md#adr-005-ltt-ground-stations-are-radios-plus-usb-debug-boards-two-way-one-source-each), [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops), [ADR-008](10-decisions.md#adr-008-usb-debug-connections-are-two-way-under-the-same-rules-as-every-route), [ADR-020](10-decisions.md#adr-020-commands), [ADR-021](10-decisions.md#adr-021-ltt-is-two-way-command-routes-the-operator-picks), [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file), [ADR-038](10-decisions.md#adr-038-transmitted-frames-are-logged), [ADR-042](10-decisions.md#adr-042-raw-and-scripted-sends-are-test-only)
- **Requirements:** [ORN-TEL-01](appendix-c-requirements.md#telemetry-operator), [ORN-SAFE-04](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-SAFE-06](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-AV-01](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers), [LA-AV-03](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers-bench-mode)
- **Related sections:** [§5.4](05-wire-contract.md#54-shared-types), [§5.10](05-wire-contract.md#510-commands-arming-and-raw-can), [§6.6](06-configuration.md#66-can-source-orion-can)
- **Tracker issues:** [#130](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/130) CAN Bridge; [#150](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/150) Send safety; [#138](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/138) LTT, raw log and replay
- **Code (universe):** [`areas/apps/orion/internal/canbridge/config.go`](/areas/apps/orion/internal/canbridge/config.go)
<!-- refs:end -->

### 8.1.2 Reading

```text
bytes ─► stamp (received_unix + monotonic) ─► frame (usb lines, length cap) ─► split (sid, data) ─► frame_seq++
      ─► .canlog ─► Parsley-go Decode ─► name (device, channel) ─► Series (source_seqs, board_ms) ─► runtime
         rejected lines (over the cap, partial, or not splitting) ─► .canlog as REJECTED, with a framing-error kind
```

**Rules:**

1. Every received frame that splits gets the next `frame_seq`, decoded or not. It never resets within an instance [ADR-026]. A transmitted frame doesn't advance it: it carries the `frame_seq` of the last received frame before the write, which is also the command's `seq_at_write` (§5.3).
1a. **Line framing** (`format = "usb"`): the framer splits the byte stream on newline.
    - **Cap:** a line MUST NOT grow past the CAN line-length cap ([§5.18](05-wire-contract.md#518-fixed-values)). When the framer holds that many bytes with no newline, it rejects them as `TOO_LONG` and discards everything up to the next newline.
    - **Reopen:** when the link closes, the framer MUST discard the partial line it holds (the bytes after the last newline), rejected as `PARTIAL`, and a reopened link starts with an empty framer. A first line that starts mid-way after a reopen fails to split and is rejected like any other.
    - **Rejected lines** are never decoded and get no `frame_seq`. Each one MUST be written to the `.canlog` as a `REJECTED` record with its receive time, its bytes (up to the cap) and its **framing-error kind**: `TOO_LONG`, `PARTIAL`, or the Parsley-go `FrameError` kind (`SYNTAX`, `HEADER`, `LENGTH`, `CRC`). Corrupted radio lines therefore stay in the raw record (ORN-AV-02). They don't go to the CAN log view, which shows frames only. `CRC` counts in `crc_errors`; every other kind counts in `framing_errors` (§8.1.4). This replaces Omnibus's behaviour, which prints a bad line and skips it.
1b. **Read timeout:** the CAN source MUST read the serial port with a read timeout (proposed: 100 ms; Omnibus polls its port without blocking and sleeps 10 ms when nothing arrived), so `Run` never blocks forever and always sees its context end. A read that returns no bytes isn't an error (the bus is quiet). A device that stops sending shows as its channels going `STALE` (rule 5) and, on an LTT source, as "no signal". There's no separate watchdog.
2. **Naming** (fixed here, because procedures, saved layouts and apps depend on the names; `kebab(X)` is lowercase, with every run of characters other than `a`–`z` and `0`–`9` replaced by one `-`, and leading and trailing `-` trimmed) [ADR-016]:
    - **Device:** a frame's device is its sending board, `kebab(board_type)-kebab(board_inst)` (`injector-rocket`). If the `board_inst` name already starts with the `board_type` name, the device is just `kebab(board_inst)`: `TELEMETRY` + `TELEMETRY_GROUND_1` → `telemetry-ground-1`, `ARMING` + `ARMING_RA_RAVEN` → `arming-ra-raven`.
    - **Actuators:** `ACTUATOR_STATUS` frames whose actuator matches a `[[source.actuator]]` go to that entry's `id` (`ox-injector-valve`), but only from a board in `boards`, never from `tx_board`, so an echo of our own transmissions or a raw frame can't become valve state or confirm a command. A mapped actuator device gets two channels: `state` (from `ACTUATOR_CURR_STATE`, which confirms commands) and `commanded-state` (from `ACTUATOR_CMD_STATE`).
    - **Channel base:** `kebab(metadata value)` when the message's metadata is an enum (`PT_CHANNEL_1` → `pt-channel-1`), otherwise `kebab(msg_type)` (`GPS_INFO` → `gps-info`).
    - **One channel per value field** (every field except `TIMESTAMP`): with exactly one value field, the channel is the base (`pt-channel-1`); with several, it's `base-kebab(field)` (`gps-info-num-sat`). For example `TELEMETRY_INFO` sent by the rocket's radio about ground channel 1 becomes `telemetry-ground-1-rssi` on device `telemetry-rocket` (its metadata is a `board_inst` enum).
    - **`GENERAL_BOARD_STATUS`** (a single bitfield) becomes the channel `board-status` on its sending board's device.
    - **Messages with no value fields** (`TELEMETRY_STATE_SWITCH`, `STREAM_RETRY`, `LEDS_ON`, `LEDS_OFF`) make no channel. They still go to the `.canlog` and the CAN log view.
    - **The same name from two messages is the same channel:** `SENSOR_ANALOG16` and `SENSOR_ANALOG32` share their sensor ID, so a sensor reported in both widths lands in one number channel (a sensor is expected to use one width).
    - **Command-type messages seen on the bus** (someone else's `ACTUATOR_CMD`) follow the same rule on their sending board's device. They're data, not commands.
    - **Listed boards only:** frames from boards not in `boards` make no channels. They're counted in `unlisted_board_frames`, and still go to the `.canlog` and the CAN log view. The umbilical is a shared bus, so `can-injector` and `can-upper` both see every board; `boards` stops them reporting each other's data.
    - **Fixtures:** the rule's fixtures (frames → expected device, channel, type and unit) are in the shared fixture set, and every implementation passes them [ADR-030].
3. **Values:**
    - uint and int → `numbers`, with unit `counts` and no `range` unless the yaml gives the field a `unit:` (a count is never labelled psi; scaling, when it comes, means adding scale, offset and unit per sensor in the yaml and changing this rule);
    - enum → `enums` (the bare name; `enum_values` lists every name in that enum);
    - bitfield → `texts` (`"A|B"`, or `"NOMINAL"`); ascii → `texts` (the characters); raw → `texts` (hex);
    - an unknown enum value → an `UNDECODABLE` problem with the raw form in `texts` (a field issue, rule 3a) [ADR-012].
3a. **Decode issues** (Parsley-go `Message.Issues`: problems that didn't stop the decode):
    - a **header** issue (an unknown board type or instance): the naming rule can't name the frame, so it makes no sample. It's counted in `unlisted_board_frames`, and stays in the `.canlog` and the CAN log view;
    - a **field** issue: an `UNDECODABLE` problem on that value only, with its raw form in `texts`. The frame's other values are published as usual [ADR-012].
4. **Catalog:** RocketCAN doesn't say which board sends which messages, so at registration the catalog holds every mapped actuator (`state` and `commanded-state`) plus one `board-status` channel per listed board. Every other channel is discovered: the first frame from a listed board that names a new channel adds it, as a `CatalogUpdate` sent before the first batch that uses it. A channel is never removed while the instance runs [ADR-016].
4a. **Time:** every sample's time is when the source received the frame (`received_unix`); that's what everything downstream uses. The board's own counter (`TimeMs`) is passed through as `board_ms`, for analysis only: it wraps every 65.5 s and resets when a board restarts, so nothing live uses it.
4b. **Catalog on every registration:** on every registration (the first, and each one after a reconnect or a server restart), the CAN source MUST send its complete current catalog in `Register`: the registration catalog of rule 4 plus every channel discovered so far in this instance. A server that restarted then knows every channel that later batches use, live or backfilled. (Within one server boot the catalog only ever adds channels, §5.7.1.) The source doesn't announce those channels again with a `CatalogUpdate` [ADR-016, ADR-018].
5. **Staleness:** the CAN source assigns each channel its staleness class, and the catalog builder only applies it (§7.11) [ADR-017]:
    - `state`, `commanded-state` (from the same `ACTUATOR_STATUS` frame as `state`, about 1 Hz) and `board-status`: about-1 Hz and on-change, 5000 ms;
    - every other channel (`rssi`, `lqi` and every discovered channel): the source's `default_stale_after_ms` (2000);
    - a per-channel override in `[source.stale_after_ms]` replaces the class. It MUST be at least 100 ms, which `--verify-config` checks. An override key that matches no channel within 10 minutes of the source starting gives a warning in the source's log (§7.15), since CAN channels are discovered at run time;
    - an LTT component with no frame for 3 s is "no signal" (`STALE`). That's the component, not a channel class.
6. **Delivery:** acked, like DAQ: the server acks, the source keeps everything it sends to the server for 30 s, and after a reconnect it resumes and re-sends what wasn't acknowledged: telemetry batches (including the status that confirms commands), raw frames (on their own acked stream, for the CAN log view) and command write results. Nothing the server sends (commands, raw sends) is ever backfilled. Frames are given up only when an outage outlasts the window (`OUTAGE`) or the window overflows (`LOST_AT_SOURCE`). They're reported in `lost` (`FRAMES`) on the next batch the source builds; for an outage, that's the first newly built batch after the resume, never a re-sent one (§7.6). Subscribers and Loggers see it as a gap. Re-sent batches never refresh a channel's freshness (§5.16) [ADR-018].
7. **`.canlog`:** every frame that splits is written to the source's `.canlog` through the shared writer, before decoding. Every transmitted frame is written too, marked TX, with its request ID and station, **before** it's written to the link, followed by a TX outcome record after the write (`OK`, or `ERROR` with the error: the frame may or may not have reached the bus). Every rejected line is written as a `REJECTED` record (rule 1a). Every CAN source keeps it (`log_dir` is required). It's **the raw record** of every frame (Loggers don't record raw frames), and it meets ORN-AV-02. It also covers outages longer than the 30 s backfill window (for example a long pad-link drop at an LTT laptop) [ADR-019, ADR-038].
7a. **`.canlog` can't be written** while running (a full disk, a removed drive, a permission change):
    - the source MUST keep reading, decoding and publishing;
    - it reports `reason = LOG_UNWRITABLE` in its health with its link still `UP`, which the server shows as `DEGRADED` (§5.7.2), and logs a warning (§7.15);
    - lines it couldn't write count in `log_dropped`; the writer keeps retrying, and the reason clears once a write succeeds;
    - commands are **not** refused: disarm, charging, reset and 5 V commands must keep working in an abort, on an LTT laptop alone (ORN-TEL-02, LA-TEL-02). Every transmitted frame is still recorded, because each `DispatchResult` carries the frames written (`written`) and the server journals them with the station (§8.1.3, §5.10).

   `--verify-config` checks that `log_dir` is writable at start (§6.6).
8. **Error sets:** `board-status` (`GENERAL_BOARD_STATUS`) channels are marked `error_set`, so the server keeps per-name history [ADR-036].
9. **Subsystems:** devices take their `subsystem` from the operations file [ADR-035].
10. **Link quality (LTT sources):** if the ground station's board reports RSSI and LQI in its status messages, an LTT source publishes them as channels `rssi` and `lqi` on that station's device (its board's device, for example `telemetry-ground-1`), so each radio's link quality sits next to its "no signal" state (ORN-TEL-04). Which message and fields carry them is to be confirmed with avionics (C-11).
11. **Raw frames carry the instance:** every `RawCanFrame` the source publishes, RX and TX, MUST carry its `instance_id`. `frame_seq` starts again in a new instance, so the CAN log view orders a component's frames by instance, then `frame_seq` (§5.5.5, §9.2a).
12. **Operation definitions arrive at registration:** the CAN source has no copy of the operations file. The server sends the typed operation definitions for the source's devices in `RegisterResponse` (§5.6). Before it accepts any dispatch, the source MUST check each one against its RocketCAN definitions: the message type exists, every fixed field and parameter names a field of that message with a matching type, and the metadata comes from the device or names a valid RocketCAN value. Every named operation has a `confirms_via`, and it must be a channel the source produces. If any definition doesn't match, the source treats the registration as refused with `OPERATIONS_MISMATCH` (§7.6): it publishes nothing and opens no command channel, logs an error naming each mismatched operation (shipped to the server's log view, §5.15), and retries the registration with the server-reconnect backoff, so a corrected operations file on the server is picked up without restarting the source [ADR-035].
13. **One batch per flush:** the batch builder flushes every 10 ms or 64 frames (§7.5).

*Example (illustrative): a CAN batch as published (JSON view)*

**How it works:** Each channel carries its own receive times (`own_sample_times`; a DAQ batch instead shares one `sample_times_unix` list). `source_seqs` give each value's frame number, which the server uses to confirm commands. `board_ms` is the board's own counter, kept for analysis only.

```json
{ "component_id": "can-injector", "instance_id": "i-0b42", "session_id": "s-8f2a", "sequence": 1042,
  "batch_built_unix": 1793291071.204, "lost": 0, "lost_unit": "LOST_UNIT_FRAMES",
  "series": [
    { "device_id": "injector-rocket", "channel_id": "pt-channel-1", "numbers": { "values": [800, 801] },
      "own_sample_times": { "times_unix": [1793291071.191, 1793291071.201] }, "source_seqs": [55031, 55036], "board_ms": [37595, 37605],
      "quality": "QUALITY_VALID" },
    { "device_id": "injector-rocket", "channel_id": "board-status", "texts": { "values": ["NOMINAL"] },
      "own_sample_times": { "times_unix": [1793291071.199] }, "source_seqs": [55034], "quality": "QUALITY_VALID" } ] }
```

*Example (illustrative): the read loop.*

**How it works:**

1. Read bytes (the port's read timeout bounds each read) and stamp the receive time.
2. Split them into lines, capped in length. A line that's too long, partial or doesn't split is written to the `.canlog` as rejected, with its kind, and counted.
3. Give every frame that splits a frame number, and write it to `.canlog` **before** decoding (always; `log_dir` is required), so even undecodable frames are kept. Every frame also goes to the CAN log view (not to Loggers).
4. Decode, name, and emit samples. New channels are announced first.

A panic on one frame is contained, and the loop continues.

```go
// frameErrorKind maps a Parsley-go FrameError to the .canlog framing-error kind (rule 1a).
func frameErrorKind(err error) canlog.FramingError {
    switch parsley.FrameErrorKind(err) {
    case parsley.ErrCRC:
        return canlog.CRC
    case parsley.ErrHeader:
        return canlog.Header
    case parsley.ErrLength:
        return canlog.Length
    default:
        return canlog.Syntax
    }
}

// reject writes a line that didn't become a frame to the .canlog, with its typed kind, and counts it.
func (d *Driver) reject(at time.Time, line []byte, kind canlog.FramingError) {
    d.canlog.Rejected(at, line, kind)
    if kind == canlog.CRC {
        d.counters.Inc("crc_errors")
    } else {
        d.counters.Inc("framing_errors") // TOO_LONG, PARTIAL, SYNTAX, HEADER, LENGTH
    }
}

func (d *Driver) Run(ctx context.Context, out component.Emitter) error {
    buf := make([]byte, 4096)
    fr := framer.New(d.cfg.Format, framer.MaxLine(canLineCap)) // "usb": split on newline; canLineCap from §5.18
    defer func() { // the link is closing: the partial line held is rejected; a reopen starts with an empty framer
        if p := fr.Partial(); len(p) > 0 {
            d.reject(d.clock.Now(), p, canlog.Partial)
        }
    }()
    for {
        n, err := d.link.Read(ctx, buf) // returns within the port's read timeout; 0 bytes is a quiet bus, not an error
        if err != nil {
            return err // the runtime closes, backs off, reopens
        }
        if n == 0 {
            continue
        }
        rx := d.clock.Now()
        out.Activity(rx)
        for _, ln := range fr.Feed(buf[:n]) {
            if ln.TooLong { // the cap was reached with no newline; the rest of the line is discarded
                d.reject(rx, ln.Bytes, canlog.TooLong)
                continue
            }
            sid, data, ferr := parsley.SplitUSBDebug(ln.Bytes)
            if ferr != nil {
                d.reject(rx, ln.Bytes, frameErrorKind(ferr))
                continue
            }
            seq := d.frameSeq.Add(1)
            d.canlog.RX(rx, sid, data) // before decoding
            containment.Each(d.log, d.counters, "decode_errors", func() error {
                msg, derr := parsley.Decode(sid, data)
                out.Raw(rawFrame(seq, rx, sid, data, parsley.FormatLine(msg), orionv1.FrameDirection_FRAME_DIRECTION_RX)) // acked raw stream; the runtime sets component_id and instance_id
                if derr != nil {
                    return derr // still in the raw log and raw view; no sample
                }
                for _, smp := range d.namer.Name(msg) { // device and channel per §8.1.2
                    if d.catalog.IsNew(smp.Device, smp.Channel) {
                        out.AddChannels(smp.Device, d.catalog.Info(smp))
                    }
                    out.Series(smp.Series(rx, seq, msg.TimeMs))
                }
                return nil
            })
        }
    }
}
```

*Example (illustrative): the naming rule.*

**How it works:** A frame belongs to its sending board, named type-instance (`injector-rocket`). A frame whose header Parsley-go couldn't resolve (an unknown board type or instance) isn't named at all. Actuator status goes to the configured actuator device, but only from a listed board. Each value field becomes one channel, a field with a decode issue is marked `UNDECODABLE`, and board status becomes an error-set channel. On an LTT source, the ground station's RSSI and LQI become `rssi` and `lqi`.

```go
func deviceID(boardType, boardInst string) string {
    t, i := kebab(boardType), kebab(boardInst)
    if strings.HasPrefix(i, t+"-") || i == t {
        return i // TELEMETRY + TELEMETRY_GROUND_1 → telemetry-ground-1
    }
    return t + "-" + i // INJECTOR + ROCKET → injector-rocket
}

// field returns the named field's value (a small helper over m.Payload.Fields()).
func field(m parsley.Message, name string) parsley.Value {
    for _, f := range m.Payload.Fields() {
        if f.Name == name {
            return f.Value
        }
    }
    return nil
}

// headerIssue reports a Parsley-go issue on the frame's header (board type or instance): the frame can't be named.
func headerIssue(m parsley.Message) bool {
    for _, is := range m.Issues { // e.g. {"BOARD_TYPE", "unknown board_type 0x1F"}
        if is.Field == "BOARD_TYPE" || is.Field == "BOARD_INST" {
            return true
        }
    }
    return false
}

// fieldIssue reports whether a Parsley-go issue covers the named value field (for example an unknown enum value).
func fieldIssue(m parsley.Message, name string) bool {
    for _, is := range m.Issues {
        if is.Field == name {
            return true
        }
    }
    return false
}

// linkQuality: an LTT source's own ground station board reports RSSI and LQI (if it does; to be confirmed with avionics).
func (n *Namer) linkQuality(dev string, m parsley.Message) []NamedSample {
    if !n.ltt || dev != n.stationDevice {
        return nil
    }
    var out []NamedSample
    if v := field(m, "RSSI"); v != nil {
        out = append(out, NamedSample{Device: dev, Channel: "rssi", Value: v})
    }
    if v := field(m, "LQI"); v != nil {
        out = append(out, NamedSample{Device: dev, Channel: "lqi", Value: v})
    }
    return out
}

func (n *Namer) Name(m parsley.Message) []NamedSample {
    if headerIssue(m) { // unknown board type or instance: no name, no sample (still in the .canlog and the raw view)
        n.counters.Inc("unlisted_board_frames")
        return nil
    }
    dev := deviceID(m.BoardType.String(), m.BoardInst.String())
    msgType := m.MsgType().String()
    meta, metaIsEnum := m.Metadata.(parsley.Enum) // Int when the metadata is UNUSED
    if metaIsEnum && msgType == "ACTUATOR_STATUS" && n.boards[dev] {
        if act, ok := n.actuators[meta.String()]; ok {
            return []NamedSample{{Device: act.ID, Channel: "state", Value: field(m, "ACTUATOR_CURR_STATE")},
                {Device: act.ID, Channel: "commanded-state", Value: field(m, "ACTUATOR_CMD_STATE")}}
        }
    }
    if !n.boards[dev] {
        n.counters.Inc("unlisted_board_frames")
        return nil
    }
    if lq := n.linkQuality(dev, m); lq != nil {
        return lq // rssi, lqi on the station's device
    }
    fields := m.Payload.Fields() // yaml order, TIMESTAMP not included
    if msgType == "GENERAL_BOARD_STATUS" {
        return []NamedSample{{Device: dev, Channel: "board-status", Value: fields[0].Value, ErrorSet: true}} // the status bitfield
    }
    base := kebab(msgType)
    if metaIsEnum {
        base = kebab(meta.String())
    }
    if len(fields) == 1 {
        return []NamedSample{{Device: dev, Channel: base, Value: fields[0].Value, Undecodable: fieldIssue(m, fields[0].Name)}}
    }
    out := make([]NamedSample, 0, len(fields))
    for _, f := range fields {
        // a field issue marks only that value UNDECODABLE (raw form in texts); the others are unaffected
        out = append(out, NamedSample{Device: dev, Channel: base + "-" + kebab(f.Name), Value: f.Value, Undecodable: fieldIssue(m, f.Name)})
    }
    return out
}
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-010](10-decisions.md#adr-010-typed-columns), [ADR-011](10-decisions.md#adr-011-string-units-from-one-list), [ADR-012](10-decisions.md#adr-012-per-value-problems-enums-start-at-zero), [ADR-014](10-decisions.md#adr-014-time-fields-and-clocks), [ADR-016](10-decisions.md#adr-016-catalog-names), [ADR-017](10-decisions.md#adr-017-staleness-defaults), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime), [ADR-030](10-decisions.md#adr-030-parsley), [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file), [ADR-036](10-decisions.md#adr-036-error-set-channels-and-error-history), [ADR-038](10-decisions.md#adr-038-transmitted-frames-are-logged)
- **Requirements:** [ORN-AV-02](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers), [ORN-TEL-04](appendix-c-requirements.md#telemetry-operator), [ORN-SW-01](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-SW-10](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-GNC-03](appendix-c-requirements.md#controls-gnc-members), [ORN-TEL-01](appendix-c-requirements.md#telemetry-operator), [LA-TEL-06](appendix-c-requirements.md#telemetry-operator-1)
- **Related sections:** [§5.5.2](05-wire-contract.md#552-channelseries), [§5.5.5](05-wire-contract.md#555-rawcanframe), [§5.6](05-wire-contract.md#56-components-api), [§5.7.1](05-wire-contract.md#571-catalog), [§6.6](06-configuration.md#66-can-source-orion-can)
- **Tracker issues:** [#134](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/134) USB debug line framer; [#135](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/135) Naming and catalog; [#136](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/136) Read loop; [#140](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/140) Raw .canlog writer; [#111](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/111) Parsley-go decode USB debug frames
- **Code (universe):** [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go), [`areas/apps/orion/internal/canbridge/config.go`](/areas/apps/orion/internal/canbridge/config.go), [`areas/sw_libs/parsley-go/types.go`](/areas/sw_libs/parsley-go/types.go)
<!-- refs:end -->

### 8.1.3 Writing

**`Write`** binds a generic command to a RocketCAN message:

- `set-state` on an actuator → `ACTUATOR_CMD` with metadata = the actuator's `rocketcan` name;
- a named operation → the message and fields in its definition, which the server sent at registration (§8.1.2 rule 12) [ADR-035];
- in ops, anything that encodes `ACTUATOR_CMD` for an RLCS-owned actuator is refused before writing (`FAILED`, reason `RLCS_OWNED`), as a second guard behind the server [ADR-006];
- a command that can't be bound or encoded ends `FAILED` (`ENCODE_FAILED`), nothing written;
- the board is `tx_board`; the priority is the command's `prio`, set by the app and used exactly as given (the source has no priority setting) [ADR-047];
- the message is encoded with Parsley-go and written as `m%08X,..;%02X` (CRC8 over the SID's 4 bytes plus the data).

**Logging and returning each transmitted frame** (every command, raw send and sequence step) [ADR-038]:

- the frame MUST be written to the `.canlog` (TX, with its request ID and station) **before** it's written to the link, and its outcome (`OK` or `ERROR`) recorded after the write (§8.1.2 rule 7). A `.canlog` that can't be written never holds the write back (§8.1.2 rule 7a);
- after the write, the frame goes to the CAN log view as a `RawCanFrame` (TX), unless no byte left (`WRITE_FAILED`): a write interrupted partway may still have reached the bus;
- every frame handed to the link MUST be returned in `DispatchResult.written` (as `RawCanBytes`): on success, the frames written; on a write error after bytes may have left (the command ends `UNKNOWN`, reason `WRITE_INTERRUPTED`), the frame that may have been written. A write error before any byte left ends `FAILED` (`WRITE_FAILED`), with `written` empty. The server journals them with the station, so the server's journal holds every transmitted frame even when the `.canlog` fails (§5.10).

Everything else (deadline, queue, safe state first, rate limit) is the shared executor (§7.8) [ADR-026].

**Raw sends** (a `Dispatch` carrying `raw_can`; test mode only) [ADR-038, ADR-042, ADR-047]:

- in ops, the CAN source MUST refuse every `RawCanSend` before writing (`FAILED`, reason `RAW_SEND_IN_OPS`, nothing written), as a second guard behind the server;
- a `RawCanMessage` MUST be encoded with Parsley-go using its `prio` as given, and with the source's `tx_board` when its `board_type` is absent (unset); one that can't be encoded ends `FAILED` (`ENCODE_FAILED`);
- a `RawCanBytes` send MUST be written unchanged (its SID already holds the priority);
- every frame a raw send writes MUST be logged and returned like a command's frame (above).

**Scripted sequences** (`SendRawCanSequence`; test mode only) [ADR-042]:

- the server sends the whole sequence to the CAN source in one `Dispatch` (`raw_sequence`, §5.10), and the CAN source times the steps on its own monotonic clock, since it's closest to the hardware and can keep the ≤ 10 ms timing;
- `ttl_ms` bounds the **first step only**: if the first step can't be written before the dispatch deadline, the sequence ends `EXPIRED` (`DEADLINE_PASSED`), nothing written;
- each later step MUST be written `delay_ms` after the previous step's write, with no deadline of its own, so a hardware-in-the-loop script can run longer than the `ttl_ms` cap (ORN-AV-04);
- the sequence holds the executor while it runs (one command at a time, §7.8). The one exception is safety: a safe-state command for **any** device MUST stop a running sequence. Its remaining steps MUST NOT be written, the sequence ends `UNKNOWN` (`SEQUENCE_INCOMPLETE`), and then the safe-state command is written. The server refuses at submit a sequence that would exceed the rate limit (`SEQUENCE_OVER_RATE_LIMIT`), so a step never waits for a token;
- every step's frame is logged and returned like a command's frame (above);
- if a step can't be written (the link isn't `UP`, a write returns an error, the server link drops, or the source shuts down), the remaining steps MUST NOT be written, and the sequence ends `UNKNOWN` (`SEQUENCE_INCOMPLETE`); `written` lists the steps that were handed to the link.

*Example (illustrative): binding and writing a command.*

**How it works:** A command becomes a RocketCAN message: actuator `set-state`, or a named operation from the definitions the server sent at registration. The frame uses the source's `tx_board` and the priority the command carries. In operations, anything aimed at an RLCS-owned actuator is refused here too, as a second guard. The frame is logged before the write with who asked for it, its outcome after, and it goes back to the server in the write result.

```go
func (d *Driver) bind(c *orionv1.GenericCommand) (parsley.Message, error) {
    if c.Operation == "set-state" { // actuator
        a := d.actuators.byDevice(c.Target)
        return parsley.NewActuatorCmd(d.txBoard, c.Prio, a.RocketCAN, enum(c.Params["state"])), nil
    }
    op, ok := d.ops.Get(c.Operation, c.Target) // definitions from RegisterResponse, checked against RocketCAN (§8.1.2 rule 12)
    if !ok {
        return parsley.Message{}, fmt.Errorf("no operation %q on %s", c.Operation, c.Target)
    }
    return op.Build(d.txBoard, c.Prio, c.Target, c.Params) // fixed fields + params + metadata from the device; prio as given
}

// writeFrame logs a TX frame before writing it and its outcome after, and returns it for DispatchResult.written.
func (d *Driver) writeFrame(ctx context.Context, sid uint32, data []byte) (component.WriteEvidence, error) {
    seq := d.frameSeq.Load() // TX frames carry the last RX frame_seq (= seq_at_write); they don't advance it
    req, op := requestID(ctx), operatorID(ctx)
    d.canlog.TX(d.clock.Now(), sid, data, req, op) // before the write; a .canlog failure never blocks it
    n, err := d.link.Write(ctx, usbdebug.CommandLine(sid, data)) // "m%08X,..;%02X"; n = bytes handed to the port
    d.canlog.TXOutcome(d.clock.Now(), sid, req, err) // OK, or ERROR with the error
    if err != nil && n == 0 { // nothing left: FAILED (WRITE_FAILED), written stays empty
        return component.WriteEvidence{}, component.Refused(orionv1.CommandReason_COMMAND_REASON_WRITE_FAILED, err)
    }
    d.out.Raw(txFrame(seq, sid, data, req, op)) // the Emitter kept from Run; CAN log view (backfilled like batches)
    ev := component.WriteEvidence{SeqAtWrite: seq, Written: []*orionv1.RawCanBytes{{Sid: sid, Data: data}}}
    return ev, err // an error after bytes may have left: UNKNOWN (WRITE_INTERRUPTED), and the frame is still returned in written
}

func (d *Driver) Write(ctx context.Context, c *orionv1.GenericCommand) (component.WriteEvidence, error) {
    msg, err := d.bind(c)
    if err != nil {
        return component.WriteEvidence{}, component.Refused(orionv1.CommandReason_COMMAND_REASON_ENCODE_FAILED, err)
    }
    if d.mode == ops && msg.MsgType().String() == "ACTUATOR_CMD" && rlcsOwned[msg.Metadata.String()] {
        return component.WriteEvidence{}, component.Refused(orionv1.CommandReason_COMMAND_REASON_RLCS_OWNED,
            errors.New("RLCS-owned actuator refused in ops")) // second guard
    }
    sid, data, err := parsley.Encode(msg)
    if err != nil {
        return component.WriteEvidence{}, component.Refused(orionv1.CommandReason_COMMAND_REASON_ENCODE_FAILED, err)
    }
    return d.writeFrame(ctx, sid, data)
}
```

The `Message` shape in these examples is the merged Parsley-go shared types. `Decode`, `Encode`, `SplitUSBDebug`, `FormatLine` and `NewActuatorCmd` are Parsley-go functions still to be built.

<!-- refs:start -->
**References**

- **Decisions:** [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops), [ADR-020](10-decisions.md#adr-020-commands), [ADR-021](10-decisions.md#adr-021-ltt-is-two-way-command-routes-the-operator-picks), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime), [ADR-030](10-decisions.md#adr-030-parsley), [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file), [ADR-038](10-decisions.md#adr-038-transmitted-frames-are-logged), [ADR-047](10-decisions.md#adr-047-the-app-sets-the-can-priority-the-can-source-sends-it-as-given)
- **Requirements:** [ORN-SAFE-06](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-AV-02](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers), [ORN-AV-03](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers)
- **Related sections:** [§5.10](05-wire-contract.md#510-commands-arming-and-raw-can), [§6.13](06-configuration.md#613-the-operations-file-operationstoml), [§7.8](07-source-runtime.md#78-command-executor)
- **Tracker issues:** [#148](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/148) Writing: commands and raw sends; [#149](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/149) Binder; [#150](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/150) Send safety; [#151](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/151) Writer; [#124](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/124) Parsley-go Encode; [#127](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/127) Parsley-go crc8
- **Code (universe):** [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go), [`areas/apps/orion/internal/canbridge/config.go`](/areas/apps/orion/internal/canbridge/config.go), [`areas/sw_libs/parsley-go/types.go`](/areas/sw_libs/parsley-go/types.go), [`areas/apps/omnibus/src/sources/parsley/main.py`](/areas/apps/omnibus/src/sources/parsley/main.py) (Omnibus reference)
<!-- refs:end -->

### 8.1.4 Counters

`framing_errors`, `crc_errors`, `decode_errors`, `unlisted_board_frames`, `dropped_frames`, `log_dropped`, `writes`, `write_failures`, `rate_limited`, plus the shared ones. `rate_unit = "frames/s"`.

A Parsley-go `FrameError` with kind `ErrCRC` counts in `crc_errors`; kinds `ErrSyntax`, `ErrHeader` and `ErrLength` count in `framing_errors`, and so do lines rejected as `TOO_LONG` or `PARTIAL` (§8.1.2 rule 1a). `log_dropped` counts records that couldn't be written to the `.canlog` (its queue was full, or a write failed, §8.1.2 rule 7a). `rate_limited` counts commands that had to wait for a rate-limit token (§7.8). A `DecodeError` counts in `decode_errors`; the frame still goes to the `.canlog` and the CAN log view. A decoded `Message` with a header issue (unknown board type or instance) counts in `unlisted_board_frames`, like a frame from a board not in `boards`; a field issue isn't counted, it's marked `UNDECODABLE` on the value (§8.1.2 rule 3a).

<!-- refs:start -->
**References**

- **Decisions:** [ADR-015](10-decisions.md#adr-015-one-health-core-and-state-rules), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime)
- **Related sections:** [§5.12.1](05-wire-contract.md#5121-counter-names), [§5.12.2](05-wire-contract.md#5122-queues)
- **Tracker issues:** [#153](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/153) CAN health reporter
- **Code (universe):** [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go), [`areas/sw_libs/parsley-go/types.go`](/areas/sw_libs/parsley-go/types.go)
<!-- refs:end -->

### 8.1.5 Changes from the CAN Bridge schema draft

History only: how v1 differs from the earlier CAN Bridge schema draft. Everything needed to build the CAN source is in §8.1 and chapters 5 to 7.

| CAN Bridge draft | v1 |
| --- | --- |
| Goroutines inside one binary; a remote bridge inside a child Orion | Its own process per connection; the LTT source on the Mission Control laptop |
| `Sink { Frame, Catalog, Health }` | The shared `Output` |
| `log_ok` in health | Writer counters and writer health |
| LTT read-only | Two-way |
| `format = "telemetry"` (binary LTT framing, keepalive) | Dropped from v1: the LTT respin uses a USB debug board, so `usb` everywhere |
| `dropped_before` | `lost` + `lost_unit = FRAMES` |
| `frame_seqs` | `source_seqs` |
| Two confirmation rules | One: above `settle_after_seq` |
| `confirm_settle_ms` default 200 | Kept: default 200 ms, always settable per actuator; mocks reply after it |
| Output queue age-bounded at 500 ms, no backfill | Replaced: acked delivery with a 30 s backfill and resume, like DAQ (batches, raw frames, write results); losses only past the window, counted in `lost` and shown as gaps |
| Only received frames logged | RX and TX logged, TX with request and station |
| One LTT source | One per ground station |
| Only actuator `set-state` | Plus named operations, whose definitions the server sends at registration || `state`/`board-status` stale default 1000 | 5000 |
| `critical` default false | Required when `command = true` |
| `tx_prio` (default `HIGHEST`); a raw send with an empty `prio` used it | Removed: the app sets `prio` on every command and raw message send; a missing `prio` fails with `INVALID_ARGUMENT` (ADR-047) |
| `[[source]] type = "can"` among several sources | `[source] type = "can"`, one connection per file, checked against the role first (§6.2) |
| No raw log setting | `log_dir` required: every CAN source keeps its own `.canlog` |
| `parsley.Value` / `any` | Typed columns |
| Its Parsley-go API (§ 5) | Superseded by the Parsley-go shared-types issue |
| `mock:<path>` labels an external pty | `mock:<scenario>` runs in-process |
| "When the laptop got the frame" | When the source received the frame |
| A `file:` link replays a `.canlog` inside the bridge | Replay is `orion replay` only; `orion can` refuses a `file:` port (§6.3, §8.5) |

<!-- refs:start -->
**References**

- **Decisions:** [ADR-001](10-decisions.md#adr-001-sourceserversink-one-server), [ADR-003](10-decisions.md#adr-003-one-source-per-process), [ADR-005](10-decisions.md#adr-005-ltt-ground-stations-are-radios-plus-usb-debug-boards-two-way-one-source-each), [ADR-010](10-decisions.md#adr-010-typed-columns), [ADR-013](10-decisions.md#adr-013-loss-counting-and-gaps), [ADR-017](10-decisions.md#adr-017-staleness-defaults), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-020](10-decisions.md#adr-020-commands), [ADR-025](10-decisions.md#adr-025-configuration), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime), [ADR-027](10-decisions.md#adr-027-mocks), [ADR-030](10-decisions.md#adr-030-parsley), [ADR-038](10-decisions.md#adr-038-transmitted-frames-are-logged), [ADR-047](10-decisions.md#adr-047-the-app-sets-the-can-priority-the-can-source-sends-it-as-given)
- **Related sections:** [§6.6](06-configuration.md#66-can-source-orion-can)
- **Tracker issues:** [#130](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/130) CAN Bridge; [#112](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/112) Parsley-go shared types
- **Code (universe):** [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go), [`areas/apps/orion/internal/canbridge/config.go`](/areas/apps/orion/internal/canbridge/config.go)
<!-- refs:end -->

## 8.2 DAQ source (`orion daq`)

**What it does:** streams the LabJack T7 through LJM, splits scans into channels, calibrates, times each sample, marks problems, and publishes with acked delivery [ADR-018]. Its file is in [§6.7](06-configuration.md#67-daq-source-orion-daq).

**Startup** (the server connection and the LabJack are independent: neither ever waits for the other):

1. Check the file (the `--verify-config` rules, §6.7). On any error, exit `78`, the config-error code ([§5.18](05-wire-contract.md#518-fixed-values)), which no supervisor restarts.
2. Start the server connection (`Hello`, `Register`, streams). The catalog doesn't depend on the device, so the source registers straight away, and `daq-main` shows `OFFLINE` instead of `MISSING` while the LabJack connects.
3. Load LJM. Only `orion daq` loads it, at run time, so every other role runs from the same binary without LJM installed. If loading fails: `link_state DOWN`, reason `OPEN_FAILED`, detail `"libLabJackM not found"`, and retry with the hardware-reconnect backoff.
4. Open the LabJack with the port's model, transport and identifier. `ANY` is allowed, as in Omnibus: `ANY:ANY` opens the first T7 LJM finds. The source reads the device's info and MUST report the serial number it opened in its health's `hardware_id`, which the server shows in `ComponentStatus.hardware_id` (model and connection go in `detail`). The server posts an event with the serial each time the source opens a device, and a warning event when the serial differs from the previous open in this instance, so a bench T7 opened by mistake under the same channel names is visible (§5.14). `--verify-config` warns about `ANY` in an ops file (§6.7).
5. Stop any stream already running on the device: the source MUST always issue a stream stop here, before configuring, and ignore exactly LJM's `STREAM_NOT_RUNNING` error, matched by its LJM error code, never by its message. Any other error is an open failure. This clears a stream left running by a crashed or killed process (Omnibus stops the stream only on a clean exit, so after a hard kill its next start fails and it restarts in a loop).
6. Configure: `STREAM_TRIGGER_INDEX = 0` and `STREAM_CLOCK_SOURCE = 0`; `STREAM_RESOLUTION_INDEX` and `STREAM_SETTLING_US` only if they're set in the file (Omnibus never writes them); then, for each enabled channel in file order, `<AIN>_RANGE` and `<AIN>_NEGATIVE_CH` (GND for single-ended, the paired input for differential).
7. Set LJM's stream receive timeout explicitly: `LJM_STREAM_RECEIVE_TIMEOUT_MODE` to manual and `LJM_STREAM_RECEIVE_TIMEOUT_MS` to max(1000 ms, 10 batch periods), where a batch period is `batch_size / rate_hz` ([§5.18](05-wire-contract.md#518-fixed-values)). That's the same mechanism Omnibus relies on, with the value stated instead of left to LJM's calculated default. It's the DAQ source's read timeout: a read that hangs (a USB hang with no error) ends as an LJM timeout error, which is a read error (rule 8).
8. Look up the scan list's addresses in the enabled channels' file order. Index `j` in the scan list is channel `j`.
9. Start the stream, take the time anchor straight away (rule 1), and keep the `actual_rate_hz` LJM returned. If it's more than 1% from `rate_hz`, health `detail` says so (`"rate 1000 Hz requested, device runs 998.4 Hz"`).
10. `link_state UP`.

**Rules:**

1. **Timing:** every sample's time is reconstructed, not stamped by the hardware, as in Omnibus: `sample_times_unix(i) = anchor + (scans_since_anchor + i) / actual_rate_hz`, with the anchor taken from the clock right after the stream starts, and every scan since the anchor counted, skipped ones included.
    - `actual_rate_hz` is the rate LJM returned when the stream started, not the configured one: the T7 can only produce certain rates.
    - A short read, a stream restart or a reopen takes a new anchor, and the count starts again from 0.
    - **Never backwards:** a new anchor MUST be at least the last sample time already sent plus one scan period (`1 / actual_rate_hz`). If the clock reads earlier than that (drift between the LabJack and the EGSE PC, or a very quick restart), the anchor is clamped to it. Times stay `anchor + n / actual_rate_hz`, as in Omnibus [ADR-014].
    - **Every re-anchor is marked** (a stream restart, a reopen or a short read): the first batch after a new anchor MUST set `stream_restarted = true` (the driver calls `Emitter.StreamRestarted()`, §7.3), which the server turns into a `Gap` with reason `STREAM_RESTART` and no count, so subscribers and Loggers see a hole whose amount is unknown (§5.5.4). Scans between the old and new anchor can't be counted, and the source never estimates them from the clock. Omnibus re-anchors without marking anything, so its recordings look complete when they aren't (ORN-DAQ-01).
    - All channels in a scan share one time (the T7's small delay between channels is ignored).
    - Times are Unix seconds from the EGSE PC's clock. Drift between the LabJack and the EGSE PC isn't corrected in v1.
    - Because the anchor is read just after the stream has started, sample times are slightly late and can end a little after `batch_built_unix`. Treat `sample_times_unix` as the data's timeline, and `batch_built_unix` as when the batch was built.
2. **Skipped scans:** a scan the LabJack couldn't store (its buffer was full) can't be recovered. LJM puts `-9999.0` (its dummy value) in place of every value in that scan, so the scan count and every later time stay right; a real ±10 V input can't read that. The scan stays in place: on every channel its value and voltage reading are `NaN`, with a `SKIPPED_SCAN` problem, so times never jump. It's counted in `skipped_scans`.
2a. **Detecting a skipped scan:** a scan is skipped exactly when every value in it equals LJM's dummy value `-9999.0`. The source MUST NOT turn off LJM's stream auto-recovery, because that's what inserts the dummy scans. An LJM error that ends auto-recovery is a read error under rule 8.
3. **Calibration** is `linear` or `thermistor` (§6.7). Zero is a valid coefficient. When a calibration can't give a real number, the value is `NaN` with a `NO_CALIBRATED_VALUE` problem, and its voltage reading is kept:
    - a thermistor at exactly `v = 0`, or with `v < 0` or `v ≥ supply` (`R ≤ 0`), or with `R` exactly at `r_inf`;
    - any result that's `NaN` or ±Inf;
    - a panic in a calibration (caught and counted).

   A value outside the channel's `range` keeps its number, with `OUT_OF_RANGE` (near `r_inf` a thermistor gives huge, meaningless numbers, which a `range` catches). These are deliberate differences from Omnibus, which crashes at `v = 0` and returns 0 °C for `R ≤ 0`. A saturated input isn't flagged, as in Omnibus.
4. **Failed values are still sent:** their voltage reading when there is one, and their number when there is one. Operators see that a value is bad and what it read, not a hole. Every value from a `mock:` port is `SIMULATED`.
5. **Differential wiring:** T7 native pairs (even AIN *n* with *n*+1) plus Omnibus's Mux80 table; anything else is refused [ADR-031].
6. **Limits** (resolution index, settling, stream rate) come from the T7 datasheet [ADR-031].
7. **One batch per read:** at 1000 Hz and 25 scans per read, that's 40 batches a second. Batches per second, not samples per second, is what loads the server, the network and the subscribers, so `batch_size` grows with `rate_hz` (§6.7).
8. **Other loss and errors:**
    - a read returns fewer scans than `batch_size`: the scans that arrived are sent as usual; the next batch starts from a new anchor (clamped, and marked with a `STREAM_RESTART` gap, rule 1), counted in `short_reads` (Omnibus crashes here);
    - a read error from LJM (every LJM error from a stream read, including the receive timeout of startup step 7): the driver stops the stream and starts it again on the same handle, inside `Run` (one attempt), counted in `read_errors` and `stream_restarts`. `link_state` is `CONNECTING`, reason `STREAM_RESTART`, during the restart. If the restart works, there's a new anchor (rule 1: clamped, and marked with a `STREAM_RESTART` gap), `link_state` goes back to `UP`, and `Run` carries on;
    - if the restart fails or the device has gone: `Run` returns the error. Only then does the runtime close the device, count `hardware_reconnects` and set `link_state DOWN` with reason `READ_TIMEOUT` (the error was LJM's receive timeout) or `READ_ERROR` (any other), and the LJM error in `detail` (§7.9). It then reopens with the hardware-reconnect backoff (1, 2, 4, 8, then every 10 s; reset once the link has stayed up for 10 s; [§5.18](05-wire-contract.md#518-fixed-values)). Each reopen goes through startup steps 4 to 10 again, and its first batch carries a `STREAM_RESTART` gap. A reopen uses the same port values, so with `ANY:ANY` it opens whichever T7 LJM finds, and `hardware_id` shows which;
    - an `Output` failure is counted in `output_errors` and never stops the read loop.

   The session doesn't change on a LabJack restart or reconnect, and `sequence` keeps counting. The DAQ source never exits on a hardware error, or because the server is down.
8a. **Open failures and stopping the stream:** a failure in startup steps 4 to 9 (opening the device, stopping a stream left running, configuring it, setting the receive timeout, looking up the scan list, or starting the stream) is an open failure: close the handle, set `link_state DOWN` with reason `OPEN_FAILED` and the LJM error in `detail`, and retry with the hardware-reconnect backoff (§7.9). The source never exits because of it. The source MUST stop the stream before it closes the handle, every time: after a failed restart, before a reopen, and on SIGTERM (§7.4). At every open it also stops any stream it finds already running, before configuring (startup step 5).
9. **Delivery:** acked, with the 30 s backfill window (§5.6) [ADR-018]:
    - the server acknowledges every batch; the source keeps each one until an ack covers it, for up to `backfill_window_s` (default 30 s, about 10 MB at 20 channels × 1 kHz);
    - while the server is unreachable or restarting, the LabJack keeps streaming and new batches go into the window under the current session and sequence. The source reconnects with the server-reconnect backoff (0.5, 1, 2, 4, then every 5 s), counted in `server_reconnects`;
    - on reconnect it registers again (same `instance_id`, same catalog). If the server still holds the old connection (half-open), it refuses the registration (`DUPLICATE_COMPONENT`) until its keepalive drops the old one ([§5.18](05-wire-contract.md#518-fixed-values)), and the source's next retry succeeds. It re-sends every batch after `resume_after`, in order, marked `backfill`, with its original `session_id` and `sequence`, then carries on live. After a server restart there's no `resume_after`, so it re-sends its whole window. Re-sent scans are counted in `backfilled_scans`;
    - re-sent batches reach the server late and go to the 10-minute history, open screens (marked `backfill`, slotted in by time) and Loggers (§5.16). They never refresh a channel's freshness or make it `LIVE`. Loggers drop duplicates by `(component_id, instance_id, sequence)`;
    - a batch still unacknowledged after `backfill_window_s` is given up: counted in `dropped_scans` and reported in `lost` (`LOST_UNIT_SCANS`) on the next batch the source builds (after an outage, the first newly built batch after the resume, never a re-sent one; §7.6), so subscribers and Loggers get a `Gap` (§5.5.4). That's real loss, so `backfill_window_s` should cover any server outage expected during a test;
    - nothing waits on the network: publishing a batch only queues it, and health is a latest-value slot sent once a second, outside the window.
10. **Health:**
    - `link_state`: `UP` while streaming, `CONNECTING` during open, configure or a stream restart, `DOWN` when the device or LJM isn't available;
    - `reason` (`StatusReason`): `OPEN_FAILED`, `STREAM_RESTART`, `READ_ERROR` or `READ_TIMEOUT`, as rules 8 and 8a say; unset while `UP`;
    - `hardware_id`: the serial number of the LabJack opened (startup step 4);
    - `last_activity_unix`: when the last read returned;
    - `lag_ms`: `(device_backlog + ljm_backlog) / actual_rate_hz × 1000`, plus how long the oldest batch not yet handed to the sender has waited (up to the hand-off to the sender; the network isn't counted, so backfill never raises it). The server marks `daq-main` `DEGRADED` (`LAG_HIGH`) when it stays over 250 ms (§5.7.2), with no DAQ knowledge;
    - `rate`: measured scans per second (`rate_unit = "scans/s"`);
    - `detail`: for people only, for example `"T7 USB, 20 ch at 1000 Hz"` or `"rate 1000 Hz requested, device runs 998.4 Hz"`.
11. **Staleness:** every DAQ channel is in the fixed-rate class, `max(3 batch periods, 250 ms)`, unless the channel sets `stale_after_ms` (§6.7). The catalog builder only applies it (§7.11) [ADR-017].
12. **Channel IDs match the Omnibus adapter's:** `daq-main`'s file MUST use the channel IDs the Omnibus adapter gives the same sensors: `kebab()` of the Omnibus label's name part (`"[OPT-301] Ox Tank (psi)"` → `opt-301-ox-tank`, §8.6.1). Only the component part of each key changes at cutover (`omnibus-daq-ljm/labjack-t7/opt-301-ox-tank` → `daq-main/labjack-t7/opt-301-ox-tank`), so saved layouts and plots keep working. A test compares `daq-main`'s file with Omnibus's sensor list.

**Counters:** `device_backlog_scans`, `ljm_backlog_scans` (latest values), `skipped_scans`, `short_reads`, `invalid_values`, `read_errors`, `stream_restarts`, `backfilled_scans`, `dropped_scans`, plus the shared ones (`output_errors`, `hardware_reconnects`, `server_reconnects`). Apart from the backlogs, each counts since the source started. The server never reads them; they're for display and recordings. Each counter counts exactly one thing, so a test can check it:

- `read_errors`: every LJM error from a stream read, the receive timeout included;
- `invalid_values`: every value marked `NO_CALIBRATED_VALUE`, calibration panics included. `OUT_OF_RANGE` values aren't counted (they keep their number), and neither are `SKIPPED_SCAN` values (counted per scan in `skipped_scans`);
- `skipped_scans`: scans marked `SKIPPED_SCAN` (rule 2a);
- `short_reads`: reads that returned fewer scans than `batch_size` (rule 8);
- `stream_restarts`: in-place restarts attempted after a read error (rule 8).

*Example (illustrative): a DAQ batch with two skipped scans (JSON view)*

**How it works:** All channels share one time list. A skipped scan stays in place as `NaN` (both value and voltage reading), with a `SKIPPED_SCAN` problem covering it, so times never jump.

```json
{ "component_id": "daq-main", "instance_id": "i-5c1e9a", "session_id": "s-31c0", "sequence": 88122,
  "batch_built_unix": 1793291071.081, "requested_rate_hz": 1000, "actual_rate_hz": 1000,
  "sample_times_unix": [1793291071.050, 1793291071.051, 1793291071.052, 1793291071.053],
  "series": [{ "device_id": "labjack-t7", "channel_id": "opt-301-ox-tank",
               "numbers": { "values": [612.5, "NaN", "NaN", 612.7] }, "voltage_readings": [2.9500, "NaN", "NaN", 2.9508],
               "quality": "QUALITY_VALID", "problems": [{ "problem": "PROBLEM_SKIPPED_SCAN", "first": 1, "count": 2 }] }] }
```

*Example (illustrative): opening the LabJack.*

**How it works:** Open the device the port names (`ANY` allowed) and report its serial. Stop any stream a crashed process left running, ignoring only LJM's "stream not running" code. Configure, and set LJM's receive timeout explicitly, so a hung read ends as an error. Any failure closes the handle, and the runtime retries with backoff.

```go
// stopStream stops a stream left running. LJM's STREAM_NOT_RUNNING, matched by its code, is the only error it ignores.
func stopStream(h *ljm.Handle) error {
    err := h.StreamStop()
    if ljm.ErrorCode(err) == ljm.STREAM_NOT_RUNNING {
        return nil
    }
    return err
}

// receiveTimeout is max(1000 ms, 10 batch periods) (§5.18).
func receiveTimeout(batchSize int, rateHz float64) time.Duration {
    return max(time.Second, time.Duration(10*float64(batchSize)/rateHz*float64(time.Second)))
}

func (d *Driver) prepare(h *ljm.Handle) error {
    if err := stopStream(h); err != nil { // startup step 5: always, before configuring
        return err
    }
    if err := d.configure(h); err != nil { // step 6: trigger, clock, resolution, settling, ranges, negative channels
        return err
    }
    if err := ljm.WriteLibraryConfig("LJM_STREAM_RECEIVE_TIMEOUT_MODE", ljm.STREAM_RECEIVE_TIMEOUT_MODE_MANUAL); err != nil { // step 7
        return err
    }
    return ljm.WriteLibraryConfig("LJM_STREAM_RECEIVE_TIMEOUT_MS", float64(receiveTimeout(d.cfg.BatchSize, d.cfg.RateHz).Milliseconds()))
}

func (d *Driver) Open(ctx context.Context) error {
    h, err := ljm.Open(d.cfg.Model, d.cfg.Transport, d.cfg.Identifier) // "T7", "ANY", "ANY" opens the first T7 found, as in Omnibus
    if err != nil {
        return err // DOWN, OPEN_FAILED; the runtime retries with backoff
    }
    if err := d.prepare(h); err != nil {
        h.Close()
        return err // DOWN, OPEN_FAILED
    }
    d.dev, d.hardwareID = h, h.SerialNumber() // hardware_id in health; the server posts an event, and a warning if it changed
    return nil
}
```

*Example (illustrative): the DAQ read loop.*

**How it works:**

1. Start the stream and take the time anchor, never earlier than the last sample sent plus one scan period. Every new anchor marks a gap whose amount is unknown.
2. For each read, give every scan a time (anchor + scan ÷ rate).
3. For each channel, mark skipped scans, calibrate each voltage reading, and flag values that failed or are out of range.
4. A short read takes a new anchor.
5. A read error (a hung read ends as LJM's receive timeout) restarts the stream once, here in the driver. Only if that fails does `Run` return, and the runtime closes the device and reopens it.

```go
// anchorAt is the new anchor: now, but never before the last sample sent plus one scan period (rule 1).
func anchorAt(now, lastSent time.Time, actualHz float64) time.Time {
    if lastSent.IsZero() {
        return now
    }
    earliest := lastSent.Add(time.Duration(float64(time.Second) / actualHz))
    if now.Before(earliest) {
        return earliest
    }
    return now
}

func (d *Driver) Run(ctx context.Context, out component.Emitter) error {
    stream, actualHz, err := d.dev.StartStream(d.scanList, d.cfg.BatchSize, d.cfg.RateHz)
    if err != nil {
        return err
    }
    reanchor := func() *SampleClock { // every new anchor: clamped, and the next batch has stream_restarted = true (a STREAM_RESTART gap, amount unknown)
        out.StreamRestarted()
        return NewSampleClock(anchorAt(d.clock.Now(), d.lastSent, actualHz), actualHz)
    }
    times := reanchor() // right after the stream starts; a reopen is a re-anchor too
    for {
        r, err := stream.Read() // a hung read ends as LJM's receive timeout (startup step 7)
        if err != nil {
            d.counters.Inc("read_errors")
            d.counters.Inc("stream_restarts")
            if stream, actualHz, err = d.restartStream(); err != nil { // rule 8: stop, start again on the same handle; CONNECTING, STREAM_RESTART meanwhile
                return err // the restart failed: the runtime closes, counts hardware_reconnects, sets DOWN (READ_TIMEOUT or READ_ERROR) and reopens with backoff
            }
            times = reanchor() // link back to UP
            continue
        }
        n := len(r.Values) / len(d.channels)
        ts := times.Next(n) // anchor + (scans_since_anchor + i) / actualHz
        out.SharedTimes(ts, actualHz, d.cfg.RateHz) // starts this read's batch; the series below use its times (§7.5)
        for j, ch := range d.channels {
            vals, readings := make([]float64, n), make([]float64, n)
            var probs ranges
            for i := 0; i < n; i++ {
                v := r.Values[i*len(d.channels)+j]
                if r.ScanSkipped(i) { // every value in the scan is -9999.0
                    vals[i], readings[i] = math.NaN(), math.NaN()
                    probs.Add(orionv1.Problem_PROBLEM_SKIPPED_SCAN, i)
                    continue
                }
                readings[i] = v
                x, ok := ch.Calibration.Apply(v)
                switch {
                case !ok:
                    vals[i] = math.NaN()
                    probs.Add(orionv1.Problem_PROBLEM_NO_CALIBRATED_VALUE, i)
                    d.counters.Inc("invalid_values") // calibration panics included
                case ch.Range != nil && (x < ch.Range[0] || x > ch.Range[1]):
                    vals[i] = x
                    probs.Add(orionv1.Problem_PROBLEM_OUT_OF_RANGE, i)
                default:
                    vals[i] = x
                }
            }
            out.Series(component.Series{Device: d.device, Channel: ch.ID, Numbers: vals, VoltageReadings: readings, Problems: probs.List()})
        }
        if n > 0 {
            d.lastSent = ts[n-1] // the floor for the next anchor
        }
        if n < d.cfg.BatchSize {
            d.counters.Inc("short_reads")
            times = reanchor() // short read → new anchor, clamped and marked
        }
    }
}
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-003](10-decisions.md#adr-003-one-source-per-process), [ADR-010](10-decisions.md#adr-010-typed-columns), [ADR-012](10-decisions.md#adr-012-per-value-problems-enums-start-at-zero), [ADR-014](10-decisions.md#adr-014-time-fields-and-clocks), [ADR-017](10-decisions.md#adr-017-staleness-defaults), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-031](10-decisions.md#adr-031-daq-specifics)
- **Requirements:** [ORN-DAQ-01](appendix-c-requirements.md#daq-operator), [ORN-DAQ-02](appendix-c-requirements.md#daq-operator), [ORN-DAQ-03](appendix-c-requirements.md#daq-operator)
- **Related sections:** [§5.5.2](05-wire-contract.md#552-channelseries), [§5.5.3](05-wire-contract.md#553-problemrange), [§6.7](06-configuration.md#67-daq-source-orion-daq), [§7.11](07-source-runtime.md#711-catalog-builder)
- **Tracker issues:** [#157](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/157) DAQ Source; [#158](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/158) DAQ bench; [#163](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/163) DAQ scan plan; [#164](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/164) DAQ calibration; [#165](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/165) DAQ sample timing; [#166](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/166) DAQ quality and problems; [#167](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/167) DAQ read loop
- **Code (universe):** [`areas/apps/orion/cmd/orion/main.go`](/areas/apps/orion/cmd/orion/main.go) (role stub)
<!-- refs:end -->

### 8.2.1 Changes from the DAQ Source and Data Schema

History only: how v1 differs from the earlier DAQ Source and Data Schema. Everything needed to build the DAQ source is in §6.7, §8.2 and chapters 5 to 7.

| DAQ doc | v1 |
| --- | --- |
| `orion --config`, `check-config` | `orion daq <file>`, `--verify-config`, `--console` |
| `[[source]]`, `[output.console]` | `[source]` (keeping `type = "daq"`, checked against the role first, §6.2), `--console` |
| `Unit` enum | String units |
| `enum Quality { VALID = 1 … }` | Every enum starts at `_UNSPECIFIED = 0` |
| `repeated double values` | `numbers` column + `voltage_readings` |
| `read_at`, `sample_times` | `batch_built_unix`, `sample_times_unix` |
| `lost_scans`, `unbackfilled_scans` | `lost` + `SCANS`; `dropped_scans` |
| `name`, `rate_hz` | `display_name`, `nominal_rate_hz`; `source_type` and `connection` always set |
| `last_read_at`, `lag_ms`, `scans_per_s` | `last_activity_unix`, `lag_ms`, `rate` + `rate_unit` |
| `send_errors` | `output_errors`; transport failures counted in `server_reconnects` |
| `labjack_reconnects` | `hardware_reconnects` (shared name) |
| `RegisterReply` | `RegisterResponse` |
| Backfilled batches only to recording subscriptions, never live values | Backfilled batches go to the history, open screens (marked `backfill`) and Loggers; latest values change only for newer samples (§5.16) |
| Duplicates dropped by `(component_id, session_id, sequence)` | `(component_id, instance_id, sequence)` |
| `°C` (`DEG_C`) | `degC` |
| Session reused with no instance check | `instance_id` in `Register` |
| `9999.0` (shared copy) | `-9999.0` |
| Mock id `daq-mock` / `daq-bench` | `mock-daq` |

<!-- refs:start -->
**References**

- **Decisions:** [ADR-002](10-decisions.md#adr-002-one-binary-the-role-is-a-subcommand), [ADR-010](10-decisions.md#adr-010-typed-columns), [ADR-011](10-decisions.md#adr-011-string-units-from-one-list), [ADR-012](10-decisions.md#adr-012-per-value-problems-enums-start-at-zero), [ADR-013](10-decisions.md#adr-013-loss-counting-and-gaps), [ADR-014](10-decisions.md#adr-014-time-fields-and-clocks), [ADR-015](10-decisions.md#adr-015-one-health-core-and-state-rules), [ADR-016](10-decisions.md#adr-016-catalog-names), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-027](10-decisions.md#adr-027-mocks), [ADR-031](10-decisions.md#adr-031-daq-specifics)
- **Related sections:** [§6.7](06-configuration.md#67-daq-source-orion-daq)
- **Tracker issues:** [#157](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/157) DAQ Source; [#92](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/92) DAQ config; [#172](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/172) DAQ converter; [#171](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/171) DAQ health reporter
<!-- refs:end -->

## 8.3 RLCS source (`orion rlcs`)

**What it does:** reads the RLCS clientside over USB serial (115200 baud, `W…R` packets at about 10 Hz), using the CAN source's serial link and backoff, and publishes **telemetry only** [ADR-006, ADR-026].

**Delivery:** not acked, the same as Omnibus's RLCS source, which publishes each parsed packet over ZMQ with no acks, sequence numbers or re-sends [ADR-018]. Like every source it reconnects by itself, but after a reconnect it sends live data only. It counts the packets it read but couldn't send while disconnected (`dropped_packets`), and reports them in `lost` (`LOST_UNIT_PACKETS`) on its first batch after re-registering, so subscribers and recordings get an `OUTAGE` gap with the count (§5.5.4). The outage also shows as the component going `STALE` or `OFFLINE`.

**Channels** (device `rlcs-clientside`, one per key of the parsed packet, kebab-cased, including the values Omnibus derives: heater thermistor temperatures and heater resistances; thermistor voltages have unit `V`):

- the switch commands (`ov101-command`, …, `qd301-command`, `ignition-primary-command`, and the other command fields);
- the limit switches;
- the towerside main and actuator batteries;
- armed and has-contact;
- the ignition primary and secondary currents;
- the heater currents, thermistors (their voltages, in `V`, and the derived temperatures) and batteries;
- the heater resistances (derived);
- the heater kelvin voltages;
- the error code: `error-code`, a number channel (unit `counts`). It's a plain 16-bit number today, with no bit or name table. An error-set channel (ADR-036) is added once a table is agreed with the RLCS team (C-10).

**Channel table** (every channel the RLCS source publishes, in packet order, from Omnibus's RLCS parser, with the derived channels last). Enum channels carry the names below as their `enum_values`. Omnibus's parser divides several raw values by 1000 without saying what unit they're in. The table gives `V` and `A`, which hold if the raw values are in mV and mA; those units are *to confirm with the RLCS team* (marked † below).

| Channel | Type | Unit | From |
| --- | --- | --- | --- |
| `ov101-command`, `ov102-command`, `ov103-command`, `nv201-command`, `cdv401-command`, `qd301-command`, `ov302-command`, `pyro-valve-command` | enum (`CLOSED`, `OPEN`) | | One byte each |
| `tank-heating-1-command`, `tank-heating-2-command` | enum (`CLOSED`, `OPEN`) | | One byte each |
| `ignition-primary-command`, `ignition-secondary-command` | enum (`CLOSED`, `OPEN`) | | One byte each |
| `towerside-main-batt-voltage`, `towerside-actuator-batt-voltage` | number | `V` † | 16 bits, little-endian, ÷ 1000 |
| `error-code` | number | `counts` | 16 bits, little-endian, not scaled |
| `towerside-armed`, `towerside-has-contact` | enum (`FALSE`, `TRUE`) | | One byte each |
| `ignition-primary-current`, `ignition-secondary-current` | number | `A` † | 16 bits, little-endian, ÷ 1000 |
| `ov101-lims`, `ov102-lims`, `cdv401-lims`, `nv201-lims` | enum (`UNKNOWN`, `OPEN`, `CLOSED`, `ERROR`) | | One byte each |
| `heater-thermistor-voltage-1`, `heater-thermistor-voltage-2` | number | `V` | A 16-bit raw ADC count, converted as a 10-bit ADC with a 4.096 V reference: `raw / 1024 × 4.096` |
| `heater-current-1`, `heater-current-2` | number | `A` † | 16 bits, little-endian, ÷ 1000 |
| `heater-battery-1-voltage`, `heater-battery-2-voltage` | number | `V` † | 16 bits, little-endian, ÷ 1000 |
| `heater-kelvin-low-1-voltage`, `heater-kelvin-low-2-voltage`, `heater-kelvin-high-1-voltage`, `heater-kelvin-high-2-voltage` | number | `V` † | 16 bits, little-endian, ÷ 1000 |
| `heater-thermistor-temp-1`, `heater-thermistor-temp-2` | number | `degC` | Derived from the thermistor voltage (a 5 V divider with 5000 Ω, a 10 kΩ thermistor at 25 °C, beta 3950). When the voltage isn't strictly between 0 and 5 V: `NaN` with `NO_CALIBRATED_VALUE` (rule 4) |
| `heater-resistance-1`, `heater-resistance-2` | number | `ohm` (added to the unit list, §5.11) | Derived: (kelvin high − kelvin low) ÷ heater current. When the heater current is 0: `NaN` with `NO_CALIBRATED_VALUE` (rule 4) |

This meets ORN-RLCS-01.

**Rules:**

1. The RLCS source MUST NOT send anything. In particular, the Omnibus switch → CAN path (QD301 → ox injector valve, Ignition Primary → ignition) is not part of Orion [ADR-006]. Ground commands for QD301 and ignition are auto-sequencing, which is outside software's scope and ownership.
2. **Counters:** `packet_errors`, `bad_terminations`, `invalid_values` (rule 4), plus the shared ones (`dropped_packets` is its `dropped_<unit>`). `rate_unit = "packets/s"`. A bad packet is counted and skipped, as Omnibus prints and skips it.
3. **Catalog:** the RLCS catalog is static. Every channel in the table above is registered at start, in `Register`, and the source never sends a `CatalogUpdate`; the packet layout is fixed in code [ADR-016].
4. **No made-up values:** where a derived value can't be computed (a thermistor voltage not strictly between 0 and 5 V, or a heater current of 0), the RLCS source MUST publish `NaN` with a `NO_CALIBRATED_VALUE` problem, as the DAQ source does (§8.2 rule 3). That's a deliberate difference from Omnibus, which publishes `0.0` for both, a value an operator can't tell from a real one. These values count in `invalid_values`.
5. **One batch per packet,** as Omnibus publishes one message per packet (§7.5).
6. **Staleness:** every RLCS channel is in the unconfigured class (2000 ms); the catalog builder only applies it (§7.11) [ADR-017].
7. **Read timeout:** the RLCS source reads the serial port with the same read timeout as the CAN source (§8.1.2 rule 1b), so `Run` never blocks forever. A device that stops sending shows as its channels going `STALE`.

*Example (illustrative): the read-only RLCS read loop.*

**How it works:** Read one RLCS packet, turn every field into a channel, and publish it as one batch. A derived value that can't be computed is `NaN` with a problem, never `0.0`. Nothing is ever sent back: RLCS stays under the control key.

```go
func (d *Driver) Run(ctx context.Context, out component.Emitter) error {
    rd := bufio.NewReader(d.link)
    for {
        if err := readUntil(rd, 'W'); err != nil { // skip to a packet start
            return err
        }
        pkt := make([]byte, rlcs.PacketSize) // fixed size: 'W' + fields + 'R' (Omnibus rlcs.EXPECTED_SIZE); binary, so a field byte can be 'R'
        pkt[0] = 'W'
        if _, err := io.ReadFull(rd, pkt[1:]); err != nil {
            return err
        }
        if pkt[len(pkt)-1] != 'R' {
            d.counters.Inc("bad_terminations")
            continue
        }
        at := d.clock.Now()
        p, perr := rlcs.Parse(pkt) // the field table from Omnibus's rlcs.py
        if perr != nil {
            d.counters.Inc("packet_errors")
            continue
        }
        out.Activity(at)
        for _, f := range p.Fields { // every key, derived values included: "Heater Battery 1 Voltage" → heater-battery-1-voltage; "Error Code" → error-code (counts)
            if f.NoValue { // a derived value that can't be computed (rule 4): NaN with a problem, not Omnibus's 0.0
                d.counters.Inc("invalid_values")
                out.Series(component.Invalid("rlcs-clientside", kebab(f.Name), orionv1.Problem_PROBLEM_NO_CALIBRATED_VALUE, at))
                continue
            }
            out.Series(component.One("rlcs-clientside", kebab(f.Name), f.Value, at))
        }
        // The batch builder flushes here: one batch per packet (rule 5).
        // Read-only: nothing is ever written to RLCS or to CAN from here (ADR-006).
    }
}
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime), [ADR-036](10-decisions.md#adr-036-error-set-channels-and-error-history), [ADR-041](10-decisions.md#adr-041-pad-link-priority)
- **Requirements:** [ORN-RLCS-01](appendix-c-requirements.md#control-rlcs-operator), [ORN-SAFE-03](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-SAFE-06](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-SAFE-07](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder)
- **Related sections:** [§4.5](04-walkthrough.md#45-rlcs-data), [§5.5.4](05-wire-contract.md#554-gap), [§6.8](06-configuration.md#68-rlcs-source-orion-rlcs), [OQ-21](12-open-questions.md)
- **Tracker issues:** [#69](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/69) RLCS Integration; [#156](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/156) Mock RLCS clientside
- **Code (universe):** [`areas/apps/orion/cmd/orion/main.go`](/areas/apps/orion/cmd/orion/main.go) (role stub), [`areas/apps/omnibus/src/sources/rlcsv3/rlcs.py`](/areas/apps/omnibus/src/sources/rlcsv3/rlcs.py) (Omnibus reference), [`areas/apps/omnibus/src/sources/rlcsv3/main.py`](/areas/apps/omnibus/src/sources/rlcsv3/main.py) (Omnibus reference)
<!-- refs:end -->

## 8.4 Fake source (`orion fake`)

- **Output:** random numbers on one channel at `rate_hz`, with an optional `seed`. Registered as `FAKE`, with data marked `SIMULATED`; an ops server refuses it [ADR-027]. It's the prototype's hardware-free source, and it exercises the real delivery, health and lifecycle ([§7.3](07-source-runtime.md#73-writing-a-driver)).
- **Delivery:** not acked. Samples it makes while disconnected are counted and reported in `lost` (`LOST_UNIT_SAMPLES`) on its first batch after re-registering (§5.5.4).
- **Batches:** one batch per tick (§7.5).
- **Staleness:** its channel is in the fixed-rate class, `max(3 batch periods, 250 ms)` with a batch period of `1 / rate_hz`; the catalog builder only applies it (§7.11) [ADR-017].

<!-- refs:start -->
**References**

- **Decisions:** [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime), [ADR-027](10-decisions.md#adr-027-mocks)
- **Requirements:** [ORN-SW-08](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer)
- **Related sections:** [§6.9](06-configuration.md#69-fake-source-orion-fake)
- **Tracker issues:** [#60](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/60) API & Component Prototype
- **Code (universe):** [`areas/apps/orion/internal/fakesource/doc.go`](/areas/apps/orion/internal/fakesource/doc.go) (doc.go placeholder), [`areas/apps/orion/cmd/orion/main.go`](/areas/apps/orion/cmd/orion/main.go) (role stub)
<!-- refs:end -->

## 8.5 Replay (`orion replay`)

- **Input:** a Logger recording or a `.canlog`, named by `[replay] input = "file:<path>"` (§6.11). `orion replay` is the only replay: `file:` is never a source port, and every source check refuses it (§6.3) [ADR-019].
- **MUST NOT** re-send recorded commands, and MUST NOT transmit anything to any hardware (ORN-LOG-02, ORN-SAFE-01).
- **MUST** be refused by an ops server.

**Rules** [ADR-019]:

1. **Original times, as Omnibus:** replay MUST publish every sample with its recorded time, and keep the recorded component, device and channel IDs. Nothing is shifted to "now".
2. **Pacing:** replay paces on the recorded times, scaled by `speed` (§6.11), as Omnibus's replay does: each batch goes out when `(its recorded batch_built_unix − the first one's) / speed` has passed since replay started; for a `.canlog`, each frame's receive time.
3. **Long silences are skipped:** when the next recorded item is more than 5 s of recorded time after the previous one (proposed), replay sends it straight away instead of waiting the silence out. The times it publishes don't change. Omnibus's replay waits every silence out.
4. **Recorded gaps are re-sent as gaps:** replay puts each recorded gap in `TelemetryBatch.replayed_gaps` of the component's next batch (a batch with no series if needed), with its recorded reason, unit and count (absent when the amount was unknown). The server accepts `replayed_gaps` only from `REPLAY` components (§5.5.1), so a replayed recording shows the same holes as the original.
5. **One component per recorded component:** replay registers each component found in the recording as its own component, on its own connection (`Hello`, `Register`, streams), with the recorded catalog. That's the second exception to one source per process, after the Omnibus adapter [ADR-003]. Each gets a fresh `instance_id`, is registered as `REPLAY` (data `SIMULATED`), and none is acked: a replayed item lost to a disconnect isn't re-sent.
6. **Freshness by arrival:** the server judges a replayed channel's staleness the usual way, by when its samples arrive (§5.8), not by their age, so a replayed channel shows `LIVE` while it plays even though its times are old. Its staleness class is the one in the recorded catalog. The 10-minute history is trimmed by arrival time at the server and queried by sample time (§5.8), so replayed samples are kept at their original times. An app viewing a replay asks for history within the replay's time range, not "the last 10 minutes" by wall clock.
7. **Replaying a `.canlog`:** a `.canlog` holds frames, not channels, so the replay file MUST name the original CAN source's config file (§6.11). Replay decodes and names the frames with that file's `boards`, actuators and connection, by the CAN source's rules (§8.1.2), so channels get the same keys as the original. It publishes the frames, RX and TX as recorded, to the CAN log view as `RawCanFrame`s under that component; a TX record is shown, never transmitted. `REJECTED` records aren't frames and aren't published.

*Note (illustrative):* to read a `.canlog`, replay may reuse the CAN driver's file reader internally (its `canlog` framer, which yields each line's receive time, SID and data). That's a shared package, not a `file:` port on `orion can`.

<!-- refs:start -->
**References**

- **Decisions:** [ADR-003](10-decisions.md#adr-003-one-source-per-process), [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-027](10-decisions.md#adr-027-mocks)
- **Requirements:** [ORN-LOG-02](appendix-c-requirements.md#anyone-reviewing-a-test-event-history), [ORN-SAFE-01](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder)
- **Related sections:** [§6.3](06-configuration.md#63-port-grammar-sources), [§6.11](06-configuration.md#611-replay-orion-replay)
- **Tracker issues:** [#72](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/72) Replay Service; [#141](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/141) file: link replay
- **Code (universe):** [`areas/apps/orion/cmd/orion/main.go`](/areas/apps/orion/cmd/orion/main.go) (role stub)
<!-- refs:end -->

## 8.6 Omnibus adapter (`orion omnibus`)

**Purpose:** during migration, Omnibus keeps owning the hardware (the serial ports and the LabJack are exclusive) and runs **unchanged** (ORN-SW-07). The adapter mirrors everything Omnibus publishes into Orion, and enables every Omnibus feature through Orion's API. Apps, including the Launch App, then use one Orion contract before and after each cutover (LA-SW-02) [ADR-044].

```text
 Omnibus (unchanged): parsley EGSE-INJECTOR · parsley EGSE-UPPER · LJM source · rlcsv3 (MC) · LTT parsley (MC) · globallog
              │ ZMQ proxy: sources publish → 5075, sinks subscribe ← 5076 (UDP broadcast "omnibus" on 5077)
              ▼ SUB "" (every channel)                                  ▲ PUB CAN/Commands (command forwarding)
       orion omnibus  (EGSE PC, a source on the shared runtime)
              ▼ Components API: Hello, Register, PublishTelemetry (not acked), ReportHealth, CommandChannel
       Orion Server ──► Launch App backend · DAQms (Orion mode) · Loggers · event journal
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime), [ADR-044](10-decisions.md#adr-044-the-omnibus-adapter)
- **Requirements:** [ORN-SW-07](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [LA-SW-02](appendix-c-requirements.md#software-maintainers)
- **Related sections:** [§3.12](03-design-doc.md#312-migration-the-omnibus-adapter), [§6.14](06-configuration.md#614-omnibus-adapter-orion-omnibus)
- **Tracker issues:** [#61](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/61) Omnibus Adapter
- **Code (universe):** [`areas/apps/orion/cmd/orion/main.go`](/areas/apps/orion/cmd/orion/main.go) (role stub), [`areas/apps/omnibus/src/omnibus/server.py`](/areas/apps/omnibus/src/omnibus/server.py) (Omnibus reference), [`areas/apps/omnibus/src/omnibus/omnibus.py`](/areas/apps/omnibus/src/omnibus/omnibus.py) (Omnibus reference)
<!-- refs:end -->

### 8.6.1 Mapping

| Omnibus channel and payload | Orion component | Devices and channels |
| --- | --- | --- |
| `DAQ/ljm` (`message_format_version` 3: `data` = `"Name (unit)"` → values, `relative_timestamps`, `sample_rate`, `timestamp`) | `omnibus-daq-ljm` (`connection = OMNIBUS`) | Device `labjack-t7`; channel = `kebab(name)` with the unit taken from the last parenthesised group, mapped to the §5.11 unit list (`C` → `degC`; a unit not on the list is passed through unchanged, and the catalog marks that channel `unit_unlisted = true`, §5.7.1); `sample_times_unix` = `relative_timestamps`; `requested_rate_hz` = `sample_rate`; `batch_built_unix` = `timestamp`. Skipped scans aren't marked (rule 3c) |
| `CAN/Parsley` (version 2: `board_type_id`, `board_inst_id`, `msg_prio`, `msg_type`, `msg_metadata`, `data`, `parsley` = `<host>/<format>/<port>`) | One component per `parsley` instance, from `[[omnibus.can]]`, or `omnibus-can-<kebab(host)>` (`omnibus-can-<kebab(host)>-<kebab(port)>` when that host has more than one instance) | Names are translated to the RocketCAN names first (rule 3a), then device and channel names follow the native CAN naming rule ([§8.1.2](#812-reading)), so keys differ from native ones only in the component. Sample time = the message envelope time (Omnibus has no per-frame receive time). Each message gets the next number in a per-component message counter, which goes in `source_seqs` and confirms commands (§8.6.2 rule 5). `data.time` (seconds; Python Parsley scales the 16-bit ms counter by 1/1000) × 1000, rounded, goes to `board_ms` |
| `RLCS` (a dict of the packet's fields) | `omnibus-rlcs` | Device `rlcs-clientside`; the same channel names as the native RLCS source (§8.3) |
| `Parsley/Health` (`{id, healthy}`) | The matching CAN component's health | `Healthy` → `link_state UP`. `Dead` (no frame decoded in the last 1 s) → `DOWN`, reason `READ_TIMEOUT`, detail `no decoded frames for 1 s (Omnibus parsley)`. No message from that instance for 5 s → `DOWN`, reason `OMNIBUS_UNREACHABLE` (rule 4b) |
| Any other channel | `omnibus-other` | Device `kebab(channel)`, one text channel holding the JSON payload. Visible, so nothing is silently lost |

<!-- refs:start -->
**References**

- **Decisions:** [ADR-011](10-decisions.md#adr-011-string-units-from-one-list), [ADR-015](10-decisions.md#adr-015-one-health-core-and-state-rules), [ADR-016](10-decisions.md#adr-016-catalog-names)
- **Requirements:** [ORN-TEL-01](appendix-c-requirements.md#telemetry-operator)
- **Related sections:** [§6.14](06-configuration.md#614-omnibus-adapter-orion-omnibus)
- **Tracker issues:** [#61](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/61) Omnibus Adapter
- **Code (universe):** [`areas/apps/omnibus/src/sources/ljm/main.py`](/areas/apps/omnibus/src/sources/ljm/main.py) (Omnibus reference), [`areas/apps/omnibus/src/sources/ljm/calibration.py`](/areas/apps/omnibus/src/sources/ljm/calibration.py) (Omnibus reference), [`areas/apps/omnibus/src/sources/parsley/main.py`](/areas/apps/omnibus/src/sources/parsley/main.py) (Omnibus reference), [`areas/apps/omnibus/src/sources/rlcsv3/main.py`](/areas/apps/omnibus/src/sources/rlcsv3/main.py) (Omnibus reference), [`areas/apps/omnibus/src/sources/rlcsv3/rlcs.py`](/areas/apps/omnibus/src/sources/rlcsv3/rlcs.py) (Omnibus reference), [`areas/sw_libs/parsley/src/parsley/message_definitions.py`](/areas/sw_libs/parsley/src/parsley/message_definitions.py) (Omnibus reference), [`areas/sw_libs/parsley/src/parsley/message_types.py`](/areas/sw_libs/parsley/src/parsley/message_types.py) (Omnibus reference)
<!-- refs:end -->

### 8.6.2 Rules

1. **Data flows one way,** Omnibus → Orion. The adapter MUST NOT republish Orion data into Omnibus. There's no reverse bridge: after a part is cut over to a native source, Omnibus simply runs with only its native components.
2. **Registration:** the adapter registers each component as `source_type = OMNIBUS_ADAPTER`, `connection = OMNIBUS`, data `VALID`. Each component has its own connection (`Hello`, `Register`, streams), since a session is bound to the connection it registered on (§5.6).
3. **Catalog:** channels are discovered as messages arrive (`CatalogUpdate`), so no Omnibus config needs copying.
3a. **Names:** Omnibus publishes Python Parsley's names (`SENSOR_PT_CHANNEL_1`, `ACTUATOR_OX_INJECTOR_VALVE`, `ACT_STATE_ON`, lowercase field names such as `cmd_state`), which differ from the RocketCAN yaml names Parsley-go uses. The adapter translates them with one table, both ways (mirrored telemetry and `CAN/Commands`), so keys match native sources. A name missing from the table is mirrored as-is and counted in `unmapped_messages`.
3b. **Catalog on every registration:** like the CAN source (§8.1.2 rule 4b), each adapter component MUST send its complete current catalog in `Register` on every registration, including every channel discovered so far in this instance [ADR-016, ADR-044].
3c. **Mirrored as Omnibus publishes it:** Omnibus calibrates LJM's `-9999.0` dummy value like a real reading, so a skipped scan arrives as a large number marked valid. The adapter mirrors it unmarked, with no `SKIPPED_SCAN` problem. Its components have source type `OMNIBUS_ADAPTER` in the catalog, so apps can label their data; the native DAQ source marks skipped scans (§8.2 rule 2).
3d. **Units:** a native source's unit must be on the unit list (§5.11). The adapter is the one exception: an Omnibus unit that isn't on the list is passed through unchanged, and the catalog marks that channel `unit_unlisted = true`, so the difference is visible and checkable.
3e. **One batch per Omnibus message** (§7.5), as Omnibus publishes one message per read or packet.
3f. **Staleness:** each adapter component's channels take the class the native source would give them: DAQ channels the fixed-rate class (`max(3 batch periods, 250 ms)`, with a batch period of one `DAQ/ljm` message's scans ÷ `sample_rate`), CAN channels as §8.1.2 rule 5 with the 2000 ms default, RLCS channels as §8.3 rule 6, and `omnibus-other` channels the unconfigured class (2000 ms). The catalog builder only applies it (§7.11) [ADR-017].
4. **Delivery: no backfill at all.** None of the adapter's components is acked (`acked_delivery = false`), whatever its kind (DAQ, CAN or RLCS). After a reconnect the adapter sends live data only. It counts what it received from Omnibus but couldn't send while disconnected (DAQ: scans; CAN: frames; RLCS: packets), and reports it in `lost` on each component's first batch after re-registering, which the server turns into an `OUTAGE` gap with the count (§5.5.4). `backfill_window_s` in its file is an error (§6.4). Omnibus → adapter (ZMQ) can drop silently too, so health `detail` says "upstream loss not measurable".
4b. **Omnibus gone:** when an adapter component has received no message on any channel it mirrors for 5 s ([§5.18](05-wire-contract.md#518-fixed-values)), the adapter MUST set its `link_state` to `DOWN` with reason `OMNIBUS_UNREACHABLE`. That's the same 5 s after which Omnibus's own receivers treat the bus as offline and reconnect, so the adapter and Omnibus agree. A CAN component's `Parsley/Health` messages count as messages, so a quiet bus isn't `OMNIBUS_UNREACHABLE`: Omnibus's parsley still reports it, as `Dead` (`DOWN`, `READ_TIMEOUT`, §8.6.1). `omnibus-other` goes `DOWN` when the adapter has received nothing from Omnibus on any channel for 5 s. A component goes back to `UP` on its next message.
4a. **No raw frames:** Omnibus publishes only decoded messages (frames that fail to decode are only printed in the parsley terminal, and written commands aren't echoed), so the adapter MUST NOT publish raw CAN frames or invent them. The CAN log view shows "raw frames not available (Omnibus adapter)" for adapter components, and the parsley terminal stays the raw view until each link moves to a native source.
5. **Commands, with every Omnibus feature enabled:** for every adapter component, the server offers the same command routes and operations as the native source would (actuators and named operations), with `via = omnibus-can-…`.
    - **What the adapter does:** it publishes to Omnibus `CAN/Commands` with the payload Omnibus expects (`{"parsley": <instance>, "data": {"time": …, "can_msg": {…}}}`) for the route's instance.
    - **Operation definitions** arrive at registration, and the adapter checks them against RocketCAN exactly as the CAN source does (§8.1.2 rule 12).
    - **Before publishing,** the adapter builds the complete `can_msg` with every field Python Parsley expects (`msg_prio`, `msg_type`, `board_type_id`, `board_inst_id`, `msg_metadata`, `time` and each data field, under Python Parsley's names, rule 3a) and checks it encodes. If it doesn't, the command ends `FAILED` (`ENCODE_FAILED`) and nothing is published: Omnibus's parsley encodes every `CAN/Commands` message before checking its instance, and an error stops every parsley process.
    - **The frame is returned:** the adapter returns the encoded frame in `DispatchResult.written`, and the server journals it with the station (§5.10). The adapter has no `.canlog`, so that journal entry is Orion's record of the frame (ORN-AV-02).
    - **`DISPATCHED`** means "published to Omnibus", since Omnibus gives no write acknowledgement.
    - **`CONFIRMED`** comes from status with the normal rule (§5.10). The adapter numbers every `CAN/Parsley` message it receives, per component, and puts that number in `source_seqs` (§8.6.1). Its `Write` returns the current number as `seq_at_write`, and the shared executor sets `settle_after_seq` from the same counter, as it does with the CAN source's `frame_seq`. So only a status message that arrives after the publish can confirm.
    - **The requirements still apply:** in ops, RLCS-owned actuators (`FAILED`, `RLCS_OWNED`) and raw sends (`FAILED`, `RAW_SEND_IN_OPS`) are refused [ADR-006, ADR-042].
    - **Per target,** a device is commanded through the adapter **or** a native source, never both: a device listed in `native_command_devices` ([§6.14](06-configuration.md#614-omnibus-adapter-orion-omnibus)) gets no adapter route.
    - **No read-only mode:** per-target ownership (`native_command_devices`) is the only control over what the adapter commands. There's no switch that turns its commands off.
6. **Echo prevention:** the adapter ignores `CAN/Commands` messages it didn't publish, and anything carrying Omnibus's WebSocket-origin suffix. It never feeds its own commands back as telemetry.
7. **Omnibus's own features stay in Omnibus:** its dashboard, DAQms (Omnibus mode), globallog and the RLCS commander keep working unchanged. The RLCS switch → CAN path stays an Omnibus-native feature for as long as Omnibus runs it. Orion doesn't carry it.


*Example (illustrative): the adapter loop and command forwarding.*

**How it works:** The adapter subscribes to every Omnibus channel and maps each kind (DAQ, CAN, RLCS, health) to Orion components with native device and channel names, one batch per message. It numbers each component's `CAN/Parsley` messages, so status can confirm commands. It ignores command echoes, and notes when each component last heard from Omnibus, so a component silent for 5 s goes `DOWN`. Commands from Orion are published to Omnibus in its own format, addressed to the right instance, and `Write` returns the message number reached so far and the encoded frame.

```go
func (a *Adapter) Run(ctx context.Context, out component.Emitter) error {
    sub := zmq.NewSub(ctx)
    sub.Dial(fmt.Sprintf("tcp://%s:%d", a.cfg.Host, a.cfg.SubPort)) // Omnibus SINK_PORT 5076
    sub.SetOption(zmq.OptionSubscribe, "")                         // every channel
    for {
        m, err := sub.Recv() // [channel, msgpack(timestamp), msgpack(payload)]
        if err != nil {
            return err
        }
        channel, at, payload := string(m.Frames[0]), unpackFloat(m.Frames[1]), unpack(m.Frames[2])
        a.heard(channel, payload, a.clock.Now()) // a 1 s ticker sets DOWN (OMNIBUS_UNREACHABLE) after 5 s with nothing heard (rule 4b)
        switch {
        case channel == "DAQ/ljm":
            a.daq(out, at, payload) // v3: "Name (unit)" → kebab(name), unit; relative_timestamps → shared times
        case channel == "CAN/Parsley":
            a.can(out, at, payload) // component from payload["parsley"]; a.msgSeq[component]++ → source_seqs; names translated (rule 3a), then the native naming rule
        case channel == "RLCS":
            a.rlcs(out, at, payload) // same channels as the native RLCS source
        case channel == "Parsley/Health":
            a.health(payload) // Healthy → UP; Dead (nothing decoded for 1 s) → DOWN, READ_TIMEOUT, on the matching component
        case strings.HasPrefix(channel, "CAN/Commands"), strings.HasSuffix(channel, omnibus.WSOriginatedSuffix):
            // never mirror commands or WebSocket echoes
        default:
            a.other(out, channel, at, payload) // visible as text, so nothing is silently lost
        }
    }
}

// Command forwarding: Orion validated, armed and journalled it; publish to Omnibus.
func (a *Adapter) Write(ctx context.Context, c *orionv1.GenericCommand) (component.WriteEvidence, error) {
    msg, err := a.bind(c) // same binder rules as the CAN source (definitions from registration, actuators); msg_prio = c.Prio
    if err != nil {
        return component.WriteEvidence{}, component.Refused(orionv1.CommandReason_COMMAND_REASON_ENCODE_FAILED, err)
    }
    canMsg, frame, err := omnibusCanMsg(msg) // every field, under Python Parsley's names (rule 3a), checked to encode; frame = the encoded SID and data
    if err != nil {
        return component.WriteEvidence{}, component.Refused(orionv1.CommandReason_COMMAND_REASON_ENCODE_FAILED, err) // a bad message would stop every Omnibus parsley
    }
    comp := componentOf(ctx)
    inst := a.instanceFor(comp) // e.g. "EGSE-UPPER/usb//dev/ttyACM0"
    payload := map[string]any{"parsley": inst, "data": map[string]any{"time": unix(a.clock.Now()), "can_msg": canMsg}}
    a.pub.Send(zmq.NewMsgFrom([]byte("CAN/Commands"), pack(unix(a.clock.Now())), pack(payload))) // SOURCE_PORT 5075
    seq := a.msgSeq[comp].Load() // CAN/Parsley messages numbered so far for this component
    return component.WriteEvidence{SeqAtWrite: seq, Written: []*orionv1.RawCanBytes{frame}}, nil // DISPATCHED = published; CONFIRMED needs a status message numbered after seq
}
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-020](10-decisions.md#adr-020-commands), [ADR-021](10-decisions.md#adr-021-ltt-is-two-way-command-routes-the-operator-picks), [ADR-038](10-decisions.md#adr-038-transmitted-frames-are-logged), [ADR-042](10-decisions.md#adr-042-raw-and-scripted-sends-are-test-only), [ADR-044](10-decisions.md#adr-044-the-omnibus-adapter), [ADR-047](10-decisions.md#adr-047-the-app-sets-the-can-priority-the-can-source-sends-it-as-given)
- **Requirements:** [ORN-SAFE-06](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-SW-07](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [LA-AV-03](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers-bench-mode), [LA-TEL-06](appendix-c-requirements.md#telemetry-operator-1)
- **Related sections:** [§5.10](05-wire-contract.md#510-commands-arming-and-raw-can), [§8.1.3](#813-writing), [§9.2a](09-clients.md#92a-the-can-log-view-and-the-log-view), [OQ-29](12-open-questions.md)
- **Tracker issues:** [#61](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/61) Omnibus Adapter; [#64](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/64) Adapted Module Testing
- **Code (universe):** [`areas/apps/omnibus/src/sources/parsley/main.py`](/areas/apps/omnibus/src/sources/parsley/main.py) (Omnibus reference), [`areas/apps/omnibus/src/omnibus/omnibus.py`](/areas/apps/omnibus/src/omnibus/omnibus.py) (Omnibus reference), [`areas/apps/omnibus/src/dashboard/dashboard.py`](/areas/apps/omnibus/src/dashboard/dashboard.py) (Omnibus reference), [`areas/apps/omnibus/src/dashboard/items/can_sender.py`](/areas/apps/omnibus/src/dashboard/items/can_sender.py) (Omnibus reference), [`areas/apps/omnibus/src/sources/rlcsv3/commander.py`](/areas/apps/omnibus/src/sources/rlcsv3/commander.py) (Omnibus reference), [`areas/apps/omnibus/src/bridge/relay.py`](/areas/apps/omnibus/src/bridge/relay.py) (Omnibus reference), [`areas/sw_libs/parsley/src/parsley/parse_to_object.py`](/areas/sw_libs/parsley/src/parsley/parse_to_object.py) (Omnibus reference)
<!-- refs:end -->

### 8.6.3 Migration stages

| Stage | Omnibus | Orion |
| --- | --- | --- |
| 0. Mirror | Owns all hardware; unchanged | Adapter mirrors everything; Launch App, Loggers and the event journal work on Orion |
| 1. Per part | Gives up one part (for example the LabJack) when its stage is approved; runs on without it | The native source for that part replaces its adapter component. Keys change only in their component part (`omnibus-daq-ljm/labjack-t7/opt-301-ox-tank` → `daq-main/labjack-t7/opt-301-ox-tank`): the native DAQ file uses the adapter's channel IDs (§8.2 rule 12), and CAN and RLCS names follow the same rules on both sides (§8.6.1) |
| 2. Done | Retired | Native sources only; the adapter is removed |

**Counters:** `upstream_messages`, `unmapped_messages`, `decode_errors`, `commands_forwarded`, plus the shared ones. `rate_unit = "messages/s"`.

<!-- refs:start -->
**References**

- **Decisions:** [ADR-044](10-decisions.md#adr-044-the-omnibus-adapter)
- **Requirements:** [ORN-SW-07](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [LA-SW-02](appendix-c-requirements.md#software-maintainers)
- **Tracker issues:** [#63](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/63) Migration Tools and Fallback; [#89](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/89) Migration Rehearsal; [#74](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/74) Rollout and Handoff
<!-- refs:end -->


## 8.7 Mock sources (`mock:` ports)

A mock is the real source (`orion can`, `orion daq` or `orion rlcs`) on a `mock:<scenario>` port: only the hardware is replaced, so it frames, calibrates, names, batches and assigns staleness classes exactly as that source's section says. Its data is `SIMULATED`, and an ops server refuses it [ADR-027].

**Rules:**

1. **Signal units:** a mock signal is written in the channel's own unit (for example `psi` for a pressure channel). A DAQ mock turns each value back into a voltage reading through the channel's calibration, and then runs the real calibration on it, so the published value and voltage reading are what real hardware would give for that pressure.
2. **Precedence:** the scenario (§6.12) defines the signals for every channel it names. A channel's own `mock_signal` overrides the scenario's signal for that channel. A channel with neither holds 0 in its unit, with no noise (§6.2).
3. **Faults** use the shared fault vocabulary (§6.12, §7.16).

<!-- refs:start -->
**References**

- **Decisions:** [ADR-027](10-decisions.md#adr-027-mocks)
- **Requirements:** [ORN-SW-08](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer)
- **Related sections:** [§6.12](06-configuration.md#612-mock-scenarios-any-mock-source), [§7.16](07-source-runtime.md#716-mocks-and-faults)
<!-- refs:end -->
