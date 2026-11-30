# 10. Decision records

> [!WARNING]
> **Draft.** This chapter is part of the draft Orion v1 specification. It has not been reviewed or approved, and anything in it may change.

Status: **Draft**

Each record gives the **context** (why a decision was needed), the **decision**, and its **consequences**. Every record is **Decided** (25 November 2026) unless it says otherwise. Records marked *Revised* were changed the same day to satisfy the requirements draft, which wins over this specification where they conflict. Records marked *Revised (meeting 2026-11-26)* were changed by the team at the 26 November 2026 meeting. Open questions are in [chapter 12](12-open-questions.md).

<!-- adr-index:start -->
## Decision index

Every record below, in one table. **Status** is the decision's state in this draft; *Revised* and *Corrected* notes say when a record changed after it was first decided.

| ADR | Decision | Area | Status | Changes |
| --- | --- | --- | --- | --- |
| [ADR-001](#adr-001-sourceserversink-one-server) | Source–Server–Sink, one server | Architecture and placement | Decided | — |
| [ADR-002](#adr-002-one-binary-the-role-is-a-subcommand) | One binary; the role is a subcommand | Architecture and placement | Decided | Revised (29 November 2026) |
| [ADR-003](#adr-003-one-source-per-process) | One source per process | Architecture and placement | Decided | Revised (30 November 2026) |
| [ADR-004](#adr-004-placement) | Placement | Architecture and placement | Decided | — |
| [ADR-005](#adr-005-ltt-ground-stations-are-radios-plus-usb-debug-boards-two-way-one-source-each) | LTT ground stations are radios plus USB debug boards; two-way; one source each | Architecture and placement | Decided | Revised (meeting 2026-11-26) |
| [ADR-006](#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops) | RLCS is read-only in Orion; RLCS-owned actuators refused in ops | Architecture and placement | Decided | Revised (meeting 2026-11-26); Revised |
| [ADR-007](#adr-007-launch-app-a-dumb-electron-app-with-a-bundled-go-backend) | Launch App: a dumb Electron app with a bundled Go backend | Architecture and placement | Decided | Revised (meeting 2026-11-26) |
| [ADR-008](#adr-008-usb-debug-connections-are-two-way-under-the-same-rules-as-every-route) | USB debug connections are two-way, under the same rules as every route | Architecture and placement | Decided | Revised (meeting 2026-11-26) |
| [ADR-009](#adr-009-one-versioned-contract-hello-first) | One versioned contract; `Hello` first | Data on the wire | Decided | — |
| [ADR-010](#adr-010-typed-columns) | Typed columns | Data on the wire | Decided | — |
| [ADR-011](#adr-011-string-units-from-one-list) | String units from one list | Data on the wire | Decided | — |
| [ADR-012](#adr-012-per-value-problems-enums-start-at-zero) | Per-value problems; enums start at zero | Data on the wire | Decided | — |
| [ADR-013](#adr-013-loss-counting-and-gaps) | Loss counting and gaps | Data on the wire | Decided | Revised (29 November 2026); Revised (30 November 2026) |
| [ADR-014](#adr-014-time-fields-and-clocks) | Time fields and clocks | Data on the wire | Decided | Revised (meeting 2026-11-26); Revised (30 November 2026) |
| [ADR-015](#adr-015-one-health-core-and-state-rules) | One health core and state rules | Data on the wire | Decided | — |
| [ADR-016](#adr-016-catalog-names) | Catalog names | Data on the wire | Decided | — |
| [ADR-017](#adr-017-staleness-defaults) | Staleness defaults | Data on the wire | Decided | Revised |
| [ADR-018](#adr-018-delivery-and-identity) | Delivery and identity | Delivery, recording and commands | Decided | Revised (27 November 2026); Revised (29 November 2026); Revised (30 November 2026) |
| [ADR-019](#adr-019-recording-and-replay) | Recording and replay | Delivery, recording and commands | Decided | Revised (meeting 2026-11-26); Revised (27 November 2026); Revised (29 November 2026); Revised (30 November 2026) |
| [ADR-020](#adr-020-commands) | Commands | Delivery, recording and commands | Decided | Revised (meeting 2026-11-26: the settle time keeps its 200 ms default); Revised (29 November 2026); Revised (30 November 2026) |
| [ADR-021](#adr-021-ltt-is-two-way-command-routes-the-operator-picks) | LTT is two-way; command routes; the operator picks | Delivery, recording and commands | Decided | Revised |
| [ADR-022](#adr-022-the-rlcs-switch-path-is-kept-as-in-omnibus-superseded) | The RLCS switch path is kept as in Omnibus | Delivery, recording and commands | Superseded | — |
| [ADR-023](#adr-023-transport-and-the-benchmark-gate) | Transport and the benchmark gate | Running it | Decided | Revised; Revised (30 November 2026) |
| [ADR-024](#adr-024-deployment) | Deployment | Running it | Decided | Revised (30 November 2026) |
| [ADR-025](#adr-025-configuration) | Configuration | Running it | Decided | Revised (26 November 2026): `type` kept as a cross-check; Revised (29 November 2026) |
| [ADR-026](#adr-026-the-shared-source-runtime) | The shared source runtime | Running it | Decided | — |
| [ADR-027](#adr-027-mocks) | Mocks | Running it | Decided | Revised (meeting 2026-11-26: the fake source is covered too); Revised (30 November 2026) |
| [ADR-028](#adr-028-lifecycle-and-diagnostic-logs) | Lifecycle and diagnostic logs | Running it | Decided | Revised (30 November 2026) |
| [ADR-029](#adr-029-apps) | Apps | Running it | Decided | — |
| [ADR-030](#adr-030-parsley) | Parsley | Running it | Decided | — |
| [ADR-031](#adr-031-daq-specifics) | DAQ specifics | Running it | Decided | Revised (29 November 2026); Revised (30 November 2026) |
| [ADR-032](#adr-032-data-studio) | Data Studio | Running it | Decided | — |
| [ADR-033](#adr-033-code-conventions) | Code conventions | Running it | Decided | Revised; Revised (29 November 2026) |
| [ADR-034](#adr-034-requirements-and-scope) | Requirements and scope | Running it | Decided | — |
| [ADR-035](#adr-035-named-operations-and-subsystems-from-one-reviewed-file) | Named operations and subsystems, from one reviewed file | Added to meet the requirements draft | Decided | Revised (30 November 2026) |
| [ADR-036](#adr-036-error-set-channels-and-error-history) | Error-set channels and error history | Added to meet the requirements draft | Decided | Revised (29 November 2026) |
| [ADR-037](#adr-037-the-server-event-journal-and-shared-zero-offsets) | The server event journal and shared zero offsets | Added to meet the requirements draft | Decided | Revised (meeting 2026-11-26); Revised (29 November 2026) |
| [ADR-038](#adr-038-transmitted-frames-are-logged) | Transmitted frames are logged | Added to meet the requirements draft | Decided | Revised (27 November 2026); Revised (30 November 2026) |
| [ADR-039](#adr-039-recent-history-and-persisted-latest-values) | Recent history and persisted latest values | Added to meet the requirements draft | Decided | Revised (30 November 2026) |
| [ADR-040](#adr-040-diagnostic-logs-shipped-to-the-server) | Diagnostic logs shipped to the server | Added to meet the requirements draft | Decided | Revised (29 November 2026); Revised (30 November 2026) |
| [ADR-041](#adr-041-pad-link-priority) | Pad link priority | Added to meet the requirements draft | Decided | Revised (meeting 2026-11-26); Revised (30 November 2026) |
| [ADR-042](#adr-042-raw-and-scripted-sends-are-test-only) | Raw and scripted sends are test-only | Added to meet the requirements draft | Decided | Revised (29 November 2026); Revised (30 November 2026) |
| [ADR-043](#adr-043-node-status-and-offline-releases) | Node status and offline releases | Added to meet the requirements draft | Decided | — |
| [ADR-044](#adr-044-the-omnibus-adapter) | The Omnibus adapter | Added to meet the requirements draft | Decided | Revised (29 November 2026); Revised (30 November 2026) |
| [ADR-045](#adr-045-data-studio-owns-export-logger-dumps-and-long-term-history) | Data Studio owns export, logger dumps and long-term history | Added to meet the requirements draft | Decided | — |
| [ADR-046](#adr-046-numbers-proposed-by-the-requirements-draft-are-adopted) | Numbers proposed by the requirements draft are adopted | Added to meet the requirements draft | Decided | — |
| [ADR-047](#adr-047-the-app-sets-the-can-priority-the-can-source-sends-it-as-given) | The app sets the CAN priority; the CAN source sends it as given | Added after the meeting | Decided | Corrected (27 November 2026) |
| [ADR-048](#adr-048-backfill-one-definition-for-both-legs) | Backfill, one definition for both legs | Added after the meeting | Decided | Revised (29 November 2026) |
| [ADR-049](#adr-049-typed-explicit-and-checkable) | Typed, explicit and checkable | Added after the meeting | Decided | — |

<!-- adr-index:end -->

## Architecture and placement

### ADR-001: Source–Server–Sink, one server

- **Context:** the exploration doc compared Source–Server–Sink with single-process nodes in a hub-and-spoke tree. The interface draft mixed the two (main and child servers).
- **Decision:** one Orion Server, on the EGSE PC. Sources, apps and Loggers are separate processes that connect to it. No child servers. A source on another computer stays a client.
- **Consequences:**
    - **Good:** independent restarts, and a separate config file per source.
    - **Cost:** more processes and loopback traffic on the Pi, measured by the benchmark in ADR-023.
    - **Coverage:** the "parent/child" case is handled by the Launch App's local mode (ADR-007), not by a second server in operations.

### ADR-002: One binary; the role is a subcommand

- **Context:** deducing the role from the TOML meant decoding into a generic shape before knowing the right struct.
- **Decision:** `orion <role> <file.toml>`, `--verify-config` (`-t`), `--console`, `--version` (`-v`: the build version and the API version) and `--help` (`-h`). Roles: `server`, `daq`, `can`, `rlcs`, `fake`, `logger`, `replay`, and `omnibus` (the migration adapter, ADR-044).
- **Consequences:** each role decodes a typed struct, so a failed decode is a failed check. systemd units name the role explicitly.
- *Revised (29 November 2026):* the `orion version` subcommand became the `--version` / `-v` flag, with `--help` / `-h` added, as merged in universe; `--version` also prints the API version once the contract exists.

### ADR-003: One source per process

- **Context:** the drafts allowed several sources in one file.
- **Decision:** one source (one hardware connection) per process. `[source]` is one hardware connection, not one sensor, as in Omnibus (one parsley process per serial port; one LJM process streams every sensor on the T7). A DAQ source lists every sensor inside it as `[[source.channel]]`; two CAN links are two files and two processes.
- **Why separate processes, not goroutines in one process:**
    - **one config file per process:** each process reads one small file for its own role;
    - **independent restarts:** restarting one source (for example after replugging its USB) doesn't touch the server or the other sources;
    - **fault containment:** a panic or a stuck driver in one source can't stop another source or the server;
    - **placement is free:** a source on a Mission Control laptop is the same program as one on the EGSE PC, so there's no second code path;
    - **goroutines are still used inside each process** (read loop, health reporter, delivery). The choice is about process boundaries, not concurrency.
- **Consequences:**
    - `can-injector` and `can-upper` are separate units and restart independently. Config files stay small.
    - **Embedding apps** (the Launch App) start the roles they need as child processes of the same `orion` binary (ADR-007, ADR-029).
    - **Cost:** more processes and loopback traffic on the EGSE PC, measured by the Pi benchmark (ADR-023).
- *Revised (30 November 2026):* `orion replay` registers one component per recorded component, each on its own connection with a fresh `instance_id`. It's the second exception to one source per process, beside the Omnibus adapter (ADR-044).

### ADR-004: Placement

- **Context:** the decision log put everything on the EGSE PC, while the hardware, the PDR minutes and Omnibus put LTT and RLCS at Mission Control.
- **Decision:**
    - **EGSE PC:** server, umbilical CAN sources, DAQ source, a Logger.
    - **Mission Control:** the LTT CAN sources, the RLCS source, the Launch App (with its Logger).
- **Consequences:** this matches Omnibus. LTT data reaches other stations through the server; the Launch App's local mode covers losing the pad.

### ADR-005: LTT ground stations are radios plus USB debug boards; two-way; one source each

- **Context:** the drafts disagreed on what LTT is. ORN-TEL-01 requires the umbilical and **two** ground radios feeding Orion at once, with each value's path visible.
- **Decision:**
    - in 2026 each ground station is a radio with a USB debug board, read with the USB debug protocol;
    - LTT is two-way;
    - there's more than one ground station, and each gets its own CAN source (`can-ltt-1`, `can-ltt-2`, …) with `connection = LIVE_TELEMETRY`;
    - this year's respin also uses a USB debug board, so the binary live-telemetry format is dropped from v1 (Omnibus keeps it as the fallback).
- **Consequences:** a value's component ID is its path. Parsley-go and the CAN source implement only the `usb` format. *Revised (meeting 2026-11-26).*

### ADR-006: RLCS is read-only in Orion; RLCS-owned actuators refused in ops

- **Context:** ORN-SAFE-06 requires Orion, in ops, to refuse `ACTUATOR_CMD` for the ox injector valve, the fuel injector valve and ignition, "whatever the client sends", because RLCS and its control key own them. ORN-RLCS-01 still requires RLCS state to be shown and recorded.
- **Decision:**
    - the RLCS source reads the clientside over USB on the Mission Control laptop and publishes **telemetry only**;
    - the Omnibus switch → CAN path is **not** carried into Orion;
    - in ops, every CAN source refuses any command, operation or frame that would send `ACTUATOR_CMD` for `OX_INJECTOR_VALVE`, `FUEL_INJECTOR_VALVE` or `IGNITION`, and `--verify-config` rejects configs that offer them;
    - RLCS v4 is deferred.
- **Consequences:**
    - An Orion restart can't change valve or ignition state (ORN-SAFE-03).
    - Ground commands for QD301 and ignition are auto-sequencing, which is completely outside software's scope and ownership. *Revised (meeting 2026-11-26).*
    - Supersedes ADR-022. *Revised.*

### ADR-007: Launch App: a dumb Electron app with a bundled Go backend

- **Context:** the Launch App must work in operations, on the bench, and when Mission Control loses the pad. ORN-TEL-02 requires the antenna laptop, with no EGSE, to show remote arming and canard state **and send a disarm** over LTT, from a cold start in under 2 minutes.
- **Decision:** the bundled Go backend is the app's only Orion client. The client is always on, and there is one extra mode:
    - **Default:** the client talks to the EGSE server, and the Launch App's Logger records it.
    - **Local mode:** an explicit switch, reachable from the start screen, and explicit back. The backend starts a local Orion server (its own ID) plus the sources the operator picks (LTT ground stations, a desk board, …), and the client and Logger move to it. The local server's mode is a setting: `ops` replaces the pad when it's unreachable, with every safety rule on (this meets ORN-TEL-02); `test` is the bench (raw sends, mocks, replay).
    - The client talks to exactly one server at a time. Moved sources keep their `instance_id`.
    - Only one process owns a serial port at a time: a source moved into local mode is repointed, never started twice.
    - Leaving local mode is explicit too: the app lists the sources running in local mode, and the operator chooses for each whether to move it back to the pad server or stop it (suggested: sources that came from the pad go back; local-only ones such as a desk board stop).
  Local mode replaces the earlier separate "standalone" and "bench" modes. The separate Parsley-TS paths are dropped. The Launch App team keeps the bundled Orion up to date.
- **Consequences:** one backend implementation and one local-mode code path; per-OS packaging and signing of a Go binary. No dual connections, so device IDs never appear twice. A lost pad connection never redirects commands silently. *Revised (meeting 2026-11-26).*

### ADR-008: USB debug connections are two-way, under the same rules as every route

- **Context:** the PDR wants USB debug at Mission Control; the drafts made it bench-only; Omnibus lets any USB debug board send. LTT ground stations themselves rely on USB debug boards, so the team treats them as two-way links like any other.
- **Decision:** `USB_DEBUG` connections are allowed in any mode and are two-way. They follow the same rules as every route: commands go through the server (actuator `set-state` and named operations), critical operations need arming, RLCS-owned actuators are refused in ops, and raw and scripted sends are test mode only. A device reachable over a USB debug source gains it as a route, so `via` is needed when there's more than one. The name "USB debug" stays (renaming it is a team-wide question).
- **Consequences:** Omnibus's reach is kept, with Orion's command rules. *Revised (meeting 2026-11-26):* was read-only in ops.

## Data on the wire

### ADR-009: One versioned contract; `Hello` first

- **Context:** five issues each claimed part of the contract, and no version check existed.
- **Decision:** one `.proto` in `areas/apis/orion`, owned by the API spec issue. Every connection calls `Hello` first (API version, build, role, instance ID, mode).
- **Consequences:** mismatched clients fail loudly, which matters for the bundled Launch App backend.

### ADR-010: Typed columns

- **Context:** the draft used a tagged union per sample, DAQ used plain doubles, and the code used `any`.
- **Decision:** each series carries one typed column (numbers, texts, enums or flags), plus DAQ's `voltage_readings`. JSON encoders write `NaN` as `"NaN"`.
- **Consequences:** compact for 20,000 samples/s, and still carries valve states.

### ADR-011: String units from one list

- **Context:** DAQ used an enum, while CAN needs `counts` and yaml units.
- **Decision:** a string from one documented list.
- **Consequences:** a new unit is one line in the list.

### ADR-012: Per-value problems; enums start at zero

- **Context:** the draft split series to mark bad values, DAQ listed per-scan problems, and the DAQ enums didn't compile in proto3.
- **Decision:**
    - `problems` (`SKIPPED_SCAN`, `NO_CALIBRATED_VALUE`, `OUT_OF_RANGE`, `UNDECODABLE`) for every source;
    - series quality is `VALID` or `SIMULATED`;
    - every enum starts with `_UNSPECIFIED = 0`, read as the most restrictive value.
- **Consequences:** failures are explicit, a series is never split, and the server derives `INVALID`.

### ADR-013: Loss counting and gaps

- **Context:** three loss fields existed, each with a different unit.
- **Decision:** `lost` plus `lost_unit` on the batch, from every source, acked or not (units: frames, scans, samples, batches, and RLCS packets). `Gap { count, unit, reason }` goes to affected subscribers.
- **Consequences:** sinks can compare losses across sources. *Revised (29 November 2026):* sources that aren't acked report outage loss too; `LOST_UNIT_PACKETS` added for RLCS.
- *Revised (30 November 2026):* a count that isn't known is absent, never 0: `Gap.count` and the other loss counts are proto3 `optional` (ADR-049). Each source declares its loss unit once, in `Register`, and each batch says how many units it covers; loss not yet reported carries forward. A DAQ stream restart or reopen gives a `STREAM_RESTART` gap with no count: Orion doesn't estimate the hole.

### ADR-014: Time fields and clocks

- **Context:** `time_basis` was removed. ORN-TIME-01 asks for 1 ms resolution and timestamps that never go backwards on every OS. ORN-TIME-02 asks for cross-device alignment and clock-sync records.
- **Decision:**
    - wall-clock fields end in `_unix` and are named for their event;
    - every process stamps from a high-resolution wall clock anchored to its monotonic clock, so it never goes backwards;
    - every process reports its clock-sync state and its offset to the EGSE PC (SNTP) in `Hello` and about every minute, and these are recorded;
    - the EGSE PC serves NTP (chrony), and Mission Control laptops sync to it;
    - freshness and deadlines use monotonic clocks only;
    - cross-device alignment is for review, never for safety logic.
- **Consequences:** recordings from different devices can be lined up, and a reviewer can see whether to trust it. The ≤ 2 ms alignment stays "proposed": real cross-device offsets are measured at the first integration test, and the target is set from those measurements. *Revised (meeting 2026-11-26).*
- *Revised (30 November 2026):* a DAQ re-anchor is clamped to at least the last sample time plus one scan period, so sample times never go backwards. Each process anchors its wall clock once, at start, and never re-anchors. `SYNCED` means the operating system reports NTP synchronisation, with no threshold until the offsets are measured.

### ADR-015: One health core and state rules

- **Context:** CAN and DAQ named the same health fields differently, and the `DEGRADED` rule used only CAN's names.
- **Decision:** one `HealthReport` core (`link_state`, `detail`, `last_activity_unix`, `lag_ms`, `rate` + unit, `counters`) and one `link_state` rule. `DEGRADED` keys on `lag_ms`. Component and channel state rules are in §5.7.2 and §5.8.
- **Consequences:** the server applies one rule to every source. Logger health is reported separately.

### ADR-016: Catalog names

- **Context:** the draft and DAQ used different names; DAQ left out `source_type` and `connection`.
- **Decision:** `display_name`, `nominal_rate_hz`, plus `calibration` and `input`. `type` and `connection` are always set. One `Register` shape. Channels are never removed in a session.
- **Consequences:** one catalog shape for every source.

### ADR-017: Staleness defaults

- **Context:** at 1 Hz, a 1000 ms default made valve state flicker. LA-ALL-03 proposes a 2 s default, and ORN-TEL-04 a 3 s "no signal" for ground radios.
- **Decision:**
    - an unconfigured channel defaults to 2000 ms;
    - about-1 Hz and on-change channels: 5000 ms;
    - fixed-rate sources: `max(3 batch periods, 250 ms)`;
    - an LTT component with no frame for 3 s is "no signal" (`STALE`).
  The numbers are marked "proposed by the requirements draft". One key shape.
- **Consequences:** to revisit when electrical confirms send rates. *Revised.*

## Delivery, recording and commands

### ADR-018: Delivery and identity

- **Context:** ORN-DAQ-01 and ORN-SW-10 require zero dropped data at full load. A restarted source could be given its old session.
- **Decision:**
    - **DAQ and CAN** use acked delivery: acks, a 30 s backfill window, and **resume** after a reconnect (the server says where to restart; the source re-sends what wasn't acknowledged);
    - it covers everything that goes **source → server**: telemetry batches (including the status that confirms commands) and, for CAN, command write results (`DispatchResult`, `SettleUpdate`, de-duplicated by `command_id`);
    - **raw CAN frames** (`PublishRawCan`, for the Launch App's CAN log view) are acked and backfilled the same way, on their own stream with `raw_resume_after`, so an open log view has no hole after a short outage. The server forwards re-sent frames marked `backfill`; apps insert them in frame order (`frame_seq`, ties by `received_unix`). Frames given up are reported like batches: `lost` from the source, and a `Gap` (`OUTAGE`, `LOST_AT_SOURCE`, or `LOST_IN_TRANSIT` for a slow view) in open views (29 November 2026). Loggers don't record raw frames; the CAN source's `.canlog` is the raw record (ADR-038). The server keeps only a 30 s resume buffer for the log view, so a view opened fresh starts empty (ADR-048);
    - **nothing that goes server → source is backfilled** (commands, raw sends, `Cancel`, `Query`): a command is never re-sent, and one not written before its deadline expires. Health and heartbeats aren't backfilled either;
    - **final states never change:** a backfilled result or status that arrives after its command is final (for example `UNCONFIRMED` after the confirm timeout) is recorded with a "late" event, and the command stays as it was;
    - **RLCS and the fake source aren't acked:** after a reconnect they send live data only. RLCS keeps Omnibus's behaviour (ZMQ publish, no acks or re-sends) (29 November 2026). They count what they read but couldn't send while disconnected, and report it in `lost` on their first batch after re-registering (RLCS in `LOST_UNIT_PACKETS`), so the first-batch rule makes an `OUTAGE` gap with a count;
    - **the Omnibus adapter isn't acked** for any component, whatever its kind: after a reconnect it sends live data only, and reports what it couldn't send in `lost`, like RLCS (29 November 2026, cross-check);
    - **a component restart** (a new `instance_id`) loses its unacknowledged data: the server sends subscribers and Loggers a `Gap { reason: RESYNC }` with no count for it (amount unknown);
    - every source sends a random `instance_id`, and Loggers drop duplicates by `(component_id, instance_id, sequence)`;
    - the sender assigns `sequence`, which never resets within an instance;
    - snapshots and subscriptions line up on `revision`.
- **Consequences:** DAQ and CAN lose nothing for outages shorter than 30 s, and restarts aren't mistaken for duplicates. Re-sent data reaches the server late and goes on to the history, open screens and Loggers (ADR-048). A command pending during a short outage can still be confirmed by backfilled status, within its timeout. Data is lost only when an outage outlasts the window (an `OUTAGE` gap) or the window overflows; the Pi benchmark must show zero drops at full load (ORN-SW-10).
- *Revised (27 November 2026):* the meeting (26 November) had made CAN live only, with no re-send; CAN now backfills its source → server data like DAQ. Raw CAN frames were briefly made live only, then backfilled again to fill holes in the CAN log view; they're still not recorded by Loggers.
- *Revised (29 November 2026):* RLCS stays unacked, as in Omnibus; raw-frame loss is reported explicitly (`PublishRawCanRequest.lost`, `SubscribeRawCanResponse.gap`). Later the same day: sources that aren't acked report what they couldn't send in `lost` (an `OUTAGE` gap); a component restart gives a `RESYNC` gap with count 0; the Omnibus adapter isn't acked for any component.
- *Revised (30 November 2026):* every source stream names its component, instance and session in its first message (`SourceBinding`), so binding never depends on the HTTP connection. A second registration of a component that's still connected is refused (`ALREADY_EXISTS`), even from the same instance; it succeeds once keepalive (1 s ping, 3 s timeout) drops the old connection. The server discards (but acks) a batch it already took, and closes a stream that skips a sequence, so the source resumes from the hole. Backfilled samples never make a channel `LIVE`. Acked sources report loss given up during an outage on their first newly built batch. The 30 s window runs on the source's monotonic clock from when an item was published.

### ADR-019: Recording and replay

- **Context:** no recording API existed; CAN wrote its own log; logs must survive a network failure.
- **Decision:**
    - one Logger on the EGSE PC and one in each Launch App (run by its backend) each record **everything** in Orion's recording format, through a resumable `SubscribeRecording` (batches including backfill, gaps, catalog, component and channel state changes, command and arm events). Raw CAN frames aren't recorded by Loggers;
    - every CAN source also keeps its own raw log (`.canlog`, in `log_dir`): **the raw record** of every received and sent frame, which also covers outages longer than the 30 s backfill window (ADR-018, ADR-038);
    - one writer and file-format family (Logger, `.canlog`, command journal), owned by the logging issue;
    - one replay tool reads recordings and `.canlog`, keeps IDs, registers `REPLAY`, never re-sends commands, and is refused in ops. Replay is `orion replay` only: `file:` is only its input (`[replay] input`), never a source port, and every source check refuses it (`source.port: file: is for orion replay`). It may reuse the CAN driver's file reader internally.
- **Consequences:** recordings hold decoded data and events; raw frames live in each CAN source's `.canlog`. Retention is 30 s (`recording_retention_s`, ADR-048): the Launch App's Logger is complete for pad-link drops up to 30 s; the EGSE PC's Logger isn't affected. *Revised (meeting 2026-11-26):* one Logger per Launch App; every CAN source keeps its `.canlog`. *Revised (27 November 2026):* raw frames are no longer recorded by Loggers. *Revised (29 November 2026):* channel state changes (`channel_status`) are recorded; replay is `orion replay` only, and `file:` is never a source port.
- *Revised (30 November 2026):* replay keeps the original sample times, as Omnibus does: it paces on them (with a speed factor), skips long silences rather than waiting them out, and re-sends the recording's own gaps as gaps. It registers one component per recorded component (ADR-003). A `.canlog` replay names the original CAN source file and shows its raw frames in the CAN log view; it never transmits. Every recording starts with the full catalog and current status and carries each component's status about once a second. The Launch App's Logger opens a new file on every server switch, named with the server and its boot.

### ADR-020: Commands

- **Context:** the issues and the draft disagreed on the command shape and the confirmation rule. ORN-SAFE-02 requires undeliverable commands to be dropped, never sent late. ORN-SAFE-05 requires telling "sent" from "confirmed".
- **Decision:**
    - **Request:** an operation on a device, typed params, `ttl_ms` (default 5 s, proposed by the requirements draft), `request_id`, and `via` when the device has several routes.
    - **Delivery:** written before the deadline or not at all. No automatic retry.
    - **Confirmation:** by a status sample showing the expected value, after `settle_after_seq`.
    - **Config:** `critical` is required when `command = true`; the settle time (`confirm_settle_ms`) defaults to 200 ms and can always be set per actuator, from electrical. Mocks reply after it.
    - **Control:** unary arming, `command_operators`, a persistent journal.
- **Consequences:** a sent frame is never mistaken for an effect. The command path is one place to test (ORN-SW-09). *Revised (meeting 2026-11-26: the settle time keeps its 200 ms default).*
- *Revised (29 November 2026):* Orion's own refusals (non-compliant or refused by policy) are RPC errors, never receipts, and each is posted as a `COMMAND_REFUSED` event; `REJECTED` is removed from `CommandState`. A receipt means the command entered the hardware path, so hardware-side outcomes (`FAILED`, `UNKNOWN`, `CONFIRMED`) are always distinguishable from Orion API errors (§5.10 rule 0).
- *Revised (30 November 2026):* `UNCONFIRMED` is its own final state: written, but no confirmation within `confirm_timeout_ms` (ORN-SAFE-05's "unconfirmed"). `UNKNOWN` now means only "may have been written". Every final state and refusal carries a typed `CommandReason` (ADR-049). `ttl_ms` is optional (absent = the operation's default, 5 s) and capped at 5 s, ORN-SAFE-02's delivery window; a scripted sequence's `ttl_ms` bounds its first step. With no write result by the deadline plus 2 s, a command ends `UNKNOWN`. A command waiting for a rate-limit token waits until its deadline, then ends `EXPIRED`: Omnibus paces commands rather than refusing them, and a "disarm all" burst must not lose commands (LA-TEL-02). A server restart ends commands still waiting for a write result `UNKNOWN`, and written ones `UNCONFIRMED`, each with the restart as its reason. A source that loses its server link fails its queued commands unwritten. A safe-state command cancels queued commands for that device on every route. When an arm ends, its holder's unwritten critical commands fail. `confirm_timeout_ms` defaults to 2000 ms (proposed). Arming: `duration_ms` is required (0, or above `max_arm_ms`, is refused); arms end at a server restart; only `command_operators` may arm or force-disarm. `command_operators` lists exact station IDs, or `"*"` for every station, and is required in both modes.

### ADR-021: LTT is two-way; command routes; the operator picks

- **Context:** operations use LTT for abort commands. ORN-SAFE-04 requires an exact target, and several ground radios share message types.
- **Decision:**
    - commands may go over LTT;
    - a device may have several **routes**, one per link (`can-injector`, `can-ltt-1`, `can-ltt-2`, or a USB debug source such as `can-desk`), each owned by one source;
    - if a device has more than one route, the request must name `via`, otherwise the call fails with `INVALID_ARGUMENT`. Only the request carries `via`; the receipt (`CommandReceipt.via`) and events report the route used;
    - Orion never picks or switches a route on its own.
- **Consequences:** the operator picks the link, as in Omnibus. *Revised.*

### ADR-022: The RLCS switch path is kept as in Omnibus (superseded)

- **Status:** **superseded by ADR-006** on 25 November 2026. ORN-SAFE-06 wins: Orion doesn't carry the switch → CAN path.

## Running it

### ADR-023: Transport and the benchmark gate

- **Context:** under Source–Server–Sink, all traffic goes over loopback on the Pi. ORN-SW-10 and ORN-DAQ-03 set load and latency targets.
- **Decision:** ConnectRPC over TCP. A Pi benchmark gates the prototype:
    - a fully loaded 1 Mbps CAN bus plus 20 channels × 1 kHz DAQ for 60 minutes, with apps and Loggers subscribed;
    - zero dropped messages;
    - ORN-DAQ-03's targets: DAQ data leaves the pad at least every 250 ms and reaches Mission Control within 250 ms of acquisition; acquisition-to-display latency ≤ 500 ms at the 95th percentile (proposed); display update ≥ 40 Hz;
    - memory growth ≤ 10 MB/h after 10 minutes.
  Unix sockets only if it fails.
- **Consequences:** performance is measured, not assumed. *Revised.*
- *Revised (30 November 2026):* the gate carries every target in ORN-DAQ-03 (250 ms to Mission Control, 500 ms to display, 40 Hz), not only the 500 ms display latency; the requirement wins (ADR-034).

### ADR-024: Deployment

- **Context:** Omnibus uses Docker Compose; the plans said systemd.
- **Decision:** a systemd target with `orion@<role>-<id>` units, an `orion-ctl` script (start, stop, status), and Ansible. No Docker for Orion.
- **Consequences:** per-process restarts. Mission Control processes are run by the Launch App backend.
- *Revised (30 November 2026):* units never give up on a crashing process (no start limit), with a growing restart delay, as Omnibus's Docker `unless-stopped` never gives up. A config error (exit 78) is never restarted.

### ADR-025: Configuration

- **Decision:**
    - TOML, one file per process, with `config_version`, strict keys, `[orion]` and `--console`;
    - the port grammar (`mock:<scenario>` in-process, `auto` test-only); `file:` is only `orion replay`'s input, never a source port (ADR-019);
    - one config toolkit (strict decode, path-qualified issues, defaults step);
    - one ID validator and channel-key type in Go and TS;
    - a source file keeps `type` in `[source]` (`can`, `daq`, `rlcs`, `fake`), checked against the subcommand before any other check, so a file given to the wrong role gets one clear error. The role still comes from the subcommand.
- **Consequences:** typos fail the check. New key names are C-4. *Revised (26 November 2026): `type` kept as a cross-check.* *Revised (29 November 2026):* `file:` left the source port grammar (only `orion replay`'s input).

### ADR-026: The shared source runtime

- **Context:** seven source kinds, of which only CAN and DAQ were designed, and they shared almost nothing.
- **Decision:** one runtime:
    - `Output` (the CAN `Sink` interface was renamed `Output`, which is done in the code; it's later replaced by the runtime's `Output` in [§7.5](07-source-runtime.md). "Sink" keeps its architecture meaning);
    - batch builder;
    - delivery;
    - health reporter and counter names;
    - backoff and `link_state`;
    - `Clock`;
    - catalog builder;
    - command executor;
    - containment;
    - lifecycle;
    - diagnostic logs;
    - the console `Output`;
    - one column-oriented `Series` type mirroring the wire.

  One counters-and-IDs table and one queue table are normative ([§5.3](05-wire-contract.md#53-counters-and-ids), [§5.12](05-wire-contract.md#512-counters-and-queues)).
- **Consequences:** every source behaves the same, and new sources are small.

### ADR-027: Mocks

- **Decision:**
    - `mock:<scenario>` runs in-process;
    - one fault vocabulary (`link_down`, `silence`, `stall`, `device_restart`, `corrupt`, `withhold_confirmation`) with `at_s`/`for_s`;
    - Python serial mocks are kept only for byte-level tests;
    - one shared scenario, `mock:cold-flow` (`mock-daq`, `mock-can`, `mock-rlcs`), defined in §6.12.1, is the single definition of the mock data (it replaces the earlier interface draft's tables: id `mock-daq`, the pad's real sensors, spares disabled, about 200 frames/s, replies after `confirm_settle_ms` + 50 ms);
    - apps test against the Orion mocks;
    - a mock commandable actuator reports its new state `confirm_settle_ms` + 50 ms after a write, so commands confirm;
    - fake, mock and replay data are `SIMULATED`, and an ops server refuses all three.
- **Consequences:** one way to script failures for every source; random or scripted data can never look live on launch day. *Revised (meeting 2026-11-26: the fake source is covered too).*
- *Revised (30 November 2026):* the `cold-flow` scenario's channels are now the sensors in Omnibus's pad config (OPT-301, FPT-301, CDPT-401, NPT-201, NPT-202, OPT-101, the flowmeter, the anemometer), with a cold-flow fill profile; `mock-can` commands only what operators command today (altimeter arm and disarm, the external 5 V), and the injector valve is read-only.

### ADR-028: Lifecycle and diagnostic logs

- **Decision:**
    - **Exit codes:** `0` clean, `1` runtime failure, `78` config error (`EX_CONFIG`, never restarted). Every exit except 78 is restarted, including Go's exit 2 on an unrecovered panic.
    - **Shutdown:** on SIGTERM, flush then close.
    - **Readiness:** systemd notify plus health.
    - **Diagnostic logs:** `log/slog` JSON with `role`, `component_id`, `instance_id`, `session_id`, written locally and shipped to the server (ADR-040).
- **Consequences:** systemd and the bundled backends supervise every role the same way.
- *Revised (30 November 2026):* config errors moved from exit 2 to 78, because Go exits 2 on an unrecovered panic and a crash must always restart. A source is ready once its config is checked and its runtime has started, without waiting for the server. Shutdown is bounded at 5 s: queued commands fail unwritten (`SHUTTING_DOWN`), and a write in progress finishes. A source refused at registration for a config mistake (version, mode, simulated data in ops, a bad ID, a missing field, an unlisted unit, a duplicate operation, acked delivery where it isn't allowed) exits 78; it retries only refusals that can clear by themselves (a duplicate registration, an operations mismatch, an unbound stream, a sequence hole). SIGINT and the Windows stop signal count as SIGTERM. Every driver's hardware read has a stated timeout, so a stuck driver is caught without a watchdog.

### ADR-029: Apps

- **Decision:**
    - one Electron + Go hosting pattern for the Launch App and Data Studio;
    - the renderer ↔ backend messages are generated from one schema;
    - DAQms gets a generated TS client (read-only);
    - plots, dashboards and the tare screen stay per app; the zero offsets themselves are shared server state (ADR-037).
- **Consequences:** both Electron apps share packaging and IPC work.

### ADR-030: Parsley

- **Decision:**
    - the Parsley-go shared-types issue defines the API;
    - `format_line` is unpadded;
    - gen_parsley becomes the only generator long-term;
    - Parsley-go targets the `2027-overhaul` yaml;
    - every port passes one shared fixture set in CI;
    - fixtures go in `testdata/` (private) or `areas/apis/orion/fixtures/` (shared).
- **Consequences:** decoders can't drift silently.

### ADR-031: DAQ specifics

- **Decision:** this specification is canonical for the DAQ source: its file, checks and calibration types are in §6.7, and its read loop, timing, loss handling and health in §8.2. The earlier DAQ Source and Data Schema is history only (§8.2.1). Differential wiring uses T7 native pairs plus the Mux80 table. Limits come from the T7 datasheet.
- *Revised (29 November 2026):* the DAQ details are inlined into the specification, which stands alone; it no longer points at a separate DAQ document.
- *Revised (30 November 2026):* LJM's stream receive timeout is set explicitly, to max(1000 ms, 10 batch periods). The stream is always stopped before it's configured. `ANY` stays allowed, as in Omnibus; the opened serial number is shown in status, with an event on every open and a warning if it changes. The native DAQ file uses the Omnibus adapter's channel IDs, so channel keys survive the cutover.

### ADR-032: Data Studio

- **Decision:** Electron plus Go (the current prototype), with a dataset model that matches the wire shape.

### ADR-033: Code conventions

- **Decision:** one Go version policy (apps pin a toolchain; libraries set a minimum), one CI template, and coverage that follows ORN-SW-09:
    - **branch coverage**, 85% overall and 100% on command-encoding and command-routing paths;
    - measured in CI with a branch-coverage tool (for example `gobco`), which reports against both targets;
    - statement coverage (`go test -cover`) may still be printed as a quick indicator, but it isn't the target.
- **Consequences:** Go's own tooling measures statements only, so CI adds a branch-coverage tool. That's one more pinned tool, and it makes the coverage step slower than plain `go test -cover`. *Revised.* *Revised (29 November 2026):* branch coverage is measured with a branch-coverage tool in CI; statement coverage is only an indicator.

### ADR-034: Requirements and scope

- **Decision:**
    - the requirements draft is the reference for v1, and **wins over this specification where they conflict**;
    - gaps get one issue each;
    - DAQms stays the DAQ screen through v1;
    - the schedule is unchanged.

## Added to meet the requirements draft

### ADR-035: Named operations and subsystems, from one reviewed file

- **Context:** ORN-SAFE-05, ORN-GNC-01, ORN-PAY-01, LA-TEL-01/02/05 and LA-GNC-02 need named operations (altimeter arm/disarm, canard reset, motor calibration, 5 V, cameras, charging, payload power), confirmed from status. ORN-TEL-03 needs subsystem state in one request.
- **Decision:**
    - **One reviewed operations file,** loaded by the server (subsystem tags, routes, the ops check) and by every CAN source, and owned with the subsystem leads. It maps each operation to:
        - a RocketCAN message, with fixed and parameter fields;
        - a confirmation rule (a channel plus the expected value);
        - critical/safe state, whether it's sensitive, and its subsystem.
    - **Subsystems:** devices carry a `subsystem` tag, and `GetSnapshot` accepts subsystems.
    - **"Disarm all"** is the app sending one confirmed command per board.
- **Consequences:** apps get ready-made, confirmed operations, and no app hard-codes CAN.
- *Revised (30 November 2026):* every named operation MUST have a confirmation channel (`confirms_via`, with `state_param` or `confirm_value`), and the server refuses to load one without it, because ORN-GNC-01, ORN-PAY-01, LA-GNC-02 and LA-TEL-05 need every operation to end confirmed or unconfirmed. Only raw sends end at "sent".

### ADR-036: Error-set channels and error history

- **Context:** ORN-GNC-03 requires each board's errors by name, current and historical, with first and last seen times.
- **Decision:**
    - channels whose value is a set of active error names are marked `error_set`;
    - the server keeps per-name first/last-seen history for the operations session (§2.5; `ListErrors`, `WatchErrors`), rebuilt from the journal's `ERROR` events after a server restart;
    - appearances and clearances become events, and are recorded;
    - a source marks a channel `error_set` only when it has names for the errors. RLCS's error code is a plain number with no bit or name table yet, so it's published as the number channel `error-code` (unit `counts`); an error-set channel is added once a table is agreed with the RLCS team (C-10).
- **Consequences:** history doesn't depend on when an app opened. The server sees only names, not CAN. *Revised (29 November 2026):* the history covers the operations session; the RLCS error code is a number until its table exists.

### ADR-037: The server event journal and shared zero offsets

- **Context:** ORN-SAFE-08 requires every station to see each command and its sender within 1 s. ORN-LOG-01 requires a time-ordered event log on the server. ORN-DAQ-04 and ORN-DAQ-06 require zero offsets and test markers in that log. LA-ALL-06 requires an event view.
- **Decision:**
    - **The event journal:** the server keeps it on disk. It holds commands (request plus each receipt, with station and outcome), requests Orion refused (`COMMAND_REFUSED`, with station, code and reason), arms, component and connection changes, board errors, zero offsets, markers and clock events.
    - **`EventService.WatchEvents`:** history since the operations session started (§2.5), then live, filterable by kind and subsystem. `event_seq` counts within the operations session and continues across server restarts, so a resuming app never meets a reset counter.
    - **`PostEvent`:** for markers.
    - **Zero offsets** are shared server state (`SetZeroOffset`), applied for display by every app and recorded. Raw data is never changed.
- **Consequences:** this replaces "tare lives only in the app". There are no per-subsystem control locks in v1: the journal's visibility plus the single arm is enough; revisit after v1 if operators ask. *Revised (meeting 2026-11-26).* *Revised (29 November 2026):* requests Orion refuses are journalled as `COMMAND_REFUSED` events; the journal covers the operations session, and `event_seq` continues across server restarts.

### ADR-038: Transmitted frames are logged

- **Context:** ORN-AV-02 requires every transmitted frame to be recorded, with the requesting station.
- **Decision:** CAN sources write every TX frame to their `.canlog`, marked TX, with `request_id` and `operator_id`, next to every received frame (before decoding). They also send TX frames as `RawCanFrame` (`direction = TX`) to the CAN log view, backfilled like batches (ADR-018). They don't go to Loggers.
- *Revised (27 November 2026):* TX frames were also sent to Loggers for recording; the `.canlog` is now the record. Raw frames to the CAN log view are backfilled.
- *Revised (30 November 2026):* every `DispatchResult` also carries the frame(s) written, and the server journals them with the station, so a transmitted frame is recorded on the server even when the `.canlog` can't be written. A CAN source whose `.canlog` fails keeps reading and keeps accepting commands (abort commands over LTT, ORN-TEL-02), and shows `DEGRADED`. A TX frame is logged before it's written and its outcome after. Lines that fail framing are kept in the `.canlog`, marked.

### ADR-039: Recent history and persisted latest values

- **Context:** LA-DAQ-01 needs plots with a 10 s to 10 min window, even when opened mid-test. ORN-TEL-05 (SHOULD) wants the last GPS fix kept across a restart.
- **Decision:**
    - the server keeps 10 minutes of history per channel in memory, served by `GetHistory(keys, since, max_points)`: raw, or min/max-decimated and marked as such;
    - the latest-value table is saved to disk, and restored as `STALE` after a restart.
- *Revised (30 November 2026):* the 10-minute history is trimmed by arrival time at the server and queried by sample time, so replayed data, which keeps its original times (ADR-019), is kept like live data.

### ADR-040: Diagnostic logs shipped to the server

- **Context:** ORN-SW-11 requires every node's and the Launch App's logs to be viewable at Mission Control within 5 s, filterable, kept for the session and surviving restarts (in this specification, the operations session, §2.5).
- **Decision:**
    - every process and the Launch App ship their structured log records to the server (`LogService.ShipLogs`), buffering on local disk while disconnected;
    - the server stores them for the operations session, across restarts, numbered by `LogRecord.seq` (continuing across restarts), and serves `QueryLogs`/`WatchLogs`.
- *Revised (29 November 2026):* "the session" is the operations session (§2.5), and `LogRecord.seq` continues across server restarts.
- *Revised (30 November 2026):* shipping is one-way. Each record carries `(instance_id, seq)`; a process re-sends its last 30 s of records after reconnecting, and the server drops duplicates by that key, so a jump in `seq` shows exactly what was lost. Each process's local log stays the complete copy.

### ADR-041: Pad link priority

- **Context:** ORN-SAFE-07: Orion traffic must never degrade the RLCS link on the shared pad link.
- **Decision:**
    - RLCS shares the pad network link with DAQ and CAN, so all three of these are **required**:
    - Orion traffic is marked low-priority (DSCP);
    - subscriber bandwidth over the pad link is capped (configurable; the value, C-8, is set from measurements);
    - an acceptance test runs full-rate DAQ and CAN while measuring RLCS link health.
- **Consequences:** RLCS health under full Orion load is part of acceptance. *Revised (meeting 2026-11-26).*
- *Revised (30 November 2026):* every Orion process, the server included, marks its traffic CS1, a fixed value with no config key.

### ADR-042: Raw and scripted sends are test-only

- **Context:** LA-AV-03 requires raw and scripted senders to be unavailable in operations mode. ORN-AV-04 (SHOULD) wants scripted timed sequences.
- **Decision:**
    - the server refuses `SendRawCan` and `SendRawCanSequence` in ops, on every link;
    - `SendRawCanSequence` sends timed steps (≤ 10 ms timing error) in test mode;
    - abort actions such as disarm are named operations (ADR-035), not raw sends;
    - **protected messages** (`RawCanMessageSpec.protected`: `*_CMD`, `CONFIG_SET`, `TELEMETRY_STATE_SWITCH`): in test mode everything raw is allowed, but apps MUST require a deliberate action (hold-to-confirm, naming the message and the target) before sending a protected message, like sensitive operations (LA-ALL-05).
- *Revised (29 November 2026):* what `protected` means in test mode.
- *Revised (30 November 2026):* in test mode, a safe-state command for any device stops a scripted sequence that's running: the remaining steps aren't sent, the sequence ends `UNKNOWN` (`SEQUENCE_INCOMPLETE`), and the safe-state command is written next.

### ADR-043: Node status and offline releases

- **Context:** ORN-SW-04 requires each node's health (version, uptime, disk, connected sources) at Mission Control and in one CLI check. ORN-SW-06 requires offline deploy, update and rollback.
- **Decision:**
    - `NodeStatus` per host, in `ServerStatus` and the status stream;
    - `orion-ctl status`;
    - releases kept on the EGSE PC (`/opt/orion/releases/<version>`, a `current` symlink), an offline Ansible bundle, and `orion-ctl rollback`.

### ADR-044: The Omnibus adapter

- **Context:** ORN-SW-07 requires Omnibus to stay fully usable and run beside Orion undisturbed until each migration stage is approved. LA-SW-02 requires the Launch App to work against Omnibus without two copies of each module.
- **Decision:** `orion omnibus` (a role on the shared runtime, on the EGSE PC) subscribes to every Omnibus channel and mirrors it into Orion, and enables every Omnibus feature, including command forwarding, through Orion's API. The requirements still apply inside Orion: RLCS-owned actuators and raw sends are refused in ops.
    - **Keys:** device and channel names follow the native rules; only the component differs. Omnibus publishes Python Parsley's names, so the adapter translates them to the RocketCAN names first (§8.6.2 rule 3a).
    - **No raw frames:** Omnibus publishes only decoded messages, so the adapter publishes no raw CAN frames; the CAN log view says so (§8.6.2 rule 4a). *Revised (29 November 2026).*
    - **Several components, one process:** the adapter registers one component per mirrored Omnibus source (`omnibus-daq-ljm`, `omnibus-can-…`, `omnibus-rlcs`), each on its own connection (`Hello`, `Register`, streams). It's one of two exceptions to ADR-003; the other is `orion replay` (ADR-019).
    - **No backfill:** none of its components is acked (`acked_delivery = false`), whatever its kind. After a reconnect it sends live data only and reports what it couldn't send in `lost` (an `OUTAGE` gap). `backfill_window_s` in its file is an error.
    - **Command confirmation:** the adapter numbers every `CAN/Parsley` message it receives, per component, in `source_seqs`, and `Write` returns the current number as `seq_at_write`, so adapter commands confirm with the normal rule.
    - **No read-only mode:** per-target ownership (`native_command_devices`) is the only control over what it commands.
    - **No reverse bridge:** after a part is cut over, Omnibus runs with only its native components.
- **Consequences:** apps use one Orion contract before and after each cutover. Design in §8.6. Without backfill, a link drop between the adapter and the server loses what Omnibus published meanwhile, counted in `lost`. *Revised (29 November 2026):* no backfill for any component (this replaces "each follows its native delivery rule"); message numbers for command confirmation; no read-only mode.
- *Revised (30 November 2026):* a component with no message for 5 s (the limit Omnibus's own receivers use) is `DOWN` (`OMNIBUS_UNREACHABLE`). Skipped DAQ scans aren't marked, as in Omnibus. An Omnibus unit not on the unit list is passed through, and the channel is flagged `unit_unlisted`. The native DAQ file uses the adapter's channel IDs (ADR-031).

### ADR-045: Data Studio owns export, logger dumps and long-term history

- **Context:** ORN-DAQ-07 (export to CSV and JSON), ORN-AV-05 (logger-board dumps) and ORN-AV-06 (cross-session history) had no owner.
- **Decision:** Data Studio provides them, reading Orion recordings. The requirements author is asked to move those rows under Data Studio.

### ADR-046: Numbers proposed by the requirements draft are adopted

- **Decision:** the draft's proposed numbers are used, and marked as such, so they change when the owning subsystems agree different values:
    - stale default 2 s;
    - LTT "no signal" 3 s;
    - default TTL 5 s;
    - local-mode cold start under 2 minutes (ORN-TEL-02);
    - benchmark load and latency;
    - display and alert times.

## Added after the meeting

### ADR-047: The app sets the CAN priority; the CAN source sends it as given

*Decided (27 November 2026), from the review of universe PR #49.*

- **Context:** the CAN source had a `tx_prio` setting (default `HIGHEST`) that it applied to every command, and raw sends fell back to it when `prio` was empty. The review of PR #49 asked that the bridge send exactly the message it's given, with the priority owned by the Launch App. Omnibus works this way: its CAN process encodes `msg_prio` exactly as received, every client sets it, and a message without `msg_prio` is never sent (Parsley raises an error, which stops Omnibus's parsley process).
- **Decision:**
    - the CAN source has no priority setting: no `tx_prio` key and no default;
    - the app sets `prio` on every command (`CommandRequest.prio`) and every raw message send (`RawCanMessage.prio`);
    - the server refuses a command or raw message send without `prio` (`INVALID_ARGUMENT`, "missing prio"), the same way it refuses a missing `via`;
    - the server passes `prio` to the source in `GenericCommand.prio`, and the CAN source (and the Omnibus adapter, as `msg_prio`) builds the frame with it as given;
    - `tx_board` is unchanged: an empty `board_type` still means the source's `tx_board`.
    - the catalog doesn't advertise priorities for commands: apps take the allowed values from the RocketCAN `msg_prio` definitions themselves, as Omnibus's dashboard does from Parsley (`RawCanMessageSpec.prios` for raw sends is unchanged);
    - apps pre-select the first `msg_prio` entry (`HIGHEST`), exactly as Omnibus's CAN sender does. The operations file can't suggest a priority;
    - the server checks only that `prio` is present. Apps only offer names from the RocketCAN `msg_prio` definitions, and an unknown name would still fail when the CAN source encodes (`FAILED`).
    - *Corrected (27 November 2026):* an earlier same-day answer had a `default_prio` in the operations file and `CommandInfo.prios`/`default_prio` in the catalog. Both were removed to match the universe code.
- **Consequences:** a command's priority is visible in the request and the journal, and is the same whichever source sends it.

### ADR-048: Backfill, one definition for both legs

*Decided (27 November 2026).*

- **Context:** "backfill" was defined only for source → server delivery (ADR-018). The pad link between Mission Control and the EGSE PC is the connection most likely to drop, and every client (the Launch App, its Logger, DAQms) crosses it, but each client stream recovered in its own way: telemetry within 10 s, recordings within a proposed 120 s, the raw CAN view not at all. Data a source re-sent after an outage went only to Loggers, so open plots kept the hole.
- **Decision:**
    - **one definition** (§5.16): after a connection drops and comes back, the receiver says the last thing it has, and the sender re-sends everything after that, as long as it still holds it; what it no longer holds is reported as a gap. Backfill only re-sends data that already happened, never an action, so commands and anything server → source are never backfilled;
    - **leg 1, source → server:** as ADR-018 (acks, resume point, 30 s);
    - **leg 2, server → client:** the client passes its own last position when it re-subscribes; no acks; the server keeps a 30 s window for live telemetry (`from_revision`), the raw CAN log view (`SubscribeRawCan.from_position`, new) and the recording subscription (`recording_retention_s` = 30 s). The event journal (`from_seq`) and the diagnostic log view (`WatchLogs.after_seq`, new) resume from what the server stores for the operations session. Status streams send the full state on reconnect; command outcomes are asked for by `request_id`;
    - **late data crosses both legs:** a batch a source re-sends after an outage goes into the 10-minute history in sample-time order, to live subscribers marked `backfill` (apps slot it in by sample time), and to Loggers; it changes a latest value only where it's newer.
- **Consequences:** a pad-link drop of up to 30 s leaves no hole in the Launch App's plots, raw CAN view, recording, event log or log view. Longer drops show explicit gaps; plots refill from the 10-minute history, events and logs are always complete. The server holds 30 s of revisions, raw frames and recording items in memory. *Revised (29 November 2026):* the journal and stored logs are kept for the operations session (§2.5).

### ADR-049: Typed, explicit and checkable

*Decided (30 November 2026).*

- **Context:** reasons were text (`FAILED "link busy"`), several fields used magic values ("`ttl_ms` 0 means the default", "count 0 means unknown", "an empty list means all"), and some defaults were only implied. Apps, tests and reviewers couldn't check any of these reliably.
- **Decision:**
    - **typed reasons:** every final command state, refusal and component state carries a typed enum (`CommandReason`, `SessionReason`, `StatusReason`). Refusals carry it as a Connect error detail (`CommandRefusal`, `SessionRefusal`). Text is only an optional detail for people;
    - **no magic values:** a count, clock offset or settle point that isn't known is absent (proto3 `optional`); `ttl_ms` absent means the default, and 0 is refused; `ArmRequest.duration_ms` 0 is refused; a resume position that's absent means "from now", and N means "after N" (0 = from the oldest kept); "all channels" and "all components" are typed flags (`all`, `all_components`), and keys not live yet come back as `pending_keys`; config lists that mean "everything" say `["*"]` (`command_operators`, the Logger's `components`);
    - **listed defaults:** every config default is in the §6.2 table, and every fixed value in §5.18;
    - **checkable rules:** every config rule is checked by `--verify-config` or a test.
- **Consequences:** apps filter on codes, not words, and a test can assert every outcome exactly. Needs the `.proto` additions in chapter 5. No field uses 0, `""` or an empty list as a sentinel (§5.1 rule 10a); in a resume field, a present 0 means "before the first item", which follows from counters starting at 1 (§5.1 rule 10b, §5.3). The only empty value kept is the unit `""`, which is a listed unit ("no unit").
