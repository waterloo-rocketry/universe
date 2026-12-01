# 11. Requirements traceability

> [!WARNING]
> **Draft.** This chapter is part of the draft Orion v1 specification. It has not been reviewed or approved, and anything in it may change.

Status: **Draft**

This chapter traces every requirement in the **Orion and Launch App requirements draft** (a draft for stakeholder review, dated 25 November 2026; copied in [Appendix C](appendix-c-requirements.md)) to this specification, and records review notes for its author, who asked for anything missing and anything that looks like a fake requirement.

**Status key:**

| Mark | Meaning |
| --- | --- |
| **Met** | The specification satisfies it as written |
| **Partly** | Mostly met; the gap is noted |
| **Open** | Depends on an open question (OQ-n) |
| **Conflict** | Contradicts a decision; on the agenda (OQ-n) |
| **App** | A Launch App screen or behaviour; Orion only supplies the data or calls |
| **Gap** | Not covered yet |
| **Not in v1.0** | Deliberately left out of v1.0 (Deferred, §12.3); may be added in a later version |

## 11.1 Orion requirements

| ID | Status | How, or the gap |
| --- | --- | --- |
| ORN-SAFE-01 | Met | No automatic retry; replay never sends; commands only from requests; no switch → CAN path in Orion (ADR-006, ADR-019, ADR-020) |
| ORN-SAFE-02 | Met | `ttl_ms` (default 5 s, capped at 5 s, the requirement's window); never written after the deadline; `EXPIRED`; a source that loses its server link fails its queued commands unwritten (ADR-020) |
| ORN-SAFE-03 | Met | Orion holds no hardware state and has no path to RLCS (ADR-006). A server restart ends unfinished commands (`UNKNOWN` if no write result yet, `UNCONFIRMED` if written), and sources fail their queued commands unwritten when the link drops, so nothing is sent after a restart. Cold-flow kill test to add |
| ORN-SAFE-04 | Met | Device plus route (`via`) is the exact target; ambiguous targets fail with `INVALID_ARGUMENT` and unknown ones with `NOT_FOUND`, before anything is sent (ADR-020, ADR-021) |
| ORN-SAFE-05 | Met | Named operations with confirmation rules, e.g. `disarm` confirmed by `alt-arm-status` (ADR-035). States `DISPATCHED` (sent), `CONFIRMED`, and `UNCONFIRMED` on timeout, distinct from `UNKNOWN` (may have been sent) (ADR-020) |
| ORN-SAFE-06 | Met | Refused in ops by the server and by the CAN source; `--verify-config` rejects such configs (ADR-006). Ground commands for QD301 and ignition are auto-sequencing: outside software's scope |
| ORN-SAFE-07 | Met | RLCS shares the pad link (meeting 2026-11-26): low-priority marking, per-subscriber bandwidth cap and an RLCS-health acceptance test under full load, all required (ADR-041); the cap value is set from measurements |
| ORN-SAFE-08 | Met | Every request and receipt is an event every station watches (ADR-037); refused attempts are journalled too (`COMMAND_REFUSED`, with the typed reason), and so are raw sends (ADR-049) |
| ORN-TEL-01 | Met | One source per ground station (more than one) plus the umbilical; the component ID is the path (ADR-005) |
| ORN-TEL-02 | Met | Local mode in `ops`: a local server with commands (ADR-007). A CAN source keeps accepting commands even when its `.canlog` can't be written, so abort commands still work (ADR-038). The written cold-start steps go in the operator guide |
| ORN-TEL-03 | Met | `GetSnapshot { subsystems }`, with a time per field, live or replayed (ADR-035) |
| ORN-TEL-04 | Met (to verify) | Per-station component status; "no signal" at 3 s (ADR-017); RSSI and LQI as channels `rssi` and `lqi` on each ground station's device, if its board reports them in its status messages (§8.1.2 rule 10; to confirm with avionics, C-11); the pad link's state is the Launch App backend's own server connection (§9.5, LA-ALL-04) |
| ORN-TEL-05 | Met | Latest values kept, and persisted across restarts (ADR-039) |
| ORN-DAQ-01 | Met | Full rate; acked delivery with a 30 s backfill; Loggers (ADR-018, ADR-019). 60 min at 1 kHz × 20 is in the benchmark |
| ORN-DAQ-02 | Met | Sample times from the device scan rate (anchor + scan ÷ actual rate), with `batch_built_unix` separate (§8.2) |
| ORN-DAQ-03 | Met (to verify) | 40 batches/s. The benchmark gate carries all of the requirement's targets: data leaves the pad at least every 250 ms and reaches Mission Control within 250 ms of acquisition, display latency ≤ 500 ms at p95, display update ≥ 40 Hz (ADR-023) |
| ORN-DAQ-04 | Met | Shared zero offsets, applied for display, recorded as events; raw data unchanged (ADR-037) |
| ORN-DAQ-05 | Met | The EGSE Logger keeps recording; Logger status and disk space are in `ServerStatus` |
| ORN-DAQ-06 | Met | Loggers always record; markers via `PostEvent` (ADR-037) |
| ORN-DAQ-07 | Met elsewhere | Data Studio (ADR-045). Suggest moving the row to Data Studio |
| ORN-DAQ-08 | Met | DAQms is served from the EGSE PC and reads the server over the pad Wi-Fi |
| ORN-RLCS-01 | Not in v1.0 | Deferred: Orion v1.0 has no RLCS source, so RLCS state isn't shown or recorded through Orion. Reading RLCS may be added in a later version if it's needed, since RLCS may have changed a lot by then (ADR-006, §12.3) |
| ORN-GNC-01 | Met | Named operations (ADR-035) |
| ORN-GNC-02 | Met | Numbers are doubles; integer counts are exact |
| ORN-GNC-03 | Met | Error-set channels with first/last-seen history (ADR-036) |
| ORN-PAY-01 | Met | A named operation (ADR-035) |
| ORN-PAY-02 | Met | Everything received is recorded |
| ORN-AV-01 | Met | Local mode in `test` (ADR-007) |
| ORN-AV-02 | Met | Each CAN source's `.canlog`: every received frame before decoding, with receive time and path (lines that fail framing included), and every transmitted frame with its request and station. Each written frame also goes back in the command's result and is journalled on the server, so it's recorded even if the `.canlog` fails (ADR-038) |
| ORN-AV-03 | Met | `ListRawCanMessages`, `SendRawCan` in test mode (local mode on the bench) |
| ORN-AV-04 | Met | `SendRawCanSequence` in test mode (ADR-042) |
| ORN-AV-05 | Met elsewhere | Data Studio (ADR-045) |
| ORN-AV-06 | Met elsewhere | Data Studio (ADR-045) |
| ORN-SW-01 | Met | The catalog comes from RocketCAN via the generator; apps build from the catalog; decode errors are counted, never a crash |
| ORN-SW-02 | Met | `Hello` (ADR-009) |
| ORN-SW-03 | Met | systemd restarts every exit except a config error (exit 78), with no start limit; client backoff of at most 5 s (ADR-024, ADR-028) |
| ORN-SW-04 | Met | `NodeStatus` per host, server disk, `orion-ctl status` (ADR-043) |
| ORN-SW-05 | Partly | An operator start guide is planned in the deployment issue; the 15 min target is to be agreed |
| ORN-SW-06 | Met | Releases kept on the EGSE PC, offline bundle, `orion-ctl rollback` (ADR-043) |
| ORN-SW-07 | Met | The Omnibus adapter mirrors Omnibus while Omnibus owns the hardware unchanged (ADR-044, §8.5) |
| ORN-SW-08 | Partly | Mocks for DAQ, CAN and LTT, with faults (ADR-027). An RLCS mock is not in v1.0, since Orion has no RLCS source (§12.3) |
| ORN-SW-09 | Met | Branch coverage: 85% overall, 100% on command encoding and routing, measured in CI with a branch-coverage tool such as `gobco`; statement coverage is only a quick indicator (ADR-033) |
| ORN-SW-10 | Met (to verify) | Zero drops at full load: 1 Mbps CAN plus DAQ for 60 min in the benchmark gate (ADR-023). DAQ and CAN both use acked delivery with a 30 s backfill (ADR-018), so outages up to 30 s lose nothing |
| ORN-SW-11 | Met | Logs shipped to the server, numbered per process and re-sent after a reconnect; `WatchLogs`/`QueryLogs`; each process keeps its local log for the session (ADR-040) |
| ORN-TIME-01 | Met (to verify) | Monotonic-anchored, never-backwards clock (ADR-014). Windows resolution to be measured |
| ORN-TIME-02 | Partly | Offsets reported and recorded (ADR-014). The 2 ms stays "proposed": offsets are measured at the first integration test, and the target is set from them (meeting 2026-11-26) |
| ORN-LOG-01 | Met | The server event journal (ADR-037) |
| ORN-LOG-02 | Met | `orion replay`; data marked `SIMULATED` |

## 11.2 Launch App requirements

| ID | Status | What Orion supplies |
| --- | --- | --- |
| LA-ALL-01, 02, 05, 07 | App | — |
| LA-ALL-03 | Met | `ChannelState`; unconfigured default 2 s (ADR-017) |
| LA-ALL-04 | Partly | Per-link component status; the backend's own server connection shown as the pad link's state (§9.5); an app marks every value from a server not live when the connection is down or silent for 3 s, and keepalive drops a dead connection within 3 s (§5.18). "DAQ receiving" is the DAQ source's component status; "RLCS receiving" is not in v1.0, since Orion has no RLCS source (§12.3) |
| LA-ALL-06 | Met | `WatchEvents`, filterable by subsystem (ADR-037) |
| LA-ALL-08 | Met | Electron plus the bundled Go backend on every OS (ADR-007, ADR-029) |
| LA-ALL-09 | Met | Units in the catalog; the path is the component ID |
| LA-FD-01, LA-FD-03 | App | Live values plus a reviewed threshold config (not Orion's) |
| LA-FD-02 | Met | Channel `STALE`, `board-status`, command receipts |
| LA-DAQ-01 | Met | `GetHistory`, up to 10 min (ADR-039) |
| LA-DAQ-02, LA-DAQ-03 | App | — |
| LA-TEL-01, 02, 05 | Met | Named operations; "disarm all" = one confirmed command per board; routes with `via` (ADR-021, ADR-035) |
| LA-TEL-03, 04 | App | — |
| LA-TEL-06 | Met | `SubscribeRawCan` per `can-ltt` source; raw frames are backfilled after a short outage, so an open view has no hole (ADR-018), and the view itself resumes after a client-side drop (ADR-048) |
| LA-GNC-01, 03 | Met | Exact numbers; channel `NO_DATA`/`STALE` |
| LA-GNC-02 | Met | Named operations (ADR-035) |
| LA-PAY-01 | Met | A named operation (ADR-035) |
| LA-AV-01, 02 | Met | Raw CAN view (backfilled, ADR-018; resumable, ADR-048), sender (local mode in `test`; the sender sets `prio`, ADR-047) |
| LA-AV-03 | Met | `ServerStatus.mode`; raw and scripted senders refused in ops (ADR-042) |
| LA-SW-01 | Met | Shared fixtures; recorded mock output can serve as module fixtures |
| LA-SW-02 | Met | Through the Omnibus adapter, the Launch App uses one Orion contract (ADR-044) |
| LA-SW-03 | Met | `Hello` gives both builds |
| LA-SW-04 | App | — |

## 11.3 User stories (examples)

The team lead's five user stories are examples drawn from the requirements above, not extra requirements. [§1.4](01-introduction.md#14-requirements-this-specification-answers) lists the requirements each one stands for.

| ID | Status | How |
| --- | --- | --- |
| US-1 | Met | Commands (§3.7) |
| US-2 | Met | Local mode in `test`, raw CAN (§3.4, §5.10) |
| US-3 | Met | Loggers on both sides, resumable recording (30 s, ADR-048) (§3.6); the Launch App's Logger records locally in local mode when the pad is unreachable (ADR-007) |
| US-4 | Met | `can-ltt` at Mission Control, plus local mode (§3.3, §3.4) |
| US-5 | Met | One command path and executor for every surface, with no exception path (§3.7, §7.8; ADR-006) |

## 11.4 Review notes for the requirements author

The specification now follows the requirements wherever they conflicted. The rule: the requirement wins.

**Questions back to the author:**

1. **ORN-SAFE-07:** answered at the meeting: RLCS does share the pad network link, so the cap and the acceptance test are required.
2. **ORN-RLCS-01, and the RLCS parts of ORN-SW-08 and LA-ALL-04:** RLCS doesn't go through Orion in v1.0, so these are not in v1.0. Suggest marking them for a later version; they come back if RLCS ever needs to connect to Orion.
3. **ORN-TIME-02:** the team keeps 2 ms as proposed and will set the target from offsets measured at the first integration test (Windows laptops on Wi-Fi may not reach 2 ms).
4. **ORN-SW-10:** confirm the USB debug board can deliver a fully loaded 1 Mbps bus to the computer.
5. **ORN-DAQ-07, ORN-AV-05, ORN-AV-06:** suggest moving these under Data Studio, which owns them (ADR-045).
6. **ORN-DAQ-03's "display ≥ 40 Hz":** this is a Launch App requirement.

**Suggested additions:**

1. **Simulated data never looks live:** in ops, fake, mock and replay data must never appear as live, and must be visibly marked.
2. **Arming:** explicit arming before critical operations; every station sees who is armed; the safe state never needs arming.
3. **Duplicate requests:** re-sending a command never executes it twice, even across a restart.
4. **Config check before start:** a pre-operations check of every config file, without hardware.
5. **Operator-side recording during a network failure:** what an operator laptop still receives (LTT in local mode) is recorded there by the Launch App's Logger, and in the LTT source's raw log.
6. **Ground station count and failover:** there's more than one station (meeting 2026-11-26); say what happens when one fails.
7. **Auto-sequencing:** state that ground commands for QD301 and ignition (auto-sequencing) are outside software's scope and ownership.
