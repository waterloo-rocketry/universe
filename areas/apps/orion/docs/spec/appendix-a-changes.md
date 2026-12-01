# Appendix A. What changed from the earlier drafts

> [!WARNING]
> **Draft.** This appendix is part of the draft Orion v1 specification. It has not been reviewed or approved, and anything in it may change.

Status: **Draft**

This specification replaces three documents. The CAN- and DAQ-specific changes are in [§8.1.5](08-sources.md#815-changes-from-the-can-bridge-schema-draft) and [§8.2.1](08-sources.md#821-changes-from-the-daq-source-and-data-schema). This appendix covers the interface draft.

| Interface draft | v1 |
| --- | --- |
| Main and child servers, server links, forwarding, `[parent]`, connection epochs | One server; removed (ADR-001) |
| Components as goroutines inside one Orion | Separate source processes (ADR-001, ADR-003) |
| `USB_DEBUG` bench-only, refused in ops | Two-way in any mode, under the same rules as every route (ADR-008) |
| `orion --config`, `orion check-config`, "the file alone decides what it is" | `orion <role> <file>`, `--verify-config` (ADR-002); source files keep `[source] type`, now only a cross-check against the subcommand (ADR-025) |
| The Launch App never bundles Orion | It bundles a Go backend: an always-on client plus one local mode with its own server, `ops` or `test` (ADR-007) |
| LTT read-only; one LTT source | Two-way; one source per ground station (more than one); command routes with `via` (ADR-005, ADR-021) |
| Binary live-telemetry format (`format = "telemetry"`, keepalive) | Dropped from v1: the LTT respin uses a USB debug board, read as `usb` (ADR-005) |
| Fake source data not covered | `SIMULATED` and refused in ops, like mock and replay (ADR-027) |
| RLCS commands through Orion | RLCS doesn't connect to Orion in v1.0 (no RLCS source); RLCS-owned actuators refused in ops; ground QD301/ignition (auto-sequencing) is outside software (ADR-006) |
| Only actuator `set-state` | Plus named operations from one reviewed operations file; subsystems (ADR-035) |
| Raw sends on the umbilical with arming | Raw and scripted sends test-only (ADR-042) |
| Core logging, no event log | Server event journal, shared zero offsets, shipped diagnostic logs (ADR-037, ADR-040) |
| CAN live drop after 500 ms | Replaced: DAQ and CAN both use acked delivery with a 30 s backfill and resume, for source → server data only (CAN: batches, raw frames, write results); commands are never backfilled (ADR-018) |
| `time_basis`, `received_at_unix` | Removed; `batch_built_unix`, `sample_times_unix` (ADR-014) |
| One clock for the tree; `clock_offset_ms` | Monotonic for decisions; NTP served but not relied on (ADR-014) |
| `values` as a list of `Value` | Typed columns (ADR-010) |
| String `unit` | String unit from one list (ADR-011) |
| Series-level `INVALID`; splitting series | Per-value `problems` (ADR-012) |
| `dropped_before` | `lost` + `lost_unit` (ADR-013) |
| `last_rx_unix`, `queue_age_ms`, `msgs_per_s`, `log_ok` | `last_activity_unix`, `lag_ms`, `rate` + `rate_unit`; `LoggerStatus` (ADR-015) |
| `frame_seqs` | `source_seqs` |
| `ArmSession` bidirectional stream | Unary `Arm` and `ArmHeartbeat` (ADR-020) |
| `ServerStatus.role`, `parent_state`, `tree_mode`, `servers` | Removed |
| The core logs; "log first" | Loggers via `SubscribeRecording` (ADR-019) |
| No version check | `Hello` first (ADR-009) |
| `Register { server_id, mode, component } → { session_id, link_epoch }` | `Register { component, instance_id, mode, acked_delivery } → { session_id, resume_after, raw_resume_after }` (ADR-018) |
| `ListSerialPorts`, `AddSource`, `RestartComponent` | Not in v1; process management is systemd and the Launch App backend (ADR-024) |
| CAN source `tx_prio` (default `HIGHEST`); raw sends with empty `prio` used it; commands had no priority | Removed. The app sets `prio` on every command (`CommandRequest.prio`, carried in `GenericCommand.prio`) and raw message send; a missing `prio` fails with `INVALID_ARGUMENT` (ADR-047) |
| Raw CAN frames: a debug view (interface draft), queued live with a 500 ms age bound (CAN Bridge draft) | `PublishRawCan` is a two-way acked stream for the CAN log view, backfilled like batches (own `sequence`, `raw_resume_after`; `SubscribeRawCan` marks re-sent frames `backfill`); Loggers don't record raw frames; each CAN source's `.canlog` (RX and TX, with station) is the raw record (ADR-018, ADR-038); loss is explicit (`PublishRawCanRequest.lost`, `SubscribeRawCanResponse.gap`, a 500 ms per-view buffer); the Omnibus adapter publishes none (ADR-018, ADR-044) |
| "Backfill" defined only for source → server; client streams each recovered their own way (telemetry ≥ 10 s, recordings 120 s proposed, raw CAN view not at all); re-sent batches went only to Loggers | One definition for both legs (§5.16, ADR-048). Server → client: 30 s windows for `SubscribeTelemetry`, `SubscribeRawCan` (new `from_position`, `boot_id`, `position`) and `SubscribeRecording` (`recording_retention_s` = 30 s); `WatchLogs` resumes from stored logs (new `after_seq`, `LogRecord.seq`). Re-sent batches also go to the 10-minute history and live subscribers, marked `backfill` |
| Protected messages (`*_CMD`, `CONFIG_SET`, `TELEMETRY_STATE_SWITCH`) refused raw on `UMBILICAL` and `LIVE_TELEMETRY` in any mode; allowed raw only on `USB_DEBUG` | Every raw send is test-only, on every link (ADR-042). In test mode protected messages are allowed, but apps require a deliberate action (hold-to-confirm, naming the message and target) before sending one (§5.10 rule 8, ADR-042) |
| `mock-replay`: replay as a mock source | `orion replay` only; `file:` is only its input, never a source port (§6.3, ADR-019) |
| `REJECTED` receipts for requests the server refused | Removed: Orion's refusals are RPC errors (`INVALID_ARGUMENT`, `NOT_FOUND`, `PERMISSION_DENIED`, `FAILED_PRECONDITION`) plus a `COMMAND_REFUSED` event; a receipt always means the command entered the hardware path (§5.10, ADR-020) |

## Chapter 3 restructured into the design doc (29 November 2026)

Chapter 3 was renamed from "Architecture" (`03-architecture.md`) to "Design doc" (`03-design-doc.md`). Its content was regrouped into Parts A to D, every section now has the same layout, and a one-page list of every decision was added ([§3.1](03-design-doc.md#31-decisions-at-a-glance)). The former §3.11 (process model, IPC and coordination) was split up: each decision went to the design doc section it belongs to, and each rule and example to the chapter that specifies that topic (§2.2, §5.1a, §5.15, §5.17, §6.15, §7.12, §7.14, §9.5). No decision changed. Old section numbers map to new ones as follows:

| Before | After |
| --- | --- |
| §3.1 System overview | [§3.2](03-design-doc.md#32-system-overview) |
| §3.2 Processes and placement | [§3.3](03-design-doc.md#33-processes-and-placement) |
| §3.3 Telemetry | [§3.5](03-design-doc.md#35-telemetry); its delivery and backfill rules moved to [§3.10](03-design-doc.md#310-delivery-reconnects-and-restarts) |
| §3.4 Recording, events and replay | [§3.6](03-design-doc.md#36-recording-events-and-replay) |
| §3.5 Commands and arming | [§3.7](03-design-doc.md#37-commands-and-arming) |
| §3.6 Health, status and logs | [§3.8](03-design-doc.md#38-health-status-and-logs) |
| §3.7 Local mode | [§3.4](03-design-doc.md#34-local-mode) |
| §3.8 Configuration, deployment and lifecycle | [§3.11](03-design-doc.md#311-configuration-deployment-and-supervision) |
| §3.9 Migration: the Omnibus adapter | [§3.12](03-design-doc.md#312-migration-the-omnibus-adapter) |
| §3.10 Shared code | [§3.13](03-design-doc.md#313-shared-code) |
| §3.11 Process model, IPC and coordination (intro and diagram) | [§3.3](03-design-doc.md#33-processes-and-placement) |
| §3.11.1 Why separate processes, not goroutines | Decision: [§3.3](03-design-doc.md#33-processes-and-placement); reasons: [ADR-003](10-decisions.md#adr-003-one-source-per-process); rules: [§6.15](06-configuration.md#615-deployment-and-supervision) rule 1, [§7.12](07-source-runtime.md#712-containment) |
| §3.11.2 How processes communicate (IPC) | Decision: [§3.9](03-design-doc.md#39-transport-and-connections); rules and listener code: [§5.1a](05-wire-contract.md#51a-transport) |
| §3.11.3 Starting, stopping and supervising processes | Decision: [§3.11](03-design-doc.md#311-configuration-deployment-and-supervision); rules, units and `orion-ctl`: [§6.15](06-configuration.md#615-deployment-and-supervision); Mission Control: [§9.5](09-clients.md#95-launch-app-backend) rules 8–9; every role's lifecycle: [§7.14](07-source-runtime.md#714-lifecycle) |
| §3.11.4 What stays consistent when one process restarts | Decision: [§3.10](03-design-doc.md#310-delivery-reconnects-and-restarts); rules and table: [§5.17](05-wire-contract.md#517-restarts) |
| §3.11.5 Data versus diagnostic logs | Decision: [§3.8](03-design-doc.md#38-health-status-and-logs); rules: [§5.15](05-wire-contract.md#515-logs) rules 0–0a, [§7.15](07-source-runtime.md#715-diagnostic-logs) |
| §3.11.6 Parent and child Orion devices | Decision: [§3.2](03-design-doc.md#32-system-overview) (Not doing), [§3.3](03-design-doc.md#33-processes-and-placement), [§3.4](03-design-doc.md#34-local-mode); rules: [§2.2](02-terms.md#22-processes-and-roles) (Orion Server), [§9.5](09-clients.md#95-launch-app-backend) rule 9 |
