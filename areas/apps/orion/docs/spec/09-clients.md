# 9. Sinks and clients

> [!WARNING]
> **Draft.** This chapter is part of the draft Orion v1 specification. It has not been reviewed or approved, and anything in it may change.

Status: **Draft**

A **sink** takes data from the server and records or displays it. This chapter covers each sink, and shows (as *Examples*) how a client uses the API.

## 9.1 Every client

1. Call `Hello` first, on every connection [ADR-009].
2. Reconnect with the server-reconnect backoff (0.5, 1, 2, 4, then every 5 s; §7.9), the same policy sources use. After a reconnect, call `Hello` again. If `boot_id` changed, drop stored statuses and take new snapshots.
3. Never compare wall clocks across machines. Use `age_ms` and `ChannelState` from the server [ADR-014].
4. **Not live when the server is gone:** when the connection to a server is down, or its `WatchComponentStatus` stream has had no heartbeat for 3 s ([§5.18](05-wire-contract.md#518-fixed-values)), an app MUST show every value from that server as not live, whatever state the server last sent. This is the one freshness judgement an app makes itself (rule 3); otherwise a frozen pressure would stay marked `LIVE`.
5. **Typed reasons:** an app MUST tell outcomes, refusals and states apart by their typed reasons (`CommandReason`, `SessionReason`, `StatusReason`, `GapReason`), never by parsing `detail` text, which is only for people. A refused call carries its reason as an error detail: `CommandRefusal` for commands, raw sends and arming, `SessionRefusal` for `Hello`, `Register` and streams (§5.13).
6. **Status streams start with the full state:** the first message has `reset = true`, and a message with `burst_end = true` follows the full-state burst. An app MUST NOT treat a component or channel as missing until it has seen `burst_end` (§5.7.3).

**How it works:** Clients use the generated ConnectRPC clients over HTTP/2 (needed for streams). The very first call is `Hello`. A version mismatch means stop and show both versions.

```go
// Go client set-up, using connect-go clients generated from areas/apis/orion.
var p http.Protocols
p.SetUnencryptedHTTP2(true) // h2c (HTTP/2 without TLS), needed for streams
hc := &http.Client{Transport: &http.Transport{Protocols: &p}}
base := "http://egse.local:7400"
session := orionv1connect.NewSessionServiceClient(hc, base)
hello, err := session.Hello(ctx, connect.NewRequest(&orionv1.HelloRequest{
    ApiVersion: 1, Build: build, Role: orionv1.Role_ROLE_APP, InstanceId: inst, Name: "launch-app@mc-laptop-2",
}))
if err != nil { // FAILED_PRECONDITION with a SessionRefusal, reason VERSION_MISMATCH: show "Orion API v<ours> vs server v<theirs>" and stop
    return err
}
bootID := hello.Msg.BootId
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-009](10-decisions.md#adr-009-one-versioned-contract-hello-first), [ADR-014](10-decisions.md#adr-014-time-fields-and-clocks), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime)
- **Requirements:** [ORN-SW-02](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-SW-03](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [LA-SW-03](appendix-c-requirements.md#software-maintainers)
- **Related sections:** [§5.2](05-wire-contract.md#52-connecting), [§5.13](05-wire-contract.md#513-errors)
- **Tracker issues:** [#70](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/70) App Integration
- **Code (universe):** [`areas/apps/orion/cmd/connectrpc-example/main.go`](/areas/apps/orion/cmd/connectrpc-example/main.go), [`areas/apps/orion/internal/backoff/doc.go`](/areas/apps/orion/internal/backoff/doc.go) (doc.go placeholder)
<!-- refs:end -->

## 9.2 Reading telemetry

**Rules:**

1. **Invalid values:** an app MUST mark a value covered by a problem as invalid, and MUST NOT plot or show it as a normal reading. It SHOULD show the value's number and voltage reading where they're present (a skipped scan has neither), so operators see that a value is bad and what it read, not a hole (§8.2 rule 4) [ADR-012].
2. **What to subscribe to:** set `all = true` to subscribe to every channel. An empty key list without `all` is refused (`INVALID_ARGUMENT`). Unknown keys are accepted, and the replies list them in `pending_keys` until their channels appear (for example after a server restart, before sources re-register); an app SHOULD show those as "waiting for data", and MUST NOT drop them.
3. **Gaps:** an app MUST mark every `Gap` on its plots. A gap with no `count` means the amount is unknown, and MUST be shown that way, never as 0. A `STREAM_RESTART` gap means the LabJack stream restarted or was reopened.
4. **History is marked like live data:** `GetHistory` returns the same problems, quality and gap ranges as live telemetry. An app refilling a plot from history MUST mark them exactly as it marks live data (rules 1 and 3).
5. **Restored values:** a latest value the server restored after its own restart has `age_approximate = true`, because its age comes from the wall clock. An app SHOULD show that age as approximate.

**How it works:**

1. Watch channel status first, so no change slips through.
2. Take a snapshot.
3. Subscribe from the snapshot's revision. Check `stream_seq` for skips, and mark gaps on the plot (with "amount unknown" when a gap has no count). Show keys in `pending_keys` as waiting for data.
4. A batch marked `backfill` reached the server late (a source re-sent it after an outage): slot it in by sample time instead of appending (§5.16).
5. After a dropped connection, resume from the last revision you have. The server keeps 30 s; if it says the revision is too old, take a new snapshot and refill plots from `GetHistory`.

```go
tel := orionv1connect.NewTelemetryServiceClient(hc, base)
keys := []string{"daq-main/labjack-t7/opt-301-ox-tank", "can-injector/ox-injector-valve/state"}

// 1. Watch status first, so no change is missed between the snapshot and the subscription.
status, _ := tel.WatchChannelStatus(ctx, connect.NewRequest(&orionv1.WatchChannelStatusRequest{Keys: keys}))
go consumeStatus(status) // keep the higher status_version per key; nothing is missing until burst_end

// 2. Snapshot, then subscribe from its revision.
snap, _ := tel.GetSnapshot(ctx, connect.NewRequest(&orionv1.GetSnapshotRequest{Keys: keys}))
show(snap.Msg.Entries)
sub, _ := tel.SubscribeTelemetry(ctx, connect.NewRequest(&orionv1.SubscribeTelemetryRequest{
    Keys: keys, FromRevision: proto.Uint64(snap.Msg.Revision), BootId: bootID, // present: everything after the snapshot's revision
}))
var last uint64
for sub.Receive() {
    m := sub.Msg()
    if last != 0 && m.StreamSeq != last+1 {
        markGap(keys) // this stream lost something
    }
    last = m.StreamSeq
    switch it := m.Item.(type) {
    case *orionv1.SubscribeTelemetryResponse_Batch:
        if it.Batch.Backfill { // late data: re-sent by a source after an outage (§5.16)
            orion.EachSample(it.Batch, func(key string, t float64, v orion.Sample, invalid bool) { plotInsert(key, t, v, invalid) }) // by sample time; invalid: marked bad, never drawn as a reading (rule 1)
        } else {
            orion.EachSample(it.Batch, func(key string, t float64, v orion.Sample, invalid bool) { plot(key, t, v, invalid) })
        }
    case *orionv1.SubscribeTelemetryResponse_Gap:
        markGap(keysOf(it.Gap.ComponentId), it.Gap.Count, it.Gap.Reason) // Count nil = amount unknown, never 0
    }
    showWaiting(m.PendingKeys)  // keys whose channels haven't appeared yet
    lastRevision = m.Revision // the resume point after a dropped connection (every message carries it)
}
// The connection dropped: subscribe again with FromRevision: proto.Uint64(lastRevision) (the server keeps 30 s).
// Leaving FromRevision unset means "from now"; there's no 0 convention.
// FAILED_PRECONDITION → older than that: take a new snapshot, refill plots from GetHistory, subscribe again.
```

`orion.EachSample` is the shared helper. It walks each series and yields `(key, time, value)`, taking each series' times from its `own_sample_times` when present, otherwise from the batch's shared `sample_times_unix`, and marking values covered by problems as invalid.

*Example (illustrative): the shared sample helper, in Go and TypeScript.*

**How it works:** The same helper in both languages: it finds each sample's time (own or shared) and whether a problem covers it, and calls you once per sample.

```go
// EachSample walks a batch and yields (key, time, value, invalid) for every sample.
func EachSample(b *orionv1.TelemetryBatch, fn func(key string, t float64, v Sample, invalid bool)) {
    for _, s := range b.Series {
        times := b.SampleTimesUnix // the batch's shared times (DAQ)
        if s.OwnSampleTimes != nil {
            times = s.OwnSampleTimes.TimesUnix // this series' own times (CAN); absent = the shared ones
        }
        bad := covered(s.Problems) // index → true
        key := b.ComponentId + "/" + s.DeviceId + "/" + s.ChannelId
        for i := range times {
            fn(key, times[i], valueAt(s, i), bad[i])
        }
    }
}

// Display value: raw minus the shared zero offset (raw data never changes).
func Display(raw float64, key string, zeros map[string]float64) float64 { return raw - zeros[key] }
```

```ts
// The same helper for DAQms (generated TS types from the .proto).
export function eachSample(b: TelemetryBatch, fn: (key: string, t: number, v: unknown, invalid: boolean) => void) {
  for (const s of b.series) {
    const times = s.ownSampleTimes ? s.ownSampleTimes.timesUnix : b.sampleTimesUnix; // own times if present, else the batch's shared times
    const bad = covered(s.problems);
    const key = `${b.componentId}/${s.deviceId}/${s.channelId}`;
    times.forEach((t, i) => fn(key, t, valueAt(s, i), bad.has(i)));
  }
}
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-010](10-decisions.md#adr-010-typed-columns), [ADR-012](10-decisions.md#adr-012-per-value-problems-enums-start-at-zero), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets), [ADR-039](10-decisions.md#adr-039-recent-history-and-persisted-latest-values), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs)
- **Requirements:** [ORN-DAQ-03](appendix-c-requirements.md#daq-operator), [ORN-DAQ-04](appendix-c-requirements.md#daq-operator), [LA-ALL-03](appendix-c-requirements.md#all-operators), [LA-DAQ-01](appendix-c-requirements.md#daq-operator-and-chief-propulsion-engineer)
- **Related sections:** [§3.5](03-design-doc.md#35-telemetry), [§5.5.2](05-wire-contract.md#552-channelseries), [§5.8](05-wire-contract.md#58-telemetry)
- **Tracker issues:** [#70](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/70) App Integration; [#103](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/103) Launch App canonical data schema; [#31](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/31) Line Plot Widget
<!-- refs:end -->

## 9.2a The CAN log view and the log view

**Rules** [ADR-018, ADR-048]:

1. **Open** the CAN log view with `SubscribeRawCan`, naming its components in `component_ids` (or setting `all_components = true`; an empty list without it is refused), and with `from_position` unset, which means "from now": a fresh view starts empty. (`from_position = 0` would mean "from the oldest frame still kept", the last 30 s.)
2. **Keep** the last `position` and the `boot_id`, and pass both when re-subscribing after a drop (`from_position` set: everything after it that's still kept). The server re-sends what it still holds (30 s), then continues live.
3. **Insert** frames marked `backfill` by instance, then `frame_seq`, within a component (every frame carries its source's `instance_id`, and `frame_seq` starts again in a new instance; TX frames sharing a value by `received_unix`), and by `received_unix` across components, instead of appending them. They're frames the source re-sent after its own outage.
4. **On a `gap`** (`OUTAGE`, `LOST_AT_SOURCE` or `LOST_IN_TRANSIT`): mark the hole in the view with its frame count and reason, or "amount unknown" when it has no count. The frames are still in the source's `.canlog`.
5. **Beyond the window** (`FAILED_PRECONDITION`: older than 30 s, or a new `boot_id`): restart from now (`from_position` unset) and mark the hole in the view.
6. **The log view** (`WatchLogs`) resumes the same way with `after_seq`, with no window limit: stored logs are kept for the operations session. Unset means live from now; `after_seq = 0` means every stored log record.
7. **The CAN sender** (test mode only) offers the messages from `ListRawCanMessages`. Before it sends a message marked `protected`, it MUST require a deliberate action (hold-to-confirm, naming the message and the target component), as for sensitive operations (LA-ALL-05). The server doesn't refuse protected messages in test mode [ADR-042].

*Example (illustrative): a resumable CAN log view*

**How it works:** The view remembers where it was. After a drop it asks for everything after that point; if the server no longer has it, the view says so instead of silently skipping.

```go
var pos *uint64 // nil: from now
boot := hello.Msg.BootId
for {
    st, err := tel.SubscribeRawCan(ctx, connect.NewRequest(&orionv1.SubscribeRawCanRequest{
        ComponentIds: []string{"can-ltt-1"}, FromPosition: pos, BootId: boot})) // set: everything after pos still kept
    if err != nil { backoff.Wait(); continue }
    for st.Receive() {
        m := st.Msg()
        for _, f := range m.Frames {
            if m.Backfill { view.InsertInOrder(f) } else { view.Append(f) }  // re-sent frames slot in by (instance_id, frame_seq) (ties by received_unix)
        }
        if g := m.Gap; g != nil { view.MarkGap(g.ComponentId, g.Count, g.Reason) }  // e.g. "412 frames lost: OUTAGE"; Count nil = "amount unknown"
        pos = proto.Uint64(m.Position)
    }
    if connect.CodeOf(st.Err()) == connect.CodeFailedPrecondition {      // older than 30 s, or a new server boot
        view.MarkHole(time.Now()); pos, boot = nil, newBootID()          // start again from now
    }
    backoff.Wait()
}
```

*Example (illustrative): the CAN sender and a protected message*

**How it works:** The sender builds its form from `ListRawCanMessages`. A protected message (a command, a config set, a telemetry state switch) is allowed in test mode, but the operator has to hold a button that names the message and the target before it goes.

```go
specs, _ := cmd.ListRawCanMessages(ctx, connect.NewRequest(&orionv1.ListRawCanMessagesRequest{TargetComponent: "can-desk"}))
spec, send := form.Pick(specs.Msg.Messages) // the operator picks a message and fills its fields and prio
if spec.Protected && !holdToConfirm(fmt.Sprintf("Send %s to can-desk", spec.MsgType)) {
    return // no deliberate action: nothing is sent (LA-ALL-05)
}
_, err := cmd.SendRawCan(ctx, connect.NewRequest(&orionv1.SendRawCanRequest{
    RequestId: me + "-" + randHex(4), OperatorId: me, TargetComponent: "can-desk", Reason: "bench check",
    TtlMs: proto.Uint32(2000), // optional: unset = 5000; 0 or above 5000 is refused (TTL_OUT_OF_RANGE)
    Send:  send,
})) // in ops: FAILED_PRECONDITION with a CommandRefusal, reason RAW_SEND_IN_OPS, protected or not
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-038](10-decisions.md#adr-038-transmitted-frames-are-logged), [ADR-040](10-decisions.md#adr-040-diagnostic-logs-shipped-to-the-server), [ADR-042](10-decisions.md#adr-042-raw-and-scripted-sends-are-test-only), [ADR-044](10-decisions.md#adr-044-the-omnibus-adapter), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs)
- **Requirements:** [LA-ALL-05](appendix-c-requirements.md#all-operators), [ORN-SW-11](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [LA-TEL-06](appendix-c-requirements.md#telemetry-operator-1), [LA-AV-01](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers-bench-mode)
- **Related sections:** [§5.5.5](05-wire-contract.md#555-rawcanframe), [§5.8](05-wire-contract.md#58-telemetry), [§5.12.2](05-wire-contract.md#5122-queues), [§5.15](05-wire-contract.md#515-logs), [§5.16](05-wire-contract.md#516-backfill), [§8.6.2](08-sources.md#862-rules)
<!-- refs:end -->

## 9.3 Sending a command

**Rules** [ADR-020, ADR-035]:

1. **One request per action:** an app MUST create one new `request_id` for each operator action, and MUST NOT resubmit a command automatically. A new `request_id` comes only from a new operator action.
2. **Lost outcomes:** to learn the outcome of a command whose reply or `WatchCommand` stream was lost, the app MUST reuse the same `request_id` (re-send it, or watch it with `WatchCommand`). The server returns the existing command and never runs it twice (§5.10 rule 2).
3. **Sensitive operations:** before submitting an operation whose `sensitive` flag is set in the catalog, the app MUST require a deliberate action from the operator (hold-to-confirm) (LA-ALL-05).
4. **Arming** (§5.10):
    - only stations in `command_operators` may arm or force-disarm; any other station is refused (`PERMISSION_DENIED`, `NOT_COMMAND_OPERATOR`);
    - `duration_ms` is required: 0, or a value above the server's `max_arm_ms`, is refused (`INVALID_ARGUMENT`). There's no "0 means the maximum";
    - the holder re-arming extends its arm and keeps the same token (an `ARM` event with action `ARM_ACTION_EXTEND`);
    - while armed, the app MUST keep the arm alive with `ArmHeartbeat` about every 1 s; the arm ends 2 s after heartbeats stop;
    - a token ended by a force-disarm gives `ABORTED`, an expired one `FAILED_PRECONDITION`, an unknown one `NOT_FOUND`. `ForceDisarm` when nobody holds the arm isn't an error: its reply has `was_armed = false`;
    - arms end when the server restarts (an `ARM` event with action `ARM_ACTION_SERVER_RESTARTED`), so after a `boot_id` change the app shows the station as disarmed. An app reads `ArmEvent.action` as the `ArmAction` enum (`ARM`, `EXTEND`, `DISARM`, `FORCE_DISARM`, `EXPIRED`, `SERVER_RESTARTED`), never as text;
    - when an arm ends, the holder's critical commands not yet written end `FAILED` (`DISARMED`).
5. **Outcomes, with their reasons:** an app MUST show each final state with its typed reason (§9.1 rule 5). Every named operation has a `confirms_via` channel, so a named command is never final at `DISPATCHED`: it ends `CONFIRMED`, `UNCONFIRMED`, `UNKNOWN`, `FAILED` or `EXPIRED`. `DISPATCHED` is final only for raw sends and scripted sequences, which have no confirmation. It MUST show `UNCONFIRMED` (written to the link, no confirmation within `confirm_timeout_ms`, reason `NO_CONFIRMATION`) differently from `UNKNOWN` (may have been written, no answer: `NO_WRITE_RESULT`, `WRITE_INTERRUPTED`, `SERVER_RESTARTED`, `SOURCE_RESTARTED` or `SEQUENCE_INCOMPLETE`), so an operator can tell "sent but not confirmed" from "don't know if it was sent" (ORN-SAFE-05).
6. **Refusals:** a refused request is an RPC error with a `CommandRefusal` detail; the app MUST show its reason (for example `NOT_ARMED`, `ROUTE_OFFLINE`, `MISSING_VIA`). Nothing was dispatched, and every station sees a `COMMAND_REFUSED` event.
7. **`ttl_ms`:** leave it unset to use the operation's `default_ttl_ms` (5000 ms). An explicit 0, or a value above the 5000 ms cap ([§5.18](05-wire-contract.md#518-fixed-values)), is refused (`INVALID_ARGUMENT`, `TTL_OUT_OF_RANGE`).

**How it works:** Arm only for critical operations, and keep the arm alive. Every button press gets a new request ID; re-sending the same ID is how you learn the state after a lost reply. Name the route when a device has more than one, and always set the CAN priority (`prio`): show the RocketCAN `msg_prio` values as a choice, pre-select the first (`HIGHEST`), and send what the operator leaves selected. Sources have no default, so a command without it fails with `INVALID_ARGUMENT`, reason `MISSING_PRIO` (an RPC error, [§5.10](05-wire-contract.md#510-commands-arming-and-raw-can) rule 0). Show every refusal and final state with its typed reason.

```go
// refusal returns the typed reason Orion attached to a refused call (its CommandRefusal error detail).
func refusal(err error) orionv1.CommandReason {
    var ce *connect.Error
    if !errors.As(err, &ce) {
        return orionv1.CommandReason_COMMAND_REASON_UNSPECIFIED // a transport error, not a refusal
    }
    for _, d := range ce.Details() {
        if v, derr := d.Value(); derr == nil {
            if r, ok := v.(*orionv1.CommandRefusal); ok {
                return r.Reason
            }
        }
    }
    return orionv1.CommandReason_COMMAND_REASON_UNSPECIFIED
}

cmd := orionv1connect.NewCommandServiceClient(hc, base)
arm := orionv1connect.NewArmingServiceClient(hc, base)

// Arm (critical operations only), and keep it alive. duration_ms is required: 0 or above max_arm_ms is refused.
a, err := arm.Arm(ctx, connect.NewRequest(&orionv1.ArmRequest{
    OperatorId: "mc-laptop-2-main", DurationMs: 60000, Reason: "pre-launch: arm altimeters",
}))
if err != nil { // e.g. ALREADY_EXISTS (ARM_HELD): someone else is armed; PERMISSION_DENIED (NOT_COMMAND_OPERATOR)
    showRefused(connect.CodeOf(err), refusal(err))
    return err
}
go keepArmed(ctx, arm, a.Msg.ArmToken) // ArmHeartbeat every 1 s; the arm ends 2 s after heartbeats stop

reqID := "mc-laptop-2-main-" + randHex(4) // one per button press; re-sends reuse it
r, err := cmd.SubmitCommand(ctx, connect.NewRequest(&orionv1.SubmitCommandRequest{Command: &orionv1.CommandRequest{
    RequestId: reqID, Target: "arming-ra-raven", Operation: "arm", // a critical operation, so it needs the arm
    Prio:     prioPicker.Value(), // offered from the RocketCAN msg_prio values, pre-selected HIGHEST; missing → INVALID_ARGUMENT (MISSING_PRIO)
    TtlMs:    proto.Uint32(2000), // optional: unset = the operation's default_ttl_ms (5000); 0 or above 5000 → TTL_OUT_OF_RANGE
    OperatorId: "mc-laptop-2-main", ArmToken: a.Msg.ArmToken,
}}))
if err != nil { // Orion refused it: INVALID_ARGUMENT, NOT_FOUND, PERMISSION_DENIED, FAILED_PRECONDITION or UNAVAILABLE; nothing was sent
    showRefused(connect.CodeOf(err), refusal(err)) // e.g. NOT_ARMED → "Orion refused: not armed"; every station sees a COMMAND_REFUSED event
    return
}
// r.Msg.Receipt.State: ACCEPTED (the command entered the hardware path)

w, _ := cmd.WatchCommand(ctx, connect.NewRequest(&orionv1.WatchCommandRequest{RequestId: reqID}))
for w.Receive() {
    rc := w.Msg().Receipt
    showState(rc.State, rc.Reason) // DISPATCHED → CONFIRMED, or UNCONFIRMED (NO_CONFIRMATION) / UNKNOWN / FAILED / EXPIRED, each with its reason; DISPATCHED is never final here (raw sends only); rc.Detail is optional text
    if rc.Final {
        break
    }
}
// Never retry automatically. If the reply is lost, re-send the same request_id to learn the state.
// A device reachable over several links needs `Via: "can-ltt-1"` (the route); otherwise INVALID_ARGUMENT (MISSING_VIA).
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-020](10-decisions.md#adr-020-commands), [ADR-021](10-decisions.md#adr-021-ltt-is-two-way-command-routes-the-operator-picks), [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets), [ADR-047](10-decisions.md#adr-047-the-app-sets-the-can-priority-the-can-source-sends-it-as-given)
- **Requirements:** [ORN-SAFE-02](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-SAFE-04](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-SAFE-05](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [LA-ALL-05](appendix-c-requirements.md#all-operators)
- **Related sections:** [§5.10](05-wire-contract.md#510-commands-arming-and-raw-can), [§5.13](05-wire-contract.md#513-errors)
- **Tracker issues:** [#70](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/70) App Integration; [#66](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/66) Command Service
<!-- refs:end -->

## 9.3a Watching every station's commands, and setting zero offsets

**Rules** [ADR-037]:

1. **Zero offsets:** every app that shows numbers MUST load `ListZeroOffsets` when it connects and again after a `boot_id` change, and MUST apply each `ZERO_OFFSET` event (§5.14) as it arrives, so every station shows the same corrected value.
2. An app MUST subtract a zero offset from the calibrated value only. It never applies it to voltage readings, ranges or problems, which stay as the source sent them. Raw data never changes (§5.14 rule 3).
3. **Command events:** an app SHOULD show a `COMMAND_REFUSED` event with its typed reason, RPC code, station and target, and a raw send's command event as a raw send (its own variant beside the named command), so every station sees raw sends too (ORN-SAFE-08). Events with no subsystem pass a subsystem filter (§5.14).

**How it works:** Watch the whole operations session's events once at start-up, then live. Zero offsets are set on the server so every station shows the same corrected value.

```go
ev := orionv1connect.NewEventServiceClient(hc, base)
stream, _ := ev.WatchEvents(ctx, connect.NewRequest(&orionv1.WatchEventsRequest{FromSeq: proto.Uint64(0)})) // 0: from the oldest kept (the whole operations session), then live; unset = from now
for stream.Receive() {
    e := stream.Msg().Event
    eventLog.Add(e) // by kind and typed fields (a refusal's reason, a command's state and reason); e.Text is for people, e.g. "mc-laptop-3-tel: disarm arming-ra-raven via can-ltt-1 → CONFIRMED"
}

// Zero offsets are shared server state; every app applies them for display only.
_, _ = ev.SetZeroOffset(ctx, connect.NewRequest(&orionv1.SetZeroOffsetRequest{
    Key: "daq-main/labjack-t7/opt-301-ox-tank", Offset: 3.2, OperatorId: "mc-laptop-1-daq",
}))
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file), [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets)
- **Requirements:** [ORN-SAFE-08](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-LOG-01](appendix-c-requirements.md#anyone-reviewing-a-test-event-history), [ORN-DAQ-04](appendix-c-requirements.md#daq-operator), [LA-ALL-06](appendix-c-requirements.md#all-operators)
- **Related sections:** [§5.14](05-wire-contract.md#514-events)
<!-- refs:end -->

## 9.3b History, subsystems and errors

**How it works:** History fills plots opened mid-test. A subsystem snapshot returns every field of, say, all remote arming boards at once. The error list shows current and past board errors with first and last seen times.

```go
h, _ := tel.GetHistory(ctx, connect.NewRequest(&orionv1.GetHistoryRequest{
    Keys: keys, SinceUnix: nowUnix() - 600, MaxPoints: proto.Uint32(2000), // a plot opened mid-test: last 10 min, decimated above 2000 points; unset = the server's maximum
})) // each channel comes with its quality, problems and gaps, marked on the plot exactly as live data (§9.2 rules 1, 3, 4)
// History is queried by sample time. A replayed component keeps its original times, so a plot of a replay asks
// within the replay's time range instead of the last 10 minutes (§8.5 rule 6).
s, _ := tel.GetSnapshot(ctx, connect.NewRequest(&orionv1.GetSnapshotRequest{Subsystems: []string{"remote-arming"}}))
errs, _ := tel.ListErrors(ctx, connect.NewRequest(&orionv1.ListErrorsRequest{AllComponents: true})) // current and historical, first/last seen; an empty component list without all_components is refused
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file), [ADR-036](10-decisions.md#adr-036-error-set-channels-and-error-history), [ADR-039](10-decisions.md#adr-039-recent-history-and-persisted-latest-values)
- **Requirements:** [ORN-TEL-03](appendix-c-requirements.md#telemetry-operator), [ORN-GNC-03](appendix-c-requirements.md#controls-gnc-members), [LA-DAQ-01](appendix-c-requirements.md#daq-operator-and-chief-propulsion-engineer), [LA-FD-02](appendix-c-requirements.md#flight-director)
- **Related sections:** [§5.8](05-wire-contract.md#58-telemetry)
<!-- refs:end -->

## 9.4 Logger (`orion logger`)

**What it does:**

- reads `SubscribeRecording`, resuming from the last position it wrote;
- writes with the shared writer into the logging issue's file format;
- reports `LoggerStatus` once a second (`writing`, `disk_free_bytes`, `dropped`, `detail`) [ADR-019].

**Where:** one on the EGSE PC (`orion logger`, a systemd service) and one inside each Launch App, run by its bundled backend. Each records **everything** (`components = ["*"]`; the key is required, and lists exact component IDs or `"*"`, §6.10) in Orion's recording format, and subscribes with `all_components = true`. The Launch App's Logger records the server its client is talking to: the pad's by default, the local one in local mode.

**Raw CAN logs** are separate: recordings don't include raw CAN frames. Every CAN source keeps its own `.canlog` (§8.1.2), which is the raw record of every received and sent frame. It also covers outages longer than the 30 s backfill window.

**Rules:**

1. **Each file can be read on its own:** at a fresh start and after every resync, the server sends the full catalog and every component's current status before live items. The recording also carries each component's typed status, counters included, about once a second (the same message as the status stream), so counters such as `skipped_scans` are in the file, not only state changes (§5.9).
2. **De-duplication memory:** a Logger MUST remember the `(component_id, instance_id, sequence)` keys it has written for at least the backfill window plus 30 s of sample time (60 s with the 30 s default), so a batch backfilled or re-sent after a resume is written once. After a restart it MUST rebuild those keys from the tail of its file before it subscribes.
3. **Fresh start:** a Logger with no position to resume from (a new file) subscribes with `resume_after` at position 0 of the server's current boot (`recording_seq = 0`, the `boot_id` from `Hello`), which means "from the oldest item still kept" (30 s), so a Logger started late still catches the last 30 s (ORN-DAQ-06). Leaving `resume_after` unset would mean "from now". A Logger resuming its own file passes the last position it wrote.
4. **Disk low or full:** a Logger never stops recording by choice (ORN-DAQ-05, ORN-DAQ-06):
    - it checks free space with each status report, and reports it in `disk_free_bytes`;
    - below `min_disk_free_mb` (default 1024 MB, §6.2) it keeps writing, sets a warning in `detail`, and logs a warning once each time it crosses the threshold (§5.15);
    - on a write error or a full disk, it sets `writing = false`, counts every record it couldn't write in `dropped`, and retries every second; `writing` goes back to `true` once a write succeeds;
    - the server shows `writing = false` for a Logger that hasn't reported for 5 s ([§5.18](05-wire-contract.md#518-fixed-values)), so a silent Logger is visible at Mission Control.
5. **The Launch App's Logger across a server switch:** on every switch between servers (into or out of local mode), it MUST close its file and start a new one, named with the new server's ID and `boot_id`. Each file then comes from one server and can be read on its own.

*Example (illustrative): the Logger's resume loop.*

**How it works:** Rebuild the duplicate keys from the file's tail, then resume from the last written position (or, for a new file, from the oldest item the server keeps). Skip duplicates by `(component_id, instance_id, sequence)` (backfill can repeat batches). A record that can't be written is counted, and the Logger keeps going. After any break, wait with backoff and resume again.

```go
func (l *Logger) Run(ctx context.Context, rec orionv1connect.RecordingServiceClient) error {
    l.seen = dedup.FromTail(l.file, l.window+30*time.Second) // keys for the backfill window + 30 s of sample time
    for ctx.Err() == nil {
        st, err := rec.SubscribeRecording(ctx, connect.NewRequest(&orionv1.SubscribeRecordingRequest{
            LoggerId: l.id, AllComponents: l.recordsAll, ComponentIds: l.components, // components = ["*"] → all_components
            ResumeAfter: l.resumePoint(), // the last position written; a new file: {boot_id from Hello, recording_seq: 0} = from the oldest item kept
        }))
        if err != nil {
            l.backoff.Wait(ctx)
            continue
        }
        for st.Receive() {
            m := st.Msg()
            b := m.GetBatch()
            if b != nil && l.seen.Has(b.ComponentId, b.InstanceId, b.Sequence) {
                continue // a backfill duplicate
            }
            if !l.status.MayWrite() { // after a write failure, writing is retried once a second; until then the record is dropped and counted
                continue
            }
            if err := l.file.Append(m); err != nil { // the shared writer: batches, gaps, catalog, status, events
                l.status.WriteFailed(err) // writing = false, dropped++
                continue
            }
            l.status.Wrote()
            if b != nil {
                l.seen.Add(b) // kept for the backfill window + 30 s of sample time
            }
            l.file.SetPosition(m.Position)
        }
        l.backoff.Wait(ctx) // the stream broke: resume from the last written position
    }
    return nil
}
// A ticker sends ReportLoggerStatus{writing, disk_free_bytes, dropped, detail, clock} every second;
// below min_disk_free_mb it keeps writing and sets a warning.
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-007](10-decisions.md#adr-007-launch-app-a-dumb-electron-app-with-a-bundled-go-backend), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-038](10-decisions.md#adr-038-transmitted-frames-are-logged), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs)
- **Requirements:** [ORN-DAQ-05](appendix-c-requirements.md#daq-operator), [ORN-DAQ-06](appendix-c-requirements.md#daq-operator)
- **Related sections:** [§5.9](05-wire-contract.md#59-recording), [§5.16](05-wire-contract.md#516-backfill), [§6.10](06-configuration.md#610-logger-orion-logger)
- **Tracker issues:** [#71](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/71) Logging Service & Format
- **Code (universe):** [`areas/apps/orion/cmd/orion/main.go`](/areas/apps/orion/cmd/orion/main.go) (role stub)
<!-- refs:end -->

## 9.5 Launch App backend

The Launch App's bundled Go backend is its only Orion client [ADR-007, ADR-029]. Electron stays "dumb": the renderer calls the backend through a narrow, generated API.

```text
React renderer ─► preload API (generated types) ─► Electron main ─► backend (Go) ─► Orion
```

The backend has an **always-on Orion client** and one extra mode [ADR-007]:

| Mode | The backend… |
| --- | --- |
| Default | Is a client of the EGSE server (§9.1 to §9.3), and runs the Launch App's Logger against it |
| Local mode | On an explicit switch: starts a local `orion server` (its own ID) plus the sources the operator picks (LTT ground stations, a desk board, …), and its client and Logger switch to that server (the Logger starts a new file, §9.4 rule 5). The local server's mode is a setting: **`ops`** replaces the pad when it's unreachable (every safety rule on; commands, arming and confirmation over LTT, ORN-TEL-02); **`test`** is the bench (raw sends, mocks and replay allowed). Leaving local mode is explicit too: the operator chooses, per source, back to the pad or stop. |

**Rules:**

1. The renderer ↔ backend messages MUST be generated from one schema, not hand-copied [ADR-029].
2. The backend MUST refuse to show data from a server whose `api_version` differs, and say why [ADR-009].
3. The hosting pattern (spawn, readiness, crash handling, shutdown, packaging and signing) is shared with Data Studio [ADR-029].
4. The client MUST talk to exactly one server at a time, so device IDs never appear twice [ADR-007].
5. **Repointing restarts the source:** moving a running source into or out of local mode MUST stop it and start it again with a generated config pointing at the other server. It gets a new `instance_id`, so subscribers and Loggers see a marked gap for it (§5.5.4); there's no in-process repointing. Only one process may own a port at a time: the backend stops the old process before it starts the new one [ADR-007].
6. When leaving local mode, the app MUST list the sources running in local mode and let the operator choose, for each, to move it back to the pad server or stop it. It SHOULD suggest "back to the pad" for sources that came from the pad and "stop" for sources started only for local mode, such as a desk board [ADR-007].
7. **The pad link's state** (LA-ALL-04, ORN-TEL-04): in the default mode the backend's client reaches the EGSE server over the pad link, so the backend MUST show its own server-connection state (connected, reconnecting, down) as the pad link's state, separate from each source's component state. In local mode it shows that the pad server isn't in use.
8. **The backend is the supervisor on its laptop** [ADR-007, ADR-024, ADR-028]. It starts the laptop's Orion processes (the LTT sources and the RLCS source on that laptop, its Logger and, in local mode, its local server) as child processes of the same `orion` binary it ships, each with its own config file. It MUST run `--verify-config` before starting each one. It MUST restart a process that exits with any code other than `78`, a crash included (with the hardware-reconnect backoff: 1, 2, 4, 8, then every 10 s, reset once the process has stayed up for 10 s), and MUST NOT restart one that exits `78`, the config-error code: it shows it as a config error instead ([§5.18](05-wire-contract.md#518-fixed-values)). A source also exits `78` when the server refuses its registration for a config reason (`VERSION_MISMATCH`, `MODE_MISMATCH`, `SIMULATED_IN_OPS`, `INVALID_ID`, `MISSING_FIELD`, `UNLISTED_UNIT`, `DUPLICATE_OPERATION`, `ACKED_NOT_ALLOWED`); it retries by itself only on `DUPLICATE_COMPONENT`, `OPERATIONS_MISMATCH`, `UNBOUND_STREAM` and `SEQUENCE_HOLE` (§7.6). When the app quits it stops them all: SIGTERM (the stop signal on Windows), then waits up to the 5 s shutdown bound for them to flush ([§5.18](05-wire-contract.md#518-fixed-values)). It never runs Orion roles as goroutines inside itself.
9. **The local server and the pad server never coordinate.** The local server doesn't forward to the pad server or sync with it; sources are moved from one to the other by restarting them (rule 5). There are no child Orion servers [ADR-001].
10. **The backend crashes:** its child processes MUST die with it (the backend starts them so the operating system ends them when it exits). Electron's main process restarts the backend, which starts them again, and meanwhile the screen shows "backend down". A restarted backend never adopts survivors, so two copies of a source can never hold one serial port.

*Example (illustrative): entering and leaving local mode.*

**How it works:** Only an explicit operator action enters or leaves local mode. Entering it starts a local server in the chosen mode, starts the chosen sources against it (restarting any already running, so each gets a new `instance_id`), and moves the client and the Logger to the local server; the Logger starts a new file. Leaving it shows the operator the sources running in local mode; for each, the operator confirms or changes the suggestion (back to the pad, or stop). Then the local server stops and the client and Logger move back to the pad. Losing the pad and bench testing are the same mode, with `ops` or `test`.

```go
type Local struct {
    Mode    orionv1.Mode // MODE_OPS: pad unreachable; MODE_TEST: bench
    Sources []string     // e.g. "can-ltt-1", "can-ltt-2", or "can-desk"
}

// EnterLocal runs only on an explicit operator action.
func (b *Backend) EnterLocal(l Local) error {
    addr := b.startLocalServer("local-"+hostname(), l.Mode) // own ID; its own journal
    for _, id := range l.Sources {
        if b.running(id) {
            b.restartPointedAt(id, addr) // e.g. can-ltt-N: stop, then start with a generated config for the local server; new instance_id
        } else {
            b.startSource(id, addr) // e.g. `orion can can-desk.toml` (connection USB_DEBUG)
        }
    }
    return b.switchTo(addr) // the client and the Logger move to the local server (a new recording file); one server at a time
}

// LeaveSuggestions lists the local sources for the operator, with a suggested action each.
func (b *Backend) LeaveSuggestions() []Choice {
    var out []Choice
    for _, id := range b.localSources() {
        act := Stop                 // started only for local mode, e.g. a desk board
        if b.cameFromPad(id) {
            act = BackToPad         // e.g. can-ltt-N
        }
        out = append(out, Choice{Source: id, Action: act})
    }
    return out
}

// LeaveLocal runs only after the operator has confirmed or changed each choice.
func (b *Backend) LeaveLocal(choices []Choice) error {
    for _, c := range choices {
        if c.Action == BackToPad {
            b.restartPointedAt(c.Source, b.cfg.PadServer) // stop, then start against the pad server; new instance_id
        } else {
            b.stopSource(c.Source)
        }
    }
    b.stopLocal()
    return b.switchTo(b.cfg.PadServer) // the client and the Logger move back to the pad (a new recording file)
}
// The renderer only sees the generated renderer contract; it never talks to Orion directly.

// PadLink is the pad link's state for the status bar (LA-ALL-04): the backend client's own connection to the EGSE server.
func (b *Backend) PadLink() LinkView {
    if b.inLocal() {
        return LinkView{Name: "pad link", State: "not in use (local mode)"}
    }
    return LinkView{Name: "pad link", State: b.client.State(), Since: b.client.Since()} // CONNECTED | RECONNECTING | DOWN
}
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-001](10-decisions.md#adr-001-sourceserversink-one-server), [ADR-007](10-decisions.md#adr-007-launch-app-a-dumb-electron-app-with-a-bundled-go-backend), [ADR-009](10-decisions.md#adr-009-one-versioned-contract-hello-first), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-029](10-decisions.md#adr-029-apps), [ADR-042](10-decisions.md#adr-042-raw-and-scripted-sends-are-test-only)
- **Requirements:** [ORN-TEL-02](appendix-c-requirements.md#telemetry-operator), [LA-ALL-04](appendix-c-requirements.md#all-operators), [ORN-TEL-04](appendix-c-requirements.md#telemetry-operator), [ORN-SW-02](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [LA-ALL-08](appendix-c-requirements.md#all-operators), [LA-AV-03](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers-bench-mode), [LA-SW-03](appendix-c-requirements.md#software-maintainers)
- **Related sections:** [§3.4](03-design-doc.md#34-local-mode), [§4.7](04-walkthrough.md#47-mission-control-loses-the-pad), [§4.9](04-walkthrough.md#49-a-bench-session)
- **Tracker issues:** [#70](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/70) App Integration; [#19](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/19) Launch App
<!-- refs:end -->

## 9.6 DAQms

DAQms is a browser app served from the EGSE PC. It stays the DAQ screen through v1 [ADR-034], and uses a TypeScript client generated from the `.proto` (connect-web: unary and server-streaming only, which is enough to read) [ADR-029].

**Rules:**

1. DAQms MUST follow §9.1 (`Hello` first, the reconnect backoff, `boot_id`, not live after 3 s without a heartbeat, typed reasons), §9.2 (invalid values, gaps, history marked like live data) and §9.3a (zero offsets).
2. DAQms MUST refresh live values at 40 Hz or more (ORN-DAQ-03).

**How it works:** DAQms runs in a browser, so it uses the generated TypeScript client with only the call types browsers support. Call `Hello` first, then snapshot, subscribe from the revision, and draw each sample with the shared helper.

```ts
const transport = createConnectTransport({ baseUrl: "http://egse.local:7400" });
const session = createClient(SessionService, transport);
const hello = await session.hello({ apiVersion: 1, build, role: Role.APP, instanceId, name: "daqms@" + location.host }); // first call; a version mismatch fails here
const bootId = hello.bootId;
const tel = createClient(TelemetryService, transport);
const snap = await tel.getSnapshot({ keys });
for await (const m of tel.subscribeTelemetry({ keys, fromRevision: snap.revision, bootId })) {
  if (m.item.case === "batch") eachSample(m.item.value, m.item.value.backfill ? drawInsert : draw); // backfill: slot in by time
  lastRevision = m.revision; // resume from here after a drop (30 s), else snapshot again
}
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-009](10-decisions.md#adr-009-one-versioned-contract-hello-first), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-029](10-decisions.md#adr-029-apps), [ADR-034](10-decisions.md#adr-034-requirements-and-scope), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs)
- **Requirements:** [ORN-DAQ-03](appendix-c-requirements.md#daq-operator), [ORN-DAQ-08](appendix-c-requirements.md#daq-operator)
- **Related sections:** [§5.8](05-wire-contract.md#58-telemetry), [§9.2](#92-reading-telemetry)
- **Tracker issues:** [#34](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/34) DAQms; [#70](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/70) App Integration
<!-- refs:end -->

## 9.7 Data Studio

Data Studio is an Electron + Go app (the current prototype) that reads recordings offline [ADR-032]. Its dataset model MUST carry the wire shape: typed values, problems, voltage readings and gaps, with NaN-safe encoding between Go and the renderer. When reading several Loggers' files, it MUST sort by sample time and de-duplicate by `(component_id, instance_id, sequence)`.

**Merging and export rules:**

1. **Gaps:** when merging several Loggers' files, Data Studio MUST show a gap only where no file has the data. A gap in one file that another file covers isn't a hole. A gap with no `count` means the amount is unknown, and MUST be shown that way, never as 0.
2. **Events:** it MUST de-duplicate events from the same server by `event_seq`.
3. **Zero offsets in exports:** exports MUST carry the raw values plus the zero-offset events (ORN-DAQ-04). A column with offsets applied MUST be labelled as such [ADR-037, ADR-045].

<!-- refs:start -->
**References**

- **Decisions:** [ADR-010](10-decisions.md#adr-010-typed-columns), [ADR-012](10-decisions.md#adr-012-per-value-problems-enums-start-at-zero), [ADR-013](10-decisions.md#adr-013-loss-counting-and-gaps), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-032](10-decisions.md#adr-032-data-studio), [ADR-045](10-decisions.md#adr-045-data-studio-owns-export-logger-dumps-and-long-term-history)
- **Requirements:** [ORN-DAQ-07](appendix-c-requirements.md#daq-operator), [ORN-AV-05](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers), [ORN-AV-06](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers)
- **Related sections:** [§5.9](05-wire-contract.md#59-recording), [§9.4](#94-logger-orion-logger)
- **Tracker issues:** [#52](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/52) Data Studio project; [#75](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/75) Data Studio Requirements and Architecture; [#77](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/77) Orion Log Prototype; [#80](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/80) Orion Import; [#93](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/93) Data Studio Repository Setup
<!-- refs:end -->
