# 12. Open questions

> [!WARNING]
> **Draft.** This chapter is part of the draft Orion v1 specification. It has not been reviewed or approved, and anything in it may change.

Status: **Draft**

**Open** questions (`OQ-n`): OQ-1 to OQ-20 were for the meeting on **Thursday 26 November 2026** and are all settled (§12.4 to §12.6); OQ-21 to OQ-29 were raised and settled on 29 November 2026 (§12.7), and the questions from checking the draft against the decisions, the tracker and the code were settled the same day (§12.8). The behaviour review's questions were settled on 30 November 2026 (§12.9). Most earlier questions were settled on 25 November by applying the requirements draft (§12.4). **Considering** items (`C-n`) are proposals not yet agreed. **Deferred** items are deliberately out of v1.

## 12.1 Open

No design questions are open. The questions for the 26 November meeting were settled (§12.5), those raised the next day too (§12.6), and the nine raised by checking this draft against the decisions and the code on 29 November 2026 were settled the same day (§12.7), as were the questions from the cross-check against the tracker and the merged code (§12.8). The behaviour review's questions were settled on 30 November 2026 (§12.9).

What's still waiting is agreement from the owners:

- **Proposed numbers** from the requirements draft, used as given until the owning subsystem agrees (ADR-046): the 5 s command TTL (also its maximum), the 2000 ms confirmation timeout, 2 s staleness default, 3 s LTT no-signal, 500 ms p95 latency, the 2-minute local-mode cold start, and the display and alert times.
- **Moving ORN-DAQ-07, ORN-AV-05 and ORN-AV-06 under Data Studio** (ADR-045), for the requirements author.

## 12.2 Considering

| # | Proposal in this draft |
| --- | --- |
| C-2 | A newer command for the same device replaces an older unwritten one, which ends `FAILED "superseded"` |
| C-3 | Every request carries an `Orion-Api-Version` header |
| C-4 | New config key names (`journal_dir`, `log_dir`, `history_s`, `state_file`, `[server.pad_link]`, `[logger]`, `[replay]`, `[omnibus]`, the operations file's keys) |
| C-5 | The exact unit list |
| C-8 | Bandwidth cap default (4000 kbps per subscriber over the pad link) |
| C-9 | Unix domain sockets (Linux, macOS) or named pipes (Windows) for links between processes on the same computer, adopted only if the Pi benchmark fails over loopback TCP; the contract and handlers don't change ([§3.9](03-design-doc.md#39-transport-and-connections), ADR-023) |
| C-10 | A bit/name table for the RLCS error code, agreed with the RLCS team. Until then it's the number channel `error-code` (unit `counts`); with the table, an error-set channel (ADR-036) is added beside it (§8.3) |
| C-11 | RSSI and LQI as channels `rssi` and `lqi` on each LTT ground station's device, if its board reports them in its status messages; which message and fields, to be confirmed with avionics (§8.1.2 rule 10, ORN-TEL-04) |
| C-12 | Put the operations session's ID on the wire (for example in `Hello` and `ServerStatus`), so a client resuming `WatchEvents` or `WatchLogs` can tell when an operator started a new operations session (`orion-ctl new-session`) and restart from the beginning; until then a resume across a new session isn't detected (§2.5, §5.14, §5.16) |

## 12.3 Deferred

- RLCS v4 (a GLS on Ethernet).
- Real operator identity and permissions (the requirements draft also puts user accounts out of scope).
- Data from altimeters with their own apps (an open question in the requirements draft).
- Control locks: a call such as `AcquireCommandPermission`, and a screen that tells every server who may command a given setup (suggested in the requirements draft's open questions). v1 has no locks (§12.5); a lock call would be a new, additive RPC.
- Payload logging enable and SD clear over CAN: added only if payload asks for them in the subsystem form ([Appendix C](appendix-c-requirements.md#c1-answers-and-later-decisions-on-the-open-questions)).

## 12.4 Settled on 25 November 2026

| Earlier question | Settled by |
| --- | --- |
| OQ-1 CAN delivery | DAQ and CAN both acked with a 30 s backfill and resume, for source → server data only; commands never backfilled (ADR-018; changed 27 November 2026, after the meeting had made CAN live only) |
| OQ-2 Commands over LTT | Routes, with the operator naming `via` (ADR-021); local mode in `ops` may command (ADR-007); abort messages are named operations (ADR-035) |
| OQ-3 RLCS switch path | Removed from Orion (ADR-006); ground QD301/ignition is auto-sequencing, outside software (§12.5) |
| OQ-5 RLCS-owned actuators | Refused in ops whatever the client sends (ADR-006) |
| OQ-6 Cross-device time | Anchored clocks and recorded offsets (ADR-014), with the target set from measurements (§12.5) |
| OQ-7 Central diagnostic logs | Shipped to the server (ADR-040) |
| OQ-8 Raw and scripted senders | Test only, plus `SendRawCanSequence` (ADR-042) |
| OQ-9 Command visibility | The event journal (ADR-037), with no control locks in v1 (§12.5) |
| OQ-10 Named operations and subsystems | The operations file (ADR-035); error history (ADR-036) |
| OQ-12 Event-log contents | ADR-037 and ADR-038 |
| OQ-13 Owners for export, history, dumps | Data Studio (ADR-045); recent history and persistence (ADR-039) |
| C-6 RLCS switch transport | Moot (ADR-006) |
| C-7 Omnibus adapter role name | `omnibus` (ADR-044) |

## 12.5 Settled at the meeting on 26 November 2026

| Question | Settled by |
| --- | --- |
| USB debug connections in ops | Two-way, under the same rules as every route (ADR-008) |
| Launch App modes | An always-on client plus one local mode (own server in `ops` or `test`, chosen sources) replacing standalone and bench (ADR-007) |
| Who records | One Logger on the EGSE PC and one per Launch App, both recording everything; every CAN source also keeps its own `.canlog`. Loggers don't record raw frames; the `.canlog` is the raw record (ADR-019, ADR-038) |
| CAN delivery | Acked like DAQ: 30 s backfill and resume for everything source → server (batches, raw frames for the CAN log view, write results); nothing server → source is backfilled; final states never change (ADR-018; changed 27 November 2026) |
| OQ-17: CAN re-sending non-action data (e.g. status frames) after a reconnect | Yes: all source → server data is backfilled, including the status that confirms commands (ADR-018; changed 27 November 2026) |
| OQ-14: QD301 and ignition from the ground | Auto-sequencing: completely outside software's scope and ownership. Orion stays read-only for RLCS and refuses the RLCS-owned actuators in ops (ADR-006) |
| OQ-4: the LTT respin, the station count, the binary format | The respin uses a USB debug board, so the binary LTT format is dropped from v1; more than one ground station, one source each (ADR-005) |
| OQ-11: RLCS on the pad link | RLCS shares it: the low-priority marking, the per-subscriber cap and the RLCS acceptance test under full load are required; the cap value (C-8) is set from measurements (ADR-041) |
| OQ-15: control locks | None in v1: the event journal plus the single arm; revisit after v1 if operators ask (ADR-037) |
| OQ-16: cross-device alignment target | Measure first: 2 ms stays proposed; offsets are measured at the first integration test, and the target is set from them (ADR-014) |
| Settle-time default | `confirm_settle_ms` keeps its 200 ms default and can always be set per actuator; mocks reply after it (ADR-020, ADR-027) |
| Fake-source data | `SIMULATED`, and refused in ops, like mock and replay (ADR-027) |
| Leaving local mode | The app lists the local sources and the operator chooses, per source, back to the pad or stop (ADR-007) |
| Telling outage loss from queue overflow | `lost` in the first batch after a (re)registration is an `OUTAGE` gap; any other `lost` is `LOST_AT_SOURCE`; no extra field (§5.5.4, ADR-018) |
| Omnibus adapter delivery | No backfill: none of its components is acked, whatever its kind. After a reconnect it sends live data only and reports what it couldn't send in `lost`, and `backfill_window_s` in its file is an error (§8.6.2 rule 4, ADR-044; changed 29 November 2026, §12.8. Earlier, each component followed its native source) |

## 12.6 Settled on 27 November 2026 (after the meeting)

| Question | Settled by |
| --- | --- |
| OQ-18: should apps pre-select a CAN priority, and may the operations file suggest one? | Apps pre-select the first `msg_prio` entry (`HIGHEST`), exactly as Omnibus's CAN sender does; the operations file can't suggest one (ADR-047; corrected 27 November) |
| OQ-19: should the server check `prio` against allowed values? | No, presence only: apps offer `prio` as a choice from the RocketCAN `msg_prio` definitions, so they only send valid names (ADR-047) |
| C-1: how much recording history the server keeps for resuming Loggers (was a 120 s proposal) | 30 s, the same backfill window as the other client streams (ADR-048) |
| OQ-20: should the catalog advertise allowed priorities for commands? | No: apps take the allowed values from the RocketCAN `msg_prio` definitions, as Omnibus's dashboard does from Parsley; `RawCanMessageSpec.prios` for raw sends is unchanged (ADR-047; corrected 27 November) |

## 12.7 Settled on 29 November 2026

| Question | Settled by |
| --- | --- |
| OQ-21: is the RLCS source acked? | No, the same as Omnibus: its RLCS source publishes each packet over ZMQ with no acks, sequence numbers or re-sends. RLCS sends live data after a reconnect; the outage shows as `STALE`/`OFFLINE`, and the packets it read but couldn't send are reported in `lost` (`LOST_UNIT_PACKETS`) on its first batch after re-registering, which recordings show as an `OUTAGE` gap with a count (§5.5.4, §12.8). Acked delivery stays DAQ and CAN only (ADR-018, §8.3) |
| OQ-22: should recordings hold channel state changes? | Yes: the recording stream gains `channel_status` (changes only), so a recording shows what operators saw marked stale, and when, as the server judged it. Omnibus never logged staleness (its dashboard worked it out); Orion records it because the server makes the judgement (§5.8, §5.9) |
| OQ-23: one server-reconnect backoff or two? | Two policies on one helper: server reconnect (sources and clients) 0.5, 1, 2, 4, then every 5 s; hardware reconnect 1, 2, 4, 8, then every 10 s. The short server cap keeps a source's reconnect well inside its 30 s backfill window (§2.5, §5.6, §7.9, §9.1) |
| OQ-24: `orion version` or `orion --version`? | `--version` / `-v` and `--help` / `-h`, as merged in universe (28 November 2026). `--version` prints the build version and the API version (`orion 1.0.0 (api v1)`), the build version alone until the contract exists; `orion version` is bad arguments (§6.1, ADR-002) |
| OQ-25: how is raw-frame loss reported? | Explicitly, as for telemetry: `PublishRawCanRequest.lost` (frames given up at the source; `OUTAGE` on the first message after a registration, otherwise `LOST_AT_SOURCE`), and a per-raw-view-subscriber buffer (500 ms) whose overflow is `LOST_IN_TRANSIT`. Open views get `SubscribeRawCanResponse.gap` and mark the hole (§5.5.4, §5.6, §5.12.2, §5.16, §9.2a) |
| OQ-26: what does the raw view's `position` count? | One server-wide counter per boot: +1 per raw frame the server takes in, from any component, like `revision`; a backfilled frame gets its position on arrival. Also settled: a TX frame carries the `frame_seq` of the last RX frame before the write (its `seq_at_write`), and TX frames sharing a value are ordered by `received_unix` (§5.3, §8.1) |
| OQ-27: a refused command: a `REJECTED` receipt or an RPC error? | Hardware-side behaviour must be clearly distinguishable from Orion API errors. Every Orion refusal, non-compliant or by policy, is an RPC error (`INVALID_ARGUMENT`, `NOT_FOUND`, `PERMISSION_DENIED`, `FAILED_PRECONDITION`), never a receipt, and is posted as a `COMMAND_REFUSED` event for every station. `REJECTED` is removed; a receipt means the command entered the hardware path (§5.10 rule 0, §5.13, ADR-020) |
| OQ-28: `backfill_window_s` in a role that isn't acked? | An error: `orion.backfill_window_s: only for acked sources (daq, can)`, in the spirit of strict keys (§6.4, §6.15). The `orion omnibus` file too, since no adapter component is acked (§12.8) |
| OQ-29: raw frames from the Omnibus adapter? | None, as in Omnibus: it publishes only decoded messages, so the adapter never invents raw frames. The CAN log view says "raw frames not available (Omnibus adapter)"; the parsley terminal stays the raw view until each link moves to a native source (§8.6.2 rule 4a) |

## 12.8 Settled on 29 November 2026 (cross-check)

Questions raised by checking the draft against the decisions, the tracker issues and the merged universe code.

| Question | Settled by |
| --- | --- |
| What does "the session" mean for the event journal, stored logs and board-error history, and does `event_seq` survive a server restart? | A new term, the **operations session**: from the server's first start on a given `journal_dir` until an operator starts a new one (for example `orion-ctl new-session`). "Session" stays one component registration. `Event.event_seq` and `LogRecord.seq` are +1 per item within the operations session and continue across server restarts, so `WatchEvents` and `WatchLogs` resume with no gap (§2.5, §5.3, §5.14, §5.15, §5.16; ADR-036, ADR-037, ADR-040) |
| Does a source that isn't acked (RLCS, fake) report outage loss? | Yes: it counts what it read but couldn't send while disconnected, and reports it in `lost` on its first batch after re-registering, so the first-batch rule makes an `OUTAGE` gap with a count. `LostUnit` gains `LOST_UNIT_PACKETS` for RLCS (§5.4, §5.5.4, §5.6 rule 2a, §8.3, §8.4; ADR-013, ADR-018) |
| What happens to data lost when a source process restarts? | On a registration with a new `instance_id`, the server sends subscribers and Loggers `Gap { reason: RESYNC, count: 0 }` for that component: the amount is unknown (*since 30 November 2026 the count is absent, not 0; §12.9*) (§3.10, §5.5.4, §5.6 rule 4; ADR-018) |
| How do commands confirm through the Omnibus adapter? | The adapter numbers every `CAN/Parsley` message it receives, per component, and puts that number in `source_seqs`; its `Write` returns the current number as `seq_at_write`, so adapter commands confirm with the normal rule (§8.6.1, §8.6.2 rule 5; ADR-044) |
| Does the Omnibus adapter have a read-only mode? | No: per-target ownership (`native_command_devices`) is the only control (§6.14, §8.6.2 rule 5; ADR-044) |
| Is the Omnibus adapter acked, and may its file set `backfill_window_s`? | No backfill at all: none of its components is acked, whatever its kind. After a reconnect it sends live data only and reports loss in `lost`. `backfill_window_s` in the `orion omnibus` file is an error (`orion.backfill_window_s: only for acked sources (daq, can)`). This replaces the earlier rule that adapter components follow their native source's delivery (§3.10, §6.4, §6.14, §6.15, §8.6.2 rule 4, §12.5; ADR-018, ADR-044) |
| What does `RawCanMessageSpec.protected` mean now that raw sends are test-only? | In test mode everything raw is allowed, but apps MUST require a deliberate action (hold-to-confirm, naming the message and target) before sending a protected message, like sensitive operations (LA-ALL-05) (§5.10 rule 8, §9.2a; ADR-042) |
| `file:` replay inside sources, or one `orion replay`? | `orion replay` only. `file:` is only replay's input (`[replay] input`), not a source port, and every source check refuses it: `source.port: file: is for orion replay`. Replay may reuse the CAN driver's file reader internally (§6.3, §6.6, §6.7, §6.11, §8.5; ADR-019, ADR-025) |
| Which way do `internal/config` and the role packages depend on each other? | The spec's direction: role packages import the `internal/config` toolkit, which imports no role; `cmd/orion` holds the roles table (§6.1, §6.13, §7.2, §7.4, §7.13) |
| What does `--verify-config` say for a `type` that isn't a source role? | Its own message: `source.type is "foo", which isn't a source role (can, daq, rlcs, fake); set type = "can"` (§6.2) |
| What does the CAN source do with Parsley-go `Message.Issues`? | A header issue (unknown board type or instance): the frame isn't named; it's counted in `unlisted_board_frames`, kept in the `.canlog` and the raw view, and makes no sample. A field issue: an `UNDECODABLE` problem on that value only (raw form in `texts`) (§8.1.2 rule 3a, §8.1.4) |
| Coverage: branch or statement? | Branch coverage, per ORN-SW-09: 85% overall and 100% on command encoding and routing, measured in CI with a branch-coverage tool (for example `gobco`); statement coverage may still be printed as a quick indicator (ADR-033, §11.1) |
| RLCS channels: derived values, and an error set with no names? | Channels are one per key of the parsed packet, including Omnibus's derived values (heater thermistor temperatures, heater resistances, thermistor voltages in volts) and the heater kelvin voltages. The error code is published now as a number channel (`error-code`, unit `counts`); an error-set channel is added once a bit/name table is agreed with the RLCS team (§8.3, C-10; ADR-036) |
| Where do ORN-TEL-04's RSSI and LQI and the pad link's state come from? | RSSI and LQI become channels `rssi` and `lqi` on each LTT ground station's device if its board reports them in its status messages, to be confirmed with avionics (§8.1.2 rule 10, C-11). The Launch App backend shows its own server-connection state as the pad link's state (§9.5 rule 7, LA-ALL-04). ORN-TEL-04 stays Met, marked "to verify" (§11.1) |
| Does the specification still depend on the DAQ and CAN Bridge documents? | No: what's still needed is inlined and they're retired. The DAQ file, checks and calibration types are in §6.7; the DAQ read loop, timing, loss and health in §8.2; the CAN naming rule in §8.1.2. The old documents are named only as history (§8.1.5, §8.2.1, Appendix A; ADR-031) |

## 12.9 Settled on 30 November 2026 (behaviour review)

Chapters 5 to 9 were reviewed for behaviour that was only implied by a schema, an example or code. The settled answers are now rules in those chapters; the main ones:

| Question | Settled by |
| --- | --- |
| How are reasons and unknown amounts written? | Typed reason enums for every outcome, refusal and component state; an unknown count, offset or settle point is absent, never 0; resume positions, "all" and "everything" are explicit; no magic values; every default and fixed value listed (ADR-049, §5.18, §6.2) |
| Which registration refusals stop a source? | Config mistakes exit 78 (never restarted); only refusals that can clear by themselves retry (§5.2, §7.6; ADR-028) |
| What happens to DAQ scans lost in a stream restart or reopen? | A `STREAM_RESTART` gap with no count: Orion doesn't estimate. The new anchor never goes back in time (§8.2; ADR-013, ADR-014) |
| How does the DAQ source catch a hung read, a stream left running, and a different LabJack? | LJM's own read timeout, set explicitly; always stop the stream before configuring; `ANY` allowed, with the opened serial in status and an event on every open (§8.2; ADR-031) |
| Do DAQ channel keys survive the move from the Omnibus adapter? | Yes: the native DAQ file uses the adapter's channel IDs (§6.7, §8.6; ADR-031, ADR-044) |
| How are streams tied to a session, and what if a component registers twice? | Every source stream names its component, instance and session in its first message; a second registration while the first is connected is refused, even from the same instance (§5.6; ADR-018) |
| Can re-sent data make a stale channel live? | No: backfilled samples never refresh freshness (§5.8; ADR-018) |
| How is a dead connection found? | HTTP/2 keepalive, 1 s ping and 3 s timeout (proposed); apps show a server's values as not live after 3 s without a heartbeat (§5.18, §9) |
| How do commands end when something goes wrong? | No write result by the deadline + 2 s: `UNKNOWN`. No confirmation in time: `UNCONFIRMED` (ORN-SAFE-05). Route offline: refused. Server restart: `UNKNOWN`, or `UNCONFIRMED` if already written. Source loses the server: queued commands fail unwritten. Arm ends: the holder's unwritten critical commands fail (§5.10; ADR-020) |
| Deadlines and the rate limit? | `ttl_ms` optional, at most 5 s (ORN-SAFE-02); a command waiting for a rate-limit token waits until its deadline, then `EXPIRED`, as Omnibus paces commands (§5.10, §7.8; ADR-020) |
| What if a CAN source's `.canlog` can't be written? | It keeps reading and keeps accepting commands (abort commands, ORN-TEL-02), shows `DEGRADED`; each written frame also goes back in the command's result and into the server's journal (ORN-AV-02) (§8.1; ADR-038) |
| Exit codes? | `78` for config errors (never restarted); everything else is restarted, including Go's `2` after a panic; systemd never gives up (§6.1, §6.16; ADR-024, ADR-028) |
| Replay timing? | Original sample times, as Omnibus; long silences skipped; recorded gaps re-sent (§8.5; ADR-019) |
| Log shipping? | Records numbered `(instance_id, seq)`, re-sent for 30 s after a reconnect, de-duplicated by the server (§5.15; ADR-040) |
| ORN-DAQ-03's 250 ms vs the benchmark's 500 ms? | The requirement wins: the benchmark gate carries all its targets (§5.1a; ADR-023) |
