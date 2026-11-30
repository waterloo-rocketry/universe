# 3. Design doc

> [!WARNING]
> **Draft.** This chapter is part of the draft Orion v1 specification. It has not been reviewed or approved, and anything in it may change.

Status: **Draft**

**This chapter is Orion's design doc: the list of design decisions for Orion v1.** Every decision is marked with its status:

| Status | Meaning |
| --- | --- |
| **Decided** | Agreed for v1. Build it this way. |
| **Considering** | A proposal, not agreed yet. Listed in [§12.2](12-open-questions.md#122-considering). |
| **Deferred** | Deliberately left out of v1. It may come later. Listed in [§12.3](12-open-questions.md#123-deferred). |
| **Not doing** | Considered and rejected. |

**What it covers:**

- **[Part A, overall architecture](#part-a-overall-architecture):** what the parts are, where they run, and how Orion works without the pad.
- **[Part B, components and the messages they pass](#part-b-components-and-the-messages-they-pass):** one section per capability (telemetry; recording; commands; health and logs).
- **[Part C, how components communicate](#part-c-how-components-communicate):** the transport, the connection rules, and what happens when a link drops or a process restarts.
- **[Part D, running Orion](#part-d-running-orion):** configuration, deployment and supervision, migration from Omnibus, and the code every source shares.

**Who it's for:** everyone with a stake in Orion, including people who don't work on software. Each part is written for a reader:

- **Not on software?** In any section, read **In plain words**, **How the requirements are met** and the **Example scenarios**; they avoid technical terms. The **Decisions** at the end are in plain words too.
- **Reviewing the design?** [§3.1](#31-decisions-at-a-glance) lists every decision, in plain words, with the technical name in brackets.
- **Building Orion?** The rest of each section (diagram, components, contracts) is the technical detail. The exact rules, and the code examples, are in chapters 5 to 9.

**What it's designed against:** the full **Orion and Launch App requirements draft**, copied in [Appendix C](appendix-c-requirements.md). Each section shows, requirement by requirement, what is asked for, what Orion does about it, and which decision does it. [Chapter 11](11-requirements.md) traces every row of the draft, including the Launch App screen requirements that Orion only supplies data for. The team lead's five user stories ([§1.4](01-introduction.md#14-requirements-this-specification-answers)) are examples taken from that draft. They aren't the full list. Where this design conflicts with a requirement, the requirement wins ([§1.3](01-introduction.md#13-conformance)).

**How every section is laid out** (the same order every time):

*For everyone:*

1. **In plain words:** what this part of Orion does, without technical terms.
2. **How the requirements are met:** a table with each requirement, what it asks for, what Orion does about it, and the decision behind it.
3. **Example scenarios:** real situations (a cable pulled, a link dropped, an altimeter disarmed) and what happens, step by step. Most sections also have a DAQ scenario, from the LabJack to the screen.

*For developers:*

4. **Diagram:** the runtime components and which way data and calls flow.
5. **Components:** the runtime parts and what each one owns.
6. **Key contracts:** the invariants: correctness, ordering, delivery and retry rules.
7. **Integration contracts:** the calls and streams other parts use, linking to the chapter with the exact rules and code.

*For everyone again:*

8. **Decisions:** each decision in plain words, with the technical name in brackets, its status, and its decision record (ADR) in [chapter 10](10-decisions.md), which gives the reasons.
9. **References:** related decisions, sections, tracker issues and code.

The detail behind each section is in the rest of the specification: every message and field in [chapter 5](05-wire-contract.md), every config file in [chapter 6](06-configuration.md), the shared source runtime in [chapter 7](07-source-runtime.md), each source in [chapter 8](08-sources.md), and each client in [chapter 9](09-clients.md).

## 3.1 Decisions at a glance

Every decision in this design doc, in plain words, with the technical name in brackets. The section linked from each row has the details, and the record in [chapter 10](10-decisions.md) gives the reasons.

**Part A: overall architecture**

| Decision | Status | Section |
| --- | --- | --- |
| One central server on the pad computer; every source, screen and recorder connects to it (Source–Server–Sink) | Decided | [§3.2](#32-system-overview) |
| No second-level ("child") servers that forward to the main one. Equipment on another computer connects to the main server directly, and working without the pad is local mode, [§3.4](#34-local-mode) (child servers, server links, forwarding) | Not doing | [§3.2](#32-system-overview) |
| Each piece of hardware gets its own small program, so one can restart or fail without affecting the others (one source per process, not goroutines in one process) | Decided | [§3.3](#33-processes-and-placement) |
| Every Orion program is the same installed program, told which job to do when it starts (one binary; the role is a subcommand) | Decided | [§3.3](#33-processes-and-placement) |
| The server, umbilical CAN, DAQ and a recorder run on the pad computer; the radio ground stations, RLCS, the Launch App and its recorder run at Mission Control (placement) | Decided | [§3.3](#33-processes-and-placement) |
| Each LTT radio ground station gets its own program and can send as well as receive; there can be several; the old binary radio format is dropped from v1 (one two-way source per station) | Decided | [§3.3](#33-processes-and-placement) |
| Orion only reads RLCS and never commands it (read-only RLCS source; the switch → CAN path removed) | Decided | [§3.3](#33-processes-and-placement) |
| A board plugged in by USB can send as well as receive, under the same safety rules as every other link (two-way USB debug connections) | Decided | [§3.3](#33-processes-and-placement) |
| The Launch App starts the Orion programs it needs as separate programs, not inside itself (child processes of the same binary) | Decided | [§3.3](#33-processes-and-placement) |
| The Launch App is always connected to one Orion server. One local mode lets a laptop run its own server, either standing in for the pad (ops, every safety rule on) or for bench work (test) (always-on client plus local mode) | Decided | [§3.4](#34-local-mode) |
| The app talks to one server at a time, so a device never shows up twice; leaving local mode asks the operator what to do with each source | Decided | [§3.4](#34-local-mode) |
| The Launch App and Data Studio host their Orion backend the same way, and the messages between screen and backend are generated from one definition (Electron + Go hosting pattern; generated renderer contract; generated TS client for DAQms) | Decided | [§3.4](#34-local-mode) |

**Part B: components and the messages they pass**

| Decision | Status | Section |
| --- | --- | --- |
| Every value is sent in its exact form (number, flag or text), never rounded (typed columns; voltage readings; NaN-safe JSON) | Decided | [§3.5](#35-telemetry) |
| Units come from one agreed list (string units) | Decided | [§3.5](#35-telemetry) |
| A bad value is marked bad on its own; nothing is silently assumed (per-value problems; enums start at UNSPECIFIED = 0) | Decided | [§3.5](#35-telemetry) |
| Lost data is always shown as a marked hole, never hidden: counted when Orion knows how much, marked "amount unknown" when it doesn't, never guessed (lost counts; gaps) | Decided | [§3.5](#35-telemetry) |
| Each value keeps the time it was measured; time-critical checks use a clock that can't jump; every computer's clock offset is reported for review (time fields; monotonic time; clock reporting) | Decided | [§3.5](#35-telemetry) |
| A value's name never changes once it's used (catalog names) | Decided | [§3.5](#35-telemetry) |
| A value is marked out of date after 2 s without an update by default, or 5 s for slow and on-change values; an LTT radio shows "no signal" after 3 s (staleness defaults) | Decided | [§3.5](#35-telemetry) |
| Values are tagged by subsystem, so a whole subsystem can be fetched at once (subsystem tags) | Decided | [§3.5](#35-telemetry) |
| Board errors are tracked by name, with first and last seen (error-set channels and error history) | Decided | [§3.5](#35-telemetry) |
| The last 10 minutes of every value are kept, and the latest values survive a restart (history; persisted latest values) | Decided | [§3.5](#35-telemetry) |
| The exact list of units (C-5) | Considering | [§3.5](#35-telemetry) |
| Signal strength (RSSI, LQI) for each ground station, if its board reports it (C-11) | Considering | [§3.5](#35-telemetry) |
| Two kinds of recorder record everything: one on the pad computer and one in each Launch App. Each CAN link also keeps its own raw log. There's one recording format and one replay tool (Loggers, .canlog, orion replay) | Decided | [§3.6](#36-recording-events-and-replay) |
| A shared logbook of every command, arm, state change and marker, kept on the server and visible to every station; zero offsets shared by every station (event journal; shared zero offsets) | Decided | [§3.6](#36-recording-events-and-replay) |
| Every CAN message Orion sends is logged with who asked for it (TX frames in the .canlog) | Decided | [§3.6](#36-recording-events-and-replay) |
| Data Studio, not Orion, handles export to CSV and JSON, logger-board dumps and long-term history | Decided | [§3.6](#36-recording-events-and-replay) |
| A command is sent before its deadline or never, is never retried automatically, and is confirmed only by the device's own status; dangerous ones need arming. The operator sees "sent", "confirmed" and "not confirmed" as different outcomes (command rules: default and maximum deadline 5 s, settle time 200 ms by default and set per actuator, `UNCONFIRMED` state, arming, command journal) | Decided | [§3.7](#37-commands-and-arming) |
| When a device can be reached over more than one link, the operator chooses the link (command routes; `via`) | Decided | [§3.7](#37-commands-and-arming) |
| The app sets each CAN message's priority, and the CAN program sends it as given (`prio` set by the app; no `tx_prio`) | Decided | [§3.7](#37-commands-and-arming) |
| In operations, Orion refuses to command the injector valves and igniter, which RLCS controls (RLCS-owned actuators refused in ops) | Decided | [§3.7](#37-commands-and-arming) |
| Operator actions come from one reviewed list; "disarm all" is one confirmed command per board (named operations) | Decided | [§3.7](#37-commands-and-arming) |
| Free-form and scripted CAN sends work only in test mode (raw and scripted sends test-only) | Decided | [§3.7](#37-commands-and-arming) |
| Ground commands for QD301 and ignition (auto-sequencing) are outside software's scope and ownership | Decided | [§3.7](#37-commands-and-arming) |
| No per-subsystem control locks in v1: every station sees every command, and dangerous actions need the single arm | Decided | [§3.7](#37-commands-and-arming) |
| A newer command for the same device replaces an older one that hasn't been sent yet (C-2) | Considering | [§3.7](#37-commands-and-arming) |
| Real operator accounts and permissions | Deferred | [§3.7](#37-commands-and-arming) |
| Control locks: who may command which subsystem | Deferred | [§3.7](#37-commands-and-arming) |
| Every source reports its health in the same form, about once a second (one health report) | Decided | [§3.8](#38-health-status-and-logs) |
| Every computer's status (versions, uptime, disk) is visible at Mission Control and in one command (node status; `orion-ctl status`) | Decided | [§3.8](#38-health-status-and-logs) |
| Recorded data and software logs are kept apart; software logs are structured (data vs diagnostic logs; `log/slog` JSON) | Decided | [§3.8](#38-health-status-and-logs) |
| Every program's software logs are collected on the server and viewable from Mission Control (log shipping; `WatchLogs`, `QueryLogs`) | Decided | [§3.8](#38-health-status-and-logs) |

**Part C: how components communicate**

| Decision | Status | Section |
| --- | --- | --- |
| Every program talks over the network the same way, on one computer or across the pad link (ConnectRPC over TCP) | Decided | [§3.9](#39-transport-and-connections) |
| One shared, versioned definition of every message; every connection checks versions first (`orion.v1`; `Hello`) | Decided | [§3.9](#39-transport-and-connections) |
| Every outcome, refusal and fault says why with a fixed code, never only free text, and nothing depends on a hidden default (typed reasons; no magic values; every default listed) | Decided | [§3.9](#39-transport-and-connections) |
| A full-load test on the pad computer must pass before the prototype is accepted (Pi benchmark gate) | Decided | [§3.9](#39-transport-and-connections) |
| On the shared pad link, Orion's traffic is low priority and limited, and RLCS is tested under full Orion load (DSCP marking; per-subscriber cap; RLCS acceptance test) | Decided | [§3.9](#39-transport-and-connections) |
| A faster local channel between programs on the same computer, only if the full-load test fails (Unix domain sockets or named pipes, C-9) | Considering | [§3.9](#39-transport-and-connections) |
| A version tag on every request, not only when connecting (`Orion-Api-Version` header, C-3) | Considering | [§3.9](#39-transport-and-connections) |
| The exact traffic limit per screen over the pad link: 4000 kbps proposed, to be set from measurements (cap default, C-8) | Considering | [§3.9](#39-transport-and-connections) |
| DAQ and CAN programs keep 30 s of what they've sent and re-send it after a drop, so short drops lose nothing. RLCS, simulated sources and the Omnibus adapter send live data only, and count what they miss (acked delivery with a 30 s backfill) | Decided | [§3.10](#310-delivery-reconnects-and-restarts) |
| The server keeps 30 s for each laptop's live views and recorder too, and late data fills in screens and history (one backfill definition for both legs) | Decided | [§3.10](#310-delivery-reconnects-and-restarts) |
| Each program run and each server start has its own ID, so a restart is never mistaken for a reconnect (`instance_id`, `boot_id`, `sequence`) | Decided | [§3.10](#310-delivery-reconnects-and-restarts) |
| Reconnecting to the server retries quickly (0.5 s, growing to every 5 s); reopening hardware retries from 1 s, growing to every 10 s (two reconnect policies) | Decided | [§3.10](#310-delivery-reconnects-and-restarts) |
| Commands are never re-sent or backfilled, and a finished command's result never changes | Decided | [§3.10](#310-delivery-reconnects-and-restarts) |
| Put the operations session's ID on the wire, so a reconnecting screen can tell that a new session started (C-12) | Considering | [§3.10](#310-delivery-reconnects-and-restarts) |

**Part D: running Orion**

| Decision | Status | Section |
| --- | --- | --- |
| One small settings file per program, strictly checked before it starts (TOML; `config_version`; strict keys; `--verify-config`) | Decided | [§3.11](#311-configuration-deployment-and-supervision) |
| On the pad computer, the operating system starts, restarts and stops every Orion program, with one operator tool; at Mission Control the Launch App does it (systemd target, `orion@` units, `orion-ctl`, Ansible) | Decided | [§3.11](#311-configuration-deployment-and-supervision) |
| Every program starts, stops and reports failure the same way; a crash is always restarted, a settings mistake never is (one lifecycle: exit codes, with 78 for config errors; shutdown; readiness) | Decided | [§3.11](#311-configuration-deployment-and-supervision) |
| Old versions stay on the pad computer, so an update can be undone offline (kept releases; offline bundle; `orion-ctl rollback`) | Decided | [§3.11](#311-configuration-deployment-and-supervision) |
| The names of some new settings, such as where journals and logs are kept (C-4) | Considering | [§3.11](#311-configuration-deployment-and-supervision) |
| Running Orion in containers (Docker) | Not doing | [§3.11](#311-configuration-deployment-and-supervision) |
| During migration, an adapter mirrors Omnibus into Orion, commands included | Decided | [§3.12](#312-migration-the-omnibus-adapter) |
| The adapter re-sends nothing after a drop, and offers no raw CAN messages, because Omnibus doesn't publish them (no backfill; no raw frames) | Decided | [§3.12](#312-migration-the-omnibus-adapter) |
| Copying Orion data back into Omnibus (reverse bridge) | Not doing | [§3.12](#312-migration-the-omnibus-adapter) |
| A separate read-only mode for the adapter; choosing per device which system commands it is the only control | Not doing | [§3.12](#312-migration-the-omnibus-adapter) |
| Every source is built on one shared core (the shared source runtime) | Decided | [§3.13](#313-shared-code) |
| Simulated sources run inside the normal program, with one set of switchable faults and one shared cold-flow scenario; simulated data is marked and refused in operations (mocks) | Decided | [§3.13](#313-shared-code) |
| One way of decoding CAN messages (Parsley rules) | Decided | [§3.13](#313-shared-code) |
| Shared code conventions; branch coverage measured in CI (85% overall, 100% for command code) | Decided | [§3.13](#313-shared-code) |

---

## Part A: overall architecture

## 3.2 System overview

**In plain words:** Orion is the ground software between the hardware and the people. Small programs next to the hardware (the **sources**) read the rocket, the pad sensors and RLCS, and send what they read to one central program, the **Orion Server**, on the pad computer. Every screen and every recorder gets its data from that server, and every command an operator sends goes through it. So everyone sees the same values, and every command follows the same rules.

**How the requirements are met:**

| Requirement | What it asks for | What Orion does | Decision record |
| --- | --- | --- | --- |
| [ORN-TEL-01](appendix-c-requirements.md#telemetry-operator) | See rocket data from the umbilical and from each LTT radio at the same time, and know which path each value came from | Each path has its own source, and every value is labelled with the source it came from | [§3.3](#33-processes-and-placement), [ADR-005](10-decisions.md#adr-005-ltt-ground-stations-are-radios-plus-usb-debug-boards-two-way-one-source-each) |
| [ORN-RLCS-01](appendix-c-requirements.md#control-rlcs-operator) | RLCS valve, heater and ignition states, currents and battery voltages available to every operator, and recorded | An RLCS source reads RLCS (it never commands it), so its values reach every screen and every recording | [§3.3](#33-processes-and-placement), [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops) |
| [ORN-DAQ-08](appendix-c-requirements.md#daq-operator) | Pad sensor data on a laptop at the pad, over the local Wi-Fi, when the Mission Control link has failed | DAQms is served from the pad computer and reads the server over the pad Wi-Fi | [§3.3](#33-processes-and-placement), [ADR-004](10-decisions.md#adr-004-placement) |

Every other requirement is met in the sections below; [chapter 11](11-requirements.md) traces every one.

**Example scenario: A tank pressure, from the sensor to the call-out**

During fill, the DAQ operator calls out the oxidizer tank pressure (OPT-301) every 50 psi. The LabJack on the pad reads OPT-301. `daq-main`, on the pad computer, sends each reading to the Orion Server, which passes it to every Launch App and to both recorders: the one on the pad computer and the one at Mission Control. The DAQ operator reads the value in the Launch App. Before the commit criteria, they check that both recordings are growing, on the pad and at Mission Control; both recorders show that in their status, at Mission Control.

*The rest of this section is technical detail for developers. Its decisions are summarised in plain words at the end.*

**Diagram:**

```text
 Links to the rocket:  umbilical = wired CAN, on the pad only;  LTT radio = two-way, pad and flight

┌─ PAD: EGSE PC (Raspberry Pi) ──────────────────────────────────────────────────────┐
│ orion server                the only operations server                             │
│ orion can     can-injector  ◄── USB ── umbilical CAN (injector board)              │
│ orion can     can-upper     ◄── USB ── umbilical CAN (support boards)              │
│ orion daq     daq-main      ◄── USB ── LabJack T7                                  │
│ orion logger  logger-egse   ──► EGSE files                                         │
│ orion omnibus (migration)   ◄── ZMQ ── Omnibus stack, unchanged                    │
└────────────────────────┬───────────────────────────────────────────────────────────┘
                         │  pad network link (Orion traffic marked low priority)
┌────────────────────────┴─ MISSION CONTROL laptops ─────────────────────────────────┐
│ orion can     can-ltt-1     ◄── USB ── ground station 1 ◄── LTT radio              │
│ orion can     can-ltt-2     ◄── USB ── ground station 2 ◄── LTT radio              │
│ orion rlcs    rlcs          ◄── USB ── RLCS clientside (read-only)                 │
│                                        (clientside ◄── RLCS radio ──► towerside)   │
│ Launch App    Electron + bundled Go backend; local mode = its own server + sources │
│ orion logger  (in each Launch App) ──► operator files                              │
└────────────────────────────────────────────────────────────────────────────────────┘
```

```mermaid
flowchart LR
  subgraph PAD["EGSE PC"]
    S[Orion Server]
    CI[can-injector] -->|acked batches, raw frames, health, logs| S
    CU[can-upper] -->|acked batches, raw frames, health, logs| S
    D[daq-main] -->|acked batches, health, logs| S
    S -->|dispatch| CI
    S -->|dispatch| CU
    S -->|recording| LP[Logger] --> FP[(EGSE files)]
  end
  subgraph MC["Mission Control"]
    L1[can-ltt-1] -->|acked batches, raw frames| S
    L2[can-ltt-2] -->|acked batches, raw frames| S
    S -->|dispatch| L1
    S -->|dispatch| L2
    R[rlcs, read-only] -->|batches, not acked| S
    LA[Launch App backend] -->|commands, arming, events, logs| S
    S -->|telemetry, status, events, history| LA
    S -->|recording| LM[Logger] --> FM[(operator files)]
  end
```

**Components:**

| Kind | What it is | Processes |
| --- | --- | --- |
| **Server** | Holds the catalog, latest values, history, staleness, the command and event journals; routes commands | `orion server` (one, on the EGSE PC) |
| **Sources** | Read one hardware connection each and publish its data; CAN sources also write commands | `orion can`, `orion daq`, `orion rlcs`, `orion fake`; `orion omnibus` during migration |
| **Sinks** | Subscribe to the server | Loggers (`orion logger`), the Launch App backend, DAQms; Data Studio works on recordings afterwards |

**Key contracts:**

1. **Data** flows source → server → sinks.
2. **Commands** flow app → server → the chosen route's source → hardware. Nothing else sends to the hardware.
3. **Outcomes, events and logs** come back to every station.
4. There's exactly one Orion Server in an operation. No server forwards to another [ADR-001].

**Integration contracts:** every part speaks the one versioned `orion.v1` contract ([§3.9](#39-transport-and-connections), [chapter 5](05-wire-contract.md)).

**Decisions:**

| Decision | Status | Record |
| --- | --- | --- |
| One central server on the pad computer; every source, screen and recorder connects to it (Source–Server–Sink) | Decided | [ADR-001](10-decisions.md#adr-001-sourceserversink-one-server) |
| No second-level ("child") servers that forward to the main one. Equipment on another computer connects to the main server directly, and working without the pad is local mode, [§3.4](#34-local-mode) (child servers, server links, forwarding) | Not doing | [ADR-001](10-decisions.md#adr-001-sourceserversink-one-server) |

<!-- refs:start -->
**References**

- **Decisions:** [ADR-001](10-decisions.md#adr-001-sourceserversink-one-server), [ADR-004](10-decisions.md#adr-004-placement), [ADR-005](10-decisions.md#adr-005-ltt-ground-stations-are-radios-plus-usb-debug-boards-two-way-one-source-each), [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops), [ADR-007](10-decisions.md#adr-007-launch-app-a-dumb-electron-app-with-a-bundled-go-backend), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-041](10-decisions.md#adr-041-pad-link-priority), [ADR-044](10-decisions.md#adr-044-the-omnibus-adapter)
- **Related sections:** [§2.1](02-terms.md#21-places-and-hardware), [§2.2](02-terms.md#22-processes-and-roles), [§3.3](#33-processes-and-placement), [§4.1](04-walkthrough.md#41-start-up-on-the-pad), [§8.6](08-sources.md#86-omnibus-adapter-orion-omnibus)
- **Tracker issues:** [#51](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/51) Orion project; [#58](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/58) Requirements and Architecture
- **Code (universe):** [`areas/apps/orion/cmd/orion/main.go`](/areas/apps/orion/cmd/orion/main.go)
<!-- refs:end -->

## 3.3 Processes and placement

**In plain words:** Orion is split into small programs: one per piece of hardware, plus the server and the recorders. Each runs on the computer its hardware is plugged into: the umbilical CAN links and the LabJack on the pad computer; the radio ground stations and RLCS on Mission Control laptops. Because each program is separate, one can be restarted (for example after replugging a cable) or can fail without disturbing the others.

**How the requirements are met:**

| Requirement | What it asks for | What Orion does | Decision record |
| --- | --- | --- | --- |
| [ORN-TEL-01](appendix-c-requirements.md#telemetry-operator) | Data from the umbilical and from each LTT radio at the same time, with each value's path visible | One program per umbilical link and one per ground station; each value carries its program's name | [ADR-003](10-decisions.md#adr-003-one-source-per-process), [ADR-005](10-decisions.md#adr-005-ltt-ground-stations-are-radios-plus-usb-debug-boards-two-way-one-source-each) |
| [ORN-RLCS-01](appendix-c-requirements.md#control-rlcs-operator) | RLCS states and voltages available to every operator, and recorded | A read-only RLCS program on the Mission Control laptop that's connected to RLCS | [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops) |
| [ORN-SW-03](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer) | Orion restarts by itself after a crash, and clients reconnect within 30 s of the server returning | Each program restarts on its own while the others keep running; reconnecting is covered in [§3.10](#310-delivery-reconnects-and-restarts) | [ADR-003](10-decisions.md#adr-003-one-source-per-process) |
| [ORN-SW-07](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer) | Omnibus stays fully usable until each migration stage is approved, and Orion runs beside it without disturbing it | A separate adapter program mirrors Omnibus into Orion without changing Omnibus | [§3.12](#312-migration-the-omnibus-adapter), [ADR-044](10-decisions.md#adr-044-the-omnibus-adapter) |
| [ORN-DAQ-08](appendix-c-requirements.md#daq-operator) | Pad sensor data on a pad laptop over Wi-Fi when the Mission Control link fails | DAQms is served from the pad computer, next to the server | [ADR-004](10-decisions.md#adr-004-placement) |

**Example scenario: A CAN link's USB cable comes loose**

Suppose the USB cable of the injector board's link comes loose. Only `can-injector` notices. It marks its link as down and keeps retrying, and every screen shows that source as offline and its values as out of date. DAQ, the other CAN link, the radio ground stations and the server carry on as normal. When the cable is plugged back in, `can-injector` reconnects by itself and its values go live again. Nobody has to restart anything.

**Example scenario (DAQ): The LabJack's USB cable comes loose during fill**

Suppose the LabJack's USB cable comes loose during fill. `daq-main` gets a read error. It restarts the stream once; that fails because the device is gone, so it closes the LabJack and marks its link as down, with the LabJack's error shown in its status. Every screen shows `daq-main` as offline and its pressures as out of date, so whether DAQ is receiving data is clear at every station. The CAN links, the radio ground stations and the server carry on. `daq-main` tries to reopen the LabJack after 1, 2, 4 and 8 seconds, then every 10 seconds. When the cable is back in, it reopens the LabJack, sets up every channel again and restarts the stream, and the pressures go live. It's the same session, so the recording simply shows a marked break for the time the cable was out.

*The rest of this section is technical detail for developers. Its decisions are summarised in plain words at the end.*

**Diagram:**

```mermaid
flowchart TB
  subgraph EGSE["EGSE PC: systemd orion.target"]
    direction TB
    SRV["orion server"]
    CAN1["orion can (can-injector)"]
    DAQ1["orion daq (daq-main)"]
    LOG1["orion logger"]
    CAN1 -- "ConnectRPC over loopback TCP" --> SRV
    DAQ1 -- "ConnectRPC over loopback TCP" --> SRV
    SRV -- "SubscribeRecording" --> LOG1
  end
  subgraph MC["Mission Control laptop: Launch App backend supervises"]
    direction TB
    BE["Launch App backend (bundled Go)"]
    LTT["orion can (can-ltt-1)"]
    LOG2["orion logger"]
    BE -. "starts and stops" .-> LTT
    BE -. "starts and stops" .-> LOG2
  end
  LTT -- "ConnectRPC over the pad network" --> SRV
  BE -- "ConnectRPC over the pad network" --> SRV
  SRV -- "SubscribeRecording" --> LOG2
```

**Components:**

- **The Orion Server** (EGSE PC).
- **Pad sources** (EGSE PC): `can-injector`, `can-upper`, `daq-main`.
- **Mission Control sources:**
    - `can-ltt-1`, `can-ltt-2`, …: one per LTT ground station (there's more than one);
    - `rlcs`, which reads the RLCS clientside **read-only**.
- **Sinks:** the Logger on the EGSE PC, the Logger inside each Launch App, the Launch App backend, and DAQms (served from the EGSE PC).
- **During migration:** the Omnibus adapter (`orion omnibus`) on the EGSE PC.

**Key contracts:**

1. **One process per source.** Each source process owns exactly one hardware connection. The Omnibus adapter, which owns no hardware, is the one process with several components [ADR-003, ADR-044].
2. **One binary.** Every process is started from the same `orion` binary, as `orion <role> <file.toml>` [ADR-002].
3. **One owner per port.** Only one process owns a serial port at a time [ADR-007].
4. **Remote hardware is a client.** A source on a Mission Control laptop is the same program as one on the EGSE PC. It connects to the EGSE server like any other client; there's no "remote source" code path and no child server [ADR-001].
5. **Goroutines inside, processes between.** Inside each process, the read loop, the health reporter and delivery run as goroutines. The split into processes is about isolation, not concurrency [ADR-003].
6. **Embedding apps start processes, not libraries.** The Launch App ships the same `orion` binary. Its backend starts only the roles it needs (its Logger, the Mission Control sources and, in local mode, a local server) as child processes, and stops them when they're no longer needed [ADR-007, ADR-029].

**Why separate processes, not goroutines in one process:** each process reads one small config file, restarts on its own, and can't stop another source or the server if it fails; moving a source to another computer changes its config, not its code. The cost is more processes and loopback traffic on the EGSE PC, which the Pi benchmark measures. The full reasoning is in [ADR-003](10-decisions.md#adr-003-one-source-per-process).

**Integration contracts:**

- **Supervision:** systemd on the EGSE PC ([§6.16](06-configuration.md#616-deployment-and-supervision)), the Launch App backend at Mission Control ([§9.5](09-clients.md#95-launch-app-backend)).
- **Connections:** every process connects to the server through the contract in [§3.9](#39-transport-and-connections).

**Decisions:**

| Decision | Status | Record |
| --- | --- | --- |
| Each piece of hardware gets its own small program, so one can restart or fail without affecting the others (one source per process, not goroutines in one process) | Decided | [ADR-003](10-decisions.md#adr-003-one-source-per-process) |
| Every Orion program is the same installed program, told which job to do when it starts (one binary; the role is a subcommand) | Decided | [ADR-002](10-decisions.md#adr-002-one-binary-the-role-is-a-subcommand) |
| The server, umbilical CAN, DAQ and a recorder run on the pad computer; the radio ground stations, RLCS, the Launch App and its recorder run at Mission Control (placement) | Decided | [ADR-004](10-decisions.md#adr-004-placement) |
| Each LTT radio ground station gets its own program and can send as well as receive; there can be several; the old binary radio format is dropped from v1 (one two-way source per station) | Decided | [ADR-005](10-decisions.md#adr-005-ltt-ground-stations-are-radios-plus-usb-debug-boards-two-way-one-source-each) |
| Orion only reads RLCS and never commands it (read-only RLCS source; the switch → CAN path removed) | Decided | [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops) |
| A board plugged in by USB can send as well as receive, under the same safety rules as every other link (two-way USB debug connections) | Decided | [ADR-008](10-decisions.md#adr-008-usb-debug-connections-are-two-way-under-the-same-rules-as-every-route) |
| The Launch App starts the Orion programs it needs as separate programs, not inside itself (child processes of the same binary) | Decided | [ADR-007](10-decisions.md#adr-007-launch-app-a-dumb-electron-app-with-a-bundled-go-backend), [ADR-029](10-decisions.md#adr-029-apps) |

<!-- refs:start -->
**References**

- **Decisions:** [ADR-001](10-decisions.md#adr-001-sourceserversink-one-server), [ADR-002](10-decisions.md#adr-002-one-binary-the-role-is-a-subcommand), [ADR-003](10-decisions.md#adr-003-one-source-per-process), [ADR-004](10-decisions.md#adr-004-placement), [ADR-005](10-decisions.md#adr-005-ltt-ground-stations-are-radios-plus-usb-debug-boards-two-way-one-source-each), [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops), [ADR-007](10-decisions.md#adr-007-launch-app-a-dumb-electron-app-with-a-bundled-go-backend), [ADR-008](10-decisions.md#adr-008-usb-debug-connections-are-two-way-under-the-same-rules-as-every-route), [ADR-023](10-decisions.md#adr-023-transport-and-the-benchmark-gate), [ADR-024](10-decisions.md#adr-024-deployment), [ADR-029](10-decisions.md#adr-029-apps), [ADR-043](10-decisions.md#adr-043-node-status-and-offline-releases), [ADR-044](10-decisions.md#adr-044-the-omnibus-adapter)
- **Related sections:** [§2.1](02-terms.md#21-places-and-hardware), [§2.2](02-terms.md#22-processes-and-roles), [§3.11](#311-configuration-deployment-and-supervision), [§4.1](04-walkthrough.md#41-start-up-on-the-pad), [§6.1](06-configuration.md#61-command-line), [§6.16](06-configuration.md#616-deployment-and-supervision), [§7.12](07-source-runtime.md#712-containment), [§8.3](08-sources.md#83-rlcs-source-orion-rlcs), [§8.6](08-sources.md#86-omnibus-adapter-orion-omnibus), [§9.5](09-clients.md#95-launch-app-backend)
- **Tracker issues:** [#58](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/58) Requirements and Architecture; [#62](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/62) Deployment; [#130](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/130) CAN Bridge (one source per LTT station); [#138](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/138) LTT, raw log and replay; [#69](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/69) RLCS Integration
- **Code (universe):** [`areas/apps/orion/cmd/orion/main.go`](/areas/apps/orion/cmd/orion/main.go), [`areas/apps/orion/internal/server/doc.go`](/areas/apps/orion/internal/server/doc.go) (doc.go placeholder)
<!-- refs:end -->

## 3.4 Local mode

**In plain words:** If Mission Control loses its connection to the pad, an operator's laptop can still talk to the rocket over the LTT radio. The operator switches the Launch App into **local mode**: the laptop runs its own small Orion server for its radio ground stations, with every safety rule still on. The same mode, set to *test*, is how an avionics engineer works with a board on the bench without any pad equipment. Switching in and out is always a deliberate choice by the operator, and the app always shows which mode it's in.

**How the requirements are met:**

| Requirement | What it asks for | What Orion does | Decision record |
| --- | --- | --- | --- |
| [ORN-TEL-02](appendix-c-requirements.md#telemetry-operator) | In an abort, disarm altimeters, enable charging, reset the canards and see the results from the antenna laptop, with no EGSE or pad network | Local mode in *ops*: the laptop's own server runs the ground stations, with commands, arming and confirmation, and every safety rule on | [ADR-007](10-decisions.md#adr-007-launch-app-a-dumb-electron-app-with-a-bundled-go-backend) |
| [ORN-AV-01](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers) | See decoded messages from every board on the bench, with no EGSE, pad computer or network | Local mode in *test*, with a USB debug board as the source | [ADR-007](10-decisions.md#adr-007-launch-app-a-dumb-electron-app-with-a-bundled-go-backend) |
| [ORN-AV-03](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers) | Send any defined CAN message, or a raw frame, in bench mode | Local mode in *test* allows free-form sends; operations never does | [ADR-007](10-decisions.md#adr-007-launch-app-a-dumb-electron-app-with-a-bundled-go-backend), [ADR-042](10-decisions.md#adr-042-raw-and-scripted-sends-are-test-only) |
| [LA-ALL-08](appendix-c-requirements.md#all-operators) | The Launch App runs on Windows, macOS and Linux | The Launch App and its bundled backend are built for all three | [ADR-029](10-decisions.md#adr-029-apps) |
| [LA-AV-03](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers-bench-mode) | The app always shows whether it's in bench or operations mode, and what it's connected to | Every connection carries the server's mode (ops or test), and the app shows it | [ADR-007](10-decisions.md#adr-007-launch-app-a-dumb-electron-app-with-a-bundled-go-backend) |

**Example scenario: A Beta abort from the antenna laptop**

In a Beta abort, the telemetry and GNC operators disconnect the laptop on the Yagi antenna from the pad network and switch its Launch App to local mode in *ops*. The laptop starts its own server, and its radio ground station connects to it. The pad computer keeps recording on its own. Over the radio, the telemetry operator turns rocket charging on and commands remote arming to disarm the altimeters, and the GNC operator resets the canard board and turns off the external 5 V, all with the same checks, arming and confirmation as usual. Afterwards, the operator leaves local mode; the app suggests moving the ground station back to the pad server, and the operator confirms.

At the bench, the same mode in *test* works with no pad equipment at all: an avionics engineer plugs a USB debug board into a laptop, picks local mode in test, and sees the board's messages. Free-form sends are allowed there, because it's test mode.

*The rest of this section is technical detail for developers. Its decisions are summarised in plain words at the end.*

**Diagram:**

```text
DEFAULT     renderer ─► Electron main ─► backend client ──► Orion Server (EGSE PC)
LOCAL MODE  renderer ─► Electron main ─► backend client ──► local `orion server` (own ID; mode ops or test)
                                           backend also starts: chosen sources (can-ltt-N, a desk board, …), Logger
```

**Components:**

- **The renderer** (screens) and **Electron main**: no Orion logic.
- **The bundled Go backend:** the Orion client, and the supervisor of every Orion process on this laptop.
- **In local mode:** a local `orion server` (its own server ID, mode `ops` or `test`), the sources the operator picks, and the Launch App's Logger.

**Key contracts:**

1. The switch into local mode and back is explicit, and is reachable from the start screen without the pad [ADR-007].
2. The local server's mode is a setting: `ops` replaces the pad when it's unreachable (every safety rule on; ORN-TEL-02); `test` is the bench (raw sends, mocks and replay allowed) [ADR-007].
3. The client talks to exactly one server at a time, so a device never appears twice. The local server and the pad server never coordinate or forward to each other [ADR-001, ADR-007].
4. Sources moved into local mode are repointed and keep their `instance_id`. Only one process owns each port at a time [ADR-007].
5. Leaving local mode is explicit: the app lists the sources running in local mode, and the operator chooses for each whether to move it back to the pad server or stop it [ADR-007].
6. The renderer ↔ backend messages are generated from one schema [ADR-029].

**Integration contracts:**

- **Backend → Orion server:** the same `orion.v1` contract as any client ([§3.9](#39-transport-and-connections)).
- **Renderer ↔ backend:** the generated renderer contract ([§9.5](09-clients.md#95-launch-app-backend)).

**Decisions:**

| Decision | Status | Record |
| --- | --- | --- |
| The Launch App is always connected to one Orion server. One local mode lets a laptop run its own server, either standing in for the pad (ops, every safety rule on) or for bench work (test) (always-on client plus local mode) | Decided | [ADR-007](10-decisions.md#adr-007-launch-app-a-dumb-electron-app-with-a-bundled-go-backend) |
| The app talks to one server at a time, so a device never shows up twice; leaving local mode asks the operator what to do with each source | Decided | [ADR-007](10-decisions.md#adr-007-launch-app-a-dumb-electron-app-with-a-bundled-go-backend) |
| The Launch App and Data Studio host their Orion backend the same way, and the messages between screen and backend are generated from one definition (Electron + Go hosting pattern; generated renderer contract; generated TS client for DAQms) | Decided | [ADR-029](10-decisions.md#adr-029-apps) |

<!-- refs:start -->
**References**

- **Decisions:** [ADR-001](10-decisions.md#adr-001-sourceserversink-one-server), [ADR-003](10-decisions.md#adr-003-one-source-per-process), [ADR-007](10-decisions.md#adr-007-launch-app-a-dumb-electron-app-with-a-bundled-go-backend), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-027](10-decisions.md#adr-027-mocks), [ADR-029](10-decisions.md#adr-029-apps), [ADR-042](10-decisions.md#adr-042-raw-and-scripted-sends-are-test-only), [ADR-046](10-decisions.md#adr-046-numbers-proposed-by-the-requirements-draft-are-adopted)
- **Related sections:** [§2.2](02-terms.md#22-processes-and-roles), [§4.7](04-walkthrough.md#47-mission-control-loses-the-pad), [§4.9](04-walkthrough.md#49-a-bench-session), [§6.6](06-configuration.md#66-can-source-orion-can), [§9.5](09-clients.md#95-launch-app-backend)
- **Tracker issues:** [#70](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/70) App Integration; [#19](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/19) Launch App
<!-- refs:end -->

---

## Part B: components and the messages they pass

## 3.5 Telemetry

**In plain words:** Telemetry is every measured value: pressures, voltages, valve states, GPS fixes, board errors. Each source labels every value with its name, its unit and the exact time it was measured, and sends it to the server. The server keeps the latest value of everything and the last 10 minutes, so a screen opened mid-test can show recent history. It also notices when a value stops updating and tells every screen it's out of date (**stale**), so nobody acts on an old reading.

**How the requirements are met:**

| Requirement | What it asks for | What Orion does | Decision record |
| --- | --- | --- | --- |
| [ORN-DAQ-01](appendix-c-requirements.md#daq-operator) | Every LabJack channel at its full rate, with no downsampling or dropped samples, for at least 20 channels at 1 kHz | Samples travel at full rate, never averaged or thinned; that load is part of the acceptance test | [ADR-010](10-decisions.md#adr-010-typed-columns), [ADR-023](10-decisions.md#adr-023-transport-and-the-benchmark-gate) |
| [ORN-DAQ-02](appendix-c-requirements.md#daq-operator) | Sample times from the ADC clock, kept separate from the computer's receive time | Each value carries its measurement time from the device's clock, separate from when the computer got it | [ADR-014](10-decisions.md#adr-014-time-fields-and-clocks) |
| [ORN-DAQ-03](appendix-c-requirements.md#daq-operator) | Live values at Mission Control within 250 ms, updating 40 times a second or more | Values are sent in small batches 40 times a second; the end-to-end delay is measured in the acceptance test | [ADR-023](10-decisions.md#adr-023-transport-and-the-benchmark-gate) |
| [ORN-TEL-03](appendix-c-requirements.md#telemetry-operator) | A subsystem's current state as one result, with when each value was last updated | One request returns every value tagged with that subsystem, each with its age | [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file) |
| [ORN-TEL-04](appendix-c-requirements.md#telemetry-operator) | Link quality for each ground radio (time since last packet, signal strength) and for the pad network | Each ground station's status and time since its last packet; signal strength if its board reports it (being confirmed); the pad link's state is shown by the Launch App ([§3.8](#38-health-status-and-logs)) | [ADR-017](10-decisions.md#adr-017-staleness-defaults) |
| [ORN-TEL-05](appendix-c-requirements.md#telemetry-operator) | The last GPS fix stays available after GPS messages stop | The server keeps every latest value, even across a restart | [ADR-039](10-decisions.md#adr-039-recent-history-and-persisted-latest-values) |
| [ORN-GNC-02](appendix-c-requirements.md#controls-gnc-members) | Navigator values delivered without rounding | Numbers are sent at full precision | [ADR-010](10-decisions.md#adr-010-typed-columns) |
| [ORN-GNC-03](appendix-c-requirements.md#controls-gnc-members) | Each board's errors by name, current and past, with first and last seen | The server tracks every board error by name, with first and last seen | [ADR-036](10-decisions.md#adr-036-error-set-channels-and-error-history) |
| [ORN-SW-01](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer) | A CAN message change reaches every app without hand-editing; bad messages are reported, never a crash | Message names come from the shared RocketCAN definitions; a message that can't be read is counted and skipped | [ADR-030](10-decisions.md#adr-030-parsley), [ADR-016](10-decisions.md#adr-016-catalog-names) |
| [ORN-SW-10](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer) | A fully loaded 1 Mbps CAN bus plus full-rate DAQ, without loss | Tested at full load before acceptance; drops of the link are covered in [§3.10](#310-delivery-reconnects-and-restarts) | [ADR-023](10-decisions.md#adr-023-transport-and-the-benchmark-gate) |
| [LA-ALL-03](appendix-c-requirements.md#all-operators) | Every value shows when it's stale, invalid or disconnected | The server decides when each value is out of date and tells every screen; bad values are marked individually | [ADR-012](10-decisions.md#adr-012-per-value-problems-enums-start-at-zero), [ADR-017](10-decisions.md#adr-017-staleness-defaults) |
| [LA-ALL-09](appendix-c-requirements.md#all-operators) | Units, and the data path where it matters, with every value | Every value has a unit, and its name starts with the source (the path) it came from | [ADR-011](10-decisions.md#adr-011-string-units-from-one-list), [ADR-016](10-decisions.md#adr-016-catalog-names) |
| [LA-DAQ-01](appendix-c-requirements.md#daq-operator-and-chief-propulsion-engineer) | Plots and readouts with a selectable time window | The server keeps the last 10 minutes of every value for plots | [ADR-039](10-decisions.md#adr-039-recent-history-and-persisted-latest-values) |
| [LA-FD-02](appendix-c-requirements.md#flight-director) | Which boards report errors or have gone silent, and when each was last heard from | Board errors, and per-value and per-source staleness, from the server | [ADR-036](10-decisions.md#adr-036-error-set-channels-and-error-history), [ADR-017](10-decisions.md#adr-017-staleness-defaults) |
| [LA-GNC-01](appendix-c-requirements.md#gnc-operator) | Navigator values at full precision, and a clear "not received" indicator | Full precision, and a "no data yet" state for every value | [ADR-010](10-decisions.md#adr-010-typed-columns), [ADR-017](10-decisions.md#adr-017-staleness-defaults) |
| [LA-TEL-06](appendix-c-requirements.md#telemetry-operator-1) | A raw view of exactly what each ground radio received | A live raw-message view per ground station, which fills in after a short drop | [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs) |

**Example scenario: The DAQ operator during fill**

During fill, the DAQ operator calls out the oxidizer tank mass from the tank load cell and the tank pressure from OPT-301, and reports anything unusual straight away. A plot of the last 10 minutes is there as soon as it's opened. If a sensor stops updating, its value greys out on every screen once it's older than its limit, with how old it is, so the DAQ operator never calls out a frozen number as if it were live. After a launch, the team records the rocket's final GPS location for the recovery team; the last fix stays available after the GPS board stops sending.

**Example scenario (DAQ): A LabJack stream, from the sensor to the plot**

`daq-main` asks the LabJack T7 for 1000 scans a second and reads 25 scans at a time, as Omnibus's pad setup does, so 40 small batches a second go to the server. The T7 reports the rate it actually runs at, and the source's status shows it. Each sample's time is worked out from when the stream started and that actual rate, so every channel in a scan shares one time. Then three things go wrong:

- **The LabJack's buffer overflows for two scans.** Those two samples on every channel are shown as missing (marked "skipped scan") in their place, so the timeline never jumps.
- **OPT-301 goes above the channel's configured range.** It keeps its number, marked out of range.
- **The stream stops with a read error, and `daq-main` restarts it.** Orion can't tell exactly how many scans fell in the pause, so every screen and recording shows a marked break whose size is "unknown", rather than a guessed number.

If `daq-main` stops sending altogether, its channels turn stale after 250 ms (three batch periods at 40 batches a second), not the 2 s used for slower values.

*The rest of this section is technical detail for developers. Its decisions are summarised in plain words at the end.*

**Diagram:**

```mermaid
flowchart LR
  HW[Hardware] --> DRV[Source driver] --> RT[Shared runtime: batch builder, Output, delivery] -->|PublishTelemetry| SRV[Server: catalog, latest values, 10-min history, errors, revisions, staleness]
  SRV -->|GetSnapshot / GetHistory / SubscribeTelemetry| APP[Apps]
  SRV -->|SubscribeRecording| LOG[Loggers]
```

**Components:**

- **In each source:** the driver (reads the hardware) and the shared runtime's batch builder and delivery ([§3.13](#313-shared-code)).
- **In the server:** the catalog, the latest-value store (persisted across restarts), the 10-minute history, the staleness judge, the error tracker, and one buffer per subscriber.
- **Consumers:** apps (the Launch App backend, DAQms) and Loggers.

**Key contracts:**

1. One series per channel per batch, never split. Values are one typed column [ADR-010].
2. A value is invalid exactly when a problem covers it [ADR-012].
3. Each series takes its times from exactly one place [ADR-014].
4. Each subscriber has its own buffer. A slow subscriber gets a `Gap`; it never stalls everyone else [ADR-013].
5. Snapshot, then subscribe from the snapshot's revision; history is available for up to 10 minutes back [ADR-018, ADR-039].
6. Freshness is judged by the server on its own monotonic clock [ADR-014].
7. Error-set channels get per-name first/last-seen history on the server [ADR-036].
8. Every loss is counted and reaches every subscriber as a gap with its reason. How data survives a dropped link is in [§3.10](#310-delivery-reconnects-and-restarts) [ADR-013, ADR-018].

**Integration contracts:**

- **Sources:** `ComponentService` (`Register`, `PublishTelemetry`, `PublishRawCan`).
- **Apps:**
    - `DiscoveryService`;
    - `TelemetryService`: `GetSnapshot` with `subsystems`, `SubscribeTelemetry`, `GetHistory`, `WatchChannelStatus`, `ListErrors`/`WatchErrors`, `SubscribeRawCan`.

**Decisions:**

| Decision | Status | Record |
| --- | --- | --- |
| Every value is sent in its exact form (number, flag or text), never rounded (typed columns; voltage readings; NaN-safe JSON) | Decided | [ADR-010](10-decisions.md#adr-010-typed-columns) |
| Units come from one agreed list (string units) | Decided | [ADR-011](10-decisions.md#adr-011-string-units-from-one-list) |
| A bad value is marked bad on its own; nothing is silently assumed (per-value problems; enums start at UNSPECIFIED = 0) | Decided | [ADR-012](10-decisions.md#adr-012-per-value-problems-enums-start-at-zero) |
| Lost data is always shown as a marked hole, never hidden: counted when Orion knows how much, marked "amount unknown" when it doesn't, never guessed (lost counts; gaps) | Decided | [ADR-013](10-decisions.md#adr-013-loss-counting-and-gaps) |
| Each value keeps the time it was measured; time-critical checks use a clock that can't jump; every computer's clock offset is reported for review (time fields; monotonic time; clock reporting) | Decided | [ADR-014](10-decisions.md#adr-014-time-fields-and-clocks) |
| A value's name never changes once it's used (catalog names) | Decided | [ADR-016](10-decisions.md#adr-016-catalog-names) |
| A value is marked out of date after 2 s without an update by default, or 5 s for slow and on-change values; an LTT radio shows "no signal" after 3 s (staleness defaults) | Decided | [ADR-017](10-decisions.md#adr-017-staleness-defaults) |
| Values are tagged by subsystem, so a whole subsystem can be fetched at once (subsystem tags) | Decided | [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file) |
| Board errors are tracked by name, with first and last seen (error-set channels and error history) | Decided | [ADR-036](10-decisions.md#adr-036-error-set-channels-and-error-history) |
| The last 10 minutes of every value are kept, and the latest values survive a restart (history; persisted latest values) | Decided | [ADR-039](10-decisions.md#adr-039-recent-history-and-persisted-latest-values) |
| The exact list of units (C-5) | Considering | [ADR-011](10-decisions.md#adr-011-string-units-from-one-list) |
| Signal strength (RSSI, LQI) for each ground station, if its board reports it (C-11) | Considering | [ADR-005](10-decisions.md#adr-005-ltt-ground-stations-are-radios-plus-usb-debug-boards-two-way-one-source-each) |

<!-- refs:start -->
**References**

- **Decisions:** [ADR-010](10-decisions.md#adr-010-typed-columns), [ADR-011](10-decisions.md#adr-011-string-units-from-one-list), [ADR-012](10-decisions.md#adr-012-per-value-problems-enums-start-at-zero), [ADR-013](10-decisions.md#adr-013-loss-counting-and-gaps), [ADR-014](10-decisions.md#adr-014-time-fields-and-clocks), [ADR-015](10-decisions.md#adr-015-one-health-core-and-state-rules), [ADR-016](10-decisions.md#adr-016-catalog-names), [ADR-017](10-decisions.md#adr-017-staleness-defaults), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime), [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file), [ADR-036](10-decisions.md#adr-036-error-set-channels-and-error-history), [ADR-039](10-decisions.md#adr-039-recent-history-and-persisted-latest-values)
- **Related sections:** [§2.3](02-terms.md#23-data), [§2.4](02-terms.md#24-freshness-and-health), [§3.10](#310-delivery-reconnects-and-restarts), [§5.5](05-wire-contract.md#55-telemetry-data), [§5.6](05-wire-contract.md#56-components-api), [§5.7.1](05-wire-contract.md#571-catalog), [§5.8](05-wire-contract.md#58-telemetry), [§5.11](05-wire-contract.md#511-units), [§8.1.2](08-sources.md#812-reading), [§8.2](08-sources.md#82-daq-source-orion-daq), [§9.2](09-clients.md#92-reading-telemetry), [§9.3b](09-clients.md#93b-history-subsystems-and-errors)
- **Tracker issues:** [#65](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/65) Telemetry Service; [#59](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/59) API & Protocol Specifications; [#157](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/157) DAQ Source; [#130](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/130) CAN Bridge
- **Code (universe):** [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go), [`areas/apps/orion/internal/component/doc.go`](/areas/apps/orion/internal/component/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/server/doc.go`](/areas/apps/orion/internal/server/doc.go) (doc.go placeholder)
<!-- refs:end -->

## 3.6 Recording, events and replay

**In plain words:** Everything Orion receives is recorded in two places, on the pad computer and on each operator's laptop, so a network failure can't cost the record. Every CAN link also keeps its own exact log of every message sent and received. The server keeps a shared logbook, the **event journal**, of every command (who sent it and what happened), every state change and alarm, and every zero-offset change, and every station can see it. Recordings can be played back later for review or training, without sending anything to the hardware.

**How the requirements are met:**

| Requirement | What it asks for | What Orion does | Decision record |
| --- | --- | --- | --- |
| [ORN-DAQ-01](appendix-c-requirements.md#daq-operator) | Every LabJack channel recorded at its full rate | The recorders store every sample as received | [ADR-019](10-decisions.md#adr-019-recording-and-replay) |
| [ORN-DAQ-04](appendix-c-requirements.md#daq-operator) | Record and apply a zero offset per ground sensor without changing the raw data | Zero offsets are shared by every station and recorded as events; screens subtract them; the raw data never changes | [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets) |
| [ORN-DAQ-05](appendix-c-requirements.md#daq-operator) | Recording keeps running on the pad computer when the Mission Control link drops, with its status visible at Mission Control | The pad computer's recorder doesn't depend on Mission Control; its status and free disk are shown at Mission Control ([§3.8](#38-health-status-and-logs)) | [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-043](10-decisions.md#adr-043-node-status-and-offline-releases) |
| [ORN-DAQ-06](appendix-c-requirements.md#daq-operator) | DAQ data kept from the moment acquisition starts, even if "begin logging" is missed; mark test start and end | The recorders always record, so there's no "begin logging" step; markers can be added to the journal | [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets) |
| [ORN-AV-02](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers) | Every CAN frame recorded raw, before decoding, with time and path, and every frame Orion sends with the requesting station | Each CAN link writes every frame to its own raw log before decoding, and every frame it sends with who asked. Each sent frame is also kept in the server's logbook, so it's recorded even if the link's own log fails | [ADR-038](10-decisions.md#adr-038-transmitted-frames-are-logged) |
| [ORN-PAY-02](appendix-c-requirements.md#payload) | Payload data recorded with the rest of the flight data | Everything received is recorded, payload included | [ADR-019](10-decisions.md#adr-019-recording-and-replay) |
| [ORN-SAFE-08](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder) | Every station sees each command and which station sent it | Every command and its outcome go into the journal every station watches | [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets) |
| [ORN-LOG-01](appendix-c-requirements.md#anyone-reviewing-a-test-event-history) | A time-ordered record of state changes, errors, commands (with station and outcome), zero-offset changes and connection changes, stored on the server | The event journal, kept on the server, survives restarts | [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets) |
| [ORN-LOG-02](appendix-c-requirements.md#anyone-reviewing-a-test-event-history) | Replay a recorded session through the same interface as live data, transmitting nothing | A replay tool plays a recording into a test server; it can't send to hardware, and it's refused in operations | [ADR-019](10-decisions.md#adr-019-recording-and-replay) |
| [LA-ALL-06](appendix-c-requirements.md#all-operators) | A scrollable event log, filterable by subsystem | The journal can be watched, and filtered by subsystem | [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets) |
| [ORN-DAQ-07](appendix-c-requirements.md#daq-operator), [ORN-AV-05](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers), [ORN-AV-06](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers) | Export to CSV and JSON; logger-board dumps; battery history across sessions | Handled by Data Studio, which reads Orion's recordings | [ADR-045](10-decisions.md#adr-045-data-studio-owns-export-logger-dumps-and-long-term-history) |

**Example scenario: Zero points, then a network drop while recording**

Before the test, the zero points of all sensors are recorded and offset, and the DAQ operator confirms it. With Orion, each offset is set once and kept on the server: every station shows the same offset values, each change goes in the shared logbook, and the recordings keep the raw readings. At the end, the DAQ operator confirms that every sensor is back at its zero point. If the link between Mission Control and the pad drops for 20 seconds during the test, the pad computer's recorder never notices, and the Mission Control recorder catches up from the server when the link comes back, so both recordings are complete.

**Example scenario (DAQ): Logging from the first reading**

Today the DAQ operator starts data logging on the pad and at Mission Control at the start of a test, and stops it and saves the data files at the end. With Orion, both recorders record every channel from the moment `daq-main` starts streaming, so nothing is lost if that first step comes late, and the recordings are written to disk as the data arrives.

*The rest of this section is technical detail for developers. Its decisions are summarised in plain words at the end.*

**Diagram:**

```mermaid
flowchart LR
  SRC[Sources] -->|batches| SRV[Server: event journal, zero offsets]
  CANSRC[Each CAN source] --> CL[(own .canlog: RX and TX frames)]
  APP[Apps] -->|PostEvent, SetZeroOffset| SRV
  SRV -->|WatchEvents| APP
  SRV -->|SubscribeRecording| LOG[Loggers] --> F[(recording files)]
  F --> RP[orion replay] -->|SIMULATED data| TS[test server]
  F --> DS[Data Studio: export, dumps, long-term history]
```

**Components:**

- **Loggers** (`orion logger`): one on the EGSE PC, one inside each Launch App.
- **The event journal and zero offsets:** stored on the server.
- **The `.canlog` writer:** inside each CAN source.
- **`orion replay`:** plays a recording into a test server.
- **Data Studio:** works on recordings after the operation.

**Key contracts:**

1. A Logger receives everything a recording needs: batches including backfill, gaps, catalog, component status and channel state changes, events. Raw CAN frames aren't in recordings: each CAN source's `.canlog` is the raw record [ADR-019, ADR-038].
2. A reconnecting Logger resumes after its last position, or gets a `RESYNC` gap ([§3.10](#310-delivery-reconnects-and-restarts)) [ADR-019].
3. Duplicates are dropped by `(component_id, instance_id, sequence)` [ADR-018].
4. The event journal is stored on the server, survives client crashes and server restarts, and every station can watch it from the start of the operations session [ADR-037].
5. Zero offsets are shared server state. Apps apply them for display only; raw data never changes [ADR-037].
6. Every transmitted CAN frame is written to its CAN source's `.canlog` with its request ID and station, and is sent to the CAN log view as a TX `RawCanFrame`. Loggers don't record raw frames [ADR-038].
7. Replay keeps the recorded times, as Omnibus does, never re-sends recorded commands, and is refused in ops [ADR-019].

**Integration contracts:**

- **Loggers:** `RecordingService` (`SubscribeRecording`, `ReportLoggerStatus`).
- **Apps:** `EventService` (`WatchEvents`, `PostEvent`, `SetZeroOffset`, `ListZeroOffsets`).

**Decisions:**

| Decision | Status | Record |
| --- | --- | --- |
| Two kinds of recorder record everything: one on the pad computer and one in each Launch App. Each CAN link also keeps its own raw log. There's one recording format and one replay tool (Loggers, .canlog, orion replay) | Decided | [ADR-019](10-decisions.md#adr-019-recording-and-replay) |
| A shared logbook of every command, arm, state change and marker, kept on the server and visible to every station; zero offsets shared by every station (event journal; shared zero offsets) | Decided | [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets) |
| Every CAN message Orion sends is logged with who asked for it (TX frames in the .canlog) | Decided | [ADR-038](10-decisions.md#adr-038-transmitted-frames-are-logged) |
| Data Studio, not Orion, handles export to CSV and JSON, logger-board dumps and long-term history | Decided | [ADR-045](10-decisions.md#adr-045-data-studio-owns-export-logger-dumps-and-long-term-history) |

<!-- refs:start -->
**References**

- **Decisions:** [ADR-013](10-decisions.md#adr-013-loss-counting-and-gaps), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-027](10-decisions.md#adr-027-mocks), [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file), [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets), [ADR-038](10-decisions.md#adr-038-transmitted-frames-are-logged), [ADR-045](10-decisions.md#adr-045-data-studio-owns-export-logger-dumps-and-long-term-history), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs)
- **Related sections:** [§3.10](#310-delivery-reconnects-and-restarts), [§5.9](05-wire-contract.md#59-recording), [§5.14](05-wire-contract.md#514-events), [§8.1.2](08-sources.md#812-reading), [§8.5](08-sources.md#85-replay-orion-replay), [§9.3a](09-clients.md#93a-watching-every-stations-commands-and-setting-zero-offsets), [§9.4](09-clients.md#94-logger-orion-logger)
- **Tracker issues:** [#71](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/71) Logging Service & Format; [#72](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/72) Replay Service; [#140](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/140) Raw .canlog writer; [#141](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/141) file: link replay; [#83](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/83) Data Studio Export
- **Code (universe):** [`areas/apps/orion/internal/canbridge/config.go`](/areas/apps/orion/internal/canbridge/config.go), [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go)
<!-- refs:end -->

## 3.7 Commands and arming

**In plain words:** An operator picks an action from a reviewed list (for example "disarm the Raven altimeter"), on a named device, through a named link when there's more than one. The server checks it, writes it in the logbook every station sees, and sends it once. It's sent before its deadline or not at all, and it's never retried automatically. Orion reports a command as done only when the device itself says so, not just because a message went out. Dangerous actions need arming first, and Orion refuses to command the valves and igniter that RLCS controls. Every Launch App and every script uses this same path, so a command behaves the same whoever sends it.

**How the requirements are met:**

| Requirement | What it asks for | What Orion does | Decision record |
| --- | --- | --- | --- |
| [ORN-SAFE-01](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder) | Commands only when an operator explicitly asks (or starts a script in bench mode) | Orion never sends a command on its own: no automatic retries, replays never send, and scripts work only in test mode | [ADR-020](10-decisions.md#adr-020-commands), [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-042](10-decisions.md#adr-042-raw-and-scripted-sends-are-test-only) |
| [ORN-SAFE-02](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder) | A command that can't be delivered in time is dropped and reported, never sent late | Every command has a deadline: 5 s by default, and never longer. Past it, the command is reported as expired and never sent | [ADR-020](10-decisions.md#adr-020-commands) |
| [ORN-SAFE-03](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder) | An Orion crash or restart changes no valve, igniter, charging or arming state | Orion holds no hardware state and re-sends nothing after a restart; commands not yet sent end "unknown" | [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops), [ADR-020](10-decisions.md#adr-020-commands) |
| [ORN-SAFE-04](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder) | Each command states its exact target; unknown or ambiguous targets are rejected | Every command names its device, and its link when there's more than one; otherwise it's refused before anything is sent | [ADR-021](10-decisions.md#adr-021-ltt-is-two-way-command-routes-the-operator-picks) |
| [ORN-SAFE-05](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder) | Tell "command sent" apart from "state confirmed by telemetry" | Each command shows sent, confirmed, and not confirmed (no confirmation in time) as different outcomes; it's confirmed only from the device's own status | [ADR-020](10-decisions.md#adr-020-commands) |
| [ORN-SAFE-06](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder) | In operations, refuse CAN commands for actuators RLCS controls (injector valves, ignition) | Refused by the server and by the CAN program in operations, whoever asks | [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops) |
| [ORN-SAFE-08](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder) | Every station sees each command and which station sent it | Every request and outcome is in the shared journal ([§3.6](#36-recording-events-and-replay)) | [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets) |
| [ORN-TEL-02](appendix-c-requirements.md#telemetry-operator) | Commands over LTT with no EGSE or pad network | Local mode in ops keeps the whole command path on the laptop ([§3.4](#34-local-mode)) | [ADR-007](10-decisions.md#adr-007-launch-app-a-dumb-electron-app-with-a-bundled-go-backend), [ADR-021](10-decisions.md#adr-021-ltt-is-two-way-command-routes-the-operator-picks) |
| [ORN-GNC-01](appendix-c-requirements.md#controls-gnc-members), [ORN-PAY-01](appendix-c-requirements.md#payload) | Named canard and payload operations that report their result from telemetry | Named operations from one reviewed list, each with the value that confirms it | [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file) |
| [ORN-AV-03](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers), [ORN-AV-04](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers) | Send any CAN message, a raw frame or a timed sequence, in bench mode | Free-form and scripted sends, in test mode only | [ADR-042](10-decisions.md#adr-042-raw-and-scripted-sends-are-test-only) |
| [LA-TEL-01](appendix-c-requirements.md#telemetry-operator-1), [LA-TEL-02](appendix-c-requirements.md#telemetry-operator-1), [LA-TEL-05](appendix-c-requirements.md#telemetry-operator-1) | Arming controls, "disarm all altimeters", charging and power controls | Named operations; "disarm all" is one confirmed command per board | [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file) |
| [LA-GNC-02](appendix-c-requirements.md#gnc-operator), [LA-PAY-01](appendix-c-requirements.md#payload-1) | One-step controls that show their confirmed result | Named operations with confirmation | [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file) |
| [LA-AV-02](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers-bench-mode) | A CAN sender with named, validated fields, plus a raw sender | The server lists every sendable message with its fields; sending is test-only | [ADR-042](10-decisions.md#adr-042-raw-and-scripted-sends-are-test-only) |
| [LA-AV-03](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers-bench-mode) | A command meant for a bench board never reaches the rocket on the pad | Free-form sends are refused in operations on every link | [ADR-042](10-decisions.md#adr-042-raw-and-scripted-sends-are-test-only) |

**Example scenario: TELEMETRY disarms the altimeters**

Before launch, the telemetry operator commands remote arming to arm ALT 01 (the Raven), then ALT 02 (the Stratologger); in an abort, to disarm them. Each command goes to that altimeter's arming board and, because the board can be reached over more than one link, the operator picks the link. Every station sees the request at once. Orion sends it once, within 5 seconds, and shows it as sent. Only when the arming board's own status reports the new state does Orion show the command as confirmed; if no status comes back in time, it ends as not confirmed, and nothing is retried automatically. (At the pad, PRIMARY still listens for each altimeter's tone.) The GNC operator works the same way: starting the canard pad filter is a named operation, confirmed only when CANARD NAV messages arrive with a quaternion approximately, but not exactly, [1 0 0 0]. The valves stay with CONTROL on RLCS: if anyone asked Orion to open an injector valve during operations, Orion would refuse.

*The rest of this section is technical detail for developers. Its decisions are summarised in plain words at the end.*

**Diagram:**

```mermaid
sequenceDiagram
  participant A as App (Launch App backend)
  participant S as Orion Server
  participant O as Route's source (e.g. can-ltt-1)
  participant H as Device
  A->>S: SubmitCommand(request_id, target, operation, params, ttl_ms, via, arm_token)
  S->>S: validate · refuse RLCS-owned actuators in ops · journal + event · arming · route
  S-->>A: ACCEPTED (or an RPC error if Orion refuses it)
  S->>O: Dispatch(command_id, remaining_ms)
  O->>H: write (before the deadline, or not at all), TX frame logged
  O-->>S: WRITTEN, seq_at_write, settle_after_seq
  S-->>A: DISPATCHED (every station sees the event)
  H-->>O: status frame
  O-->>S: batch (confirms_via sample with the expected value, after settle_after_seq)
  S-->>A: CONFIRMED (or UNCONFIRMED on timeout)
```

**Components:**

- **The app** (the Launch App backend): builds the request from the operations file and the operator's choice.
- **The server's command service:** validation, the safety refusals, the command journal, arming, routing and confirmation.
- **The route's source:** the shared command executor, which writes before the deadline or not at all.
- **The device:** reports its own state, which is the only thing that confirms a command.

**Key contracts:**

1. A command is written before its deadline or not at all. The deadline defaults to 5 s and can't be longer (ORN-SAFE-02's window) [ADR-020].
2. A repeated `request_id` never runs twice, including across server restarts [ADR-020].
3. Nothing is retried automatically [ADR-020].
4. Only a status sample after `settle_after_seq` that shows the expected value confirms a command [ADR-020, ADR-035].
5. A device may have several **routes** (one per link). If it has more than one, the request MUST name `via`, otherwise the call fails with `INVALID_ARGUMENT` [ADR-021].
6. Every command and raw send carries its CAN priority (`prio`), set by the app. The CAN source sends it exactly as given and has no priority setting of its own. Apps offer the RocketCAN `msg_prio` values as a choice, pre-selecting the first (`HIGHEST`). A command or raw message send without it is refused with `INVALID_ARGUMENT` ("missing prio"), an RPC error ([§5.10](05-wire-contract.md#510-commands-arming-and-raw-can) rule 0) [ADR-047].
7. **In ops, Orion refuses any command or frame that would send `ACTUATOR_CMD` for the ox injector valve, the fuel injector valve or ignition,** whatever the client sends. RLCS owns those [ADR-006].
8. Raw and scripted CAN sends are refused in ops on every link [ADR-042].
9. Every command and arm is an event every station sees within 1 s [ADR-037].
10. Critical operations need arming; commanding the safe state never does [ADR-020].
11. Commands are never re-sent or backfilled after a dropped link or a restart ([§3.10](#310-delivery-reconnects-and-restarts)) [ADR-018].

**Integration contracts:**

- **Apps:** `CommandService`, `ArmingService`, `EventService`.
- **Sources:** `ComponentService.CommandChannel`.

**Decisions:**

| Decision | Status | Record |
| --- | --- | --- |
| A command is sent before its deadline or never, is never retried automatically, and is confirmed only by the device's own status; dangerous ones need arming. The operator sees "sent", "confirmed" and "not confirmed" as different outcomes (command rules: default and maximum deadline 5 s, settle time 200 ms by default and set per actuator, `UNCONFIRMED` state, arming, command journal) | Decided | [ADR-020](10-decisions.md#adr-020-commands) |
| When a device can be reached over more than one link, the operator chooses the link (command routes; `via`) | Decided | [ADR-021](10-decisions.md#adr-021-ltt-is-two-way-command-routes-the-operator-picks) |
| The app sets each CAN message's priority, and the CAN program sends it as given (`prio` set by the app; no `tx_prio`) | Decided | [ADR-047](10-decisions.md#adr-047-the-app-sets-the-can-priority-the-can-source-sends-it-as-given) |
| In operations, Orion refuses to command the injector valves and igniter, which RLCS controls (RLCS-owned actuators refused in ops) | Decided | [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops) |
| Operator actions come from one reviewed list; "disarm all" is one confirmed command per board (named operations) | Decided | [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file) |
| Free-form and scripted CAN sends work only in test mode (raw and scripted sends test-only) | Decided | [ADR-042](10-decisions.md#adr-042-raw-and-scripted-sends-are-test-only) |
| Ground commands for QD301 and ignition (auto-sequencing) are outside software's scope and ownership | Decided | [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops) |
| No per-subsystem control locks in v1: every station sees every command, and dangerous actions need the single arm | Decided | [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets) |
| A newer command for the same device replaces an older one that hasn't been sent yet (C-2) | Considering | [ADR-020](10-decisions.md#adr-020-commands) |
| Real operator accounts and permissions | Deferred | [§12.3](12-open-questions.md#123-deferred) |
| Control locks: who may command which subsystem | Deferred | [§12.3](12-open-questions.md#123-deferred) |

<!-- refs:start -->
**References**

- **Decisions:** [ADR-005](10-decisions.md#adr-005-ltt-ground-stations-are-radios-plus-usb-debug-boards-two-way-one-source-each), [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops), [ADR-008](10-decisions.md#adr-008-usb-debug-connections-are-two-way-under-the-same-rules-as-every-route), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-020](10-decisions.md#adr-020-commands), [ADR-021](10-decisions.md#adr-021-ltt-is-two-way-command-routes-the-operator-picks), [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file), [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets), [ADR-042](10-decisions.md#adr-042-raw-and-scripted-sends-are-test-only), [ADR-047](10-decisions.md#adr-047-the-app-sets-the-can-priority-the-can-source-sends-it-as-given)
- **Related sections:** [§2.6](02-terms.md#26-commands), [§4.4](04-walkthrough.md#44-the-telemetry-operator-disarms-an-altimeter), [§5.10](05-wire-contract.md#510-commands-arming-and-raw-can), [§5.13](05-wire-contract.md#513-errors), [§5.14](05-wire-contract.md#514-events), [§6.13](06-configuration.md#613-the-operations-file-operationstoml), [§7.8](07-source-runtime.md#78-command-executor), [§8.1.3](08-sources.md#813-writing), [§9.3](09-clients.md#93-sending-a-command)
- **Tracker issues:** [#66](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/66) Command Service; [#148](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/148) Writing: commands and raw sends; [#149](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/149) Binder; [#150](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/150) Send safety and rate limit; [#151](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/151) Writer
- **Code (universe):** [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go), [`areas/apps/orion/internal/canbridge/config.go`](/areas/apps/orion/internal/canbridge/config.go), [`areas/apps/orion/internal/component/doc.go`](/areas/apps/orion/internal/component/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/server/doc.go`](/areas/apps/orion/internal/server/doc.go) (doc.go placeholder)
<!-- refs:end -->

## 3.8 Health, status and logs

**In plain words:** Every Orion program reports, about once a second, whether it's working and how its link to the hardware is. The server turns that into a simple status per source (online, stale, offline, …) that every screen shows, and into a status for every computer (versions, uptime, free disk). Separately, every program's error and warning messages are collected on the server, so the on-site software engineer can see every computer's problems from Mission Control in one place.

**How the requirements are met:**

| Requirement | What it asks for | What Orion does | Decision record |
| --- | --- | --- | --- |
| [ORN-SW-04](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer) | Each node's health (running, version, uptime, disk space, connected sources) visible from Mission Control | Every computer's status is in the server's status report, and in one command (`orion-ctl status`) | [ADR-043](10-decisions.md#adr-043-node-status-and-offline-releases) |
| [ORN-SW-11](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer) | The software logs of every node and Launch App viewable from Mission Control in one place, filterable | Every program sends its logs to the server; the Launch App shows and filters them | [ADR-040](10-decisions.md#adr-040-diagnostic-logs-shipped-to-the-server) |
| [ORN-TEL-04](appendix-c-requirements.md#telemetry-operator) | Link quality for each ground radio | Each ground station's status and time since its last packet | [ADR-015](10-decisions.md#adr-015-one-health-core-and-state-rules), [ADR-017](10-decisions.md#adr-017-staleness-defaults) |
| [ORN-DAQ-05](appendix-c-requirements.md#daq-operator) | Recording status (running, data written, free disk space) visible at Mission Control | Each recorder reports its status and free disk, shown with the server's status | [ADR-043](10-decisions.md#adr-043-node-status-and-offline-releases) |
| [ORN-TIME-01](appendix-c-requirements.md#timing-across-devices), [ORN-TIME-02](appendix-c-requirements.md#timing-across-devices) | Timestamps with 1 ms resolution; data from different devices lines up within a few milliseconds when clocks are synced | Every program reports whether its clock is synced and how far off it is, so alignment can be checked; the 2 ms target is set after measuring | [ADR-014](10-decisions.md#adr-014-time-fields-and-clocks) |
| [LA-ALL-04](appendix-c-requirements.md#all-operators) | See at a glance which link has failed: Launch App to Orion, Mission Control to pad, or each LTT radio | A status per source, plus the Launch App's own connection to the pad | [ADR-015](10-decisions.md#adr-015-one-health-core-and-state-rules) |
| [LA-FD-02](appendix-c-requirements.md#flight-director) | Which boards report errors, which have gone silent, when each was last heard from, and whether commanded boards responded | Board errors, per-source status and command outcomes from the server | [ADR-036](10-decisions.md#adr-036-error-set-channels-and-error-history), [ADR-015](10-decisions.md#adr-015-one-health-core-and-state-rules) |
| [LA-SW-03](appendix-c-requirements.md#software-maintainers) | The app's and Orion's versions shown, and local logs of app errors | Both versions are exchanged when connecting; the app logs locally and sends its logs to the server | [ADR-009](10-decisions.md#adr-009-one-versioned-contract-hello-first), [ADR-040](10-decisions.md#adr-040-diagnostic-logs-shipped-to-the-server) |

**Example scenario: The on-site engineer checks the system before a count**

Before a test, the software build running at Mission Control is recorded, the DAQ computer is checked over SSH, the software is started, and the DAQ computer needs at least 20 GB free. With Orion, one command, `orion-ctl status`, lists every computer and Orion program with its version, uptime and free disk, and whether its clock is synced; the Launch App shows the same, and the state of each source. At the launch commit criteria, the DAQ operator confirms the logs are growing and the tank pressures are steady, and the telemetry operator confirms the altimeters are armed, the remote arming voltages are 8.5 V or more, at least one ground LTT is receiving and Stratologger altitude messages are arriving; each of these reads straight off live values in the Launch App.

**Example scenario (DAQ): The DAQ starts falling behind**

During fill, the DAQ operator watches every sensor. Suppose the pad computer gets busy and data starts backing up in the LabJack and its driver. `daq-main` reports how far behind live it is every second. Once that stays over 250 ms, every screen shows `daq-main` as degraded, so the DAQ operator knows the numbers on screen are lagging, not just that the pressure is steady. The source's status also names the LabJack it opened (model, serial number and connection) and its scan rate, and the pad recorder's free disk space is shown at Mission Control.

*The rest of this section is technical detail for developers. Its decisions are summarised in plain words at the end.*

**Diagram:**

```mermaid
flowchart LR
  SRC[Every source] -->|ReportHealth about 1/s| SRV[Server: component state, channel state, nodes]
  LOG[Every Logger] -->|ReportLoggerStatus about 1/s| SRV
  ALL[Every process and the Launch App] -->|ShipLogs, buffered while disconnected| SRV
  SRV -->|WatchComponentStatus, ServerStatus| APP[Apps]
  SRV -->|WatchLogs, QueryLogs| APP
```

**Components:**

- **In each source:** the shared health reporter and its counters.
- **In the server:** the component and channel state judges, node status, and the diagnostic log store.
- **Consumers:** the Launch App's connection bar and log view; `orion-ctl status`.

**Key contracts:**

1. One `HealthReport` shape for every source; `DEGRADED` decided from `lag_ms` [ADR-015].
2. `ServerStatus` includes Loggers, nodes (processes, versions, uptime, disk) and the server's disk [ADR-043].
3. Every process reports its clock-sync state and its offset to the EGSE PC in `Hello` and about every minute [ADR-014].
4. **Data and diagnostic logs are separate streams.** Data (telemetry batches, catalog, health, events, command receipts) goes over the `orion.v1` contract and is recorded by Loggers. Diagnostic logs are structured JSON from every process ([§5.15](05-wire-contract.md#515-logs), [§7.15](07-source-runtime.md#715-diagnostic-logs)) [ADR-028].
5. Each process writes its diagnostic logs locally and ships them to the server. They reach the server within 5 s, are buffered locally while disconnected, and are kept for the operations session, across server restarts [ADR-040].
6. Counters (decode errors, reconnects, lost data, and so on) travel in the health report, so they're both visible live and recorded [ADR-015].

**Integration contracts:**

- **Sources:** `ComponentService.ReportHealth`.
- **Loggers:** `RecordingService.ReportLoggerStatus`.
- **Every process:** `LogService.ShipLogs`.
- **Apps:** `DiscoveryService.WatchComponentStatus`, `GetServerInfo`; `TelemetryService.WatchChannelStatus`; `LogService.WatchLogs`, `QueryLogs`.

**Decisions:**

| Decision | Status | Record |
| --- | --- | --- |
| Every source reports its health in the same form, about once a second (one health report) | Decided | [ADR-015](10-decisions.md#adr-015-one-health-core-and-state-rules) |
| Every computer's status (versions, uptime, disk) is visible at Mission Control and in one command (node status; `orion-ctl status`) | Decided | [ADR-043](10-decisions.md#adr-043-node-status-and-offline-releases) |
| Recorded data and software logs are kept apart; software logs are structured (data vs diagnostic logs; `log/slog` JSON) | Decided | [ADR-028](10-decisions.md#adr-028-lifecycle-and-diagnostic-logs) |
| Every program's software logs are collected on the server and viewable from Mission Control (log shipping; `WatchLogs`, `QueryLogs`) | Decided | [ADR-040](10-decisions.md#adr-040-diagnostic-logs-shipped-to-the-server) |

<!-- refs:start -->
**References**

- **Decisions:** [ADR-014](10-decisions.md#adr-014-time-fields-and-clocks), [ADR-015](10-decisions.md#adr-015-one-health-core-and-state-rules), [ADR-017](10-decisions.md#adr-017-staleness-defaults), [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime), [ADR-028](10-decisions.md#adr-028-lifecycle-and-diagnostic-logs), [ADR-040](10-decisions.md#adr-040-diagnostic-logs-shipped-to-the-server), [ADR-043](10-decisions.md#adr-043-node-status-and-offline-releases)
- **Related sections:** [§2.4](02-terms.md#24-freshness-and-health), [§5.6](05-wire-contract.md#56-components-api), [§5.7.2](05-wire-contract.md#572-component-state), [§5.7.3](05-wire-contract.md#573-status-messages), [§5.12.1](05-wire-contract.md#5121-counter-names), [§5.15](05-wire-contract.md#515-logs), [§7.7](07-source-runtime.md#77-health-and-counters), [§7.15](07-source-runtime.md#715-diagnostic-logs)
- **Tracker issues:** [#65](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/65) Telemetry Service (component/channel state); [#62](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/62) Deployment (log retrieval); [#152](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/152) CAN health story; [#153](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/153) CAN health reporter; [#160](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/160) DAQ restart, reconnect and health; [#171](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/171) DAQ health reporter
- **Code (universe):** [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go), [`areas/apps/orion/internal/component/doc.go`](/areas/apps/orion/internal/component/doc.go) (doc.go placeholder)
<!-- refs:end -->

---

## Part C: how components communicate

## 3.9 Transport and connections

**In plain words:** All Orion programs talk to each other the same way, over the network, whether or not they're on the same computer. The first thing every connection does is check that both sides run compatible versions; if not, it refuses and says why. On the shared pad network link, Orion's traffic is marked low priority and limited, so it can never crowd out RLCS. Before the system is accepted, a full-load test on the pad computer has to show it keeps up.

**How the requirements are met:**

| Requirement | What it asks for | What Orion does | Decision record |
| --- | --- | --- | --- |
| [ORN-SW-02](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer) | A Launch App that doesn't match the server's version refuses to connect, and says why | Every connection starts with a version check; a mismatch is refused, naming both versions | [ADR-009](10-decisions.md#adr-009-one-versioned-contract-hello-first) |
| [LA-SW-03](appendix-c-requirements.md#software-maintainers) | The app's and Orion's versions shown in the app | Both versions are exchanged in that first check | [ADR-009](10-decisions.md#adr-009-one-versioned-contract-hello-first) |
| [ORN-SW-10](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer) | A fully loaded 1 Mbps CAN bus plus full-rate DAQ, without loss | A full-load acceptance test on the pad computer, with zero dropped messages | [ADR-023](10-decisions.md#adr-023-transport-and-the-benchmark-gate) |
| [ORN-DAQ-03](appendix-c-requirements.md#daq-operator) | Live values at Mission Control within 250 ms | The acceptance test measures the delay from acquisition to display | [ADR-023](10-decisions.md#adr-023-transport-and-the-benchmark-gate) |
| [ORN-SAFE-07](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder) | Orion's traffic on the shared pad link never degrades the RLCS link | Orion's traffic is marked low priority and capped per screen, and RLCS is tested under full Orion load | [ADR-041](10-decisions.md#adr-041-pad-link-priority) |

**Example scenario: A laptop with an old Launch App**

Suppose a team member brings a laptop with an older Launch App build. When it connects, the app and the server compare versions first. They don't match, so the app refuses to show any data and names both versions, instead of showing values it might misread. Meanwhile, during fill, the pad link carries DAQ and CAN data to Mission Control, but marked low priority and capped, so RLCS traffic on the same link always gets through.

**Example scenario (DAQ): A DAQ technician at the pad during an abort**

In a Beta abort, a DAQ technician goes to the pad with the pad crew, takes a laptop and connects to the local Wi-Fi. With Orion, the technician opens DAQms in the laptop's browser. DAQms is served by the pad computer, and it reads the live pressures straight from the Orion Server there, so it doesn't need Mission Control at all.

*The rest of this section is technical detail for developers. Its decisions are summarised in plain words at the end.*

**Diagram:**

```mermaid
flowchart LR
  SRC[Sources] -->|ComponentService| SRV[Orion Server]
  APP[Apps] -->|Discovery, Telemetry, Command, Arming, Event, Log| SRV
  LOG[Loggers] -->|RecordingService| SRV
  ALL[Every process] -->|SessionService.Hello first, LogService.ShipLogs| SRV
```

**Components and the messages they pass:**

| Who | Service | What flows |
| --- | --- | --- |
| Every process | `SessionService` | `Hello` first: API version, build, role, instance ID, mode |
| Sources | `ComponentService` | `Register` (catalog); `PublishTelemetry` and `PublishRawCan` (data, acked for DAQ and CAN); `ReportHealth`; `CommandChannel` (commands in, write results out) |
| Apps | `DiscoveryService` | Server info, components, channels, commands; catalog and component status streams |
| Apps | `TelemetryService` | Snapshots, live telemetry, channel state, raw CAN view, history, errors |
| Apps | `CommandService`, `ArmingService` | Commands and their outcomes; raw and scripted sends (test only); arming |
| Apps | `EventService` | The event journal, markers, zero offsets |
| Loggers | `RecordingService` | The recording stream; the Logger's own status |
| Every process, apps | `LogService` | Diagnostic logs shipped in; queried and watched out |

**Key contracts:**

1. **One transport:** ConnectRPC (HTTP/2) over TCP for every link, whether the two ends share a computer (loopback) or not (the pad network). There's no second, "local" channel ([§5.1a](05-wire-contract.md#51a-transport)) [ADR-023].
2. **One contract:** every message is defined once, in the versioned `orion.v1` `.proto` files ([chapter 5](05-wire-contract.md)) [ADR-009].
3. **Versions first:** every connection calls `Hello` before anything else, and a mismatched client is refused with both versions named ([§5.2](05-wire-contract.md#52-connecting)) [ADR-009].
4. **The pad link is protected:** Orion traffic over the pad link is marked low-priority and capped per subscriber, and RLCS is tested under full Orion load ([§5.1a](05-wire-contract.md#51a-transport)) [ADR-041].
5. **Measured, not assumed:** a Pi benchmark at full load gates the prototype ([§5.1a](05-wire-contract.md#51a-transport)) [ADR-023].

**Integration contracts:** every service and message is in [chapter 5](05-wire-contract.md) and [Appendix B](appendix-b-message-reference.md). Clients connect as in [§5.2](05-wire-contract.md#52-connecting).

**Decisions:**

| Decision | Status | Record |
| --- | --- | --- |
| Every program talks over the network the same way, on one computer or across the pad link (ConnectRPC over TCP) | Decided | [ADR-023](10-decisions.md#adr-023-transport-and-the-benchmark-gate) |
| One shared, versioned definition of every message; every connection checks versions first (`orion.v1`; `Hello`) | Decided | [ADR-009](10-decisions.md#adr-009-one-versioned-contract-hello-first) |
| Every outcome, refusal and fault says why with a fixed code, never only free text, and nothing depends on a hidden default (typed reasons; no magic values; every default listed) | Decided | [ADR-049](10-decisions.md#adr-049-typed-explicit-and-checkable) |
| A full-load test on the pad computer must pass before the prototype is accepted (Pi benchmark gate) | Decided | [ADR-023](10-decisions.md#adr-023-transport-and-the-benchmark-gate) |
| On the shared pad link, Orion's traffic is low priority and limited, and RLCS is tested under full Orion load (DSCP marking; per-subscriber cap; RLCS acceptance test) | Decided | [ADR-041](10-decisions.md#adr-041-pad-link-priority) |
| A faster local channel between programs on the same computer, only if the full-load test fails (Unix domain sockets or named pipes, C-9) | Considering | [ADR-023](10-decisions.md#adr-023-transport-and-the-benchmark-gate) |
| A version tag on every request, not only when connecting (`Orion-Api-Version` header, C-3) | Considering | [ADR-009](10-decisions.md#adr-009-one-versioned-contract-hello-first) |
| The exact traffic limit per screen over the pad link: 4000 kbps proposed, to be set from measurements (cap default, C-8) | Considering | [ADR-041](10-decisions.md#adr-041-pad-link-priority) |

<!-- refs:start -->
**References**

- **Decisions:** [ADR-001](10-decisions.md#adr-001-sourceserversink-one-server), [ADR-009](10-decisions.md#adr-009-one-versioned-contract-hello-first), [ADR-023](10-decisions.md#adr-023-transport-and-the-benchmark-gate), [ADR-041](10-decisions.md#adr-041-pad-link-priority)
- **Related sections:** [§5.1](05-wire-contract.md#51-conventions), [§5.1a](05-wire-contract.md#51a-transport), [§5.2](05-wire-contract.md#52-connecting), [§12.2](12-open-questions.md#122-considering)
- **Tracker issues:** [#59](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/59) API & Protocol Specifications; [#58](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/58) Requirements and Architecture; [#73](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/73) Integration Testing (benchmark)
- **Code (universe):** [`areas/apps/orion/cmd/connectrpc-example/main.go`](/areas/apps/orion/cmd/connectrpc-example/main.go), [`areas/apis/orion/buf.yaml`](/areas/apis/orion/buf.yaml), [`areas/apis/orion/buf.gen.yaml`](/areas/apis/orion/buf.gen.yaml), [`areas/apis/orion/proto/orion/example/v1/example.proto`](/areas/apis/orion/proto/orion/example/v1/example.proto)
<!-- refs:end -->

## 3.10 Delivery, reconnects and restarts

**In plain words:** Networks drop. When the link between a source and the server drops for up to 30 seconds, the DAQ and CAN programs hold on to what they read and send it once the link is back, so nothing is lost, and screens fill in the gap. The same happens between the server and each laptop. Anything older, or from a program that doesn't keep a copy (RLCS), is shown as a counted, marked hole; it's never hidden. Commands are the exception: a command is never re-sent after a drop or a restart, because repeating an action could be dangerous.

**How the requirements are met:**

| Requirement | What it asks for | What Orion does | Decision record |
| --- | --- | --- | --- |
| [ORN-SW-10](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer) | No loss at full load | DAQ and CAN lose nothing in a link drop of up to 30 s | [ADR-018](10-decisions.md#adr-018-delivery-and-identity) |
| [ORN-DAQ-01](appendix-c-requirements.md#daq-operator) | No dropped DAQ samples | DAQ re-sends what the server missed after a drop of up to 30 s | [ADR-018](10-decisions.md#adr-018-delivery-and-identity) |
| [ORN-SW-03](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer) | Clients reconnect within 30 s of the server returning | Every program reconnects by itself, retrying at least every 5 s | [§7.9](07-source-runtime.md#79-backoff-and-link-state) |
| [ORN-SAFE-02](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder) | A command is never sent late after a link recovers | Commands are never re-sent or held over a drop: a program that loses the server drops its waiting commands unsent | [ADR-020](10-decisions.md#adr-020-commands) |
| [ORN-SAFE-03](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder) | A crash or restart changes no hardware state | A restarted server sends nothing to the hardware | [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-020](10-decisions.md#adr-020-commands) |
| [ORN-DAQ-05](appendix-c-requirements.md#daq-operator) | Recording keeps running on the pad computer when Mission Control drops | The pad recorder doesn't depend on Mission Control; laptop recorders catch up after a drop of up to 30 s | [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs) |
| [LA-TEL-06](appendix-c-requirements.md#telemetry-operator-1) | The raw radio view has no hole after a short drop | Raw messages are re-sent after a drop, and the view picks up where it left off | [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs) |

**Example scenario: The pad link drops for 20 seconds during fill**

Suppose the link between Mission Control and the pad drops for 20 seconds during fill. At the pad nothing is lost: the server, `daq-main` and the pad recorder all keep running. When the link is back, the Mission Control recorder and the Launch App's plots fill in the 20-second hole from the server, marked as late data. RLCS doesn't keep a copy, so its 20 seconds show as a counted, marked gap.

**Example scenario (DAQ): The Orion Server restarts mid-fill**

Suppose the server crashes during fill. The pad computer's operating system restarts it within seconds. `daq-main` keeps streaming the LabJack the whole time and holds every batch the server hasn't confirmed, for up to 30 seconds. When the server is back, `daq-main` reconnects and re-sends everything it's holding, marked as late data, then carries on live. Plots fill in the hole. The pad recorder notes that the server restarted, then records the re-sent batches; any duplicates are dropped. Only if the server were gone for more than 30 seconds would scans be lost, and then they'd be counted and shown as a marked gap.

*The rest of this section is technical detail for developers. Its decisions are summarised in plain words at the end.*

**Diagram:**

```mermaid
sequenceDiagram
  participant Src as Source (DAQ or CAN)
  participant S as Orion Server
  participant C as Client or Logger
  Note over Src,S: link drops for 20 s, the source keeps reading and holds unacknowledged data (30 s window)
  Src->>S: Hello
  Src->>S: Register(same instance_id)
  S-->>Src: resume_after (CAN: also raw_resume_after)
  Src->>S: re-sends everything after it (marked backfill)
  S-->>Src: acks
  Note over S,C: the client's own link drops and comes back
  C->>S: re-subscribe from its last position
  S-->>C: re-sends from its 30 s window, then live
```

**Components:**

- **In each source:** the shared runtime's sender, which reconnects, resumes, and holds unacknowledged data (DAQ and CAN).
- **In the server:** ack and resume tracking per source, one buffer per subscriber, 30 s resume windows for client streams, and the journals and latest values on disk.

**Key contracts:**

1. **Backfill has one definition for both legs** ([§5.16](05-wire-contract.md#516-backfill)): after a drop, the receiver says the last thing it has, and the sender re-sends everything after that, as long as it still holds it (30 s). Anything older is reported as a gap [ADR-048].
2. **Source → server:** DAQ and CAN use acked delivery. They keep everything they send to the server for 30 s until it's acknowledged and resume after a reconnect: for CAN that's batches, raw CAN frames and command write results. RLCS, the fake source and the Omnibus adapter send live data only after a reconnect, and report what they read but couldn't send in `lost` (an `OUTAGE` gap) [ADR-018].
3. **Server → clients:** live telemetry, the raw CAN view and recordings resume from a 30 s window. The event journal resumes from the whole operations session. Status is sent in full on reconnect [ADR-048].
4. **Late data:** data re-sent after an outage goes into the history, to open screens (marked `backfill`, slotted in by time) and to Loggers. A latest value only changes if the re-sent one is newer [ADR-048].
5. **Loss is always shown:** data is lost only when an outage outlasts the window (an `OUTAGE` gap) or the window overflows while connected (a `LOST_AT_SOURCE` gap) [ADR-013, ADR-018].
6. **Identity:** each process run has an `instance_id`, so the server can tell a restart from a reconnect. Each server boot has a `boot_id`. `sequence` never resets within an instance [ADR-018].
7. **Reconnect timing:** connecting to the server retries at 0.5, 1, 2, 4, then every 5 s (sources and clients); reopening hardware retries at 1, 2, 4, 8, then every 10 s. The short server cap keeps a reconnect well inside the 30 s window ([§7.9](07-source-runtime.md#79-backoff-and-link-state); settled as OQ-23 in [§12.7](12-open-questions.md#127-settled-on-29-november-2026)).
8. **Commands are never re-sent or backfilled.** A final command state never changes: a result that arrives after it is recorded, with an event saying it arrived late ([§5.10](05-wire-contract.md#510-commands-arming-and-raw-can) rule 3a) [ADR-018, ADR-020].
9. **Restarts:** a restarted source gets a new `instance_id` and a `RESYNC` gap with no count (amount unknown); a restarted server restores its journals, logs and latest values from disk and continues the operations session; nothing is ever re-sent toward the hardware ([§5.17](05-wire-contract.md#517-restarts)) [ADR-018].

**What happens when something restarts or drops:** the full table, per process and per link, is in [§5.17](05-wire-contract.md#517-restarts) (restarts) and [§5.16](05-wire-contract.md#516-backfill) (dropped links and every stream's backfill rule).

**Integration contracts:**

- **Sources:** `Register` (answers `resume_after`, `raw_resume_after`), the acked `PublishTelemetry` and `PublishRawCan` streams.
- **Clients:** resume fields on `SubscribeTelemetry` (revision, `boot_id`), `SubscribeRawCan` (`from_position`, `boot_id`), `SubscribeRecording` (`resume_after`), `WatchEvents` and `WatchLogs` (`after_seq`).

**Decisions:**

| Decision | Status | Record |
| --- | --- | --- |
| DAQ and CAN programs keep 30 s of what they've sent and re-send it after a drop, so short drops lose nothing. RLCS, simulated sources and the Omnibus adapter send live data only, and count what they miss (acked delivery with a 30 s backfill) | Decided | [ADR-018](10-decisions.md#adr-018-delivery-and-identity) |
| The server keeps 30 s for each laptop's live views and recorder too, and late data fills in screens and history (one backfill definition for both legs) | Decided | [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs) |
| Each program run and each server start has its own ID, so a restart is never mistaken for a reconnect (`instance_id`, `boot_id`, `sequence`) | Decided | [ADR-018](10-decisions.md#adr-018-delivery-and-identity) |
| Reconnecting to the server retries quickly (0.5 s, growing to every 5 s); reopening hardware retries from 1 s, growing to every 10 s (two reconnect policies) | Decided | OQ-23 in [§12.7](12-open-questions.md#127-settled-on-29-november-2026); [§7.9](07-source-runtime.md#79-backoff-and-link-state) |
| Commands are never re-sent or backfilled, and a finished command's result never changes | Decided | [ADR-020](10-decisions.md#adr-020-commands) |
| Put the operations session's ID on the wire, so a reconnecting screen can tell that a new session started (C-12) | Considering | [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs) |

<!-- refs:start -->
**References**

- **Decisions:** [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops), [ADR-009](10-decisions.md#adr-009-one-versioned-contract-hello-first), [ADR-013](10-decisions.md#adr-013-loss-counting-and-gaps), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-020](10-decisions.md#adr-020-commands), [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets), [ADR-038](10-decisions.md#adr-038-transmitted-frames-are-logged), [ADR-039](10-decisions.md#adr-039-recent-history-and-persisted-latest-values), [ADR-040](10-decisions.md#adr-040-diagnostic-logs-shipped-to-the-server), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs)
- **Related sections:** [§2.5](02-terms.md#25-delivery-and-identity), [§4.7](04-walkthrough.md#47-mission-control-loses-the-pad), [§4.8](04-walkthrough.md#48-the-server-restarts), [§5.6](05-wire-contract.md#56-components-api), [§5.9](05-wire-contract.md#59-recording), [§5.10](05-wire-contract.md#510-commands-arming-and-raw-can), [§5.16](05-wire-contract.md#516-backfill), [§5.17](05-wire-contract.md#517-restarts), [§7.9](07-source-runtime.md#79-backoff-and-link-state)
- **Tracker issues:** [#175](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/175) Source sender (acks, backfill); [#176](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/176) Server acks and backfill routing; [#65](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/65) Telemetry Service; [#66](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/66) Command Service
- **Code (universe):** [`areas/apps/orion/internal/delivery/doc.go`](/areas/apps/orion/internal/delivery/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/server/doc.go`](/areas/apps/orion/internal/server/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/backoff/doc.go`](/areas/apps/orion/internal/backoff/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/canbridge/config.go`](/areas/apps/orion/internal/canbridge/config.go)
<!-- refs:end -->

---

## Part D: running Orion

## 3.11 Configuration, deployment and supervision

**In plain words:** Each Orion program has one small settings file, checked for mistakes before the program starts, so a typo is caught on the bench, not at the pad. On the pad computer the operating system starts all Orion programs together and restarts any that crash, and an operator can see everything with one command. Old versions stay on the pad computer, so a bad update can be undone on site without internet.

**How the requirements are met:**

| Requirement | What it asks for | What Orion does | Decision record |
| --- | --- | --- | --- |
| [ORN-SW-03](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer) | Orion restarts automatically after a crash | The pad computer's operating system (systemd) restarts any Orion program that crashes | [ADR-024](10-decisions.md#adr-024-deployment) |
| [ORN-SW-04](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer) | Each node's health from Mission Control, in one check | One command shows every computer and program (`orion-ctl status`) | [ADR-043](10-decisions.md#adr-043-node-status-and-offline-releases) |
| [ORN-SW-05](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer) | Install and start Orion and the Launch App from one plain-language guide | *Partly met:* a start guide is planned in the deployment work; the 15-minute target is still to agree | [ADR-024](10-decisions.md#adr-024-deployment) |
| [ORN-SW-06](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer) | Deploy, update and roll back on the pad computer without internet | Old releases are kept, installs come from an offline bundle, and rollback is one command | [ADR-043](10-decisions.md#adr-043-node-status-and-offline-releases) |
| [ORN-SAFE-06](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder) | No path in operations to the actuators RLCS controls | The settings check rejects any setup that could command them in operations | [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops), [ADR-025](10-decisions.md#adr-025-configuration) |

**Example scenario: A typo, then a bad update at the launch site**

Suppose that the day before a test, someone edits a settings file and mistypes a setting's name. The check that runs before every start catches it and names the setting, and the program doesn't start, so the mistake is found on the bench, not during the count. At the launch site, a new release misbehaves. The on-site engineer runs one command to go back to the previous release, with no internet needed.

**Example scenario (DAQ): A mistake in the DAQ settings file**

Suppose someone adds a new pressure transducer to `daq-main.toml`. They set its input range to 5 V, which the T7 doesn't offer (it offers 10, 1, 0.1 or 0.01 V), and leave out the calibration offset. The check that runs before start reports both problems, each with its exact place in the file, and `daq-main` doesn't start; the operating system doesn't keep restarting it either, but waits for a fixed file. An offset of zero would have been fine: zero is a valid value, but a missing one is an error.

*The rest of this section is technical detail for developers. Its decisions are summarised in plain words at the end.*

**Diagram:**

```mermaid
flowchart TB
  subgraph EGSE["EGSE PC"]
    CTL["orion-ctl (start, stop, status, rollback)"] --> T["systemd orion.target"]
    T --> U1["orion@server-egse-main"]
    T --> U2["orion@can-can-injector"]
    T --> U3["orion@daq-daq-main"]
    T --> U4["orion@logger-logger-egse"]
    REL[("/opt/orion/releases, current symlink")] -.-> U1
  end
  subgraph MC["Mission Control laptop"]
    BE["Launch App backend"] --> P1["orion can (can-ltt-N)"]
    BE --> P2["orion rlcs"]
    BE --> P3["orion logger"]
    BE --> P4["local orion server (local mode only)"]
  end
```

**Components:**

- **One TOML config file per process,** checked with `--verify-config` before start.
- **On the EGSE PC:** systemd (`orion.target` and one templated unit per process, `orion@<role>-<id>`), the `orion-ctl` script, and releases installed by an offline Ansible bundle.
- **On Mission Control laptops:** the Launch App backend, which starts and supervises the local processes (LTT sources, the RLCS source, its Logger and, in local mode, its local server).

**Key contracts:**

1. **Config:** one TOML file per process, with `config_version` and strict keys, so a typo fails the check ([§6.2](06-configuration.md#62-rules-for-every-file)) [ADR-025].
2. **Check before start:** `--verify-config` checks a file without hardware, and the supervisor runs it before every start ([§6.1](06-configuration.md#61-command-line)) [ADR-002, ADR-025].
3. **One lifecycle for every role:** the same exit codes (`0` clean and `1` runtime failure, restarted, like any other code, including Go's `2` after a crash; `78` config error, never restarted), shutdown and readiness ([§7.14](07-source-runtime.md#714-lifecycle)) [ADR-028].
4. **Supervision:** systemd restarts a failed process on its own, without touching the others, and never gives up on it (a growing delay, no start limit), as Omnibus's Docker setup never gives up; `orion-ctl` runs the whole set and shows every node ([§6.16](06-configuration.md#616-deployment-and-supervision)) [ADR-024, ADR-043].
5. **Offline releases:** old releases stay on the EGSE PC, so a bad update is undone on site without internet [ADR-043].

**Integration contracts:** the command line and every config file are in [chapter 6](06-configuration.md); the units, the target and `orion-ctl` in [§6.16](06-configuration.md#616-deployment-and-supervision); Mission Control supervision in [§9.5](09-clients.md#95-launch-app-backend).

**Decisions:**

| Decision | Status | Record |
| --- | --- | --- |
| One small settings file per program, strictly checked before it starts (TOML; `config_version`; strict keys; `--verify-config`) | Decided | [ADR-025](10-decisions.md#adr-025-configuration) |
| On the pad computer, the operating system starts, restarts and stops every Orion program, with one operator tool; at Mission Control the Launch App does it (systemd target, `orion@` units, `orion-ctl`, Ansible) | Decided | [ADR-024](10-decisions.md#adr-024-deployment) |
| Every program starts, stops and reports failure the same way; a crash is always restarted, a settings mistake never is (one lifecycle: exit codes, with 78 for config errors; shutdown; readiness) | Decided | [ADR-028](10-decisions.md#adr-028-lifecycle-and-diagnostic-logs) |
| Old versions stay on the pad computer, so an update can be undone offline (kept releases; offline bundle; `orion-ctl rollback`) | Decided | [ADR-043](10-decisions.md#adr-043-node-status-and-offline-releases) |
| The names of some new settings, such as where journals and logs are kept (C-4) | Considering | [ADR-025](10-decisions.md#adr-025-configuration) |
| Running Orion in containers (Docker) | Not doing | [ADR-024](10-decisions.md#adr-024-deployment) |

<!-- refs:start -->
**References**

- **Decisions:** [ADR-002](10-decisions.md#adr-002-one-binary-the-role-is-a-subcommand), [ADR-003](10-decisions.md#adr-003-one-source-per-process), [ADR-007](10-decisions.md#adr-007-launch-app-a-dumb-electron-app-with-a-bundled-go-backend), [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-024](10-decisions.md#adr-024-deployment), [ADR-025](10-decisions.md#adr-025-configuration), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime), [ADR-028](10-decisions.md#adr-028-lifecycle-and-diagnostic-logs), [ADR-038](10-decisions.md#adr-038-transmitted-frames-are-logged), [ADR-043](10-decisions.md#adr-043-node-status-and-offline-releases)
- **Related sections:** [§6.1](06-configuration.md#61-command-line), [§6.2](06-configuration.md#62-rules-for-every-file), [§6.4](06-configuration.md#64-orion-every-source-the-omnibus-adapter-the-logger-and-replay), [§6.6](06-configuration.md#66-can-source-orion-can), [§6.16](06-configuration.md#616-deployment-and-supervision), [§7.13](07-source-runtime.md#713-config-toolkit), [§7.14](07-source-runtime.md#714-lifecycle), [§9.5](09-clients.md#95-launch-app-backend), [§12.2](12-open-questions.md#122-considering)
- **Tracker issues:** [#62](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/62) Deployment; [#174](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/174) Config loader; [#87](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/87) Repository Setup; [#92](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/92) DAQ config
- **Code (universe):** [`areas/apps/orion/cmd/orion/main.go`](/areas/apps/orion/cmd/orion/main.go), [`areas/apps/orion/internal/config/config.go`](/areas/apps/orion/internal/config/config.go), [`areas/apps/orion/internal/canbridge/config.go`](/areas/apps/orion/internal/canbridge/config.go), [`areas/apps/orion/configs/bench.toml`](/areas/apps/orion/configs/bench.toml), [`areas/apps/orion/docs/stack.md`](/areas/apps/orion/docs/stack.md), [`areas/apps/orion/internal/component/doc.go`](/areas/apps/orion/internal/component/doc.go) (doc.go placeholder)
<!-- refs:end -->

## 3.12 Migration: the Omnibus adapter

**In plain words:** Omnibus, today's ground software, keeps running unchanged while Orion is introduced. A small adapter copies everything Omnibus publishes into Orion, and lets Orion's screens send commands through Omnibus. So the Launch App is built once, against Orion, and each part moves from Omnibus to Orion only when its migration stage is approved.

**How the requirements are met:**

| Requirement | What it asks for | What Orion does | Decision record |
| --- | --- | --- | --- |
| [ORN-SW-07](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer) | Omnibus stays fully usable until each migration stage is approved, and Orion runs beside it without disturbing it | The adapter only listens to Omnibus and sends Omnibus its normal commands; Omnibus itself isn't changed | [ADR-044](10-decisions.md#adr-044-the-omnibus-adapter) |
| [LA-SW-02](appendix-c-requirements.md#software-maintainers) | The Launch App works against Omnibus without keeping two copies of each module | The Launch App only ever talks to Orion; the adapter covers Omnibus | [ADR-044](10-decisions.md#adr-044-the-omnibus-adapter) |

**Example scenario: The first cold flow with Orion beside Omnibus**

Omnibus and its logger start as they do today, and Omnibus still owns the hardware. The adapter copies what Omnibus publishes into Orion, so the Launch App shows the same readings (OPT-301, the tank load cell, …) through Orion, under the names a native Orion source would use. Once that part's migration stage is approved, Orion's own source takes over, and the Launch App doesn't change.

**Example scenario (DAQ): DAQ data through the adapter**

Before DAQ moves to Orion, Omnibus's own LabJack source keeps streaming exactly as today. The adapter copies its data into Orion, so the ox tank pressure appears in the Launch App as `omnibus-daq-ljm / labjack-t7 / opt-301-ox-tank`, timed from Omnibus's own timestamps. The adapter keeps no copy, so if its link to the server drops, the scans in that time are counted and shown as a marked gap. Once the DAQ stage is approved, `daq-main` replaces it. `daq-main.toml` uses the same channel names the adapter used (for example `daq-main / labjack-t7 / opt-301-ox-tank`), so only the program's name changes and saved screens and plots keep working.

*The rest of this section is technical detail for developers. Its decisions are summarised in plain words at the end.*

**Diagram:**

```mermaid
flowchart LR
  HW[Hardware] --> OMB[Omnibus stack, unchanged]
  OMB -->|ZMQ: DAQ/ljm, CAN/Parsley, RLCS| AD[orion omnibus]
  AD -->|one component per mirrored source| SRV[Orion Server]
  SRV -->|commands via omnibus-can-…| AD
  AD -->|CAN/Commands| OMB
  SRV --> APP[Apps: one Orion contract]
```

**Components:**

- **Omnibus:** keeps owning the hardware, unchanged.
- **The adapter** (`orion omnibus`, on the EGSE PC): one component per mirrored Omnibus source, each on its own connection.
- **The Orion Server and apps:** see adapter components like native ones.

**Key contracts:**

1. **Data flows one way,** Omnibus → Orion. There's no reverse bridge [ADR-044].
2. **Same names as native sources:** device and channel names follow the native rules; only the component differs. Python Parsley's names are translated to the RocketCAN names first [ADR-044].
3. **No backfill:** none of the adapter's components is acked. After a reconnect it sends live data only and counts what it couldn't send in `lost` [ADR-044].
4. **No raw frames:** Omnibus publishes only decoded messages, so the adapter publishes no raw CAN frames; the CAN log view says so [ADR-044].
5. **Commands:** the adapter publishes to Omnibus `CAN/Commands`. `DISPATCHED` means "published to Omnibus", and confirmation uses the normal status rule. The ops refusals still apply (RLCS-owned actuators, raw sends) [ADR-006, ADR-042, ADR-044].
6. **One path per device:** a device is commanded through the adapter **or** a native source, never both [ADR-044].

**Integration contracts:**

- **Omnibus side:** subscribes to every Omnibus channel over ZMQ; publishes `CAN/Commands`.
- **Orion side:** `ComponentService`, like any source ([§8.6](08-sources.md#86-omnibus-adapter-orion-omnibus)).

**Decisions:**

| Decision | Status | Record |
| --- | --- | --- |
| During migration, an adapter mirrors Omnibus into Orion, commands included | Decided | [ADR-044](10-decisions.md#adr-044-the-omnibus-adapter) |
| The adapter re-sends nothing after a drop, and offers no raw CAN messages, because Omnibus doesn't publish them (no backfill; no raw frames) | Decided | [ADR-044](10-decisions.md#adr-044-the-omnibus-adapter) |
| Copying Orion data back into Omnibus (reverse bridge) | Not doing | [ADR-044](10-decisions.md#adr-044-the-omnibus-adapter) |
| A separate read-only mode for the adapter; choosing per device which system commands it is the only control | Not doing | [ADR-044](10-decisions.md#adr-044-the-omnibus-adapter) |

<!-- refs:start -->
**References**

- **Decisions:** [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops), [ADR-016](10-decisions.md#adr-016-catalog-names), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-042](10-decisions.md#adr-042-raw-and-scripted-sends-are-test-only), [ADR-044](10-decisions.md#adr-044-the-omnibus-adapter), [ADR-047](10-decisions.md#adr-047-the-app-sets-the-can-priority-the-can-source-sends-it-as-given)
- **Related sections:** [§6.14](06-configuration.md#614-omnibus-adapter-orion-omnibus), [§8.6](08-sources.md#86-omnibus-adapter-orion-omnibus), [§8.6.1](08-sources.md#861-mapping), [§8.6.2](08-sources.md#862-rules), [§8.6.3](08-sources.md#863-migration-stages)
- **Tracker issues:** [#61](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/61) Omnibus Adapter; [#54](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/54) Adaptation and Migration; [#63](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/63) Migration Tools and Fallback; [#64](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/64) Adapted Module Testing
- **Code (universe):** [`areas/apps/orion/cmd/orion/main.go`](/areas/apps/orion/cmd/orion/main.go) (role stub), [`areas/apps/omnibus/src/sources/parsley/main.py`](/areas/apps/omnibus/src/sources/parsley/main.py) (Omnibus reference), [`areas/apps/omnibus/src/sources/ljm/main.py`](/areas/apps/omnibus/src/sources/ljm/main.py) (Omnibus reference)
<!-- refs:end -->

## 3.13 Shared code

**In plain words:** Every source is built on the same shared core, so they all behave the same way: the same health reports, the same reconnect behaviour, the same command handling. Simulated versions of every source, with faults that can be switched on, let the team develop and test without hardware; simulated data is always marked and can never appear as live data in operations. The safety-critical command code must be fully covered by tests.

**How the requirements are met:**

| Requirement | What it asks for | What Orion does | Decision record |
| --- | --- | --- | --- |
| [ORN-SW-01](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer) | A CAN message change reaches every app without hand-editing; bad messages reported, never a crash | Decoding comes from the shared RocketCAN definitions; a message that can't be read is counted and skipped | [ADR-030](10-decisions.md#adr-030-parsley), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime) |
| [ORN-SW-08](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer) | Simulated DAQ, CAN, LTT and RLCS sources with injectable faults | Built-in simulated sources, with one set of switchable faults | [ADR-027](10-decisions.md#adr-027-mocks) |
| [ORN-SW-09](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer) | Branch coverage of 85% or more, and 100% on command encoding and routing | Measured in CI with a branch-coverage tool | [ADR-033](10-decisions.md#adr-033-code-conventions) |
| [ORN-TIME-01](appendix-c-requirements.md#timing-across-devices) | Timestamps with 1 ms resolution or better on Windows, macOS and Linux | One shared clock for every source | [ADR-014](10-decisions.md#adr-014-time-fields-and-clocks) |
| [LA-SW-01](appendix-c-requirements.md#software-maintainers) | Every display module testable with fixture data and no Orion | Recorded simulated output can serve as fixture data | [ADR-027](10-decisions.md#adr-027-mocks) |

**Example scenario: Testing a missing confirmation without hardware**

A developer runs the simulated cold-flow setup on a laptop and switches on the "withhold confirmation" fault. They send a command and check that it ends as not confirmed (`UNCONFIRMED`), not confirmed by mistake, once its time runs out. Everything the simulated sources send is marked as simulated, so an operations server would refuse it.

**Example scenario (DAQ): Rehearsing LabJack failures without a LabJack**

A developer runs `mock-daq` with the shared cold-flow scenario. The voltage readings are simulated, but they go through the same calibration as the real channels. They switch on faults one at a time: the LabJack disappearing for 10 seconds, its backlog rising to a peak and draining again, a few skipped scans. Then they check that the Launch App shows the source offline, then degraded, and the skipped scans as marked holes. Everything `mock-daq` sends is marked as simulated, so it could never be shown as live data in operations.

*The rest of this section is technical detail for developers. Its decisions are summarised in plain words at the end.*

**Diagram:**

```mermaid
flowchart LR
  DRV["Driver (per source): Open, Read, Write"] --> RT
  subgraph RT["Shared runtime"]
    BB[batch builder] --> DEL[delivery]
    HR[health reporter, counters]
    EX[command executor]
    CK[Clock]
    BO[backoff, link_state]
    CT[containment, lifecycle, diagnostic logs]
  end
  DEL -->|ComponentService| SRV[Orion Server]
```

**Components:** the runtime's parts ([chapter 7](07-source-runtime.md)): `Output`, the batch builder, delivery, the health reporter and counter names, backoff and `link_state`, `Clock`, the catalog builder, the command executor, containment, lifecycle, diagnostic logs, the console `Output`, and one column-oriented `Series` type that mirrors the wire.

**Key contracts:**

1. Every source is a driver on the shared runtime. The driver opens, reads and writes the hardware; everything else (batches, delivery, health, backoff, commands, lifecycle) is the runtime's [ADR-026].
2. Mocks run in-process (`mock:<scenario>`), with one fault vocabulary (`link_down`, `silence`, `stall`, `device_restart`, `corrupt`, `withhold_confirmation`) and one shared cold-flow scenario [ADR-027].
3. Fake, mock and replay data are marked `SIMULATED`, and an ops server refuses all three [ADR-027].
4. Coverage is measured as branch coverage in CI: 85% overall, 100% on command-encoding and command-routing paths [ADR-033].

**Integration contracts:** the driver interface and every runtime part are in [chapter 7](07-source-runtime.md); mock scenarios are in [§6.12](06-configuration.md#612-mock-scenarios-any-mock-source).

**Decisions:**

| Decision | Status | Record |
| --- | --- | --- |
| Every source is built on one shared core (the shared source runtime) | Decided | [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime) |
| Simulated sources run inside the normal program, with one set of switchable faults and one shared cold-flow scenario; simulated data is marked and refused in operations (mocks) | Decided | [ADR-027](10-decisions.md#adr-027-mocks) |
| One way of decoding CAN messages (Parsley rules) | Decided | [ADR-030](10-decisions.md#adr-030-parsley) |
| Shared code conventions; branch coverage measured in CI (85% overall, 100% for command code) | Decided | [ADR-033](10-decisions.md#adr-033-code-conventions) |

<!-- refs:start -->
**References**

- **Decisions:** [ADR-014](10-decisions.md#adr-014-time-fields-and-clocks), [ADR-015](10-decisions.md#adr-015-one-health-core-and-state-rules), [ADR-017](10-decisions.md#adr-017-staleness-defaults), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-025](10-decisions.md#adr-025-configuration), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime), [ADR-027](10-decisions.md#adr-027-mocks), [ADR-028](10-decisions.md#adr-028-lifecycle-and-diagnostic-logs), [ADR-030](10-decisions.md#adr-030-parsley), [ADR-033](10-decisions.md#adr-033-code-conventions)
- **Related sections:** [§6.12](06-configuration.md#612-mock-scenarios-any-mock-source), [§7.1](07-source-runtime.md#71-what-the-runtime-does), [§7.16](07-source-runtime.md#716-mocks-and-faults)
- **Tracker issues:** [#87](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/87) Repository Setup (runtime placeholders); [#175](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/175) Source sender (internal/delivery); [#142](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/142) CAN mock hardware; [#110](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/110) Parsley-go
- **Code (universe):** [`areas/apps/orion/internal/component/doc.go`](/areas/apps/orion/internal/component/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/clock/doc.go`](/areas/apps/orion/internal/clock/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/backoff/doc.go`](/areas/apps/orion/internal/backoff/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/queue/doc.go`](/areas/apps/orion/internal/queue/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/console/doc.go`](/areas/apps/orion/internal/console/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/mockfault/doc.go`](/areas/apps/orion/internal/mockfault/doc.go) (doc.go placeholder), [`areas/sw_libs/parsley-go/types.go`](/areas/sw_libs/parsley-go/types.go)
<!-- refs:end -->
