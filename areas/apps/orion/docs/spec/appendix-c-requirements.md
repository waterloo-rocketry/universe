# Appendix C. Orion and Launch App requirements (reference copy)

> [!WARNING]
> **Draft.** This appendix, like the whole specification, is a draft. It is not yet reviewed or published, and anything in it may change.

Status: **Draft**

This appendix is a copy of the **Orion and Launch App requirements draft** (a draft for stakeholder review, dated 25 November 2026). It's kept here so the specification and the requirements it answers can be read side by side. The requirement texts are copied unchanged; only the heading levels and the callout format were adapted to Markdown. Answers given after the draft was written, and later team decisions on its open questions, are **not** edited into the copy: they're listed after it, in [§C.1](#c1-answers-and-later-decisions-on-the-open-questions).

- **How each requirement is met:** [chapter 11](11-requirements.md) traces every row to the sections and decisions of this specification.
- **Precedence:** where this specification conflicts with a requirement, the requirement wins and the specification changes to match [ADR-034]. Numbers marked "proposed" are used as given until the owning subsystem agrees others [ADR-046].
- **Not in v1.0:** RLCS doesn't go through Orion in v1.0, so Orion has no RLCS source ([ADR-006](10-decisions.md#adr-006-rlcs-owned-actuators-are-refused-in-ops), [§12.3](12-open-questions.md#123-deferred)). ORN-RLCS-01, the simulated RLCS source in ORN-SW-08 and "RLCS receiving" in LA-ALL-04 are therefore left for a later version. Their text below is unchanged; [chapter 11](11-requirements.md) marks them. The RLCS safety requirements (ORN-SAFE-03, ORN-SAFE-06, ORN-SAFE-07) still apply in full.
- **Where the original lives:** the requirements page is maintained by its author on Notion. If this copy and that page differ, the page wins; update this copy.

---

> [!NOTE]
> **Draft for stakeholder review.** Each requirement says what a stakeholder needs and why, not how we build it. Format: *As a [stakeholder], I need [capability], because [real use].* MUST and SHOULD follow RFC 2119. Each row has a check we can run and the source it came from. Numbers marked "proposed" need agreement from the owning subsystem.

## How to read this page

- Requirements are split by app (Orion, then Launch App) and then by stakeholder. Roles overlap; a requirement sits with the stakeholder who needs it most.
- The vehicle is a stakeholder. Its requirements are in Orion › Vehicle and pad safety and apply to every workflow.
- Operator roles follow the Polaris Launch Operations Procedure: FLIGHT, CONTROL, DAQ, TELEMETRY, GNC, PROP.
- To comment, add a Notion comment on the row. To change a requirement, change its text and keep its ID.

---

## Orion (ground server)

Orion collects data from DAQ, RLCS, the umbilical, and the LTT radios, records it, and routes operator commands to the hardware.

### Vehicle and pad safety (the vehicle as stakeholder)

These requirements protect the rocket, the pad, and the people near them. They apply to every Orion workflow, including bench mode, replay, and scripted sends.

| ID | Level | Requirement | Acceptance check | Source |
| --- | --- | --- | --- | --- |
| ORN-SAFE-01 | MUST | As the vehicle, I need Orion to send an arming, actuator, or reset command only when an operator explicitly requests that command (or starts a script in bench mode), because an unintended arm fires black-powder charges and an unintended actuation can vent or ignite propellant. | Code review and test: no code path sends a command without an operator request. This includes startup, reconnect, replay, and retry. A replayed log produces zero transmitted frames unless transmit is explicitly enabled for that replay. | HUD 12:23–14:03; PDR (safety-critical paths) |
| ORN-SAFE-02 | MUST | As the vehicle, I need a command that Orion cannot deliver within its delivery window to be dropped and reported as failed, never sent late, because a command delivered minutes after a link recovers can act on a rocket whose state has changed. | Test: block the link and send a command. Restore the link after the window (proposed 5 s). The command is never transmitted, and the operator sees a 'not delivered' outcome. The window allows for the LTT uplink time slot. | ARCH §9; FDR §9.4.2 (LTT time-division) |
| ORN-SAFE-03 | MUST | As the vehicle, I need an Orion crash or restart to cause no change to any valve, igniter, charging, or arming state, because RLCS and the avionics boards own the safe-state behaviour and Orion must not add a new way to change it. | Test on the cold-flow bench: kill and restart Orion while valves are actuated and altimeters are armed (simulated). No state changes occur. | FDR §13.1.2 |
| ORN-SAFE-04 | MUST | As the vehicle, I need each command to state its exact target (board type and instance, or ground device), and I need Orion to reject a command whose target is unknown or ambiguous, because the two remote arming boards and the two ground radios share message types. | Test: a command without a resolvable single target is rejected before transmission, with an error that names the problem. | FDR §9.2.6; DOCS live-telemetry |
| ORN-SAFE-05 | MUST | As the vehicle, I need Orion to tell the operator the difference between 'command sent' and 'state confirmed by telemetry', because a sent frame does not prove that the altimeter armed or the valve moved. | Test: for ALT_ARM_CMD, the outcome is 'sent', then 'confirmed' only after ALT_ARM_STATUS reports the new state. Timeout gives 'unconfirmed'. | ARCH §6; HUD 16:13 |
| ORN-SAFE-06 | MUST | As the vehicle, I need Orion in operations mode to refuse CAN commands for actuators that RLCS controls (injector valves, ignition), because a second path to ignition gets around the control key and the pad lockout. | Test: in operations mode, an ACTUATOR_CMD for ACTUATOR_OX_INJECTOR_VALVE, ACTUATOR_FUEL_INJECTOR_VALVE, or ACTUATOR_IGNITION is rejected by Orion, whatever the client sends. | LOP 64, 133 (control key); PRE 62 (lockout); parsley message_types |
| ORN-SAFE-07 | MUST | As the vehicle, I need Orion's traffic on the shared pad radio link never to degrade the RLCS link, because DAQ, RLCS, and umbilical CAN share that link, and an RLCS link drop safes the valves and can vent half the oxidizer supply. | Test: full-rate DAQ and CAN traffic over the pad link while RLCS link health is measured. No RLCS timeouts. | FDR §13.1.4–13.1.5; PM §2 (Aug 17) |
| ORN-SAFE-08 | MUST | As the vehicle, I need every station that shows a subsystem to see each command sent to that subsystem and which station sent it, because two stations can otherwise send conflicting arm and disarm commands without knowing. | Test: send a command from station A. Station B shows it, with sender and outcome, within 1 s (proposed). | ARCH §5 |

### Telemetry operator

TELEMETRY monitors rocket data over the umbilical and the live telemetry (LTT) radio and commands remote arming and charging.

| ID | Level | Requirement | Acceptance check | Source |
| --- | --- | --- | --- | --- |
| ORN-TEL-01 | MUST | As the telemetry operator, I need to receive rocket data from the umbilical path and from each ground LTT radio at the same time, and to see which path each value came from, because the umbilical disconnects at liftoff and LTT then becomes the only data source. | Test with a USB debug board and two mock ground radios: all three feed Orion together. Every value carries its source path. | HUD 17:17; PDR (Controls: make LTT state obvious); PRE 52–53 |
| ORN-TEL-02 | MUST | As the telemetry or GNC operator, I need the LTT path to work on the antenna laptop with no connection to EGSE or the pad network, because in a Beta abort I must disarm altimeters, enable charging, reset the canard board, and disable 5 V over LTT alone. | Test: unplug Ethernet. From a cold start, the antenna laptop displays remote arming and canard state and can send a disarm in under 2 minutes (proposed), using written steps. | Beta abort 3–10; PDR (system architecture) |
| ORN-TEL-03 | MUST | As the telemetry operator, I need to request the current state of a subsystem as one result (for example: for each remote arming board, mag switch, arm state, battery voltage, drogue and main line voltages, and when each was last updated), because I check rocket state, not a stream of CAN messages. | Test: one request returns the full latest state of each remote arming board, with a timestamp per field, from both live and replayed data. | HUD 15:53–16:30; FDR §9.2.6 |
| ORN-TEL-04 | MUST | As the telemetry operator, I need link quality for each ground radio (time since last packet, RSSI, LQI) and for the pad network, because I must tell a radio dropout from a Wi-Fi or Ethernet fault right away. | Test: stop one mock radio. Within 3 s its status shows 'no signal' while the other radio and the network show healthy. | PDR (Controls: obvious if Wi-Fi or telem link); DOCS live-telemetry (3 s no-signal) |
| ORN-TEL-05 | MUST | As the telemetry operator, I need the last GPS board fix (latitude, longitude, altitude, fix time) to stay available after GPS messages stop, because I record the rocket's final location for the recovery team. | Test: after GPS messages stop, the last fix and its age are still returned. (SHOULD: also after an Orion restart.) | LOP 131; FDR §9.2.4 |

### DAQ operator

DAQ runs the ground-side LabJack sensors (pressures, load cells, thermistors) and the test recording.

| ID | Level | Requirement | Acceptance check | Source |
| --- | --- | --- | --- | --- |
| ORN-DAQ-01 | MUST | As the DAQ operator, I need every LabJack channel recorded at its full acquisition rate with no downsampling or dropped samples, for at least 20 channels at 1 kHz, because post-test analysis of transients and thrust needs the raw data. | Test: 20 channels at 1 kHz for 60 minutes. The recorded sample count equals the LabJack scan count. Zero gaps. | PDR (feasibility; raw data never downsampled); SYS 25-SOFT-004 |
| ORN-DAQ-02 | MUST | As the DAQ operator, I need sample times derived from the ADC clock and kept separate from host receive time, because the ADC clock gives accurate time deltas and host time does not. | Test: recorded sample time deltas match the configured scan rate. Receive time is stored as a separate field. | SYS 25-SOFT-005; ARCH §8 (timing) |
| ORN-DAQ-03 | MUST | As the DAQ operator, I need live sensor values to reach Mission Control within 250 ms of acquisition and update at 40 Hz or more, because I call out pressures continuously during fill. | Test on the pad network: LabJack data leaves the pad at least every 250 ms. Acquisition-to-display latency ≤ 500 ms at the 95th percentile (proposed). Display update ≥ 40 Hz. | SYS 25-SOFT-002, 25-SOFT-003; LOP 33–35 |
| ORN-DAQ-04 | MUST | As the DAQ operator, I need to record and apply a zero offset per ground sensor without changing the raw recorded data, because the procedure confirms all zero points before fill and again after safing. | Test: set zeros. Displayed values are offset, the raw log is unchanged, and the offsets and the time they were set appear in the event log. (Rocket-side zeros for TELEMETRY and GNC: see open questions.) | LOP 5–7, 27, 148 |
| ORN-DAQ-05 | MUST | As the DAQ operator, I need recording to keep running on the pad computer when the Mission Control link drops, and I need the recording status (running, data written, free disk space) visible at Mission Control, because the launch commit criteria check that the logs are growing. | Test: drop the link for 5 minutes. No data is missing on the pad computer. Recording status and free space are shown when connected. | PRE 14; LOP 96; FDR §13.1.4 |
| ORN-DAQ-06 | MUST | As the DAQ operator, I need DAQ data kept from the moment acquisition starts, even if the 'begin logging' step is missed, and I need to mark test start and end, because a lost test costs a week of preparation. | Test: start acquisition without pressing 'begin logging'. Data is still retained. Markers appear in the log and export. | HUD 54:04 (prep cost); LOP 1, 155 |
| ORN-DAQ-07 | MUST | As a DAQ or propulsion engineer, I need to export any recorded session (DAQ and CAN) to CSV and JSON, because people analyse test data with their own scripts and spreadsheets. | Test: export a recorded session. Row count matches the recorded sample count. Timestamps and units are present. | SYS 25-SOFT-006 |
| ORN-DAQ-08 | MUST | As the DAQ operator, I need to view live ground sensor data on a laptop at the pad over the local Wi-Fi when the Mission Control link has failed, because the Beta abort sends a DAQ technician to the pad for sensor readings. | Test: with the pad-to-Mission-Control bridge down, a laptop on the pad Wi-Fi shows live DAQ values. | Beta abort 15 |

### Control (RLCS) operator

CONTROL operates valves, tank heating, and ignition through the RLCS clientside box with the physical control key. Orion does not replace RLCS; it records and shares RLCS state.

| ID | Level | Requirement | Acceptance check | Source |
| --- | --- | --- | --- | --- |
| ORN-RLCS-01 | MUST | As the control operator, I need commanded valve, tank-heating, and ignition states, primary and secondary ignition current, and RLCS and heater battery voltages available to every operator and recorded, because I confirm command states and call out ignition current during the count. | Test with the mock RLCS: each change appears on another operator's Launch App within 1 s (proposed) and in the recording. | LOP 20–24, 121–122; PRE 80–82; omnibus RLCS source |

### Controls (GNC) members

GNC runs the canard system: pad filter, motor calibration, external 5 V, and the controls cameras.

| ID | Level | Requirement | Acceptance check | Source |
| --- | --- | --- | --- | --- |
| ORN-GNC-01 | MUST | As a GNC operator, I need named canard operations (reset canard board, start motor calibration, pad filter on, external 5 V on or off, camera record on) that report their result from board telemetry, because the procedure repeats reset, calibrate, and pad filter until the navigator output is valid, including during aborts. | Test with a canard board or mock: each named operation sends the correct message. The outcome shows confirmed or unconfirmed based on the next status or CANARD NAV data. | LOP 55–58, 82–88; Alpha abort 11–12; Beta abort 9–10; CTRL 26-CTRL-017 |
| ORN-GNC-02 | MUST | As a GNC operator, I need canard navigator values (quaternion, angular rates, encoder angle) delivered without rounding, because the pass check is 'approximately but not exactly [1 0 0 0]' and 'rates exactly 0'. | Test: a quaternion of exactly 10000/0/0/0 scaled telemetry is distinguishable from 9999/1/0/0 at the API. | LOP 56, 82 |
| ORN-GNC-03 | MUST | As a controls or avionics engineer, I need each board's reported errors by board and error name, current and historical, with first and last seen times, because boards replace their status message with an error message for ground operators, and we abort if a failure appears. | Test: inject each error bit of one board. Each appears by name with first and last seen time, and stays in history after clearing. | FDR §9.1.2; CTRL 26-CTRL-018 (should); PDR (Controls: historical and current errors) |

### Payload

Payload powers its experiment over CAN on the pad and logs to SD card and, if possible, live telemetry.

| ID | Level | Requirement | Acceptance check | Source |
| --- | --- | --- | --- | --- |
| ORN-PAY-01 | SHOULD | As a payload member, I need to power the experiment on and off through a named operation and see the result, because the payload should be controllable on the pad without opening the rocket. | Test: the operation sends the correct actuator command and shows the resulting power state from status messages. | SYS 25-PAYL-010 (should) |
| ORN-PAY-02 | SHOULD | As a payload member, I need payload sensor data received over CAN or LTT to be recorded with the rest of the flight data, because we may not recover the SD card. | Test: payload sensor messages in a replayed flight log appear in the recording and export. | SYS 25-PAYL-006 |

### Electrical, avionics, and firmware engineers

These users build and test RocketCAN boards at the bench and run electrical checkouts before launch.

| ID | Level | Requirement | Acceptance check | Source |
| --- | --- | --- | --- | --- |
| ORN-AV-01 | MUST | As an avionics engineer, I need to connect a USB debug board to my laptop and see decoded messages from every board on the bus, with no EGSE, pad computer, or network, because I test boards at the bench. | Test: laptop plus USB debug board plus one RocketCAN board. Decoded status messages appear within 10 s of starting, offline. | HUD 21:00–21:44; ARCH §3 (test bench) |
| ORN-AV-02 | MUST | As an avionics engineer, I need every CAN frame received from any path recorded raw, before decoding, with its receive time and source path, and every frame Orion transmits recorded with the requesting station, because that is the only exact record of what the ground received and sent, and decoding bugs must not lose data. | Test: a frame that fails to decode is still in the raw log. A raw log replayed through the decoder reproduces the decoded log. Every transmitted frame appears with its station. | PDR (Skyler: parsley terminal shows exactly what LTT received); FDR §13.2.3; SYS 25-ELEC-002 (log all CAN messages sent) |
| ORN-AV-03 | MUST | As a firmware developer, I need to send any defined CAN message by choosing its type and filling named fields, and also a raw frame, in bench mode, because I test commands that have no named operation yet. | Test: send every message type defined in parsley with valid fields. Invalid field values are rejected before sending. | LAD (raw CAN sender); PDR (Skyler: CAN sending was the worst offender) |
| ORN-AV-04 | SHOULD | As an electrical engineer, I need to send a scripted, timed sequence of CAN messages, because I simulate a flight for hardware-in-the-loop tests. | Test: a script of 100 messages with given delays replays on a bench bus with timing error ≤ 10 ms per message (proposed). | PDR (Darien: program a series of CAN messages) |
| ORN-AV-05 | SHOULD | As an avionics engineer, I need logger board SD and flash dumps decoded into the same format as live data, because the onboard log is the full flight record and telemetry received only 65 altimeter points last flight. | Test: decode a logger dump in the documented 4 KiB 'LOG' page format. The output matches the known messages, and the end-of-page marker is handled. | PM §5; DOCS logger-data-format |
| ORN-AV-06 | SHOULD | As an electrical engineer, I need battery-related history across sessions (for example, powered hours and average current per board or battery), because I decide when batteries need replacement. | Test: query a board's powered hours and average current over a date range covering several recorded sessions. | PDR (Skyler: long-term historical data) |

### Software maintainers and on-site software engineer

At least one senior software member supports every test. Software failure during a test scrubs a week of preparation.

| ID | Level | Requirement | Acceptance check | Source |
| --- | --- | --- | --- | --- |
| ORN-SW-01 | MUST | As a software maintainer, I need a CAN message definition change to reach every app without hand-editing each one, and unknown or malformed messages to be reported as errors instead of crashing anything, because hard-coded mappings across apps broke last year. | Test: change one message definition. No Launch App module code changes. Feeding random bytes for 10 minutes causes no crash and produces decode-error counts. | HUD 38:11–39:09; FDR §13.2.3 |
| ORN-SW-02 | MUST | As an operator, I need a Launch App that does not match the server version to refuse to connect and say why, because a dashboard must never display misparsed data. | Test: a client built against an older major version is refused with a message naming both versions. | HUD 35:32; GH #51 |
| ORN-SW-03 | MUST | As the on-site software engineer, I need Orion to restart automatically after a crash, and clients to reconnect within 30 s of the server returning, because nobody should have to restart services by hand during a count. | Test: kill the Orion process. Service is back and all clients reconnected within 30 s. | SYS 25-SOFT-013 |
| ORN-SW-04 | MUST | As the on-site software engineer, I need to see the health of each Orion node (running, version, uptime, disk space, connected sources) from Mission Control, because 'towerside service healthy' is a pre-launch check. | Test: health of each node is visible in the Launch App and in one command-line check. | PRE 14–15 |
| ORN-SW-05 | MUST | As a team member who is not on software, I need to install and start Orion and the Launch App by following one plain-language guide that is easy to find, because tests must not depend on a specific software person being present. | Test: a non-software member follows the guide on a clean machine and is receiving data within 15 minutes (proposed), without help. | PDR (Darien: start-up instructions) |
| ORN-SW-06 | MUST | As the on-site software engineer, I need to deploy, update, and roll back Orion on the pad computer without internet, because launch sites have no internet and a bad update must be undone on site. | Test: offline, deploy version N+1, then roll back to N. Both complete with the documented procedure. | GH #51; HUD 51:11 (provisioning procedure) |
| ORN-SW-07 | MUST | As a software lead, I need Omnibus to stay fully usable until each migration stage is approved, and Orion to run beside it without disturbing it, because Orion features must be tested in real tests before we rely on them. | Test: in a cold-flow or static fire, Omnibus and Orion run together. Omnibus behaviour is unchanged. | PDR (staged migration); GH #51; SYS 25-SOFT-012 |
| ORN-SW-08 | MUST | As a software maintainer, I need simulated DAQ, CAN, LTT, and RLCS sources with injectable faults, because most development and all automated tests run without hardware. | Test: the full test suite runs in CI with no hardware attached. | GH #142, #155, #156, #159 |
| ORN-SW-09 | MUST | As a software lead, I need branch coverage of 85% or more on Orion, and 100% on command-encoding and command-routing paths, because these paths are safety critical. | CI reports coverage against both targets. | PDR (testing); SYS 25-SOFT-016 |
| ORN-SW-10 | MUST | As a software maintainer, I need Orion to handle a fully loaded 1 Mbps CAN bus (several thousand messages per second) over the USB debug path together with full-rate DAQ, without loss, because the bus may run at this rate. | Load test on the pad computer: 1 Mbps CAN plus 20 channels at 1 kHz for 60 minutes. Zero dropped messages. Memory growth after the first 10 minutes ≤ 10 MB/h (proposed). | PDR (feasibility) |
| ORN-SW-11 | MUST | As the on-site software engineer, I need the software logs of every Orion node and Launch App (errors, warnings, restarts, reconnects, decode errors, and dropped or late data) viewable from Mission Control in one place, filterable by time, device, component, and severity, without logging in to the pad computer, because I must diagnose a fault during a count when nobody can go to the pad. | Test: inject an error on the pad node and on another laptop. Both appear at Mission Control within 5 s (proposed) with device, component, severity, and time. Each device keeps its logs for the whole session, and they survive a restart. | Software lead request (2026-11-25); PRE 15; PDR (reliability and recovery) |

### Timing across devices

Data and commands are captured on several computers: the pad computer, the antenna laptop, and each operator laptop. These requirements let us put all of them on one timeline.

| ID | Level | Requirement | Acceptance check | Source |
| --- | --- | --- | --- | --- |
| ORN-TIME-01 | MUST | As any engineer reviewing a test, I need every device that captures data, events, or commands to timestamp them with 1 ms resolution or better on Windows, macOS, and Linux, because the default Windows clock updates in coarse steps (about 15.6 ms on many machines), and that blurs the order of events. | Test on each OS: record 10,000 events in a tight loop. Timestamps have 1 ms resolution or better and never go backwards on one device. | Software lead request (2026-11-25); LA-ALL-08 (most of the team uses Windows) |
| ORN-TIME-02 | MUST | As any engineer reviewing a test, I need data captured on different devices to line up within a few milliseconds when their clocks are NTP-synced, including LabJack sample times, LTT data received on the antenna laptop, and operator commands, because I compare, for example, a valve command, tank pressure, and rocket telemetry on one timeline. | Test: with NTP synced, send one event that two devices both observe. The recorded times differ by ≤ 2 ms (proposed). Each device records its clock-sync state and NTP offset at session start and every minute (proposed), so a reviewer knows whether the alignment can be trusted. | Software lead request (2026-11-25); ORN-DAQ-02; ARCH §8 (timing) |

### Anyone reviewing a test (event history)

| ID | Level | Requirement | Acceptance check | Source |
| --- | --- | --- | --- | --- |
| ORN-LOG-01 | MUST | As any operator or reviewer, I need a time-ordered record of state changes, errors, operator commands (with station and outcome), zero-offset changes, and connection changes, stored on the server, because we reconstruct what happened during tests and aborts. | Test: after a scripted session, the event log contains every injected event with correct order and source. It survives a client crash. | HUD 26:13–27:39; LOP (audio recording used today) |
| ORN-LOG-02 | SHOULD | As any operator or reviewer, I need to replay a recorded session through the same API as live data, without transmitting anything, because we review tests and train new operators with real data. | Test: replay a recorded test. The Launch App shows it as replay, and no frame is sent to any device. | HUD 27:09; GH #138, #141 |

## Launch App (operator dashboard)

Launch App replaces Omnibus Dashboard, and the avionics testing app. It shows rocket and ground state and sends operator commands through Orion.

### All operators

Operators include FLIGHT, DAQ, TELEMETRY, GNC, CONTROL, and PROP. Roles change between tests, so the app is organised by rocket subsystem, not by role.

| ID | Level | Requirement | Acceptance check | Source |
| --- | --- | --- | --- | --- |
| LA-ALL-01 | MUST | As an operator, I need modules grouped by rocket and ground subsystem (for example: remote arming, canards, power and charging, GPS, fill plumbing, RLCS), which I can place on a grid and save as my layout, because each operator watches different subsystems and roles move between people. | Test: arrange modules on the grid and save. The layout survives an app restart. (SHOULD: several named layouts per laptop.) | HUD 24:42–25:24; PDR (Controls: blocks and snapping); LAD |
| LA-ALL-02 | MUST | As an operator, I need layouts locked during operations, with editing only in a separate edit mode, because a misclick during a count must not move or remove a module. | Test: in view mode, drag and resize do nothing. Editing never interrupts incoming data. | LAD (editing vs production) |
| LA-ALL-03 | MUST | As an operator, I need every value to show when it is stale, invalid, or disconnected, distinct from live values, because acting on an old reading is worse than having none. | Test: stop a source. Each affected value is visibly marked stale within 1 s after its staleness limit (proposed default 2 s). Live values stay unmarked. | LAD (reliability); ARCH §8 |
| LA-ALL-04 | MUST | As an operator, I need to see at a glance which link has failed: Launch App to local Orion, Mission Control to pad, or each LTT radio, because each fault needs a different response. | Test: break each link in turn. The status bar names the failed link within 3 s (proposed). 'DAQ receiving' and 'RLCS receiving' show as separate states. | PDR (Controls); Alpha abort 3–4; Beta abort |
| LA-ALL-05 | MUST | As an operator, I need sensitive operations to need a deliberate action, such as hold-to-confirm, that differs from ordinary buttons and shows the target, because these actions are hard to undo. Sensitive operations include arm and disarm, resets (a remote arming board powers up armed), power rail changes, and SD or flash erase (an erase destroys the onboard flight record). | Usability test: no sensitive operation fires from a single click or key press. The confirmation names the target board and action. | HUD 13:12, 23:56; FDR §9.2.6 (fails armed); DOCS packet-format (*_SD_CLEAR, *_FLASH_ERASE) |
| LA-ALL-06 | MUST | As an operator, I need a scrollable event log of state changes, errors, and commands sent, with time, filterable by subsystem, because I check what happened without a terminal. | Test: events from ORN-LOG-01 appear in order. Filtering by subsystem works. Each event expands to show details. | HUD 26:13–27:09; PDR (Controls: dynamic textbox) |
| LA-ALL-07 | MUST | As an operator, I need the app to stay responsive for a full pad hold of at least 6 hours at full data rate, because the rocket can hold on the pad for 6 hours. | Soak test: 6 hours at maximum data rate. Input response stays under 100 ms. No memory growth after the first hour (proposed). | Vehicle hold time: SYS 25-PAYL-005, CTRL 26-CTRL-016; HUD 16:31 |
| LA-ALL-08 | MUST | As an operator, I need the Launch App to run on Windows, macOS, and Linux, because operators use their own laptops, and most of the team uses Windows. | Test: the release checklist runs on all three. Windows gets the full checklist. | PDR (launch app); SYS 25-SOFT-011 |
| LA-ALL-09 | MUST | As an operator, I need values shown with units and, where it matters, the data path (umbilical or LTT), because the same number from different paths can differ in age. | Review: every numeric module shows units. Rocket data modules show the source path. | PDR (Controls: obvious that readouts show LTT state) |

### Flight director

FLIGHT runs the count and the Go/No-Go poll.

| ID | Level | Requirement | Acceptance check | Source |
| --- | --- | --- | --- | --- |
| LA-FD-01 | MUST | As the flight director, I need a launch commit view that shows each commit criterion as pass or fail from live data (pressures in range, altimeters armed, remote arming voltages ≥ 8.5 V, at least one LTT receiving, Stratologger altitude received, logs growing, wind gusts under 30 km/h from the anemometer), because I check these items aloud before asking the RSO for permission to launch. | Test with replayed data: each criterion changes state when its input crosses the threshold. Thresholds come from one reviewed configuration that matches the procedure. | LOP 93–106; PRE 58 (anemometer) |
| LA-FD-02 | MUST | As the flight director or an integration engineer, I need a system health summary showing which boards report errors, which have gone silent, when each was last heard from, and whether recently commanded boards responded, because I decide on aborts quickly, and during integration the payload stopped other boards from receiving commands. | Test: silence one board, inject an error on another, and send a command with no status response. All three appear in the summary within 3 s (proposed). | HUD 25:29–26:13; PM §2 (Aug 16) |
| LA-FD-03 | SHOULD | As the telemetry or control operator, I need each telemetered battery voltage shown against its procedure threshold, because the pre-launch checkout verifies them all. | Test: a voltage below its threshold (for example, a 9 V battery under 8.5 V) is flagged. Thresholds come from the same reviewed configuration as LA-FD-01. | PRE 79–86 |

### DAQ operator and chief propulsion engineer

| ID | Level | Requirement | Acceptance check | Source |
| --- | --- | --- | --- | --- |
| LA-DAQ-01 | MUST | As the DAQ operator, I need plots and large numeric readouts of the pressure and load-cell channels, with a selectable time window and trend (rate of change), because I call out pressures in fixed steps and watch for steady or rising values. | Test: a plot window is selectable from 10 s to 10 min (proposed). Rate of change is shown in units per second. | LOP 33–35, 70, 77; PDR (Controls: slopes and graphs) |
| LA-DAQ-02 | MUST | As the chief propulsion engineer, I need the fuel-to-oxidizer tank pressure difference shown live and highlighted when it exceeds 50 psi, because that is an abort criterion. | Test: replayed data with a 55 psi difference triggers the highlight. | LOP 89 |
| LA-DAQ-03 | MUST | As the DAQ operator, I need a zero check view that shows each sensor's reading against its recorded zero point, because the procedure confirms zeros three times. | Test: a sensor off its zero by more than its tolerance is flagged. | LOP 27, 148, 154 |

### Telemetry operator

| ID | Level | Requirement | Acceptance check | Source |
| --- | --- | --- | --- | --- |
| LA-TEL-01 | MUST | As the telemetry operator, I need a remote arming module for each altimeter (Raven and Stratologger) that shows mag switch state, arm state, battery voltage, and drogue and main line voltages, flags values under 8.5 V, and lets me arm or disarm each altimeter with the sensitive-operation pattern from LA-ALL-05, because I arm each altimeter separately and confirm the voltages before launch. | Test with a remote arming board or mock: arm and disarm each altimeter separately. The state comes from ALT_ARM_STATUS, not from the button. | LOP 46–49, 101–103; FDR §9.2.6; HUD 13:12 |
| LA-TEL-02 | MUST | As the telemetry operator, I need a 'disarm all altimeters' action and a per-board disarm reachable in two actions or fewer from any layout, because disarming is an early step in the Alpha, Beta, and Gamma Mission Control aborts. | Test: from any saved layout, disarm-all and each per-board disarm are sent within two actions plus the confirm. | Alpha abort 10; Beta abort 8; Gamma-MC 2–3 |
| LA-TEL-03 | MUST | As the telemetry operator, I need altitude, apogee, and drogue and main deployment events shown in large text, because I give continuous callouts during flight. | Test with a replayed flight: altitude updates on each message. Apogee and deployments appear as events. | LOP 125 |
| LA-TEL-04 | MUST | As the telemetry operator, I need GPS lock status and the last position, with a copy button, because I confirm lock before launch and hand the final position to recovery. | Test: lock state and last fix with age are shown. Copy puts the coordinates on the clipboard. | PRE 39–41; LOP 131 |
| LA-TEL-05 | MUST | As the telemetry or control operator, I need rocket charging and power rail state and controls, because charging is disabled just before launch and enabled during aborts. | Test: charging on and off commands confirm through rocket power board status. (Which station owns charging: see open questions.) | LOP 109; Alpha abort 9; Beta abort 7; Gamma-MC 5 |
| LA-TEL-06 | SHOULD | As the telemetry operator, I need a raw message view of exactly what each ground radio received, because I use it to tell a decoding problem from a radio problem. | Test: the raw view lists received frames per radio, in order, with receive time. | PDR (Skyler: parsley source terminal) |

### GNC operator

| ID | Level | Requirement | Acceptance check | Source |
| --- | --- | --- | --- | --- |
| LA-GNC-01 | MUST | As the GNC operator, I need a canard module with navigator quaternion and angular rates at full precision, encoder angle, pad filter state, and a clear 'no CANARD NAV received' indicator, because the procedure checks for absent messages and exact values. | Test: stop CANARD NAV messages. The module shows 'not received' within 2 s (proposed). Exact [10000 0 0 0] is visibly different from near values. | LOP 54–58, 82 |
| LA-GNC-02 | MUST | As the GNC operator, I need one-step controls for canard reset, motor calibration, pad filter on, external 5 V, and camera recording, each showing its confirmed result, because during aborts I must reset the canard board and cut 5 V quickly and without a CAN sender. | Test: each control sends the operation from ORN-GNC-01 and shows confirmed or unconfirmed. | LOP 55, 84–88; Alpha 11–12; HUD 14:27–15:16 |
| LA-GNC-03 | MUST | As the GNC operator, I need camera recording status for each camera (side-looking, down-looking, recovery), because I confirm all three before launch. | Test: each camera's recording state is shown from board status. | LOP 85–88 |

### Payload

| ID | Level | Requirement | Acceptance check | Source |
| --- | --- | --- | --- | --- |
| LA-PAY-01 | SHOULD | As a payload member, I need a payload module showing power state and live payload sensor values, with a power on/off control, because I check the payload on the pad from Mission Control. | Test with payload status messages: each field updates, and the power control confirms its result. | SYS 25-PAYL-006, 25-PAYL-010 (both should) |

### Electrical, avionics, and firmware engineers (bench mode)

Bench mode replaces the avionics testing app and the CAN-debug use of Omnibus dashboard.

| ID | Level | Requirement | Acceptance check | Source |
| --- | --- | --- | --- | --- |
| LA-AV-01 | MUST | As an avionics engineer, I need a live list of all decoded messages from all boards, filterable by board and message type, with a raw view, because I debug daisy-chained boards at the bench. | Test: filter to one board and one message type. Raw bytes are shown beside the decoded fields. | HUD 21:25–21:44; LAD (multi-functional) |
| LA-AV-02 | MUST | As a firmware developer, I need a CAN sender that builds messages from the parsley definitions with named, validated fields, plus a raw sender, because I test commands that have no named operation yet. | Test: invalid values cannot be sent. (SHOULD: saved favourite messages.) | LAD (CAN sender); PDR (Skyler) |
| LA-AV-03 | MUST | As an avionics engineer, I need the app to always show whether it is in bench mode or operations mode and which bus or rocket it is connected to, because a command meant for a bench board must never reach the rocket on the pad. | Test: the mode and target are visible on every screen. The raw and scripted senders are unavailable in operations mode. | ARCH §3 (explicit mode and target) |

### Software maintainers

| ID | Level | Requirement | Acceptance check | Source |
| --- | --- | --- | --- | --- |
| LA-SW-01 | MUST | As a software maintainer, I need every display module testable with fixture data and no Orion, because representative unit tests must not need a backend. | CI runs module tests from shared fixtures. Each module has fixtures for live, stale, invalid, and disconnected data. | HUD 32:46–34:28; LAD (development and testing) |
| LA-SW-02 | MUST | As a software lead, I need the Launch App to work against Omnibus until each Orion stage is approved, without keeping two copies of each module, because Orion is migrated in stages (see ORN-SW-07). | Test: the same module tests pass with the Omnibus adapter and with the Orion adapter. | HUD 28:07–31:03; PDR (staged migration) |
| LA-SW-03 | MUST | As the on-site software engineer, I need the app version and Orion version shown in the app, and local logs of app errors, because I must find the cause of a fault during or after a test. | Test: the version is visible in the app. A forced module error is written to the local log with time and module. | PDR (application lifecycle) |
| LA-SW-04 | MUST | As a software maintainer, I need a crash in one module to leave the other modules running, because one bad value must not blank the whole dashboard. | Test: a module that throws shows an error box. Other modules keep updating. | LAD (minimize the failure); HUD 39:00 |

## Out of scope

- User-defined actions and result transforms (custom scripts in the dashboard). Operations are named and defined with the subsystem owners instead (HUD 22:43).
- Data Studio (post-test analysis app). Separate project; this page covers only export (ORN-DAQ-07) and replay (ORN-LOG-02).
- User accounts and per-operator permissions. Bench versus operations mode (LA-AV-03) covers the immediate risk.
- Cloud storage or remote viewing outside the team network.

## Open questions

- Subsystem data requests: the form asking each subsystem for the data, history length, and format they need is still outstanding (HUD action item; PDR 'Request to the subsystems'). Payload and electrical needs here come from requirement sheets and procedures, not from the form. Update the module requirements when responses arrive.
- Numbers marked 'proposed' need agreement from the owning subsystem. These include the 5 s command delivery window, 2 s staleness default, the 1 to 3 s display and alert times, 500 ms DAQ latency, 2 min Beta abort start-up, 15 min first-time setup, 10 ms script timing, memory growth limits, the plot window range, the 5 s log visibility time, the 2 ms cross-device alignment, and the clock-sync recording interval.
- Payload logging enable and SD clear over CAN: add these only if payload asks for them in the subsystem form. The payload SD card is formatted before insertion today (PRE 43).
- Rocket-side zero points (LOP 6–7, TELEMETRY and GNC): are these set onboard, or must the ground apply offsets as in ORN-DAQ-04?
    - These are set by ground side too
- Which station owns rocket charging: CONTROL (LOP 109, Alpha 9) or TELEMETRY (Beta 7, Gamma-MC 5)?
    - CONTROL is RLCS
    - TELEMETRY is the Telemetry operator, who has a ltt antenna
- Delivery platform: PDR suggested dropping Electron. LA-ALL-08 states only the need to run on Windows, macOS, and Linux.
- **Third-party altimeters with their own apps (Darien, PDR): decide whether their data must be imported.**
- Who may send commands when several operators are connected: who has control of each subsystem, and how conflicting requests are resolved (ARCH §5). ORN-SAFE-08 covers only visibility.
    - There should some kind of lock (?) that prevents two people from commanding the same avionic?
    - Like an AcquireCommandPermission API + corresponding screen that lets you let all Orion servers know if you can command a given setup.

## Source key

- **PDR**: Orion PDR Minutes (Notion)
- **HUD**: Launch App huddle, 2026-09-30 (transcript timestamps)
- **PRE**: Polaris Launch Operations Procedure, 'Prior to Launch Operations Start' checklist (step numbers)
- **LOP**: Polaris Launch Operations Procedure, main procedure (step numbers)
- **Alpha / Beta / Gamma-MC**: Polaris abort procedures (step numbers)
- **PM**: 2026 LC Post-Mortem Report
- **FDR**: 2026 LC Final Design Report
- **SYS**: 2026 Rocket Requirements – System Requirements
- **CTRL**: 2026 Controls Requirements – Full System
- **LAD**: Launch App Design (Notion)
- **ARCH**: Orion Architecture and Interface Design Exploration (Notion)
- **GH**: 2026-2027-software-issues on GitHub
- **DOCS**: docs.waterloorocketry.com

---

## C.1 Answers and later decisions on the open questions

> [!NOTE]
> The copy above keeps the requirements draft's open questions as written, including the short answers its author added under some of them. This section records what the team decided afterwards and how this specification applies each answer.

| Open question in the draft | Answer or decision | Status | Where in this specification |
| --- | --- | --- | --- |
| Subsystem data requests (the form to each subsystem) | Still outstanding. Module requirements are updated when the responses arrive. | Open (outside this specification) | — |
| Numbers marked "proposed" | Adopted as given until the owning subsystem agrees others. | Decided | [ADR-046](10-decisions.md#adr-046-numbers-proposed-by-the-requirements-draft-are-adopted) |
| Payload logging enable and SD clear over CAN | Added only if payload asks in the subsystem form. If added, they are named operations, and SD clear is a sensitive operation (LA-ALL-05). | Deferred (waiting on payload) | [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file) |
| Rocket-side zero points (LOP 6–7) | **Set on the ground side too** (the author's answer). Zero offsets are per channel, for any channel, rocket channels included: shared server state, applied for display and recorded, with raw data never changed. | Decided | [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets), [§5.14](05-wire-contract.md#514-events) |
| Which station owns rocket charging | The author's answer names the roles: **CONTROL** is the RLCS operator, and **TELEMETRY** is the telemetry operator, who has an LTT antenna. Orion doesn't assign subsystems to stations: any permitted station may command, through the route it picks (`via`), and every station sees each command and its sender. Charging is a named operation. | Decided for Orion (no ownership enforced); procedure ownership is the operations team's | [§3.7](03-design-doc.md#37-commands-and-arming), [ADR-021](10-decisions.md#adr-021-ltt-is-two-way-command-routes-the-operator-picks), [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file), [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets) |
| Delivery platform (PDR suggested dropping Electron) | The Launch App is a thin Electron app with a bundled Go backend, on Windows, macOS and Linux. | Decided | [ADR-007](10-decisions.md#adr-007-launch-app-a-dumb-electron-app-with-a-bundled-go-backend), [ADR-029](10-decisions.md#adr-029-apps) |
| Third-party altimeters with their own apps | Not in v1. | Deferred | [§12.3](12-open-questions.md#123-deferred) |
| Who may command when several operators are connected; locks | The author suggested a lock, such as an `AcquireCommandPermission` call and a screen that tells every server who may command a given setup. **The team decided on no control locks in v1** (meeting, 26 November 2026): the event journal shows every command and sender to every station, and critical operations need the operator's arm. Revisit after v1 if operators ask; a lock call would be a new, additive RPC. | Decided (no locks in v1); the lock idea is Deferred | [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets), [§12.3](12-open-questions.md#123-deferred) |

**Correction to a source citation:** ORN-LOG-02 cites GH #138 and #141 as its source. Replay through the same API as live data is GH #72 (the Orion Replay Service); #141 is the task for the CAN-only `file:` link (replaying a `.canlog`). The requirement text is unchanged. See [§8.4](08-sources.md#84-replay-orion-replay) and [ADR-019](10-decisions.md#adr-019-recording-and-replay).
