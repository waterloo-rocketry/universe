# Appendix B. Message reference

> [!WARNING]
> **Draft.** This appendix is part of the draft Orion v1 specification. It has not been reviewed or approved, and anything in it may change.

Status: **Draft** (generated from the draft `.proto` files, which are kept with the specification's sources until they move to `areas/apis/orion`; do not edit by hand, regenerate).

Every service call, message, field and enum of the v1 wire contract. Meanings and rules are in [chapter 5](05-wire-contract.md); this appendix is the complete field-level reference.

**Labels:** `repeated` = a list; `optional` = presence is tracked (absent is different from zero); *oneof x* = exactly one field of group x is set.

## Contents

- **common.proto**: [Value](#value), [Range](#range), [HelloRequest](#hellorequest), [ClockInfo](#clockinfo), [HelloResponse](#helloresponse), [SessionRefusal](#sessionrefusal), [SourceBinding](#sourcebinding), [Mode](#mode), [Role](#role), [SourceType](#sourcetype), [Connection](#connection), [ValueType](#valuetype), [Quality](#quality), [LostUnit](#lostunit), [ClockSyncState](#clocksyncstate), [SessionReason](#sessionreason)
- **catalog.proto**: [ComponentInfo](#componentinfo), [DeviceInfo](#deviceinfo), [ChannelInfo](#channelinfo), [ParamInfo](#paraminfo), [CommandInfo](#commandinfo), [CatalogUpdate](#catalogupdate), [DeviceChannels](#devicechannels), [SafetyClass](#safetyclass)
- **telemetry.proto**: [ProblemRange](#problemrange), [SampleTimes](#sampletimes), [NumberColumn](#numbercolumn), [TextColumn](#textcolumn), [EnumColumn](#enumcolumn), [FlagColumn](#flagcolumn), [ChannelSeries](#channelseries), [TelemetryBatch](#telemetrybatch), [Gap](#gap), [RawCanFrame](#rawcanframe), [SnapshotEntry](#snapshotentry), [BoardError](#boarderror), [ChannelHistory](#channelhistory), [HistoryGap](#historygap), [ChannelStatus](#channelstatus), [Problem](#problem), [GapReason](#gapreason), [FrameDirection](#framedirection), [ChannelState](#channelstate)
- **status.proto**: [HealthReport](#healthreport), [ComponentStatus](#componentstatus), [LoggerStatus](#loggerstatus), [NodeStatus](#nodestatus), [NodeProcess](#nodeprocess), [ServerStatus](#serverstatus), [LinkState](#linkstate), [StatusReason](#statusreason), [ComponentState](#componentstate)
- **command.proto**: [CommandRequest](#commandrequest), [CommandReceipt](#commandreceipt), [CommandRefusal](#commandrefusal), [Dispatch](#dispatch), [GenericCommand](#genericcommand), [DispatchResult](#dispatchresult), [SettleUpdate](#settleupdate), [Cancel](#cancel), [ArmState](#armstate), [RawCanSend](#rawcansend), [RawCanMessage](#rawcanmessage), [RawCanBytes](#rawcanbytes), [RawCanStep](#rawcanstep), [RawCanSequence](#rawcansequence), [RawCanMessageSpec](#rawcanmessagespec), [ParamSpec](#paramspec), [OperationDefinition](#operationdefinition), [CommandState](#commandstate), [CommandReason](#commandreason), [WriteOutcome](#writeoutcome)
- **services.proto**: [SessionService](#sessionservice), [ComponentService](#componentservice), [DiscoveryService](#discoveryservice), [TelemetryService](#telemetryservice), [RecordingService](#recordingservice), [CommandService](#commandservice), [ArmingService](#armingservice), [EventService](#eventservice), [LogService](#logservice), [RegisterRequest](#registerrequest), [RegisterResponse](#registerresponse), [DeliveryPoint](#deliverypoint), [PublishTelemetryRequest](#publishtelemetryrequest), [PublishTelemetryResponse](#publishtelemetryresponse), [Ack](#ack), [PublishRawCanRequest](#publishrawcanrequest), [PublishRawCanResponse](#publishrawcanresponse), [ReportHealthRequest](#reporthealthrequest), [ReportHealthResponse](#reporthealthresponse), [Heartbeat](#heartbeat), [Query](#query), [QueryReply](#queryreply), [CommandChannelRequest](#commandchannelrequest), [CommandChannelResponse](#commandchannelresponse), [GetServerInfoRequest](#getserverinforequest), [GetServerInfoResponse](#getserverinforesponse), [ListComponentsRequest](#listcomponentsrequest), [ListComponentsResponse](#listcomponentsresponse), [ListChannelsRequest](#listchannelsrequest), [ChannelEntry](#channelentry), [ListChannelsResponse](#listchannelsresponse), [ListCommandsRequest](#listcommandsrequest), [CommandEntry](#commandentry), [ListCommandsResponse](#listcommandsresponse), [WatchCatalogRequest](#watchcatalogrequest), [WatchCatalogResponse](#watchcatalogresponse), [WatchComponentStatusRequest](#watchcomponentstatusrequest), [WatchComponentStatusResponse](#watchcomponentstatusresponse), [GetSnapshotRequest](#getsnapshotrequest), [GetSnapshotResponse](#getsnapshotresponse), [SubscribeTelemetryRequest](#subscribetelemetryrequest), [SubscribeTelemetryResponse](#subscribetelemetryresponse), [WatchChannelStatusRequest](#watchchannelstatusrequest), [WatchChannelStatusResponse](#watchchannelstatusresponse), [SubscribeRawCanRequest](#subscriberawcanrequest), [SubscribeRawCanResponse](#subscriberawcanresponse), [GetHistoryRequest](#gethistoryrequest), [GetHistoryResponse](#gethistoryresponse), [ListErrorsRequest](#listerrorsrequest), [ListErrorsResponse](#listerrorsresponse), [WatchErrorsRequest](#watcherrorsrequest), [WatchErrorsResponse](#watcherrorsresponse), [RecordingPosition](#recordingposition), [SubscribeRecordingRequest](#subscriberecordingrequest), [CommandEvent](#commandevent), [CommandRefused](#commandrefused), [ArmEvent](#armevent), [SubscribeRecordingResponse](#subscriberecordingresponse), [ReportLoggerStatusRequest](#reportloggerstatusrequest), [ReportLoggerStatusResponse](#reportloggerstatusresponse), [SubmitCommandRequest](#submitcommandrequest), [SubmitCommandResponse](#submitcommandresponse), [WatchCommandRequest](#watchcommandrequest), [WatchCommandResponse](#watchcommandresponse), [ListRawCanMessagesRequest](#listrawcanmessagesrequest), [ListRawCanMessagesResponse](#listrawcanmessagesresponse), [SendRawCanRequest](#sendrawcanrequest), [SendRawCanResponse](#sendrawcanresponse), [SendRawCanSequenceRequest](#sendrawcansequencerequest), [SendRawCanSequenceResponse](#sendrawcansequenceresponse), [ArmRequest](#armrequest), [ArmResponse](#armresponse), [ArmHeartbeatRequest](#armheartbeatrequest), [ArmHeartbeatResponse](#armheartbeatresponse), [DisarmRequest](#disarmrequest), [DisarmResponse](#disarmresponse), [ForceDisarmRequest](#forcedisarmrequest), [ForceDisarmResponse](#forcedisarmresponse), [WatchArmStateRequest](#watcharmstaterequest), [WatchArmStateResponse](#watcharmstateresponse), [Event](#event), [ZeroOffset](#zerooffset), [WatchEventsRequest](#watcheventsrequest), [EventKindFilter](#eventkindfilter), [StringFilter](#stringfilter), [WatchEventsResponse](#watcheventsresponse), [PostEventRequest](#posteventrequest), [PostEventResponse](#posteventresponse), [SetZeroOffsetRequest](#setzerooffsetrequest), [SetZeroOffsetResponse](#setzerooffsetresponse), [ListZeroOffsetsRequest](#listzerooffsetsrequest), [ListZeroOffsetsResponse](#listzerooffsetsresponse), [LogRecord](#logrecord), [ShipLogsRequest](#shiplogsrequest), [ShipLogsResponse](#shiplogsresponse), [LogFilter](#logfilter), [QueryLogsRequest](#querylogsrequest), [QueryLogsResponse](#querylogsresponse), [WatchLogsRequest](#watchlogsrequest), [WatchLogsResponse](#watchlogsresponse), [QueryKind](#querykind), [ArmAction](#armaction), [EventKind](#eventkind), [LogLevel](#loglevel)

## common.proto

### Value

One value. Used for command parameters, snapshots and catalog defaults. Bulk telemetry uses typed columns instead (telemetry.proto).

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `number` | *oneof kind* `double` | A number. |
| 2 | `text` | *oneof kind* `string` | A text value. |
| 3 | `enum_value` | *oneof kind* `string` | A name from the catalog's enum_values. |
| 4 | `flag` | *oneof kind* `bool` | A boolean. |

### Range

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `min` | `double` | Lower bound. |
| 2 | `max` | `double` | Upper bound. |

### HelloRequest

First call on every connection, from every role (sources, apps, Loggers). Refused with FAILED_PRECONDITION and a SessionRefusal detail.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `api_version` | `uint32` | Major version of this contract (1 for v1) |
| 2 | `build` | `string` | E.g. "orion 1.0.0 (abc1234)". |
| 3 | `role` | [`Role`](#role) | What the client is. |
| 4 | `instance_id` | `string` | Random per process start. |
| 5 | `name` | `string` | Component_id, logger_id or app name. |
| 6 | `mode` | [`Mode`](#mode) | Checked for sources only; apps and Loggers learn the server's mode from the reply. |
| 7 | `host` | `string` | The computer this process runs on. |
| 8 | `clock` | [`ClockInfo`](#clockinfo) | The client's clock state. |

### ClockInfo

A device's clock state, for lining up recordings across devices (review only; never used for safety logic). Reported in Hello and refreshed about every minute.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `sync_state` | [`ClockSyncState`](#clocksyncstate) | Whether the clock is NTP-synced. |
| 2 | `offset_ms` | optional `double` | Measured against the EGSE PC (SNTP); absent: unknown. |
| 3 | `source` | `string` | E.g. "sntp:egse.local". |
| 4 | `measured_unix` | `double` | When the clock offset was measured. |

### HelloResponse

Response of `SessionService.Hello`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `api_version` | `uint32` | The server's contract version. |
| 2 | `build` | `string` | The server's build. |
| 3 | `server_id` | `string` | The server's ID, e.g. `egse-main`. |
| 4 | `mode` | [`Mode`](#mode) | The server's mode. |
| 5 | `boot_id` | `string` | Changes every server start. |

### SessionRefusal

Error detail on every Hello, Register and source-stream refusal.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `reason` | [`SessionReason`](#sessionreason) | Why, as a typed code. |
| 2 | `detail` | `string` | Optional, for people. |

### SourceBinding

Set on the first message of every source stream (PublishTelemetry, PublishRawCan, ReportHealth, CommandChannel); ties the stream to a Register.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `component_id` | `string` | The registered component. |
| 2 | `instance_id` | `string` | The registering process instance. |
| 3 | `session_id` | `string` | From RegisterResponse. |

### Mode

Run mode. UNSPECIFIED is treated as OPS (the stricter mode).

| Value | Number | Meaning |
| --- | --- | --- |
| `MODE_UNSPECIFIED` | 0 | Not set; treated as `OPS` (the stricter mode). |
| `MODE_OPS` | 1 | Operations: mocks, replay and raw/scripted sends are refused; RLCS-owned actuators are refused. |
| `MODE_TEST` | 2 | Testing: mocks, replay and raw/scripted sends are allowed (local mode on the bench). |

### Role

What a process is. Matches the CLI subcommand `orion <role>`.

| Value | Number | Meaning |
| --- | --- | --- |
| `ROLE_UNSPECIFIED` | 0 | Not set; invalid. |
| `ROLE_SERVER` | 1 | The Orion Server (`orion server`). |
| `ROLE_DAQ` | 2 | The DAQ source (`orion daq`). |
| `ROLE_CAN` | 3 | A CAN source (`orion can`). |
| `ROLE_RLCS` | 4 | The read-only RLCS source (`orion rlcs`). |
| `ROLE_FAKE` | 5 | The fake source (`orion fake`). |
| `ROLE_LOGGER` | 6 | A Logger (`orion logger`). |
| `ROLE_REPLAY` | 7 | The replay tool (`orion replay`). |
| `ROLE_APP` | 8 | Launch App backend, DAQms, other clients. |
| `ROLE_OMNIBUS_ADAPTER` | 9 | CLI role `orion omnibus` |

### SourceType

Where a source's data really comes from. Set by code from the port scheme, never by config text. UNSPECIFIED is refused in ops.

| Value | Number | Meaning |
| --- | --- | --- |
| `SOURCE_TYPE_UNSPECIFIED` | 0 | Not set; refused in ops. |
| `SOURCE_TYPE_CAN` | 1 | Real CAN hardware. |
| `SOURCE_TYPE_DAQ` | 2 | A real LabJack. |
| `SOURCE_TYPE_RLCS` | 3 | The real RLCS clientside. |
| `SOURCE_TYPE_FAKE` | 4 | Random numbers for development; data is SIMULATED; refused in ops. |
| `SOURCE_TYPE_MOCK` | 5 | Mock:<scenario> ports; data is SIMULATED; refused in ops. |
| `SOURCE_TYPE_REPLAY` | 6 | The replay role (orion replay, its file: input); data is SIMULATED; refused in ops. |
| `SOURCE_TYPE_OMNIBUS_ADAPTER` | 7 | Data mirrored from Omnibus by `orion omnibus` (migration). |

### Connection

What kind of link a source talks over. Shown on the connection bar and used by send rules. UNSPECIFIED is treated as read-only.

| Value | Number | Meaning |
| --- | --- | --- |
| `CONNECTION_UNSPECIFIED` | 0 | Not set; treated as read-only. |
| `CONNECTION_UMBILICAL` | 1 | Pad support board on the rocket's CAN bus. |
| `CONNECTION_LIVE_TELEMETRY` | 2 | LTT ground station (radio + USB debug board); two-way. |
| `CONNECTION_USB_DEBUG` | 3 | A USB debug board on a desk or laptop; two-way, same rules as every route. |
| `CONNECTION_LABJACK` | 4 | A LabJack T7. |
| `CONNECTION_RLCS_CLIENTSIDE` | 5 | The RLCS clientside box (read-only). |
| `CONNECTION_NONE` | 6 | Fake, replay. |
| `CONNECTION_OMNIBUS` | 7 | The Omnibus adapter (migration) |

### ValueType

Value type of a channel or parameter. UNSPECIFIED is invalid.

| Value | Number | Meaning |
| --- | --- | --- |
| `VALUE_TYPE_UNSPECIFIED` | 0 | Not set; invalid. |
| `VALUE_TYPE_NUMBER` | 1 | A number (double); sent in `numbers` columns. |
| `VALUE_TYPE_TEXT` | 2 | Text; sent in `texts` columns. |
| `VALUE_TYPE_ENUM` | 3 | A name from `enum_values`; sent in `enums` columns. |
| `VALUE_TYPE_FLAG` | 4 | A boolean; sent in `flags` columns. |

### Quality

How far to trust a whole series. Per-value failures are `problems`, not quality. UNSPECIFIED is treated as invalid.

| Value | Number | Meaning |
| --- | --- | --- |
| `QUALITY_UNSPECIFIED` | 0 | Not set; treated as invalid. |
| `QUALITY_VALID` | 1 | Trustworthy as far as the source knows (per-value failures are problems). |
| `QUALITY_SIMULATED` | 2 | Fake, mock or replay: must never look like live data. |

### LostUnit

Unit of a loss count. Each source declares one in Register. UNSPECIFIED is allowed only where the count is absent (amount unknown).

| Value | Number | Meaning |
| --- | --- | --- |
| `LOST_UNIT_UNSPECIFIED` | 0 | Not set; allowed only where the count is absent (amount unknown) |
| `LOST_UNIT_FRAMES` | 1 | CAN frames. |
| `LOST_UNIT_SCANS` | 2 | DAQ scans (one sample on every channel) |
| `LOST_UNIT_SAMPLES` | 3 | Individual samples. |
| `LOST_UNIT_BATCHES` | 4 | Whole batches. |
| `LOST_UNIT_PACKETS` | 5 | RLCS packets. |

### ClockSyncState

UNSPECIFIED is treated as UNKNOWN.

| Value | Number | Meaning |
| --- | --- | --- |
| `CLOCK_SYNC_STATE_UNSPECIFIED` | 0 | Not set; treated as `UNKNOWN`. |
| `CLOCK_SYNC_STATE_SYNCED` | 1 | The device's clock is synchronised to the EGSE PC. |
| `CLOCK_SYNC_STATE_UNSYNCED` | 2 | The device's clock isn't synchronised; alignment can't be trusted. |
| `CLOCK_SYNC_STATE_UNKNOWN` | 3 | The sync state couldn't be read. |

### SessionReason

Why the server refused Hello, Register or a source stream. Sent as a SessionRefusal error detail. A source exits with the config-error code (78) on VERSION_MISMATCH, MODE_MISMATCH and SIMULATED_IN_OPS, and retries with the server-reconnect backoff on every other reason.

| Value | Number | Meaning |
| --- | --- | --- |
| `SESSION_REASON_UNSPECIFIED` | 0 | Not set; the source treats it as retryable. |
| `SESSION_REASON_VERSION_MISMATCH` | 1 | Hello: api_version differs from the server's. |
| `SESSION_REASON_MODE_MISMATCH` | 2 | Hello or Register from a source: mode differs from the server's (UNSPECIFIED reads as ops) |
| `SESSION_REASON_SIMULATED_IN_OPS` | 3 | Register in ops: source_type is FAKE, MOCK, REPLAY or UNSPECIFIED. |
| `SESSION_REASON_DUPLICATE_COMPONENT` | 4 | Register: this component ID is already registered and connected (any instance_id) |
| `SESSION_REASON_ACKED_NOT_ALLOWED` | 5 | Register: acked_delivery set by a source that isn't the native DAQ or CAN source. |
| `SESSION_REASON_UNLISTED_UNIT` | 6 | Register: a native source's channel unit isn't on the unit list. |
| `SESSION_REASON_OPERATIONS_MISMATCH` | 7 | The operations sent in RegisterResponse don't match the source's RocketCAN definitions (found by the source) |
| `SESSION_REASON_UNBOUND_STREAM` | 8 | A source stream whose first message has no SourceBinding, or names an unknown session. |
| `SESSION_REASON_INVALID_ID` | 9 | Register: an ID breaks the ID grammar. |
| `SESSION_REASON_MISSING_FIELD` | 10 | Register: a required field or enum is missing or UNSPECIFIED (e.g. a channel's type, lost_unit) |
| `SESSION_REASON_DUPLICATE_OPERATION` | 11 | Register: the component offers the same (device, operation) twice. |
| `SESSION_REASON_SEQUENCE_HOLE` | 12 | A publish stream closed because a message arrived after a hole in its sequence. |

## catalog.proto

### ComponentInfo

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `component_id` | `string` | E.g. "can-injector"; unique on the server. |
| 2 | `source_type` | [`SourceType`](#sourcetype) | Where the data really comes from; set by code from the port scheme. |
| 3 | `connection` | [`Connection`](#connection) | What kind of link the component talks over. |
| 4 | `display_name` | `string` | Name shown to people. |
| 5 | `devices` | repeated [`DeviceInfo`](#deviceinfo) | The devices this component knows about. |

### DeviceInfo

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `device_id` | `string` | E.g. "injector-rocket", "labjack-t7", "ox-injector-valve". |
| 2 | `display_name` | `string` | Name shown to people. |
| 3 | `channels` | repeated [`ChannelInfo`](#channelinfo) | The device's channels. |
| 4 | `commands` | repeated [`CommandInfo`](#commandinfo) | The commands this component offers for the device (one route) |
| 5 | `subsystem` | `string` | From the reviewed operations file, e.g. "remote-arming", "canards". |

### ChannelInfo

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `channel_id` | `string` | E.g. "opt-301-ox-tank"; the key component/device/channel is never renamed. |
| 2 | `display_name` | `string` | E.g. "[OPT-301] Ox Tank". |
| 3 | `type` | [`ValueType`](#valuetype) | Value type; MUST be set. |
| 4 | `unit` | `string` | From the documented unit list, where "" is the listed unit "no unit" (text/enum/flag, unitless numbers); Omnibus adapter: may be unlisted, see unit_unlisted. |
| 5 | `enum_values` | repeated `string` | For enum channels: every allowed name. |
| 6 | `stale_after_ms` | `uint32` | Always set. |
| 7 | `nominal_rate_hz` | optional `double` | Expected sample rate, if fixed. |
| 8 | `range` | optional [`Range`](#range) | Outside -> OUT_OF_RANGE problem (set by the source) |
| 9 | `calibration` | `string` | For people, e.g. "250*x + -125 (psi)"; never parsed. |
| 10 | `input` | `string` | For people, e.g. "AIN0, single-ended, ±10 V"; never parsed. |
| 11 | `has_voltage_readings` | `bool` | True if each value carries a voltage reading (DAQ). |
| 12 | `error_set` | `bool` | The value is a set of active error names ("A|B", "NOMINAL"); the server keeps per-name history. |
| 13 | `unit_unlisted` | `bool` | The unit isn't on the unit list; only ever true for Omnibus adapter channels (passed through from Omnibus) |

### ParamInfo

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `name` | `string` | Parameter name. |
| 2 | `type` | [`ValueType`](#valuetype) | Parameter value type. |
| 3 | `enum_values` | repeated `string` | For enum parameters: allowed names. |
| 4 | `range` | optional [`Range`](#range) | Allowed numeric range. |
| 5 | `unit` | `string` | Parameter unit, if numeric. |

### CommandInfo

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `operation` | `string` | E.g. "set-state". |
| 2 | `params` | repeated [`ParamInfo`](#paraminfo) | The operation's parameters. |
| 3 | `safety_class` | [`SafetyClass`](#safetyclass) | `NORMAL` or `CRITICAL` (critical needs arming). |
| 4 | `safe_state` | optional [`Value`](#value) | Commanding this value needs no arming. |
| 5 | `state_param` | optional `string` | The param that carries the target state; absent: none. |
| 6 | `confirms_via` | optional `string` | Channel key that proves the command worked; always present: the server refuses to load an operation, or register a command, without it. |
| 7 | `default_ttl_ms` | `uint32` | Used when a request has no ttl_ms; 1 to 5000 (the delivery window), default 5000. |
| 8 | `confirm_timeout_ms` | `uint32` | Starts at DISPATCHED; no confirmation by then -> UNCONFIRMED; default 2000. |
| 9 | `confirm_value` | optional [`Value`](#value) | Expected value on confirms_via. Absent: the value of state_param. |
| 10 | `display_name` | `string` | E.g. "Disarm Raven". |
| 11 | `sensitive` | `bool` | Apps require a deliberate action (hold-to-confirm) |
| 12 | `confirm_settle_ms` | `uint32` | Only samples arriving this long after the write can confirm; default 200. |

### CatalogUpdate

Channels added after registration (CAN discovers them). The catalog never removes within a server boot.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `component_id` | `string` | The component whose catalog grew. |
| 2 | `session_id` | `string` | The component's session. |
| 3 | `added` | repeated [`DeviceChannels`](#devicechannels) | The new channels, grouped by device. |

### DeviceChannels

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `device_id` | `string` | The device the channels were added to. |
| 2 | `channels` | repeated [`ChannelInfo`](#channelinfo) | New channels on this device. |

### SafetyClass

UNSPECIFIED is treated as CRITICAL.

| Value | Number | Meaning |
| --- | --- | --- |
| `SAFETY_CLASS_UNSPECIFIED` | 0 | Not set; treated as `CRITICAL`. |
| `SAFETY_CLASS_NORMAL` | 1 | No arming needed. |
| `SAFETY_CLASS_CRITICAL` | 2 | Needs arming, except when commanding the safe state. |

## telemetry.proto

### ProblemRange

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `problem` | [`Problem`](#problem) | Why these values are bad. |
| 2 | `first` | `uint32` | Index into this series' samples. |
| 3 | `count` | `uint32` | How many samples in a row. |
| 4 | `detail` | `string` | Optional, for people. |

### SampleTimes

A list of sample times, one per value (wall clock, unix seconds).

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `times_unix` | repeated `double` | One per value, in order. |

### NumberColumn

*(no fields)*

### TextColumn

*(no fields)*

### EnumColumn

*(no fields)*

### FlagColumn

*(no fields)*

### ChannelSeries

All samples of one channel in one batch. Never split.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `device_id` | `string` | The channel's device. |
| 2 | `channel_id` | `string` | The channel. |
| 3 | `numbers` | *oneof values* [`NumberColumn`](#numbercolumn) | Numeric values (doubles). |
| 4 | `texts` | *oneof values* [`TextColumn`](#textcolumn) | Text values. |
| 5 | `enums` | *oneof values* [`EnumColumn`](#enumcolumn) | Enum values (names from the channel's `enum_values`). |
| 6 | `flags` | *oneof values* [`FlagColumn`](#flagcolumn) | Boolean values. |
| 7 | `own_sample_times` | [`SampleTimes`](#sampletimes) | This series' own times (CAN: when the source received each frame); absent: the batch's sample_times_unix apply (DAQ) |
| 8 | `quality` | [`Quality`](#quality) | `VALID` or `SIMULATED` for the whole series. |
| 9 | `problems` | repeated [`ProblemRange`](#problemrange) | Ranges of bad values, with the reason. |
| 10 | `voltage_readings` | repeated `double` | DAQ: the voltage reading behind each value. |
| 11 | `source_seqs` | repeated `uint64` | Per-sample source sequence (CAN: frame_seq); used to confirm commands. |
| 12 | `board_ms` | repeated `uint32` | CAN: raw 16-bit board clock; analysis only, never sort by it. |

### TelemetryBatch

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `component_id` | `string` | Who sent it. |
| 2 | `instance_id` | `string` | The sender's process instance. |
| 3 | `session_id` | `string` | The sender's session. |
| 4 | `sequence` | `uint64` | +1 per batch within an instance; assigned by the sender. |
| 5 | `batch_built_unix` | `double` | When the source finished building this batch. |
| 6 | `sample_times_unix` | repeated `double` | Shared times (DAQ: anchor + scan / actual rate) |
| 7 | `requested_rate_hz` | `double` | Fixed-rate sources only. |
| 8 | `actual_rate_hz` | `double` | The rate the device reported at stream start. |
| 9 | `lost` | `uint32` | Given up at the source since the previous batch, in lost_unit; exact (0 = none) |
| 10 | `lost_unit` | [`LostUnit`](#lostunit) | Must equal the unit the source declared in Register. |
| 11 | `series` | repeated [`ChannelSeries`](#channelseries) | May be empty if only `lost` is reported. |
| 12 | `backfill` | `bool` | Re-sent after the server missed it (§5.16); live subscribers slot it in by sample time. |
| 13 | `units` | `uint32` | How many loss units this batch covers (DAQ: scans; CAN: frames; RLCS: packets) |
| 14 | `stream_restarted` | `bool` | First batch after the source re-anchored its sample times (DAQ: a stream restart, a reopen, or a short read): data before it is missing, amount unknown. |
| 15 | `replayed_gaps` | repeated [`Gap`](#gap) | REPLAY components only: gaps recorded in the file just before this batch's samples, re-sent with their recorded reason and count. |

### Gap

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `component_id` | `string` | Whose data is missing. |
| 2 | `count` | optional `uint32` | Absent: amount unknown; present: exactly this many (0 included) |
| 3 | `unit` | [`LostUnit`](#lostunit) | UNSPECIFIED only when count is absent. |
| 4 | `reason` | [`GapReason`](#gapreason) | Why the data is missing. |

### RawCanFrame

One raw CAN frame, received or transmitted, for the CAN log view (backfilled after a reconnect; never recorded by Loggers; the CAN source's .canlog is the raw record).

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `component_id` | `string` | Which link. |
| 10 | `instance_id` | `string` | The CAN source instance that read or wrote it; frame_seq counts within it. |
| 2 | `frame_seq` | `uint64` | The CAN source's frame sequence for this frame. |
| 3 | `received_unix` | `double` | RX: when received. TX: when written. |
| 4 | `sid` | `uint32` | 29-bit. |
| 5 | `data` | `bytes` | 0-8 bytes. |
| 6 | `decoded_text` | `string` | Parsley-go FormatLine, unpadded; for people, never parsed. |
| 7 | `direction` | [`FrameDirection`](#framedirection) | `RX` (received) or `TX` (transmitted). |
| 8 | `request_id` | `string` | TX: the command or raw send that caused it. |
| 9 | `operator_id` | `string` | TX: the requesting station. |

### SnapshotEntry

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `key` | `string` | Component/device/channel. |
| 2 | `value` | optional [`Value`](#value) | Absent when there is no sample yet. |
| 3 | `voltage_reading` | optional `double` | The voltage reading behind the latest value (DAQ). |
| 4 | `sample_time_unix` | optional `double` | When the latest sample was taken; absent when there is no sample yet. |
| 5 | `quality` | [`Quality`](#quality) | Quality of the latest sample's series. |
| 6 | `problems` | repeated [`Problem`](#problem) | Problems covering the latest value. |
| 7 | `state` | [`ChannelState`](#channelstate) | `LIVE`, `STALE`, `INVALID` or `NO_DATA`. |
| 8 | `age_ms` | `uint32` | Since the latest sample arrived, on the serving server's monotonic clock. |
| 9 | `status_version` | `uint64` | Version of `state`; compare with `ChannelStatus.status_version`. |
| 10 | `age_approximate` | `bool` | True: restored from disk after a server restart, so age_ms comes from the wall clock. |

### BoardError

One error name on an error-set channel, with its history (operations session).

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `key` | `string` | Channel key of the error-set channel. |
| 2 | `name` | `string` | E.g. "5V_OVER_VOLT". |
| 3 | `active` | `bool` | True while the board reports it. |
| 4 | `first_seen_unix` | `double` | When this error was first seen in the operations session. |
| 5 | `last_seen_unix` | `double` | When it was last reported. |
| 6 | `occurrences` | `uint32` | How many separate times the error appeared. |

### ChannelHistory

Recent history of one channel.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `key` | `string` | The channel. |
| 2 | `decimated` | `bool` | True: min/max pairs per bucket, not raw samples. |
| 3 | `sample_times_unix` | repeated `double` | Sample times, or bucket start times when decimated. |
| 4 | `numbers` | *oneof values* [`NumberColumn`](#numbercolumn) | Raw numeric values (not decimated). |
| 5 | `texts` | *oneof values* [`TextColumn`](#textcolumn) | Raw text values. |
| 6 | `enums` | *oneof values* [`EnumColumn`](#enumcolumn) | Raw enum values. |
| 7 | `flags` | *oneof values* [`FlagColumn`](#flagcolumn) | Raw boolean values. |
| 8 | `mins` | repeated `double` | Decimated only. |
| 9 | `maxs` | repeated `double` | Decimated only. |
| 10 | `quality` | [`Quality`](#quality) | As in live telemetry; SIMULATED if any returned sample was. |
| 11 | `problems` | repeated [`ProblemRange`](#problemrange) | As in live telemetry; decimated: indexes buckets, and a bucket is covered if any of its samples was. |
| 12 | `gaps` | repeated [`HistoryGap`](#historygap) | The gaps live subscribers got for this channel's component, placed in time. |

### HistoryGap

A gap in one channel's history, placed after the last sample before it.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `after_sample_unix` | optional `double` | The gap follows the sample at this time; absent: before the first sample returned. |
| 2 | `gap` | [`Gap`](#gap) | How much is missing and why, as sent live. |

### ChannelStatus

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `key` | `string` | The channel. |
| 2 | `state` | [`ChannelState`](#channelstate) | `LIVE`, `STALE`, `INVALID` or `NO_DATA`. |
| 3 | `age_ms` | `uint32` | Time since the last sample, on the serving server's monotonic clock. |
| 4 | `status_version` | `uint64` | +1 per change for this key; compare only within one boot_id. |
| 5 | `boot_id` | `string` | The server boot this status belongs to. |

### Problem

Why a single value is bad. A value is INVALID exactly when a problem covers it.

| Value | Number | Meaning |
| --- | --- | --- |
| `PROBLEM_UNSPECIFIED` | 0 | Not set; invalid in a problem range. |
| `PROBLEM_SKIPPED_SCAN` | 1 | DAQ: the scan never happened; value (and voltage reading) NaN. |
| `PROBLEM_NO_CALIBRATED_VALUE` | 2 | DAQ: calibration gave no real number; value NaN, voltage reading kept. |
| `PROBLEM_OUT_OF_RANGE` | 3 | Outside the catalog range; number kept. |
| `PROBLEM_UNDECODABLE` | 4 | CAN: field did not decode (e.g. unknown enum id); text holds the raw form. |

### GapReason

| Value | Number | Meaning |
| --- | --- | --- |
| `GAP_REASON_UNSPECIFIED` | 0 | Not set; treat as unknown loss. |
| `GAP_REASON_LOST_AT_SOURCE` | 1 | The source couldn't keep it (its unacked window overflowed while connected); from TelemetryBatch.lost or PublishRawCanRequest.lost. |
| `GAP_REASON_LOST_IN_TRANSIT` | 2 | This subscriber's buffer overflowed. |
| `GAP_REASON_OUTAGE` | 3 | Lost to an outage: an acked source's backfill window ran out, or a source that isn't acked couldn't send while disconnected; from lost on the first newly built message after a (re)registration. |
| `GAP_REASON_RESYNC` | 4 | After a resume that's no longer possible, a server restart, or a component restart (new instance_id); amount unknown. |
| `GAP_REASON_STREAM_RESTART` | 5 | The source re-anchored its sample times (DAQ: a stream restart, a reopen, or a short read); amount unknown. |

### FrameDirection

UNSPECIFIED is treated as RX.

| Value | Number | Meaning |
| --- | --- | --- |
| `FRAME_DIRECTION_UNSPECIFIED` | 0 | Not set; treated as `RX`. |
| `FRAME_DIRECTION_RX` | 1 | Received from the bus. |
| `FRAME_DIRECTION_TX` | 2 | Transmitted by Orion. |

### ChannelState

Freshness, judged by the server the client is connected to. UNSPECIFIED is treated as STALE.

| Value | Number | Meaning |
| --- | --- | --- |
| `CHANNEL_STATE_UNSPECIFIED` | 0 | Not set; treated as `STALE`. |
| `CHANNEL_STATE_LIVE` | 1 | Recent, valid samples are arriving. |
| `CHANNEL_STATE_STALE` | 2 | No sample within `stale_after_ms`, or the component isn't up. |
| `CHANNEL_STATE_INVALID` | 3 | The latest value is covered by a problem. |
| `CHANNEL_STATE_NO_DATA` | 4 | No sample yet. |

## status.proto

### HealthReport

Sent by every source about once a second. One core for every source kind.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `component_id` | `string` | Who. |
| 2 | `instance_id` | `string` | The source's process instance. |
| 3 | `session_id` | `string` | The source's session. |
| 4 | `link_state` | [`LinkState`](#linkstate) | Whether the hardware link is open. |
| 5 | `detail` | `string` | Optional, for people, e.g. "next retry in 4 s". |
| 6 | `last_activity_unix` | `double` | Last data from the hardware; display only. |
| 7 | `lag_ms` | `uint32` | From reading to hand-off to the sender (the network isn't counted); drives DEGRADED. |
| 8 | `rate` | `double` | Measured throughput. |
| 9 | `rate_unit` | `string` | "frames/s", "scans/s", "packets/s". |
| 10 | `counters` | map&lt;`string`, `double`&gt; | Shared names (output_errors, hardware_reconnects, server_reconnects, ...) + source-specific. |
| 11 | `clock` | [`ClockInfo`](#clockinfo) | Refreshed about every minute. |
| 12 | `reason` | [`StatusReason`](#statusreason) | Why the link isn't UP, or why the source is degraded; UNSPECIFIED while all is well. |
| 13 | `hardware_id` | optional `string` | The device actually opened, e.g. the LabJack serial number; absent: none is open. |

### ComponentStatus

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `component_id` | `string` | The component (one source process / hardware connection), e.g. `can-injector`. |
| 2 | `state` | [`ComponentState`](#componentstate) | `ONLINE`, `DEGRADED`, `STALE`, `OFFLINE` or `MISSING`. |
| 3 | `link_state` | [`LinkState`](#linkstate) | From the latest health report. |
| 4 | `detail` | `string` | From the latest health report. |
| 5 | `rate` | `double` | From the latest health report. |
| 6 | `rate_unit` | `string` | From the latest health report. |
| 7 | `lag_ms` | `uint32` | From the latest health report. |
| 8 | `host` | `string` | Where the source process runs. |
| 9 | `counters` | map&lt;`string`, `double`&gt; | From the latest health report. |
| 10 | `reason` | [`StatusReason`](#statusreason) | Why the state isn't ONLINE (the source's reason, or the server's); UNSPECIFIED when ONLINE. |
| 11 | `hardware_id` | optional `string` | The device the source has open, e.g. the LabJack serial number; absent: none is open. |
| 12 | `rejected` | `uint64` | Batches the server dropped from this component this boot (rule breaks); counted by the server. |

### LoggerStatus

A Logger's own health (Loggers are sinks, not components).

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `logger_id` | `string` | The Logger's ID. |
| 2 | `host` | `string` | Computer the Logger runs on. |
| 3 | `writing` | `bool` | False on a write error, a full disk, or no report for 5 s. |
| 4 | `disk_free_bytes` | `uint64` | Free disk where the Logger writes. |
| 5 | `dropped` | `uint64` | Records the Logger could not write. |
| 6 | `detail` | `string` | Human-readable state, e.g. `disk 92% full`. |
| 7 | `last_written_unix` | `double` | When the Logger last wrote a record. |
| 8 | `clock` | [`ClockInfo`](#clockinfo) | The Logger's clock state. |

### NodeStatus

One computer running Orion processes (EGSE PC, Mission Control laptops).

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `host` | `string` | The computer. |
| 2 | `processes` | repeated [`NodeProcess`](#nodeprocess) | The Orion processes on this computer. |
| 3 | `disk_free_bytes` | `uint64` | Free disk on the computer. |
| 4 | `clock` | [`ClockInfo`](#clockinfo) | The computer's clock state. |
| 5 | `last_seen_unix` | `double` | When any process on it was last heard from. |

### NodeProcess

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `role` | [`Role`](#role) | The process's role. |
| 2 | `name` | `string` | Component_id, logger_id or app name. |
| 3 | `build` | `string` | The process's build. |
| 4 | `uptime_s` | `uint64` | Seconds since the process started. |
| 5 | `connected` | `bool` | True while the process is connected to the server. |

### ServerStatus

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `server_id` | `string` | The server's ID, e.g. `egse-main`. |
| 2 | `mode` | [`Mode`](#mode) | The server's mode. |
| 3 | `uptime_s` | `uint64` | Seconds since the server started. |
| 4 | `boot_id` | `string` | This server boot. |
| 5 | `build` | `string` | The server's build. |
| 6 | `api_version` | `uint32` | The server's contract version. |
| 7 | `expected_components` | repeated `string` | Components listed in the server's `expect`. |
| 8 | `missing_components` | repeated `string` | Expected components that never registered. |
| 9 | `config_name` | `string` | File name of the server's config. |
| 10 | `config_hash` | `string` | First 8 hex chars of the config file's SHA-256. |
| 11 | `loggers` | repeated [`LoggerStatus`](#loggerstatus) | Every connected Logger's health. |
| 12 | `nodes` | repeated [`NodeStatus`](#nodestatus) | Every computer running Orion processes. |
| 13 | `disk_free_bytes` | `uint64` | Free disk on the server's computer. |

### LinkState

The hardware link of a source. UNSPECIFIED is treated as DOWN.

| Value | Number | Meaning |
| --- | --- | --- |
| `LINK_STATE_UNSPECIFIED` | 0 | Not set; treated as `DOWN`. |
| `LINK_STATE_UP` | 1 | The hardware link is open and working. |
| `LINK_STATE_CONNECTING` | 2 | Opening or restarting the link. |
| `LINK_STATE_DOWN` | 3 | The hardware is unavailable; the source retries with backoff. |

### StatusReason

Why a component is not fully healthy, as a typed code. Set by the source in HealthReport, or by the server in ComponentStatus. UNSPECIFIED means no problem to report.

| Value | Number | Meaning |
| --- | --- | --- |
| `STATUS_REASON_UNSPECIFIED` | 0 | No problem to report. |
| `STATUS_REASON_OPEN_FAILED` | 1 | The source couldn't open its hardware. |
| `STATUS_REASON_READ_ERROR` | 2 | A hardware read returned an error. |
| `STATUS_REASON_READ_TIMEOUT` | 3 | A hardware read hit its stated timeout. |
| `STATUS_REASON_STREAM_RESTART` | 4 | The device's stream is restarting or being reopened (DAQ) |
| `STATUS_REASON_LAG_HIGH` | 5 | Lag_ms over the DEGRADED threshold. |
| `STATUS_REASON_LOG_UNWRITABLE` | 6 | The source's raw log (.canlog) can't be written. |
| `STATUS_REASON_OMNIBUS_UNREACHABLE` | 7 | Omnibus adapter: no message on any mirrored channel for 5 s. |
| `STATUS_REASON_SERVER_LINK_DOWN` | 8 | Server: the source's connection is gone (OFFLINE) |
| `STATUS_REASON_NO_HEALTH` | 9 | Server: no health report for heartbeat_stale_ms (STALE) |
| `STATUS_REASON_NO_DATA` | 10 | Server: no data for 5 s while the link is UP (STALE) |
| `STATUS_REASON_NO_SIGNAL` | 11 | Server: an LTT component received no frame for 3 s (STALE) |
| `STATUS_REASON_OPERATIONS_MISMATCH` | 12 | The source refused the operations sent at Register; it publishes nothing. |

### ComponentState

Worked out by the server. UNSPECIFIED is treated as STALE.

| Value | Number | Meaning |
| --- | --- | --- |
| `COMPONENT_STATE_UNSPECIFIED` | 0 | Not set; treated as `STALE`. |
| `COMPONENT_STATE_ONLINE` | 1 | Registered, health arriving, link up, data arriving. |
| `COMPONENT_STATE_DEGRADED` | 2 | Online, but lag over 250 ms for 2 reports (clears below 150 ms). |
| `COMPONENT_STATE_STALE` | 3 | No health for 5 s, or no data while up (LTT: no frame for 3 s = no signal). |
| `COMPONENT_STATE_OFFLINE` | 4 | Link down or disconnected; a new registration starts here. |
| `COMPONENT_STATE_MISSING` | 5 | Expected by the server but never registered. |

## command.proto

### CommandRequest

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `request_id` | `string` | One per button press; a resend reuses it and never runs twice. |
| 2 | `target` | `string` | A device_id. |
| 3 | `operation` | `string` | The operation to perform, e.g. `set-state`, `disarm`. |
| 4 | `params` | map&lt;`string`, [`Value`](#value)&gt; | Parameters by name; must match the operation's `CommandInfo`. |
| 5 | `ttl_ms` | optional `uint32` | Total budget from when the server receives it; absent = the operation's default_ttl_ms; 0 or above 5000 refused. |
| 6 | `operator_id` | `string` | Hostname + station, e.g. "mc-laptop-2-main". |
| 7 | `arm_token` | `string` | Needed for CRITICAL operations (except the safe state) |
| 8 | `via` | optional `string` | The route: the component that sends it (e.g. "can-injector", "can-ltt-1"). Absent: the target's only route. Absent when the target has more than one route -> INVALID_ARGUMENT (MISSING_VIA). |
| 9 | `prio` | `string` | The CAN priority (a msg_prio name, e.g. "HIGHEST"), set by the app and sent exactly as given. Required: a command without it fails with INVALID_ARGUMENT (MISSING_PRIO). |

### CommandReceipt

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `command_id` | `string` | The command, assigned when the server accepts it. |
| 2 | `request_id` | `string` | The app's request ID. |
| 3 | `state` | [`CommandState`](#commandstate) | Where the command is in its lifecycle. |
| 4 | `final` | `bool` | True once the state will not change again. |
| 5 | `detail` | `string` | Optional, for people. |
| 6 | `age_ms` | `uint32` | Time since the server received the command. |
| 7 | `via` | `string` | The component that sends it (the resolved route), e.g. "can-ltt-1". |
| 8 | `reason` | [`CommandReason`](#commandreason) | Why it ended this way; UNSPECIFIED for ACCEPTED, DISPATCHED and CONFIRMED. |

### CommandRefusal

Error detail on every command, raw-send and arming refusal.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `reason` | [`CommandReason`](#commandreason) | A refusal reason. |
| 2 | `detail` | `string` | Optional, for people. |

### Dispatch

Server -> source.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `command_id` | `string` | The command. |
| 2 | `request_id` | `string` | The app's request ID. |
| 3 | `session_id` | `string` | The source session the command is for (a stale session refuses it). |
| 4 | `remaining_ms` | `uint32` | The source sets its local monotonic deadline from this. |
| 5 | `safe_state` | `bool` | Jumps the queue; cancels queued commands for the same target; stops a running scripted sequence. |
| 6 | `command` | *oneof body* [`GenericCommand`](#genericcommand) | A catalog command or named operation. |
| 7 | `raw_can` | *oneof body* [`RawCanSend`](#rawcansend) | A raw CAN send (test mode only). |
| 8 | `raw_sequence` | *oneof body* [`RawCanSequence`](#rawcansequence) | Scripted steps; the CAN source times them. |

### GenericCommand

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `target` | `string` | The target device ID. |
| 2 | `operation` | `string` | The operation. |
| 3 | `params` | map&lt;`string`, [`Value`](#value)&gt; | Parameters by name. |
| 4 | `prio` | `string` | From CommandRequest.prio; the CAN source builds the frame with it as given. |

### DispatchResult

Source -> server.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `command_id` | `string` | The command. |
| 2 | `outcome` | [`WriteOutcome`](#writeoutcome) | `WRITTEN` (becomes `DISPATCHED`), `FAILED`, `EXPIRED` or `UNKNOWN`. |
| 3 | `seq_at_write` | `uint64` | The source's sequence right after the write. |
| 4 | `settle_after_seq` | optional `uint64` | Only samples with source_seqs above this can confirm; absent: not yet known (a SettleUpdate follows) |
| 5 | `detail` | `string` | Optional, for people. |
| 6 | `reason` | [`CommandReason`](#commandreason) | Why, for FAILED, EXPIRED and UNKNOWN outcomes. |
| 7 | `written` | repeated [`RawCanBytes`](#rawcanbytes) | Every frame written for this command (and, for UNKNOWN, the one that may have been); empty for FAILED and EXPIRED. |

### SettleUpdate

Sent later when settle_after_seq was not yet known at write time.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `command_id` | `string` | The command. |
| 2 | `settle_after_seq` | `uint64` | Only samples with a source sequence above this can confirm the command. |

### Cancel

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `command_ids` | repeated `string` | The commands to cancel, if not yet written. |
| 2 | `reason` | [`CommandReason`](#commandreason) | What each unwritten command ends with: CANCELLED or DISARMED. |

### ArmState

Arming: unary calls, so browser clients can arm too.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `operator_id` | `string` | Who holds (or held) the arm. |
| 2 | `armed` | `bool` | True while armed. |
| 3 | `remaining_ms` | `uint32` | Time left before the arm expires. |

### RawCanSend

Raw CAN sends (the CAN sender).

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `message` | *oneof form* [`RawCanMessage`](#rawcanmessage) | Encoded by the CAN source with Parsley-go. |
| 2 | `bytes` | *oneof form* [`RawCanBytes`](#rawcanbytes) | Exact bytes. |

### RawCanMessage

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `msg_type` | `string` | RocketCAN message type to send. |
| 2 | `metadata` | [`Value`](#value) | The metadata value. |
| 3 | `fields` | map&lt;`string`, [`Value`](#value)&gt; | Field values by name; the CAN source validates and encodes them. |
| 4 | `board_type` | optional `string` | Absent: the source's tx_board. |
| 5 | `board_inst` | optional `string` | Absent: the source's tx_board instance. |
| 6 | `prio` | `string` | Required; sent exactly as given (the source has no default) |

### RawCanBytes

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `sid` | `uint32` | 29-bit CAN ID. |
| 2 | `data` | `bytes` | The CAN data bytes (0-8). |

### RawCanStep

A scripted, timed sequence (HIL). Each step is sent `delay_ms` after the previous one.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `delay_ms` | `uint32` | Wait this long after the previous step before sending. |
| 2 | `send` | [`RawCanSend`](#rawcansend) | The frame for this step. |

### RawCanSequence

The steps of a scripted sequence, as dispatched to the CAN source.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `steps` | repeated [`RawCanStep`](#rawcanstep) | The timed steps, in order. |

### RawCanMessageSpec

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `msg_type` | `string` | RocketCAN message type, e.g. `ACTUATOR_CMD`. |
| 2 | `metadata` | [`ParamSpec`](#paramspec) | The metadata field's type and allowed values. |
| 3 | `fields` | repeated [`ParamSpec`](#paramspec) | The message's fields with their types and allowed values. |
| 4 | `protected` | `bool` | *_CMD, CONFIG_SET, TELEMETRY_STATE_SWITCH: allowed in test mode, but apps MUST require a deliberate action (hold-to-confirm naming the message and target) before sending it. |
| 5 | `board_types` | repeated `string` | Allowed board types for this message. |
| 6 | `board_insts` | repeated `string` | Allowed board instances for this message. |
| 7 | `prios` | repeated `string` | Allowed priorities for this message. |

### ParamSpec

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `name` | `string` | Field name. |
| 2 | `type` | [`ValueType`](#valuetype) | Field value type. |
| 3 | `enum_values` | repeated `string` | For enum fields: allowed names. |
| 4 | `range` | optional [`Range`](#range) | Allowed numeric range. |

### OperationDefinition

One named operation from the reviewed operations file, as the server sends it to a source in RegisterResponse. The source checks it against its own RocketCAN definitions.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `device_ids` | repeated `string` | The registering component's devices it applies to. |
| 2 | `info` | [`CommandInfo`](#commandinfo) | The operation as it appears in the catalog. |
| 3 | `message` | `string` | The RocketCAN message it sends, e.g. "ALT_ARM_CMD". |
| 4 | `fields` | map&lt;`string`, [`Value`](#value)&gt; | The RocketCAN field values it sets. |
| 5 | `metadata_from` | `string` | Where the message's metadata comes from, as in the operations file (e.g. "device") |

### CommandState

UNSPECIFIED is treated as UNKNOWN.

| Value | Number | Meaning |
| --- | --- | --- |
| `COMMAND_STATE_UNSPECIFIED` | 0 | Not set; treated as `UNKNOWN`. |
| `COMMAND_STATE_ACCEPTED` | 1 | Validated, journalled, and queued for dispatch. |
| `COMMAND_STATE_DISPATCHED` | 3 | The source wrote it to the link. |
| `COMMAND_STATE_CONFIRMED` | 4 | The device reported the new state. |
| `COMMAND_STATE_FAILED` | 5 | Nothing written. |
| `COMMAND_STATE_EXPIRED` | 6 | Deadline passed; nothing written. |
| `COMMAND_STATE_UNKNOWN` | 7 | May have been written; no answer. |
| `COMMAND_STATE_UNCONFIRMED` | 8 | Written to the link; no confirmation within confirm_timeout_ms. |

### CommandReason

Why a command ended as it did, or why Orion refused a request. Final-state reasons go in CommandReceipt.reason and DispatchResult.reason; refusal reasons go in CommandRefusal. UNSPECIFIED means no reason applies (ACCEPTED, DISPATCHED, CONFIRMED).

| Value | Number | Meaning |
| --- | --- | --- |
| `COMMAND_REASON_UNSPECIFIED` | 0 | No reason applies (ACCEPTED, DISPATCHED, CONFIRMED) |
| `COMMAND_REASON_DEADLINE_PASSED` | 1 | EXPIRED: not written before the deadline (including waiting for a rate-limit token) |
| `COMMAND_REASON_NO_WRITE_RESULT` | 2 | UNKNOWN: no write result by the deadline plus the 2 s grace. |
| `COMMAND_REASON_NO_CONFIRMATION` | 3 | UNCONFIRMED: written, but no confirming sample within confirm_timeout_ms. |
| `COMMAND_REASON_SERVER_RESTARTED` | 4 | UNKNOWN: the server restarted before the command was final. |
| `COMMAND_REASON_SOURCE_RESTARTED` | 5 | UNKNOWN: the route's source restarted (new instance_id) before the command was final. |
| `COMMAND_REASON_SERVER_LINK_LOST` | 6 | FAILED: the source lost its server link while holding the command; not written. |
| `COMMAND_REASON_CANCELLED_BY_SAFING` | 7 | FAILED: a safe-state command for the same device on this route replaced it; not written. |
| `COMMAND_REASON_CANCELLED` | 8 | FAILED: cancelled by the server (a safe-state command went through another route); not written. |
| `COMMAND_REASON_DISARMED` | 9 | FAILED: a critical command whose holder's arm ended before it was written. |
| `COMMAND_REASON_SHUTTING_DOWN` | 10 | FAILED: the source shut down before writing it. |
| `COMMAND_REASON_LINK_BUSY` | 11 | FAILED: the source's writer queue was full; not written. |
| `COMMAND_REASON_WRITE_FAILED` | 12 | FAILED: the link write returned an error before any byte left; nothing written. |
| `COMMAND_REASON_ENCODE_FAILED` | 13 | FAILED: the source couldn't encode the frame (e.g. an unknown prio name); not written. |
| `COMMAND_REASON_RLCS_OWNED` | 14 | An RLCS-owned actuator in ops: refused by the server (PERMISSION_DENIED), or FAILED by the source's own guard (not written) |
| `COMMAND_REASON_SEQUENCE_INCOMPLETE` | 15 | UNKNOWN: a scripted raw sequence stopped partway (a write failed, or a safe-state command stopped it) |
| `COMMAND_REASON_ROUTE_OFFLINE` | 16 | UNAVAILABLE: the route's source has no open command channel. |
| `COMMAND_REASON_MISSING_PRIO` | 17 | INVALID_ARGUMENT: no prio. |
| `COMMAND_REASON_MISSING_VIA` | 18 | INVALID_ARGUMENT: the target has more than one route and no via. |
| `COMMAND_REASON_MISSING_REASON` | 19 | INVALID_ARGUMENT: a raw send with no reason. |
| `COMMAND_REASON_BAD_PARAMS` | 20 | INVALID_ARGUMENT: bad parameters or message shape (e.g. an empty request_id, an arm duration of 0 or above max_arm_ms) |
| `COMMAND_REASON_UNKNOWN_TARGET` | 21 | NOT_FOUND: no such device or target component. |
| `COMMAND_REASON_UNKNOWN_ROUTE` | 22 | NOT_FOUND: via names no route for the target. |
| `COMMAND_REASON_UNKNOWN_OPERATION` | 23 | NOT_FOUND: the target has no such operation. |
| `COMMAND_REASON_NOT_COMMAND_OPERATOR` | 24 | PERMISSION_DENIED: the station isn't in command_operators. |
| `COMMAND_REASON_NOT_ARMED` | 25 | FAILED_PRECONDITION: a critical command without the station's live arm. |
| `COMMAND_REASON_RAW_SEND_IN_OPS` | 26 | FAILED_PRECONDITION: a raw or scripted send in ops. |
| `COMMAND_REASON_REQUEST_ID_CONFLICT` | 27 | ALREADY_EXISTS: the request_id is in use with different content. |
| `COMMAND_REASON_TTL_OUT_OF_RANGE` | 28 | INVALID_ARGUMENT: ttl_ms set to 0, or above the 5000 ms cap. |
| `COMMAND_REASON_SEQUENCE_OVER_RATE_LIMIT` | 29 | INVALID_ARGUMENT: a scripted sequence would exceed the source's rate limit. |
| `COMMAND_REASON_JOURNAL_UNAVAILABLE` | 30 | UNAVAILABLE: the command journal can't be written. |
| `COMMAND_REASON_ARM_HELD` | 31 | ALREADY_EXISTS: another station holds the arm. |
| `COMMAND_REASON_ARM_FORCE_DISARMED` | 32 | ABORTED: the arm token was ended by a force-disarm. |
| `COMMAND_REASON_ARM_EXPIRED` | 33 | FAILED_PRECONDITION: the arm token has expired. |
| `COMMAND_REASON_UNKNOWN_ARM_TOKEN` | 34 | NOT_FOUND: no such arm token. |
| `COMMAND_REASON_WRITE_INTERRUPTED` | 35 | UNKNOWN: the link write returned an error after bytes may have left. |

### WriteOutcome

UNSPECIFIED is treated as UNKNOWN.

| Value | Number | Meaning |
| --- | --- | --- |
| `WRITE_OUTCOME_UNSPECIFIED` | 0 | Not set; treated as `UNKNOWN`. |
| `WRITE_OUTCOME_WRITTEN` | 1 | Becomes DISPATCHED. |
| `WRITE_OUTCOME_FAILED` | 2 | Refused before any byte was written. |
| `WRITE_OUTCOME_EXPIRED` | 3 | The deadline passed before writing; nothing written. |
| `WRITE_OUTCOME_UNKNOWN` | 4 | The write broke part-way; bytes may be out. |

## services.proto

### SessionService

| Call | Request | Response | Meaning |
| --- | --- | --- | --- |
| `Hello` | [`HelloRequest`](#hellorequest) | [`HelloResponse`](#helloresponse) | Fails with FAILED_PRECONDITION (SessionRefusal VERSION_MISMATCH, or MODE_MISMATCH for a source). |

### ComponentService

| Call | Request | Response | Meaning |
| --- | --- | --- | --- |
| `Register` | [`RegisterRequest`](#registerrequest) | [`RegisterResponse`](#registerresponse) | Declare the component's catalog after Hello; returns the session, and the resume point when acked_delivery is set. |
| `PublishTelemetry` | stream [`PublishTelemetryRequest`](#publishtelemetryrequest) | stream [`PublishTelemetryResponse`](#publishtelemetryresponse) | Batches and catalog updates up; acks down (acks only when acked_delivery). |
| `PublishRawCan` | stream [`PublishRawCanRequest`](#publishrawcanrequest) | stream [`PublishRawCanResponse`](#publishrawcanresponse) | Raw CAN frames (RX and TX) from a CAN source, for the CAN log view; acked and backfilled like batches, never recorded by Loggers. |
| `ReportHealth` | stream [`ReportHealthRequest`](#reporthealthrequest) | [`ReportHealthResponse`](#reporthealthresponse) | One health report about every second; latest value only, never acked. |
| `CommandChannel` | stream [`CommandChannelRequest`](#commandchannelrequest) | stream [`CommandChannelResponse`](#commandchannelresponse) | Dispatches down; results up. Only sources that own commandable devices open it. |

### DiscoveryService

| Call | Request | Response | Meaning |
| --- | --- | --- | --- |
| `GetServerInfo` | [`GetServerInfoRequest`](#getserverinforequest) | [`GetServerInfoResponse`](#getserverinforesponse) | The server's status: mode, build, Loggers, nodes, expected and missing components. |
| `ListComponents` | [`ListComponentsRequest`](#listcomponentsrequest) | [`ListComponentsResponse`](#listcomponentsresponse) | Every component, including MISSING ones (which carry only their ID). |
| `ListChannels` | [`ListChannelsRequest`](#listchannelsrequest) | [`ListChannelsResponse`](#listchannelsresponse) | Every channel with its catalog entry, optionally for some components. |
| `ListCommands` | [`ListCommandsRequest`](#listcommandsrequest) | [`ListCommandsResponse`](#listcommandsresponse) | Every command route: (component, device, operation) with its CommandInfo. |
| `WatchCatalog` | [`WatchCatalogRequest`](#watchcatalogrequest) | stream [`WatchCatalogResponse`](#watchcatalogresponse) | Catalog changes: a full reset first, then registrations and added channels. |
| `WatchComponentStatus` | [`WatchComponentStatusRequest`](#watchcomponentstatusrequest) | stream [`WatchComponentStatusResponse`](#watchcomponentstatusresponse) | Includes MISSING components, server status, and a heartbeat every 1 s. |

### TelemetryService

| Call | Request | Response | Meaning |
| --- | --- | --- | --- |
| `GetSnapshot` | [`GetSnapshotRequest`](#getsnapshotrequest) | [`GetSnapshotResponse`](#getsnapshotresponse) | Latest value, state and age of each key (or of every channel in some subsystems), with the revision to subscribe from. |
| `SubscribeTelemetry` | [`SubscribeTelemetryRequest`](#subscribetelemetryrequest) | stream [`SubscribeTelemetryResponse`](#subscribetelemetryresponse) | Every later batch that contains a key, cut down to the keys, plus gaps; re-sent batches marked backfill (§5.16). |
| `WatchChannelStatus` | [`WatchChannelStatusRequest`](#watchchannelstatusrequest) | stream [`WatchChannelStatusResponse`](#watchchannelstatusresponse) | Channel state changes (LIVE, STALE, INVALID, NO_DATA); a full reset first. |
| `SubscribeRawCan` | [`SubscribeRawCanRequest`](#subscriberawcanrequest) | stream [`SubscribeRawCanResponse`](#subscriberawcanresponse) | Raw CAN frames (RX and TX), batched about every 50 ms, for the CAN log view; resumable within 30 s (§5.16). |
| `GetHistory` | [`GetHistoryRequest`](#gethistoryrequest) | [`GetHistoryResponse`](#gethistoryresponse) | What arrived in the last 10 min per channel, selected and ordered by sample time, raw or min/max-decimated, with the same problems, quality and gaps as live telemetry. |
| `ListErrors` | [`ListErrorsRequest`](#listerrorsrequest) | [`ListErrorsResponse`](#listerrorsresponse) | Board errors (error-set channels): current and historical, first/last seen. |
| `WatchErrors` | [`WatchErrorsRequest`](#watcherrorsrequest) | stream [`WatchErrorsResponse`](#watcherrorsresponse) | Board-error changes: a full reset first, then each appearance and clearance. |

### RecordingService

| Call | Request | Response | Meaning |
| --- | --- | --- | --- |
| `SubscribeRecording` | [`SubscribeRecordingRequest`](#subscriberecordingrequest) | stream [`SubscribeRecordingResponse`](#subscriberecordingresponse) | Everything a recording needs, including backfill, gaps, catalog, status, command and arm events. Resumable from the last position written. |
| `ReportLoggerStatus` | [`ReportLoggerStatusRequest`](#reportloggerstatusrequest) | [`ReportLoggerStatusResponse`](#reportloggerstatusresponse) | A Logger's own health, about once a second; shown in ServerStatus. |

### CommandService

| Call | Request | Response | Meaning |
| --- | --- | --- | --- |
| `SubmitCommand` | [`SubmitCommandRequest`](#submitcommandrequest) | [`SubmitCommandResponse`](#submitcommandresponse) | ACCEPTED, or the existing state for a repeated request_id. Orion refusing the request is an RPC error, never a receipt (§5.10). |
| `WatchCommand` | [`WatchCommandRequest`](#watchcommandrequest) | stream [`WatchCommandResponse`](#watchcommandresponse) | Receipts for one request until the receipt with final = true. |
| `ListRawCanMessages` | [`ListRawCanMessagesRequest`](#listrawcanmessagesrequest) | [`ListRawCanMessagesResponse`](#listrawcanmessagesresponse) | Every message a CAN source can encode, with field types and allowed values, for the CAN sender. |
| `SendRawCan` | [`SendRawCanRequest`](#sendrawcanrequest) | [`SendRawCanResponse`](#sendrawcanresponse) | Test mode only. |
| `SendRawCanSequence` | [`SendRawCanSequenceRequest`](#sendrawcansequencerequest) | [`SendRawCanSequenceResponse`](#sendrawcansequenceresponse) | Test mode only. |

### ArmingService

| Call | Request | Response | Meaning |
| --- | --- | --- | --- |
| `Arm` | [`ArmRequest`](#armrequest) | [`ArmResponse`](#armresponse) | Take the single arm for a limited time; returns the arm token. ALREADY_EXISTS if someone else holds it; the holder arming again keeps its token. |
| `ArmHeartbeat` | [`ArmHeartbeatRequest`](#armheartbeatrequest) | [`ArmHeartbeatResponse`](#armheartbeatresponse) | About every 1 s while armed. |
| `Disarm` | [`DisarmRequest`](#disarmrequest) | [`DisarmResponse`](#disarmresponse) | End your own arm. |
| `ForceDisarm` | [`ForceDisarmRequest`](#forcedisarmrequest) | [`ForceDisarmResponse`](#forcedisarmresponse) | End someone else's arm (for a frozen app); recorded loudly. |
| `WatchArmState` | [`WatchArmStateRequest`](#watcharmstaterequest) | stream [`WatchArmStateResponse`](#watcharmstateresponse) | Every arm, always as the full set. |

### EventService

| Call | Request | Response | Meaning |
| --- | --- | --- | --- |
| `WatchEvents` | [`WatchEventsRequest`](#watcheventsrequest) | stream [`WatchEventsResponse`](#watcheventsresponse) | History since the operations session started (from_seq = 0), then live. Filter by kind/subsystem. |
| `PostEvent` | [`PostEventRequest`](#posteventrequest) | [`PostEventResponse`](#posteventresponse) | Markers and notes. |
| `SetZeroOffset` | [`SetZeroOffsetRequest`](#setzerooffsetrequest) | [`SetZeroOffsetResponse`](#setzerooffsetresponse) | Set (or clear, with 0) a shared zero offset for one channel; recorded as an event. |
| `ListZeroOffsets` | [`ListZeroOffsetsRequest`](#listzerooffsetsrequest) | [`ListZeroOffsetsResponse`](#listzerooffsetsresponse) | Every zero offset currently in force. |

### LogService

| Call | Request | Response | Meaning |
| --- | --- | --- | --- |
| `ShipLogs` | stream [`ShipLogsRequest`](#shiplogsrequest) | [`ShipLogsResponse`](#shiplogsresponse) | Client stream, no acks; after a reconnect the client re-sends its last 30 s of records, and the server de-duplicates. |
| `QueryLogs` | [`QueryLogsRequest`](#querylogsrequest) | [`QueryLogsResponse`](#querylogsresponse) | Stored log records by time range, host, name and level. |
| `WatchLogs` | [`WatchLogsRequest`](#watchlogsrequest) | stream [`WatchLogsResponse`](#watchlogsresponse) | Log records matching a filter, live; resumable from the operations session's stored logs (§5.16). |

### RegisterRequest

Request of `ComponentService.Register`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `component` | [`ComponentInfo`](#componentinfo) | The full catalog of this component. |
| 2 | `instance_id` | `string` | Random per process start: tells a restart from a reconnect. |
| 3 | `mode` | [`Mode`](#mode) | Must match the server. |
| 4 | `acked_delivery` | `bool` | Acks, backfill and resume: true for the native DAQ and CAN sources only (never the Omnibus adapter) |
| 5 | `lost_unit` | [`LostUnit`](#lostunit) | The one unit this source counts loss in (DAQ: SCANS; CAN: FRAMES; RLCS: PACKETS); required. |

### RegisterResponse

Response of `ComponentService.Register`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `session_id` | `string` | The session for this registration. |
| 2 | `resume_after` | optional [`DeliveryPoint`](#deliverypoint) | Acked sources only: last batch the server has from this instance. |
| 3 | `raw_resume_after` | optional [`DeliveryPoint`](#deliverypoint) | Acked CAN sources only: last raw-frame message the server has. |
| 4 | `operations` | repeated [`OperationDefinition`](#operationdefinition) | The operations file's named operations for this component's devices; the source checks them. |

### DeliveryPoint

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `session_id` | `string` | The session of the last batch the server has. |
| 2 | `sequence` | `uint64` | The sequence of the last batch the server has. |

### PublishTelemetryRequest

Request of `ComponentService.PublishTelemetry`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `batch` | *oneof item* [`TelemetryBatch`](#telemetrybatch) | A telemetry batch. |
| 2 | `catalog_update` | *oneof item* [`CatalogUpdate`](#catalogupdate) | Always before the first batch that uses the new channel. |
| 3 | `binding` | [`SourceBinding`](#sourcebinding) | First message of the stream only. |

### PublishTelemetryResponse

Response of `ComponentService.PublishTelemetry`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `ack` | *oneof item* [`Ack`](#ack) | Cumulative acknowledgement. |

### Ack

Cumulative: every message on this stream (batches on PublishTelemetry, raw-frame messages on PublishRawCan) up to and including acked_through has arrived.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `session_id` | `string` | The session being acknowledged. |
| 2 | `acked_through` | `uint64` | Every message of this session on this stream (batches, or raw-frame messages) up to and including this sequence has arrived. |

### PublishRawCanRequest

Request of `ComponentService.PublishRawCan`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `frames` | repeated [`RawCanFrame`](#rawcanframe) | Raw frames, RX and TX. |
| 2 | `session_id` | `string` | The session the frames were read in (the original one when backfilled) |
| 3 | `sequence` | `uint64` | +1 per message, set by the sender, never resets within an instance. |
| 4 | `backfill` | `bool` | Re-sent after a reconnect. |
| 5 | `lost` | `uint32` | Raw frames given up at the source since the previous message (unit: frames; exact). On the first. |
| 6 | `binding` | [`SourceBinding`](#sourcebinding) | First message of the stream only. |

### PublishRawCanResponse

Response of `ComponentService.PublishRawCan`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `ack` | *oneof item* [`Ack`](#ack) | Cumulative, on the raw-frame sequence. |

### ReportHealthRequest

Request of `ComponentService.ReportHealth`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `report` | [`HealthReport`](#healthreport) | The health report. |
| 2 | `binding` | [`SourceBinding`](#sourcebinding) | First message of the stream only. |

### ReportHealthResponse

Response of `ComponentService.ReportHealth`.

*(no fields)*

### Heartbeat

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `heartbeat_seq` | `uint64` | +1 per heartbeat on this stream. |

### Query

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `query_id` | `string` | Matches the reply to this query. |
| 2 | `kind` | [`QueryKind`](#querykind) | What sort of event this is. |

### QueryReply

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `query_id` | `string` | The query being answered. |
| 2 | `opaque` | `bytes` | The server never interprets it. |
| 3 | `unknown_kind` | `bool` | The source doesn't serve this kind; opaque is empty. |

### CommandChannelRequest

Request of `ComponentService.CommandChannel`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `result` | *oneof item* [`DispatchResult`](#dispatchresult) | The outcome of a dispatched command. |
| 2 | `settle` | *oneof item* [`SettleUpdate`](#settleupdate) | The settle sequence, when it wasn't known at write time. |
| 3 | `query_reply` | *oneof item* [`QueryReply`](#queryreply) | The reply to a query. |
| 4 | `heartbeat` | *oneof item* [`Heartbeat`](#heartbeat) | About every 1 s. |
| 5 | `binding` | [`SourceBinding`](#sourcebinding) | First message of the stream only. |

### CommandChannelResponse

Response of `ComponentService.CommandChannel`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `dispatch` | *oneof item* [`Dispatch`](#dispatch) | A command to execute. |
| 2 | `cancel` | *oneof item* [`Cancel`](#cancel) | Cancel queued commands. |
| 3 | `query` | *oneof item* [`Query`](#query) | A request for opaque information (e.g. the raw-CAN message list). |
| 4 | `heartbeat` | *oneof item* [`Heartbeat`](#heartbeat) | About every 1 s. |

### GetServerInfoRequest

Request of `DiscoveryService.GetServerInfo`.

*(no fields)*

### GetServerInfoResponse

Response of `DiscoveryService.GetServerInfo`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `server` | [`ServerStatus`](#serverstatus) | The server's status. |

### ListComponentsRequest

Request of `DiscoveryService.ListComponents`.

*(no fields)*

### ListComponentsResponse

Response of `DiscoveryService.ListComponents`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `components` | repeated [`ComponentInfo`](#componentinfo) | MISSING ones have only component_id. |

### ListChannelsRequest

Request of `DiscoveryService.ListChannels`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `component_ids` | repeated `string` | Limit to these components (or set all_components) |
| 2 | `all_components` | `bool` | Every component, including later ones; component_ids must then be empty. Empty component_ids without it -> INVALID_ARGUMENT. |

### ChannelEntry

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `key` | `string` | The channel key. |
| 2 | `component_id` | `string` | The component that owns the channel. |
| 3 | `device_id` | `string` | The channel's device. |
| 4 | `info` | [`ChannelInfo`](#channelinfo) | The channel's catalog entry. |

### ListChannelsResponse

Response of `DiscoveryService.ListChannels`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `channels` | repeated [`ChannelEntry`](#channelentry) | Every matching channel. |

### ListCommandsRequest

Request of `DiscoveryService.ListCommands`.

*(no fields)*

### CommandEntry

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `component_id` | `string` | The route: the component that executes it. |
| 2 | `target` | `string` | The device the operation acts on. |
| 3 | `info` | [`CommandInfo`](#commandinfo) | The operation's catalog entry. |

### ListCommandsResponse

Response of `DiscoveryService.ListCommands`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `commands` | repeated [`CommandEntry`](#commandentry) | Every command route the server offers. |

### WatchCatalogRequest

Request of `DiscoveryService.WatchCatalog`.

*(no fields)*

### WatchCatalogResponse

Response of `DiscoveryService.WatchCatalog`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `reset` | `bool` | True: full current state follows. |
| 2 | `registered` | *oneof item* [`ComponentInfo`](#componentinfo) | A component registered or re-registered (full replacement). |
| 3 | `update` | *oneof item* [`CatalogUpdate`](#catalogupdate) | Channels added to a component's catalog. |
| 4 | `burst_end` | `bool` | True: the full state that followed reset is complete (sent alone, with no item) |

### WatchComponentStatusRequest

Request of `DiscoveryService.WatchComponentStatus`.

*(no fields)*

### WatchComponentStatusResponse

Response of `DiscoveryService.WatchComponentStatus`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `reset` | `bool` | True: the full current state follows. |
| 2 | `status` | *oneof item* [`ComponentStatus`](#componentstatus) | A component's status changed. |
| 3 | `server` | *oneof item* [`ServerStatus`](#serverstatus) | Server status changed. |
| 4 | `heartbeat` | *oneof item* [`Heartbeat`](#heartbeat) | Sent every 1 s, so a dead stream can be told from a quiet one. |
| 5 | `node` | *oneof item* [`NodeStatus`](#nodestatus) | A computer's status changed. |
| 6 | `burst_end` | `bool` | True: the full state that followed reset is complete (sent alone, with no item) |

### GetSnapshotRequest

Request of `TelemetryService.GetSnapshot`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `keys` | repeated `string` | These channels. |
| 2 | `subsystems` | repeated `string` | And every channel of every device tagged with these subsystems. |
| 3 | `all` | `bool` | Every channel; keys and subsystems must then be empty. All three empty -> INVALID_ARGUMENT. |

### GetSnapshotResponse

Response of `TelemetryService.GetSnapshot`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `revision` | `uint64` | Subscribe from this revision to get every later batch. |
| 2 | `boot_id` | `string` | Pass to `SubscribeTelemetry`. |
| 3 | `entries` | repeated [`SnapshotEntry`](#snapshotentry) | One entry per channel. |

### SubscribeTelemetryRequest

Request of `TelemetryService.SubscribeTelemetry`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `keys` | repeated `string` | Unknown keys are accepted and listed in pending_keys until they appear. |
| 2 | `from_revision` | optional `uint64` | Absent: from now; N: every batch after revision N still kept (0: from the oldest kept) |
| 3 | `boot_id` | `string` | Required with from_revision: a different boot -> FAILED_PRECONDITION, take a new snapshot. |
| 4 | `all` | `bool` | Every channel; keys must then be empty. Empty keys without all -> INVALID_ARGUMENT. |

### SubscribeTelemetryResponse

Response of `TelemetryService.SubscribeTelemetry`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `stream_seq` | `uint64` | +1 per message on this stream; a skip means this stream lost something. |
| 2 | `revision` | `uint64` | Resume point; a message with no batch repeats the last revision sent. |
| 3 | `batch` | *oneof item* [`TelemetryBatch`](#telemetrybatch) | Cut down to the subscribed keys; batch.backfill = re-sent late, slot in by sample time. |
| 4 | `gap` | *oneof item* [`Gap`](#gap) | Data is missing (sent before the next batch). |
| 5 | `pending_keys` | repeated `string` | The asked-for keys that don't exist yet; the full current list on every message. |

### WatchChannelStatusRequest

Request of `TelemetryService.WatchChannelStatus`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `keys` | repeated `string` | Unknown keys are accepted and listed in pending_keys until they appear. |
| 2 | `all` | `bool` | Every channel; keys must then be empty. Empty keys without all -> INVALID_ARGUMENT. |

### WatchChannelStatusResponse

Response of `TelemetryService.WatchChannelStatus`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `reset` | `bool` | True: the full current status set follows. |
| 2 | `statuses` | repeated [`ChannelStatus`](#channelstatus) | Changed (or, on reset, all) statuses. |
| 3 | `burst_end` | `bool` | True: the full state that followed reset is complete (sent alone, with no statuses) |
| 4 | `pending_keys` | repeated `string` | The asked-for keys that don't exist yet; the full current list on every message. |

### SubscribeRawCanRequest

Request of `TelemetryService.SubscribeRawCan`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `component_ids` | repeated `string` | Limit to these components (or set all_components) |
| 2 | `from_position` | optional `uint64` | Absent: from now; N: every frame after N still kept (0: from the oldest kept) |
| 3 | `boot_id` | `string` | Required with from_position: a different boot, or N > 0 older than the 30 s resume buffer -> FAILED_PRECONDITION. |
| 4 | `all_components` | `bool` | Every component, including later ones; component_ids must then be empty. Empty component_ids without it -> INVALID_ARGUMENT. |

### SubscribeRawCanResponse

Response of `TelemetryService.SubscribeRawCan`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `stream_seq` | `uint64` | +1 per message on this stream. |
| 2 | `frames` | repeated [`RawCanFrame`](#rawcanframe) | Batched about every 50 ms; RX and TX. |
| 3 | `backfill` | `bool` | Re-sent frames that arrived late; within a component place them by instance, then frame_seq (ties by received_unix), across components by received_unix. |
| 4 | `position` | `uint64` | Position of the last frame in this message (a message with no frames repeats the last position sent); pass it as from_position to resume. |
| 5 | `gap` | [`Gap`](#gap) | Frames missing before this message (unit FRAMES): OUTAGE or LOST_AT_SOURCE from the source's lost,. |

### GetHistoryRequest

Request of `TelemetryService.GetHistory`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `keys` | repeated `string` | Channel keys `component/device/channel`. |
| 2 | `since_unix` | `double` | Sample time; only samples that arrived in the last 10 min are kept (replay: ask within the replay's times) |
| 3 | `max_points` | optional `uint32` | Above this many points per channel, the server decimates (min/max per bucket); absent: the server's maximum; 0 or above it -> INVALID_ARGUMENT. |

### GetHistoryResponse

Response of `TelemetryService.GetHistory`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `channels` | repeated [`ChannelHistory`](#channelhistory) | One history per requested key. |

### ListErrorsRequest

Request of `TelemetryService.ListErrors`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `component_ids` | repeated `string` | Limit to these components (or set all_components) |
| 2 | `active_only` | `bool` | Return only errors that are active now. |
| 3 | `all_components` | `bool` | Every component, including later ones; component_ids must then be empty. Empty component_ids without it -> INVALID_ARGUMENT. |

### ListErrorsResponse

Response of `TelemetryService.ListErrors`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `errors` | repeated [`BoardError`](#boarderror) | Matching board errors. |

### WatchErrorsRequest

Request of `TelemetryService.WatchErrors`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `component_ids` | repeated `string` | Limit to these components (or set all_components) |
| 2 | `all_components` | `bool` | Every component, including later ones; component_ids must then be empty. Empty component_ids without it -> INVALID_ARGUMENT. |

### WatchErrorsResponse

Response of `TelemetryService.WatchErrors`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `reset` | `bool` | True: the full current error list follows. |
| 2 | `errors` | repeated [`BoardError`](#boarderror) | Changed (or, on reset, all) board errors. |
| 3 | `burst_end` | `bool` | True: the full state that followed reset is complete (sent alone, with no errors) |

### RecordingPosition

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `boot_id` | `string` | The server boot. |
| 2 | `recording_seq` | `uint64` | +1 per recording item, per server boot. |

### SubscribeRecordingRequest

Request of `RecordingService.SubscribeRecording`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `logger_id` | `string` | The Logger's ID. |
| 2 | `component_ids` | repeated `string` | Limit to these components (or set all_components) |
| 3 | `resume_after` | optional [`RecordingPosition`](#recordingposition) | Absent: from now; recording_seq N: every item after N still kept (0: from the oldest kept); too old or another boot -> starts with a RESYNC gap. |
| 4 | `all_components` | `bool` | Every component, including later ones; component_ids must then be empty. Empty component_ids without it -> INVALID_ARGUMENT. |

### CommandEvent

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `at_unix` | `double` | When it happened. |
| 2 | `request` | *oneof request_kind* [`CommandRequest`](#commandrequest) | A named command. |
| 4 | `raw_send` | *oneof request_kind* [`SendRawCanRequest`](#sendrawcanrequest) | A raw CAN send (test mode) |
| 5 | `raw_sequence` | *oneof request_kind* [`SendRawCanSequenceRequest`](#sendrawcansequencerequest) | A scripted raw CAN sequence (test mode) |
| 3 | `receipt` | [`CommandReceipt`](#commandreceipt) | Absent on a refusal. |
| 6 | `refused` | [`CommandRefused`](#commandrefused) | Set only on a COMMAND_REFUSED event. |

### CommandRefused

What Orion refused, and why (EVENT_KIND_COMMAND_REFUSED).

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `rpc_code` | `uint32` | The Connect/gRPC code number returned, e.g. 9 = FAILED_PRECONDITION. |
| 2 | `reason` | [`CommandReason`](#commandreason) | The refusal reason sent in the error's CommandRefusal. |
| 3 | `detail` | `string` | Optional, for people. |
| 4 | `operator_id` | `string` | The station that sent the request. |
| 5 | `target` | `string` | The device (named command) or target component (raw send) |

### ArmEvent

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `at_unix` | `double` | When it happened. |
| 2 | `state` | [`ArmState`](#armstate) | The arm state after the change. |
| 3 | `action` | [`ArmAction`](#armaction) | What happened to the arm. |
| 4 | `requested_by` | `string` | The station that caused the change. |

### SubscribeRecordingResponse

Response of `RecordingService.SubscribeRecording`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `position` | [`RecordingPosition`](#recordingposition) | Resume after this position if the stream breaks. |
| 2 | `batch` | *oneof item* [`TelemetryBatch`](#telemetrybatch) | Live and backfill. |
| 4 | `gap` | *oneof item* [`Gap`](#gap) | Data is missing, with a reason. |
| 5 | `registered` | *oneof item* [`ComponentInfo`](#componentinfo) | A component registered or re-registered. |
| 6 | `catalog_update` | *oneof item* [`CatalogUpdate`](#catalogupdate) | Channels added to a component. |
| 7 | `component_status` | *oneof item* [`ComponentStatus`](#componentstatus) | A component's state changed. |
| 8 | `command` | *oneof item* [`CommandEvent`](#commandevent) | A command request or receipt. |
| 9 | `arm` | *oneof item* [`ArmEvent`](#armevent) | An arm change. |
| 10 | `server` | *oneof item* [`ServerStatus`](#serverstatus) | Server status changed. |
| 11 | `event` | *oneof item* [`Event`](#event) | A server journal event. |
| 12 | `channel_status` | *oneof item* [`ChannelStatus`](#channelstatus) | A channel's state changed (LIVE, STALE, INVALID, NO_DATA); changes only. |

### ReportLoggerStatusRequest

Request of `RecordingService.ReportLoggerStatus`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `status` | [`LoggerStatus`](#loggerstatus) | The Logger's status. |

### ReportLoggerStatusResponse

Response of `RecordingService.ReportLoggerStatus`.

*(no fields)*

### SubmitCommandRequest

Request of `CommandService.SubmitCommand`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `command` | [`CommandRequest`](#commandrequest) | The command to submit. |

### SubmitCommandResponse

Response of `CommandService.SubmitCommand`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `receipt` | [`CommandReceipt`](#commandreceipt) | `ACCEPTED`, or the existing state for a repeated `request_id`; Orion refusing the request is an RPC error instead. |

### WatchCommandRequest

Request of `CommandService.WatchCommand`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `request_id` | `string` | The command to watch. |

### WatchCommandResponse

Response of `CommandService.WatchCommand`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `receipt` | [`CommandReceipt`](#commandreceipt) | The stream ends after final = true. |

### ListRawCanMessagesRequest

Request of `CommandService.ListRawCanMessages`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `target_component` | `string` | The CAN source to ask. |

### ListRawCanMessagesResponse

Response of `CommandService.ListRawCanMessages`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `messages` | repeated [`RawCanMessageSpec`](#rawcanmessagespec) | Every message this CAN source can encode. |

### SendRawCanRequest

Request of `CommandService.SendRawCan`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `request_id` | `string` | One per send; re-sends reuse it. |
| 2 | `operator_id` | `string` | The station sending. |
| 3 | `arm_token` | `string` | Unused in test mode (raw sends are refused in ops). |
| 4 | `target_component` | `string` | The CAN source whose bus to use. |
| 5 | `reason` | `string` | Required; recorded. |
| 6 | `ttl_ms` | optional `uint32` | Absent = 5000; 0 or above 5000 refused. |
| 7 | `send` | [`RawCanSend`](#rawcansend) | The frame, by message or as exact bytes. |

### SendRawCanResponse

Response of `CommandService.SendRawCan`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `receipt` | [`CommandReceipt`](#commandreceipt) | ACCEPTED (or the existing state for a repeated request_id); watch the outcome with WatchCommand. |

### SendRawCanSequenceRequest

Request of `CommandService.SendRawCanSequence`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `request_id` | `string` | One per sequence; re-sends reuse it. |
| 2 | `operator_id` | `string` | The station sending. |
| 3 | `target_component` | `string` | The CAN source whose bus to use. |
| 4 | `reason` | `string` | Why; required and recorded. |
| 5 | `steps` | repeated [`RawCanStep`](#rawcanstep) | The timed steps, in order. |
| 6 | `ttl_ms` | optional `uint32` | Bounds the first step only; absent = 5000; 0 or above 5000 refused. |

### SendRawCanSequenceResponse

Response of `CommandService.SendRawCanSequence`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `receipt` | [`CommandReceipt`](#commandreceipt) | ACCEPTED; it ends DISPATCHED when every step was written, or FAILED/UNKNOWN otherwise. |

### ArmRequest

Request of `ArmingService.Arm`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `operator_id` | `string` | The station arming. |
| 2 | `duration_ms` | `uint32` | Required: 1 to max_arm_ms; 0 or above max_arm_ms -> INVALID_ARGUMENT. |
| 3 | `reason` | `string` | Why the operator is arming; shown and recorded. |

### ArmResponse

Response of `ArmingService.Arm`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `arm_token` | `string` | Carry this in critical commands and heartbeats. |
| 2 | `state` | [`ArmState`](#armstate) | The arm state after arming. |

### ArmHeartbeatRequest

Request of `ArmingService.ArmHeartbeat`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `arm_token` | `string` | The arm to keep alive. |

### ArmHeartbeatResponse

Response of `ArmingService.ArmHeartbeat`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `state` | [`ArmState`](#armstate) | No heartbeat for 2 s -> disarmed. |

### DisarmRequest

Request of `ArmingService.Disarm`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `arm_token` | `string` | The arm to end. |

### DisarmResponse

Response of `ArmingService.Disarm`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `state` | [`ArmState`](#armstate) | The arm state after disarming. |

### ForceDisarmRequest

Request of `ArmingService.ForceDisarm`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `operator_id` | `string` | The operator whose arm to end. |
| 2 | `reason` | `string` | Why; recorded loudly. |
| 3 | `requested_by` | `string` | The station forcing the disarm. |

### ForceDisarmResponse

Response of `ArmingService.ForceDisarm`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `state` | [`ArmState`](#armstate) | The arm state after the forced disarm. |
| 2 | `was_armed` | `bool` | False: nobody held the arm (not an error) |

### WatchArmStateRequest

Request of `ArmingService.WatchArmState`.

*(no fields)*

### WatchArmStateResponse

Response of `ArmingService.WatchArmState`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `arms` | repeated [`ArmState`](#armstate) | Always the full set. |

### Event

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `event_seq` | `uint64` | +1 per event within the operations session; continues across server restarts. |
| 2 | `at_unix` | `double` | When it happened. |
| 3 | `kind` | [`EventKind`](#eventkind) | What sort of event. |
| 4 | `subsystem` | optional `string` | Absent: a server-wide event (passes every subsystem filter) |
| 5 | `component_id` | `string` | The component involved, if any. |
| 6 | `operator_id` | `string` | Who caused it, when a station did. |
| 7 | `text` | `string` | For people. |
| 8 | `command` | [`CommandEvent`](#commandevent) | For `COMMAND` events: the request (first event) and receipt. |
| 9 | `arm` | [`ArmEvent`](#armevent) | For `ARM` events: the arm change. |
| 10 | `zero_offset` | [`ZeroOffset`](#zerooffset) | For `ZERO_OFFSET` events: the new offset. |
| 11 | `error` | [`BoardError`](#boarderror) | For `ERROR` events: the error that appeared or cleared. |

### ZeroOffset

A shared zero offset for one channel. Apps subtract it for display; raw data never changes.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `key` | `string` | The channel. |
| 2 | `offset` | `double` | In the channel's unit. |
| 3 | `set_by` | `string` | Operator_id. |
| 4 | `set_unix` | `double` | When the offset was set. |

### WatchEventsRequest

Request of `EventService.WatchEvents`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `from_seq` | optional `uint64` | Absent: live from now; N: every event after N (0: the whole operations session), then live. |
| 2 | `kinds` | [`EventKindFilter`](#eventkindfilter) | Absent: every kind. |
| 3 | `subsystems` | [`StringFilter`](#stringfilter) | Absent: every subsystem; server-wide events always pass. |

### EventKindFilter

A filter on event kinds: only these. Absent where it's used: not filtered. An empty list is refused (INVALID_ARGUMENT).

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `kinds` | repeated [`EventKind`](#eventkind) | The kinds to keep; at least one. |

### StringFilter

A filter on names (subsystems, hosts, process names): only these. Absent where it's used: not filtered. An empty list is refused (INVALID_ARGUMENT).

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `values` | repeated `string` | The names to keep; at least one. |

### WatchEventsResponse

Response of `EventService.WatchEvents`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `event` | [`Event`](#event) | The next event. |

### PostEventRequest

Request of `EventService.PostEvent`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `kind` | [`EventKind`](#eventkind) | MARKER only, from apps. |
| 2 | `text` | `string` | The marker or note text, e.g. `test start`. |
| 3 | `operator_id` | `string` | The station posting it. |
| 4 | `subsystem` | optional `string` | Absent: a server-wide marker. |

### PostEventResponse

Response of `EventService.PostEvent`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `event_seq` | `uint64` | The event's number (+1 per event within the operations session; continues across server restarts). |

### SetZeroOffsetRequest

Request of `EventService.SetZeroOffset`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `key` | `string` | The channel. |
| 2 | `offset` | `double` | New offset in the channel's unit (0 clears it). |
| 3 | `operator_id` | `string` | The station setting it. |

### SetZeroOffsetResponse

Response of `EventService.SetZeroOffset`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `zero_offset` | [`ZeroOffset`](#zerooffset) | The offset now in force. |

### ListZeroOffsetsRequest

Request of `EventService.ListZeroOffsets`.

*(no fields)*

### ListZeroOffsetsResponse

Response of `EventService.ListZeroOffsets`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `zero_offsets` | repeated [`ZeroOffset`](#zerooffset) | Every current zero offset. |

### LogRecord

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `at_unix` | `double` | When it was logged. |
| 2 | `level` | [`LogLevel`](#loglevel) | Severity. |
| 3 | `host` | `string` | Computer the record came from. |
| 4 | `role` | [`Role`](#role) | Role of the process that wrote it. |
| 5 | `name` | `string` | Component_id, logger_id or app name. |
| 6 | `instance_id` | `string` | Process instance that wrote it. |
| 7 | `message` | `string` | The message. |
| 8 | `attrs` | map&lt;`string`, `string`&gt; | Structured details (sid, error code, ...). |
| 9 | `seq` | `uint64` | Assigned by the server when stored; +1 per record within the operations session; continues across server restarts. |
| 10 | `record_seq` | `uint64` | Set by the process: +1 per record within its instance; (instance_id, record_seq) is the de-duplication key. |

### ShipLogsRequest

Request of `LogService.ShipLogs`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `records` | repeated [`LogRecord`](#logrecord) | A batch of records from this process. |

### ShipLogsResponse

Response of `LogService.ShipLogs`.

*(no fields)*

### LogFilter

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `since_unix` | optional `double` | Absent: no lower bound. |
| 2 | `until_unix` | optional `double` | Absent: no upper bound. |
| 3 | `hosts` | [`StringFilter`](#stringfilter) | Absent: every host. |
| 4 | `names` | [`StringFilter`](#stringfilter) | Absent: every process (component_id, logger_id or app name) |
| 5 | `min_level` | optional [`LogLevel`](#loglevel) | Absent: every level. |

### QueryLogsRequest

Request of `LogService.QueryLogs`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `filter` | [`LogFilter`](#logfilter) | Which records. |
| 2 | `limit` | optional `uint32` | At most this many records, oldest first; absent: the server's maximum; 0 or above it -> INVALID_ARGUMENT. |

### QueryLogsResponse

Response of `LogService.QueryLogs`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `records` | repeated [`LogRecord`](#logrecord) | Matching records, oldest first. |
| 2 | `more` | `bool` | True: more records matched than were returned. |

### WatchLogsRequest

Request of `LogService.WatchLogs`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `filter` | [`LogFilter`](#logfilter) | Which records. |
| 2 | `after_seq` | optional `uint64` | Absent: live from now; N: every stored record after N (0: the whole operations session), then live. |

### WatchLogsResponse

Response of `LogService.WatchLogs`.

| # | Field | Type | Meaning |
| --- | --- | --- | --- |
| 1 | `record` | [`LogRecord`](#logrecord) | The next matching record. |

### QueryKind

What a Query asks a source for. UNSPECIFIED is answered with unknown_kind.

| Value | Number | Meaning |
| --- | --- | --- |
| `QUERY_KIND_UNSPECIFIED` | 0 | Not set; answered with unknown_kind. |
| `QUERY_KIND_RAW_CAN_MESSAGES` | 1 | Every message the CAN source can encode (for ListRawCanMessages) |

### ArmAction

What happened to an arm. UNSPECIFIED is invalid.

| Value | Number | Meaning |
| --- | --- | --- |
| `ARM_ACTION_UNSPECIFIED` | 0 | Not set; invalid. |
| `ARM_ACTION_ARM` | 1 | A station took the arm. |
| `ARM_ACTION_EXTEND` | 2 | The holder armed again: same token, new end time. |
| `ARM_ACTION_DISARM` | 3 | The holder ended it. |
| `ARM_ACTION_FORCE_DISARM` | 4 | Another station ended it. |
| `ARM_ACTION_EXPIRED` | 5 | Its duration ran out, or 2 s passed with no heartbeat. |
| `ARM_ACTION_SERVER_RESTARTED` | 6 | The server restarted; arms are not kept across restarts. |

### EventKind

| Value | Number | Meaning |
| --- | --- | --- |
| `EVENT_KIND_UNSPECIFIED` | 0 | Not set; invalid. |
| `EVENT_KIND_COMMAND` | 1 | A command request or receipt (with station and outcome) |
| `EVENT_KIND_ARM` | 2 | An arm, disarm, forced disarm or expiry. |
| `EVENT_KIND_COMPONENT_STATE` | 3 | ONLINE / OFFLINE / ... changes. |
| `EVENT_KIND_CONNECTION` | 4 | Clients and Loggers connecting and leaving. |
| `EVENT_KIND_ERROR` | 5 | Board errors appearing and clearing. |
| `EVENT_KIND_ZERO_OFFSET` | 6 | A zero offset was set or cleared. |
| `EVENT_KIND_MARKER` | 7 | Test start/end, notes. |
| `EVENT_KIND_CLOCK` | 8 | A device's clock sync state or offset changed. |
| `EVENT_KIND_COMMAND_REFUSED` | 9 | Orion refused a command request (CommandEvent.refused: code, reason, station, target); nothing was dispatched. |

### LogLevel

| Value | Number | Meaning |
| --- | --- | --- |
| `LOG_LEVEL_UNSPECIFIED` | 0 | Not set; treated as `INFO`. |
| `LOG_LEVEL_DEBUG` | 1 | Detail for developers. |
| `LOG_LEVEL_INFO` | 2 | Normal operation. |
| `LOG_LEVEL_WARN` | 3 | Something unusual that doesn't stop work. |
| `LOG_LEVEL_ERROR` | 4 | A failure. |

