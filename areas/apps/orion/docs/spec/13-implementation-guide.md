# 13. Where the code is

> [!WARNING]
> **Draft.** This chapter is part of the draft Orion v1 specification. It has not been reviewed or approved, and anything in it may change.

Status: **Draft**

The illustrative code now sits next to the rules it illustrates, in the main chapters. This index lists where each piece is.

| Part | Where |
| --- | --- |
| How the pieces connect (diagram) | below |
| `Hello`: server and client | [§5.2](05-wire-contract.md#52-connecting) |
| Building batches; reading samples | [§5.5.2](05-wire-contract.md#552-channelseries), [§9.2](09-clients.md#92-reading-telemetry) |
| Server: sessions, instances, ingest, acks (DAQ and CAN), lost-data gaps, the `RESYNC` gap on a component restart | [§5.6](05-wire-contract.md#56-components-api) |
| Server: component and channel state | [§5.7.2](05-wire-contract.md#572-component-state) |
| App: catalog, buttons, status | [§5.7.4](05-wire-contract.md#574-rpcs) |
| Server: fan-out with gaps; board errors | [§5.8](05-wire-contract.md#58-telemetry) |
| Server and Logger (EGSE PC and Launch App): recording subscription | [§5.9](05-wire-contract.md#59-recording), [§9.4](09-clients.md#94-logger-orion-logger) |
| Server: commands (validate, journal, dispatch, confirm); app: arm and submit | [§5.10](05-wire-contract.md#510-commands-arming-and-raw-can), [§9.3](09-clients.md#93-sending-a-command) |
| Server: event journal (reopened after a restart, `event_seq` continuing); app: events and zero offsets | [§5.14](05-wire-contract.md#514-events), [§9.3a](09-clients.md#93a-watching-every-stations-commands-and-setting-zero-offsets) |
| Logs: shipping, viewing, storage; persisted latest values | [§5.15](05-wire-contract.md#515-logs) |
| Backfill on both legs: definition, windows, the pad-link drop example | [§5.16](05-wire-contract.md#516-backfill) |
| Fixed values: timeouts, caps, backoffs, the shutdown bound, exit codes | [§5.18](05-wire-contract.md#518-fixed-values) |
| Process model: listeners over TCP or a Unix socket; systemd units (restart on every exit but `78`, no start limit) | [§5.1a](05-wire-contract.md#51a-transport), [§6.16](06-configuration.md#616-deployment-and-supervision) |
| Command line, exit codes and typed config per role | [§6.1](06-configuration.md#61-command-line), [§6.2](06-configuration.md#62-rules-for-every-file), [§6.15](06-configuration.md#615-typed-config-per-role) |
| Operations file: types and checks | [§6.13](06-configuration.md#613-the-operations-file-operationstoml) |
| Source runtime: driver, start-up, output, delivery, health, executor, backoff, clock, catalog, config, logs, mocks, tests | [Chapter 7](07-source-runtime.md) |
| CAN: read loop, naming (with Parsley-go issues and LTT link quality), writing, example batch | [§8.1](08-sources.md#81-can-source-orion-can) |
| DAQ: read loop, example batch | [§8.2](08-sources.md#82-daq-source-orion-daq) |
| RLCS: read-only loop | [§8.3](08-sources.md#83-rlcs-source-orion-rlcs) |
| Omnibus adapter: loop, message numbering and command forwarding | [§8.6](08-sources.md#86-omnibus-adapter-orion-omnibus) |
| Launch App backend: always-on client, local mode and the pad link's state | [§9.5](09-clients.md#95-launch-app-backend) |
| Client set-up; resumable CAN log view; the CAN sender and protected messages; events, zero offsets, history, subsystems and errors | [§9.1](09-clients.md#91-every-client), [§9.2a](09-clients.md#92a-the-can-log-view-and-the-log-view), [§9.3a](09-clients.md#93a-watching-every-stations-commands-and-setting-zero-offsets), [§9.3b](09-clients.md#93b-history-subsystems-and-errors) |
| DAQms client | [§9.6](09-clients.md#96-daqms) |
| Each capability, in plain words with a scenario (no code) | [Chapter 3](03-design-doc.md) |
| End-to-end walkthroughs with messages | [Chapter 4](04-walkthrough.md) |

## 13.1 How the pieces connect

```text
                                   ┌──────────────── internal/server ─────────────────┐
 sources ─ Hello/Register ───────► │ sessions  ── owners/routes ── catalog (+subsys)  │
         ─ PublishTelemetry ─────► │ ingest ─► revision ─► latest ─► history ring     │──► SubscribeTelemetry (per-subscriber buffer)
           ◄─ Ack ───────────────  │        └► error-set tracker ─► events            │──► SubscribeRecording (positions)
     CAN ─ PublishRawCan (acked)─► │ raw frames: 30 s resume buffer, no history       │──► SubscribeRawCan (resumable, 30 s)
         ─ ReportHealth ─────────► │ component state ─► channel-state sweep (100 ms)  │──► WatchChannelStatus / WatchComponentStatus
         ◄─ CommandChannel ──────► │ command service: validate · journal · dispatch   │◄── SubmitCommand / Arm*
                                   │                  confirm matcher · timeouts      │──► WatchCommand / WatchEvents
 every process ─ ShipLogs ───────► │ log store                                        │──► QueryLogs / WatchLogs
                                   └──────────────────────────────────────────────────┘
```
