# 2. Terms

> [!WARNING]
> **Draft.** This chapter is part of the draft Orion v1 specification. It has not been reviewed or approved, and anything in it may change.

Status: **Draft**

Each term is defined once, here. Later chapters use these meanings only.

## 2.1 Places and hardware

- **EGSE:** the ground support equipment case at the pad. The pad hardware (LabJack, umbilical support boards) is wired to it.
- **EGSE PC:** the computer in the EGSE (the Raspberry Pi). It runs the Orion Server. Always called the EGSE PC.
- **Mission Control (MC):** where the operators sit, about 3000 ft from the pad. It's connected to the pad by the **pad network link** (the *pad link*), which RLCS also uses.
- **Umbilical:** the wired CAN connection to the rocket while it is on the pad. The EGSE PC reaches it through **umbilical support boards** (INJECTOR, UPPER) over USB.
- **USB debug board:** a board that bridges a CAN bus to a computer over USB, using the USB debug text protocol (`$SID:data` lines in, `m<SID>,<data>;<CRC8>` commands out).
- **LTT (live telemetry):** the two-way radio link between the rocket and the ground, working on the pad and in flight.
- **LTT ground station:** a radio, pointed at the rocket by hand, with a USB debug board attached. It sits at Mission Control. There's more than one, each with its own source (`can-ltt-1`, `can-ltt-2`, …), read with the USB debug protocol (`format = "usb"`).
- **RLCS:** the remote launch control system for fill valves, tank heating and ignition. Its **towerside** (relays at the pad) talks only to its **clientside** (the operator box at Mission Control, with switches and a physical key) over its own radio. Only the clientside has a computer link (USB serial).
- **LabJack (T7):** the DAQ hardware reading pressure transducers, load cells and thermistors.

## 2.2 Processes and roles

- **Process:** one running copy of the `orion` binary, started as `orion <role> <file.toml>`.
- **Role:** what a process does: `server`, `daq`, `can`, `rlcs`, `fake`, `logger`, `replay` or `omnibus` (the migration adapter).
- **Orion Server (server):** the one process that keeps the catalog and latest values, judges freshness, routes data to sinks and commands to sources, and journals commands. It knows no hardware. There's exactly one in an operation, and there are no child servers: a local-mode server is used *instead of* the pad's, never alongside or under it.
- **Source:** a process that owns one hardware connection (or a simulation of one), and publishes its data to the server. It may also execute commands for devices it owns. Examples: `can-injector`, `can-ltt-1`, `daq-main`, `rlcs`.
- **Connection:** the kind of link a source talks over: `UMBILICAL`, `LIVE_TELEMETRY`, `USB_DEBUG`, `LABJACK`, `RLCS_CLIENTSIDE`, `NONE` or `OMNIBUS`.
- **Sink:** a client that takes data from the server and records or displays it. Loggers, the Launch App and DAQms are sinks.
- **Logger:** a sink that writes recordings to files, on the EGSE PC (**EGSE files**) or on an operator laptop (**operator files**).
- **App:** a sink that people use: the Launch App, DAQms or Data Studio.
- **Launch App backend:** the Go program bundled inside the Launch App. It is the app's only Orion client. Electron's renderer only talks to it.
- **Local mode:** the one Launch App mode besides the default (a client of the pad's server). Chosen explicitly, the backend starts a local Orion server plus the sources the operator picks (LTT ground stations, a desk board, …), and its client switches to that server. The local server runs in `ops` (replacing the pad when it's unreachable: every safety rule on) or `test` (the bench: raw sends, mocks and replay allowed).
- **Mode:** `ops` (operations) or `test`. Fake, mock and replay sources, and raw and scripted CAN sends, work only in `test`.
- **Node:** one computer running Orion processes (the EGSE PC, a Mission Control laptop).
- **Supervisor:** what starts, restarts and stops the Orion processes on a node: systemd (`orion.target`) on the EGSE PC (§6.16), the Launch App backend on a Mission Control laptop (§9.5).
- **Omnibus adapter:** the `orion omnibus` process that mirrors Omnibus into Orion during migration.

## 2.3 Data

- **Component:** a source as the server sees it, named by a **component ID** (`can-injector`). One component per source process, except the Omnibus adapter, which registers one component per mirrored Omnibus source ([§8.6](08-sources.md#86-omnibus-adapter-orion-omnibus)).
- **Device:** a physical thing a component knows about, named by a **device ID** (`injector-rocket`, `labjack-t7`, `ox-injector-valve`).
- **Channel:** one measurement or state on a device, named by a **channel ID** (`opt-301-ox-tank`, `state`).
- **Channel key:** `component/device/channel`, for example `daq-main/labjack-t7/opt-301-ox-tank`. It is never renamed.
- **Catalog:** the devices, channels and commands a component declares at registration. Apps build their screens from it.
- **Sample:** one value of one channel at one time.
- **Series:** all of one channel's samples in one batch, as one typed **column** (numbers, texts, enums or flags).
- **Batch (`TelemetryBatch`):** one message from one source, carrying a series for each channel it has new samples for.
- **Voltage reading:** the raw voltage behind a calibrated DAQ value. Every DAQ sample carries one.
- **Problem:** a per-value mark saying why a value is bad (`SKIPPED_SCAN`, `NO_CALIBRATED_VALUE`, `OUT_OF_RANGE`, `UNDECODABLE`). A value is **invalid** exactly when a problem covers it.
- **Quality:** a whole-series label: `VALID`, or `SIMULATED` (from a fake, mock or replay source).
- **Lost:** a count of data a source lost before sending, with its unit (frames, scans, samples or packets). Every source reports it, acked or not.
- **Gap:** a message telling a receiver (a sink, or the server) that data is missing, with how much and why. It's what a receiver gets for anything its sender no longer holds when it resumes (§5.16).
- **Raw CAN frame:** a CAN frame exactly as received or sent: SID, data bytes and time. Sent to the server for the CAN log view, and backfilled after a reconnect so an open view has no holes. Loggers don't record raw frames; the CAN source's `.canlog` is the raw record.
- **Unit:** a short string from one documented list (`psi`, `degC`, `counts`, …).
- **Subsystem:** a named group of devices (`remote-arming`, `canards`), defined in the operations file.
- **Error set:** a channel whose value is the set of a board's active error names. The server keeps each name's first and last seen times.
- **History:** the last 10 minutes of each channel, kept by the server.

## 2.4 Freshness and health

- **Stale:** a **channel** is stale when the server hasn't received a new sample for longer than its `stale_after_ms`, measured on the server's own monotonic clock from when the last sample arrived. The last value is kept but marked stale until a fresh one arrives. A **component** is stale when its health reports stop for 5 s, or its data stops for 5 s while its link is up; an LTT source shows "no signal" (stale) after 3 s with no frame ([§5.7.2](05-wire-contract.md#572-component-state)).
- **Channel state:** `LIVE`, `STALE`, `INVALID` or `NO_DATA`, judged by the server.
- **Health report:** what a source says about itself about once a second: link state, lag, rate and counters.
- **Link state:** whether the source's hardware link is `UP`, `CONNECTING` or `DOWN`.
- **Component state:** `ONLINE`, `DEGRADED`, `STALE`, `OFFLINE` or `MISSING`, judged by the server.
- **Lag:** how far behind live a source is, in milliseconds.

## 2.5 Delivery and identity

- **Instance ID:** a random ID a source picks each time its process starts. It tells the server a restart from a reconnect.
- **Session:** one registration of a component, named by a **session ID** the server assigns. It's about delivery only; retention uses the operations session.
- **Operations session:** the span the server's event journal, stored logs and board-error history cover: from the server's first start on a given `journal_dir` until an operator starts a new one (for example `orion-ctl new-session`). It continues across server restarts. `Event.event_seq` and `LogRecord.seq` count within it.
- **Sequence:** a per-instance message counter: one for batches, and (CAN) a separate one for raw-frame messages. Each goes up by one per message and never resets within an instance.
- **Reconnect:** a source re-establishing its connection to the Orion Server after it drops. Every source does this by itself, with the server-reconnect backoff. It's separate from a **hardware reconnect** (reopening the USB port or the LabJack).
- **Resume:** picking a stream up again after a reconnect from the last thing the receiver has. Source → server: the server says where to restart (`resume_after`) and the source re-sends what wasn't acknowledged (DAQ and CAN). Server → client: the client passes its own last position (revision, raw-frame position, recording position, event or log `seq`). See §5.16.
- **Acked delivery:** the server acknowledges what a source sends; the source keeps anything unacknowledged and re-sends it when it resumes. DAQ and CAN use it. It covers only source → server data (batches, and for CAN also raw CAN frames and command write results); commands going the other way are never backfilled.
- **Backfill:** after a connection drops and comes back, the **receiver** says the last thing it has, and the **sender** re-sends everything after that, as long as it still holds it; what it no longer holds is reported as a **gap**. Backfill only re-sends data that already happened, never an action, so commands are never backfilled. It works on both legs: source → server and server → client ([§5.16](05-wire-contract.md#516-backfill)). Re-sent data is marked `backfill` where the message has the flag, and apps slot it in by time.
- **Backfill window:** how long a sender keeps data to re-send: 30 s for sources (unacknowledged data) and for the server's client streams (revisions, raw frames, recording items). The event journal and stored logs are kept for the whole operations session (§5.16).
- **Revision:** a server-wide counter that goes up per batch the server takes in. Snapshots and subscriptions use it to line up.
- **Snapshot:** the latest value, state and age of each requested channel, with the revision it corresponds to (`GetSnapshot`).
- **Raw view position:** a server-wide counter per boot, +1 per raw frame taken in, used to resume `SubscribeRawCan` ([§5.3](05-wire-contract.md#53-counters-and-ids)).
- **Boot ID:** a random ID for each server start.

## 2.6 Commands

- **Command:** a request to perform an **operation** (`set-state`) on a **target** device, with typed **params**.
- **Request ID:** the ID an app gives a command, one per button press. Re-sending it never runs the command twice.
- **Command ID:** the ID the server gives an accepted command.
- **Operation:** a named action on a device (`set-state`, `disarm`, `reset`), defined in the shared, reviewed **operations file**, with its confirmation rule.
- **Priority (`prio`):** the CAN `msg_prio` name the app sets on every command and raw message send. Sources send it as given and have no default; a request without one fails with `INVALID_ARGUMENT` [ADR-047].
- **Route:** one link a device can be commanded through (a component, for example `can-injector` or `can-ltt-1`). A request names the route with **`via`** when there's more than one.
- **Owner:** the component that executes commands on a route.
- **Dispatch:** the server handing a command to its owner.
- **Confirmation:** proof from the device's own reported state that the command took effect. **Settle sequence** (`settle_after_seq`) is the source sequence after which a state sample may count as confirmation.
- **Outcome:** a command's final state. **Confirmed:** the device reported the new state. **Unconfirmed:** written to the link, but no confirmation in time. **Unknown:** it may or may not have been written (no answer came back). **Expired:** the deadline passed and nothing was written. **Failed:** nothing was written. Each carries a **reason**: a fixed code saying why (§5.10).
- **TTL (`ttl_ms`):** a command's total time budget, at most 5 s. Left out, it's the operation's default. After it, the command is never written.
- **Critical:** an operation that needs **arming**. **Safe state:** the parameter value (for example `OFF`) that never needs arming.
- **Sensitive:** an operation apps require a deliberate action for (hold-to-confirm), whether or not it is critical.
- **Arming:** an operator declaring "I am about to send critical commands", for a stated time (at most `max_arm_ms`). One holder at a time, identified by an **arm token**. Arms end when the server restarts.
- **Command operator:** a station allowed to command and to arm, listed by its exact ID in the server config (`"*"` means every station).
- **Station:** one operator seat on one computer, named by its `operator_id` (hostname plus station, for example `mc-laptop-2-main`); never a person's name.
- **RLCS-owned actuators:** the ox injector valve, the fuel injector valve and ignition. RLCS and its control key own them, and Orion never commands them in ops ([ADR-006]). The Omnibus behaviour where RLCS switches drive them over CAN is **not** part of Orion.
- **Raw send:** a CAN frame sent from the CAN sender, either by message name and fields or as exact bytes. Test mode only. A **raw sequence** is a timed list of raw sends.
- **Event journal:** the server's on-disk, time-ordered record of commands, arms, state and connection changes, errors, zero offsets and markers. Every station can watch it.
- **Zero offset:** a shared per-channel offset that apps subtract for display. Raw data never changes.

## 2.7 Runtime and tooling

- **Shared source runtime:** the common code every source is built on ([chapter 7](07-source-runtime.md)).
- **Driver:** the source-specific part of a source: open the hardware, read, and optionally write.
- **Output:** the in-process interface a source's runtime hands batches, catalog changes and health to. It's either the server sender or the console.
- **Backoff:** the growing wait between reconnect attempts. There are two policies on one helper: **server reconnect** (sources and clients to the Orion Server) waits 0.5, 1, 2, 4, then every 5 s; **hardware reconnect** (reopening the USB port or the LabJack) waits 1, 2, 4, 8, then every 10 s. Both reset after a good connection.
- **Mock:** an in-process simulated source (`mock:<scenario>`). **Fault:** a scheduled failure in a mock scenario.
- **Recording subscription:** the resumable stream a Logger reads ([§5.9](05-wire-contract.md#59-recording)).
- **`.canlog`:** every CAN source's own raw-frame log (received and transmitted frames), written to its `log_dir`.
- **CAN log view:** the Launch App's view of raw CAN frames (RX and TX) from `SubscribeRawCan`. **CAN sender:** its form for raw sends (`ListRawCanMessages`, `SendRawCan`).
- **Command journal:** the server's persistent record of commands, which keeps request-ID de-duplication working across restarts.
- **Clock info:** a process's clock-sync state and its measured offset to the EGSE PC, reported for lining up recordings.
- **Shipped logs:** diagnostic logs every process sends to the server, so they can be viewed at Mission Control.

## 2.8 Glossary

| Term | Section |
| --- | --- |
| Acked delivery | 2.5 |
| App | 2.2 |
| Arming, arm token | 2.6 |
| Backfill, backfill window | 2.5 |
| Backoff | 2.7 |
| Batch | 2.3 |
| Boot ID | 2.5 |
| CAN log view, CAN sender, `.canlog` | 2.7 |
| Catalog | 2.3 |
| Channel, channel key, channel state | 2.3, 2.4 |
| Column | 2.3 |
| Command, command ID, command operator, command journal | 2.6, 2.7 |
| Component, component state | 2.3, 2.4 |
| Confirmation, settle sequence | 2.6 |
| Connection | 2.2 |
| Critical, safe state | 2.6 |
| Device | 2.3 |
| Dispatch | 2.6 |
| Driver | 2.7 |
| EGSE, EGSE PC | 2.1 |
| EGSE files, operator files | 2.2 |
| Gap | 2.3 |
| Hardware reconnect | 2.5, 2.7 |
| Health report | 2.4 |
| Instance ID | 2.5 |
| Lag, link state | 2.4 |
| Launch App backend | 2.2 |
| Local mode | 2.2 |
| Logger | 2.2 |
| Lost | 2.3 |
| LTT, LTT ground station | 2.1 |
| Mission Control | 2.1 |
| Mock, fault | 2.7 |
| Mode | 2.2 |
| Output | 2.7 |
| Outcome (confirmed, unconfirmed, unknown, expired, failed), reason | 2.6 |
| Owner | 2.6 |
| Pad link | 2.1 |
| Priority (`prio`) | 2.6 |
| Problem, invalid | 2.3 |
| Quality | 2.3 |
| Raw CAN frame, raw send, raw sequence | 2.3, 2.6 |
| Raw view position | 2.5 |
| Reconnect | 2.5 |
| Recording subscription | 2.7 |
| Request ID | 2.6 |
| Resume | 2.5 |
| Revision | 2.5 |
| RLCS (towerside, clientside), RLCS-owned actuators | 2.1, 2.6 |
| Route, `via`, operation, operations file | 2.6 |
| Subsystem, error set, history | 2.3 |
| Node, Omnibus adapter | 2.2 |
| Event journal, zero offset | 2.6 |
| Clock info, shipped logs | 2.7 |
| Role, process | 2.2 |
| Sample, series | 2.3 |
| Sensitive | 2.6 |
| Sequence, session, operations session | 2.5 |
| Server | 2.2 |
| Shared source runtime | 2.7 |
| Snapshot | 2.5 |
| Sink, source | 2.2 |
| Stale | 2.4 |
| Station | 2.6 |
| TTL | 2.6 |
| Umbilical, umbilical support board | 2.1 |
| Unit | 2.3 |
| USB debug board | 2.1 |
| Voltage reading | 2.3 |
