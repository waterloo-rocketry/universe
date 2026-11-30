# 4. How it fits together

> [!WARNING]
> **Draft.** This chapter is part of the draft Orion v1 specification. It has not been reviewed or approved, and anything in it may change.

Status: **Draft**

*This whole chapter is an Example (non-normative).* It follows one cold-flow test from start to finish, with the messages that actually flow. Messages are written as JSON views of the protobuf messages in [chapter 5](05-wire-contract.md), shortened with `…`.

## 4.1 Start-up on the pad

The EGSE PC boots. The `orion.target` systemd target starts one unit per process:

```text
orion@server-egse-main      orion server  /etc/orion/server.toml
orion@can-can-injector      orion can     /etc/orion/can-injector.toml
orion@can-can-upper         orion can     /etc/orion/can-upper.toml
orion@daq-daq-main          orion daq     /etc/orion/daq-main.toml
orion@logger-logger-egse    orion logger  /etc/orion/logger-egse.toml
```

Each unit first checked its file with `--verify-config` (exit `78` on a bad file, which systemd doesn't restart). The server starts with every component in `expect` shown as `MISSING`.

`daq-main` starts, picks a random instance ID, and tells systemd it's ready as soon as its config is checked and its runtime has started; it doesn't wait for the server. Then it connects:

```json
// SessionService.Hello
{ "api_version": 1, "build": "orion 1.0.0 (abc1234)", "role": "ROLE_DAQ",
  "instance_id": "i-5c1e9a", "name": "daq-main", "mode": "MODE_OPS" }
→ { "api_version": 1, "server_id": "egse-main", "mode": "MODE_OPS", "boot_id": "b-77d0" }

// ComponentService.Register
{ "component": { "component_id": "daq-main", "source_type": "SOURCE_TYPE_DAQ",
    "connection": "CONNECTION_LABJACK",
    "devices": [{ "device_id": "labjack-t7", "channels": [
      { "channel_id": "opt-301-ox-tank", "display_name": "[OPT-301] Ox Tank", "type": "VALUE_TYPE_NUMBER",
        "unit": "psi", "stale_after_ms": 250, "nominal_rate_hz": 1000, "range": { "min": 0, "max": 1015 },
        "calibration": "203.0532*x + 0 (psi)", "input": "AIN70, differential, ±10 V", "has_voltage_readings": true }, "…" ] }] },
  "instance_id": "i-5c1e9a", "mode": "MODE_OPS", "acked_delivery": true, "lost_unit": "LOST_UNIT_SCANS" }
→ { "session_id": "s-31c0" }
```

`daq-main` moves from `MISSING` to `OFFLINE`, then to `ONLINE` after its first health report says `LINK_STATE_UP`. The first message on each of its streams (telemetry, health) carries its binding: `component_id`, `instance_id` and `session_id`. The CAN sources and, at Mission Control, `can-ltt-1`, `can-ltt-2` and `rlcs` do the same. A CAN source's `Register` reply also carries the operation definitions for its devices, which it checks against its own RocketCAN definitions before it opens its command channel.

<!-- refs:start -->
**References**

- **Decisions:** [ADR-002](10-decisions.md#adr-002-one-binary-the-role-is-a-subcommand), [ADR-009](10-decisions.md#adr-009-one-versioned-contract-hello-first), [ADR-015](10-decisions.md#adr-015-one-health-core-and-state-rules), [ADR-016](10-decisions.md#adr-016-catalog-names), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-024](10-decisions.md#adr-024-deployment), [ADR-025](10-decisions.md#adr-025-configuration)
- **Requirements:** [ORN-SW-02](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer)
- **Related sections:** [§3.11](03-design-doc.md#311-configuration-deployment-and-supervision), [§5.2](05-wire-contract.md#52-connecting), [§5.6](05-wire-contract.md#56-components-api), [§5.7.1](05-wire-contract.md#571-catalog), [§5.7.2](05-wire-contract.md#572-component-state), [§6.1](06-configuration.md#61-command-line)
- **Tracker issues:** [#62](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/62) Deployment; [#161](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/161) DAQ: hooking into the Orion Server; [#65](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/65) Telemetry Service
- **Code (universe):** [`areas/apps/orion/cmd/orion/main.go`](/areas/apps/orion/cmd/orion/main.go), [`areas/apps/orion/internal/config/config.go`](/areas/apps/orion/internal/config/config.go)
<!-- refs:end -->

## 4.2 Data flows

**From DAQ:** all 20 channels share one list of sample times (anchor + scan ÷ the actual rate). Each value has its voltage reading.

```json
{ "component_id": "daq-main", "instance_id": "i-5c1e9a", "session_id": "s-31c0", "sequence": 88120,
  "batch_built_unix": 1793291071.026,
  "sample_times_unix": [1793291071.000, 1793291071.001, "…"],
  "requested_rate_hz": 1000, "actual_rate_hz": 1000,
  "series": [{ "device_id": "labjack-t7", "channel_id": "opt-301-ox-tank",
               "numbers": { "values": [612.4, 612.6, "…"] }, "voltage_readings": [2.9496, 2.9504, "…"],
               "quality": "QUALITY_VALID" }, "…"] }
```

**From CAN:** frames arrive one at a time, so each series has its own times (`own_sample_times`; a DAQ series leaves it out and uses the batch's `sample_times_unix`). `source_seqs` (each frame's sequence) let the server confirm commands later. `units` is how many frames the batch covers (three here), in the loss unit `can-injector` declared in `Register`, so a batch given up later is counted exactly.

```json
{ "component_id": "can-injector", "instance_id": "i-0b42", "session_id": "s-8f2a", "sequence": 1042,
  "batch_built_unix": 1793291071.204, "units": 3, "lost_unit": "LOST_UNIT_FRAMES",
  "series": [
    { "device_id": "injector-rocket", "channel_id": "pt-channel-1",
      "numbers": { "values": [800, 801] }, "own_sample_times": { "times_unix": [1793291071.191, 1793291071.201] },
      "source_seqs": [55031, 55036], "board_ms": [37595, 37605], "quality": "QUALITY_VALID" },
    { "device_id": "ox-injector-valve", "channel_id": "state",
      "enums": { "values": ["OFF"] }, "own_sample_times": { "times_unix": [1793291071.196] }, "source_seqs": [55033],
      "quality": "QUALITY_VALID" }] }
```

The server gives each batch a revision, updates the latest values and sends each subscriber only its keys. Every Logger gets everything.

<!-- refs:start -->
**References**

- **Decisions:** [ADR-010](10-decisions.md#adr-010-typed-columns), [ADR-013](10-decisions.md#adr-013-loss-counting-and-gaps), [ADR-014](10-decisions.md#adr-014-time-fields-and-clocks), [ADR-018](10-decisions.md#adr-018-delivery-and-identity)
- **Requirements:** [ORN-DAQ-01](appendix-c-requirements.md#daq-operator), [ORN-DAQ-02](appendix-c-requirements.md#daq-operator), [ORN-SAFE-05](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-TEL-01](appendix-c-requirements.md#telemetry-operator)
- **Related sections:** [§5.5.1](05-wire-contract.md#551-telemetrybatch), [§5.5.2](05-wire-contract.md#552-channelseries), [§8.1.2](08-sources.md#812-reading), [§8.2](08-sources.md#82-daq-source-orion-daq)
- **Tracker issues:** [#172](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/172) DAQ converter; [#154](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/154) CAN converter; [#65](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/65) Telemetry Service
<!-- refs:end -->

## 4.3 An app joins

The Launch App backend connects partway through the test:

```text
Hello(role=ROLE_APP, name="launch-app@mc-laptop-2")             → api_version 1, boot_id b-77d0
WatchChannelStatus(keys)                                        → reset=true, current states, burst_end (opened first)
GetSnapshot(["daq-main/labjack-t7/opt-301-ox-tank"])         → revision 5512, value 612.6, LIVE, age_ms 14
SubscribeTelemetry(keys, from_revision=5512, boot_id="b-77d0")  → stream_seq 1, 2, 3 … from revision 5513
```

The status watch opens first and keeps whichever status has the higher `status_version`, so no change is missed between the two calls. The message marked `burst_end` tells the app it now has the full state.

<!-- refs:start -->
**References**

- **Decisions:** [ADR-009](10-decisions.md#adr-009-one-versioned-contract-hello-first), [ADR-015](10-decisions.md#adr-015-one-health-core-and-state-rules), [ADR-018](10-decisions.md#adr-018-delivery-and-identity)
- **Requirements:** [LA-ALL-03](appendix-c-requirements.md#all-operators)
- **Related sections:** [§5.2](05-wire-contract.md#52-connecting), [§5.8](05-wire-contract.md#58-telemetry), [§9.2](09-clients.md#92-reading-telemetry)
- **Tracker issues:** [#70](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/70) App Integration; [#65](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/65) Telemetry Service
<!-- refs:end -->

## 4.4 The telemetry operator disarms an altimeter

`disarm` is a named operation from the operations file. `arming-ra-raven` is reachable over the umbilical and each ground station, so the operator picks the route.

```text
SubmitCommand({ request_id: "mc-laptop-3-tel-41c2", target: "arming-ra-raven", operation: "disarm",
                via: "can-ltt-1", prio: "HIGHEST", ttl_ms: 5000, operator_id: "mc-laptop-3-tel" })
  → { command_id: "cmd-31", state: ACCEPTED }                  (every station's event log shows it)
Server → can-ltt-1: Dispatch{ command_id: "cmd-31", remaining_ms: 4991, command: … }
can-ltt-1 writes ALT_ARM_CMD (TX frame logged with request and station)
  → DispatchResult{ WRITTEN, seq_at_write: 9120, settle_after_seq: 9124, written: [{ sid: …, data: … }] }
WatchCommand("mc-laptop-3-tel-41c2")
  → ACCEPTED → DISPATCHED → CONFIRMED  ("arming-ra-raven/alt-arm-status = DISARMED", source_seq 9131 > 9124)
```

`ttl_ms` could be left out: the operation's `default_ttl_ms` (5000) applies. An explicit 0, or more than 5000, is refused (`INVALID_ARGUMENT`, reason `TTL_OUT_OF_RANGE`). The server journals the frame in `written` with the station, so the transmitted frame is on record even if `can-ltt-1`'s raw log can't be written.

Without `via`, `SubmitCommand` fails with `INVALID_ARGUMENT`, reason `MISSING_VIA` (the target is ambiguous), and every station sees a `COMMAND_REFUSED` event with the code, the reason and the station. If the frame is written but no confirming status arrives within `confirm_timeout_ms` (2000 ms by default), the last receipt is `UNCONFIRMED`, reason `NO_CONFIRMATION`: sent, but not confirmed. Nothing is retried, and every station sees each step as an event.

**What Orion refuses in ops:** a command or operation that would send `ACTUATOR_CMD` for the ox injector valve, the fuel injector valve or ignition (RLCS owns them; `PERMISSION_DENIED`, reason `RLCS_OWNED`), and every raw or scripted send (`FAILED_PRECONDITION`, reason `RAW_SEND_IN_OPS`).

<!-- refs:start -->
**References**

- **Decisions:** [ADR-005](10-decisions.md#adr-005-ltt-ground-stations-are-radios-plus-usb-debug-boards-two-way-one-source-each), [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops), [ADR-020](10-decisions.md#adr-020-commands), [ADR-021](10-decisions.md#adr-021-ltt-is-two-way-command-routes-the-operator-picks), [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file), [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets), [ADR-038](10-decisions.md#adr-038-transmitted-frames-are-logged), [ADR-042](10-decisions.md#adr-042-raw-and-scripted-sends-are-test-only), [ADR-047](10-decisions.md#adr-047-the-app-sets-the-can-priority-the-can-source-sends-it-as-given)
- **Requirements:** [ORN-SAFE-04](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-SAFE-05](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-SAFE-06](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-SAFE-08](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [LA-TEL-01](appendix-c-requirements.md#telemetry-operator-1), [LA-TEL-02](appendix-c-requirements.md#telemetry-operator-1), [LA-AV-03](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers-bench-mode)
- **Related sections:** [§3.7](03-design-doc.md#37-commands-and-arming), [§5.10](05-wire-contract.md#510-commands-arming-and-raw-can), [§6.13](06-configuration.md#613-the-operations-file-operationstoml), [§9.3](09-clients.md#93-sending-a-command)
- **Tracker issues:** [#66](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/66) Command Service; [#149](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/149) Binder; [#151](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/151) Writer; [#138](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/138) LTT, raw log and replay
<!-- refs:end -->

## 4.5 RLCS data

The CONTROL operator works the RLCS clientside with its key, as today. The `rlcs` source only reads:

```text
clientside ──USB 'W…R' packet (~10 Hz)──► rlcs ──► channels on rlcs-clientside:
  qd301-command, ignition-primary-command, ignition-primary-current, heater-battery-1-voltage, …
every station sees them within 1 s; Loggers record them. Orion sends nothing to RLCS.
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-019](10-decisions.md#adr-019-recording-and-replay)
- **Requirements:** [ORN-RLCS-01](appendix-c-requirements.md#control-rlcs-operator), [ORN-SAFE-06](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder)
- **Related sections:** [§6.8](06-configuration.md#68-rlcs-source-orion-rlcs), [§8.3](08-sources.md#83-rlcs-source-orion-rlcs)
- **Tracker issues:** [#69](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/69) RLCS Integration; [#156](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/156) Mock RLCS clientside
<!-- refs:end -->

## 4.6 Something goes wrong: a CAN cable is pulled

```text
can-injector: port read fails → link_state DOWN, reason READ_ERROR, detail "DOWN: port /dev/ttyACM0 not found; next retry in 1 s"
server: can-injector → OFFLINE; every can-injector channel → STALE
can-injector: retries at 1, 2, 4, 8, then every 10 s (OPEN_FAILED); the cable is re-plugged → UP → ONLINE
channels: STALE → LIVE once two batches arrive within one stale window
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-015](10-decisions.md#adr-015-one-health-core-and-state-rules), [ADR-017](10-decisions.md#adr-017-staleness-defaults), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime)
- **Requirements:** [LA-ALL-03](appendix-c-requirements.md#all-operators), [LA-ALL-04](appendix-c-requirements.md#all-operators)
- **Related sections:** [§5.7.2](05-wire-contract.md#572-component-state), [§5.8](05-wire-contract.md#58-telemetry), [§7.9](07-source-runtime.md#79-backoff-and-link-state)
- **Tracker issues:** [#133](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/133) Link interface and serial reconnect; [#153](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/153) CAN health reporter; [#145](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/145) Mock fault flags
<!-- refs:end -->

## 4.7 Mission Control loses the pad

```text
Pad:   server, CAN, DAQ and the EGSE Logger carry on. EGSE files stay complete.
MC:    the Launch App shows "can't reach Orion" (no heartbeat for 3 s: every pad value shown as
       not live); can-ltt and rlcs reconnect with backoff.
       Commands still queued in can-ltt-N end FAILED (SERVER_LINK_LOST), none written.
       can-ltt-N keeps its batches, raw frames and write results for 30 s and re-sends
       them when it reconnects (open CAN log views fill the hole). Data from an outage longer
       than that is counted as lost (an OUTAGE gap, reported on its first new batch after the
       resume) and is still in can-ltt-N's raw log.
       Operator switches the Launch App to LOCAL MODE in ops (explicit, from the start screen):
         backend starts a local `orion server` (id "local-mc-laptop-3", ops mode)
         and restarts can-ltt-1 and can-ltt-2 with generated configs pointing at it (new
         instance_ids; their unacknowledged pad data is still in their raw logs); the Launch
         App's Logger records it, in a new file named for the local server.
         The operators can turn rocket charging on, disarm the altimeters, reset the canard board
         and turn off the external 5 V over LTT,
         with the same validation, arming and confirmation (ORN-TEL-02).
       The Launch App Logger's subscription to the pad is broken.
Link returns: operator leaves local mode explicitly. The app lists can-ltt-1 and can-ltt-2 and suggests
       "back to the pad" for both; the operator confirms, and the backend restarts them pointing at
       the pad server. Each registers with a new instance_id, so the pad server marks a RESYNC gap
       for it (amount unknown) and ends any command still open on the old instance UNKNOWN, or
       UNCONFIRMED if it was already written (SOURCE_RESTARTED). What they read in local mode is in the local recording and their raw logs.
       The Launch App Logger starts a new file for the pad server and resumes after its last
       position. If that's still in the server's recording history (30 s) it continues;
       otherwise it gets a RESYNC gap.
Short drop (≤ 30 s, no local mode): every Launch App stream resumes from its own last position (§5.16):
       telemetry from its last revision, the CAN log view from its last frame, events and logs from
       their last seq, its Logger from its last recording position. can-ltt-N's re-sent data reaches
       the server late and goes on to open plots and the CAN log view marked backfill (slotted in by
       time), to the 10-minute history, and to Loggers. Status streams send the full state again
       (reset, then burst_end).
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-007](10-decisions.md#adr-007-launch-app-a-dumb-electron-app-with-a-bundled-go-backend), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-038](10-decisions.md#adr-038-transmitted-frames-are-logged), [ADR-041](10-decisions.md#adr-041-pad-link-priority), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs)
- **Requirements:** [ORN-TEL-02](appendix-c-requirements.md#telemetry-operator), [ORN-DAQ-05](appendix-c-requirements.md#daq-operator), [ORN-AV-02](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers), [LA-TEL-06](appendix-c-requirements.md#telemetry-operator-1)
- **Related sections:** [§3.4](03-design-doc.md#34-local-mode), [§3.10](03-design-doc.md#310-delivery-reconnects-and-restarts), [§5.6](05-wire-contract.md#56-components-api), [§9.2a](09-clients.md#92a-the-can-log-view-and-the-log-view), [§9.5](09-clients.md#95-launch-app-backend)
- **Tracker issues:** [#70](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/70) App Integration (local mode); [#175](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/175) Source sender; [#176](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/176) Server acks and backfill routing; [#71](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/71) Logging Service & Format
<!-- refs:end -->

## 4.8 The server restarts

```text
systemd restarts orion@server-egse-main within seconds (new boot_id); every exit but 78 is restarted.
daq-main: Register (same instance_id) → no resume_after → re-sends its whole 30 s window with
          backfill: true under its original session and sequences; the new server accepts it
          because the instance_id matches. Live batches continue.
CAN:      can-injector, can-upper, can-ltt-N: commands still queued when the link dropped ended
          FAILED (SERVER_LINK_LOST), none written. Then the same as daq-main: re-send their whole
          30 s window (batches, raw frames and command write results) under the original sessions.
          A result for a command that ended meanwhile is only recorded, with a "late" event.
rlcs:     re-registers and sends live data; the packets it read while the server was down come as
          lost on its first batch (in packets, the loss unit it declared in Register) → an OUTAGE
          gap with the count.
Loggers:  resume fails (other boot) → RESYNC gap, then catalog and status, then backfill and live
          batches. Duplicates are dropped by (component_id, instance_id, sequence).
Events:   the journal reopens; event_seq continues, so apps resume WatchEvents(from_seq) with no gap.
Apps:     reconnect, Hello (new boot_id), drop stored statuses, take new snapshots.
Commands: every command that wasn't final when the server stopped ends UNKNOWN, or UNCONFIRMED if it
          was already written (SERVER_RESTARTED).
          The journal survives the restart, so re-sending an old request_id still never runs twice.
Arming:   arms aren't kept across a restart: each one ended, with an event; operators arm again.
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-020](10-decisions.md#adr-020-commands), [ADR-024](10-decisions.md#adr-024-deployment), [ADR-039](10-decisions.md#adr-039-recent-history-and-persisted-latest-values), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs)
- **Requirements:** [ORN-SW-03](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-SAFE-01](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-SAFE-03](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder)
- **Related sections:** [§3.10](03-design-doc.md#310-delivery-reconnects-and-restarts), [§5.6](05-wire-contract.md#56-components-api), [§5.9](05-wire-contract.md#59-recording), [§5.10](05-wire-contract.md#510-commands-arming-and-raw-can)
- **Tracker issues:** [#176](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/176) Server acks and backfill routing; [#175](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/175) Source sender; [#65](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/65) Telemetry Service; [#66](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/66) Command Service
<!-- refs:end -->

## 4.9 A bench session

```text
Engineer plugs a USB debug board into a laptop and picks LOCAL MODE in test in the Launch App,
with the desk board as its source.
backend starts:  orion server local.toml       (mode test, 127.0.0.1)
                 orion can can-desk.toml       (connection USB_DEBUG, port auto)
The app shows decoded messages, the raw CAN view (SubscribeRawCan) and the CAN sender
(ListRawCanMessages, SendRawCan). Raw sends work here because the local server is in test mode;
named operations work in any mode, as on every route.
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-007](10-decisions.md#adr-007-launch-app-a-dumb-electron-app-with-a-bundled-go-backend), [ADR-008](10-decisions.md#adr-008-usb-debug-connections-are-two-way-under-the-same-rules-as-every-route), [ADR-025](10-decisions.md#adr-025-configuration), [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file), [ADR-042](10-decisions.md#adr-042-raw-and-scripted-sends-are-test-only)
- **Requirements:** [ORN-AV-01](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers), [ORN-AV-03](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers), [LA-AV-01](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers-bench-mode), [LA-AV-02](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers-bench-mode)
- **Related sections:** [§3.4](03-design-doc.md#34-local-mode), [§5.10](05-wire-contract.md#510-commands-arming-and-raw-can), [§6.3](06-configuration.md#63-port-grammar-sources), [§6.6](06-configuration.md#66-can-source-orion-can)
- **Tracker issues:** [#131](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/131) Bench bridge; [#137](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/137) Console sink; [#158](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/158) DAQ bench; [#168](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/168) DAQ console printer
- **Code (universe):** [`areas/apps/orion/configs/bench.toml`](/areas/apps/orion/configs/bench.toml), [`areas/apps/orion/cmd/orion/main.go`](/areas/apps/orion/cmd/orion/main.go)
<!-- refs:end -->
