# 7. The shared source runtime

> [!WARNING]
> **Draft.** This chapter is part of the draft Orion v1 specification. It has not been reviewed or approved, and anything in it may change.

Status: **Draft**

Every source is a small **driver** on one shared runtime [ADR-026]. The runtime gives every source the same delivery, health, reconnect, catalog, command, error and shutdown behaviour. The code here is an *Example (non-normative)*: it shows what to build and how it's used. Names that also appear in a rule or in the `.proto` files are normative.

## 7.1 What the runtime does

```text
                 ┌──────────────────────── internal/component (shared runtime) ─────────────────────┐
 hardware ◄──►   │ driver ──Series──► batch builder ──Batch──► Output ──► delivery (acks per source)│ ──► Orion Server
                 │   ▲ Write()          health reporter ──Health──┘        console (--console)      │
                 │   └── command executor ◄── Dispatch ◄── CommandChannel ◄───────────────────────  │ ◄──
                 │ clock · backoff · link_state · catalog builder · containment · lifecycle · logs  │
                 └──────────────────────────────────────────────────────────────────────────────────┘
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-014](10-decisions.md#adr-014-time-fields-and-clocks), [ADR-015](10-decisions.md#adr-015-one-health-core-and-state-rules), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-020](10-decisions.md#adr-020-commands), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime), [ADR-028](10-decisions.md#adr-028-lifecycle-and-diagnostic-logs)
- **Requirements:** [ORN-SW-08](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-SW-09](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-SW-01](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer)
- **Related sections:** [§7.5](#75-series-batches-and-output), [§7.6](#76-delivery), [§7.8](#78-command-executor)
- **Tracker issues:** [#87](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/87) Repository Setup (placeholders); [#175](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/175) Source sender
- **Code (universe):** [`areas/apps/orion/internal/component/doc.go`](/areas/apps/orion/internal/component/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/delivery/doc.go`](/areas/apps/orion/internal/delivery/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/console/doc.go`](/areas/apps/orion/internal/console/doc.go) (doc.go placeholder)
<!-- refs:end -->

## 7.2 Package layout

In `areas/apps/orion` [ADR-026]:

| Package | Holds |
| --- | --- |
| `internal/component` | The runtime: driver interfaces, batch builder, health reporter, catalog builder, command executor, containment, lifecycle |
| `internal/delivery` | The server sender: `Hello`, `Register`, streams, reconnect; acks, backfill and resume when acked (DAQ and CAN) |
| `internal/clock` | `Clock`, real and virtual |
| `internal/backoff` | Reconnect policy |
| `cmd/orion` | `main` and the roles table (role name → entry point, §7.4): the only package that imports every role |
| `internal/config` | The config toolkit only: strict decode, path-qualified issues (`Issue`), the shared `[orion]` table (`Orion`), the `[source] type` check, ID/port/mode validators, the channel key. It imports no role package; role packages import it (§7.13) |
| `internal/queue` | Bounded queue with drop accounting |
| `internal/console` | The console `Output` |
| `internal/mockfault` | Fault schedule and vocabulary |
| `internal/canbridge`, `internal/daqsource`, `internal/rlcs`, `internal/fakesource`, `internal/replay` | Drivers |
| `internal/omnibus` | The Omnibus adapter (`orion omnibus`): Omnibus subscriber, mapping and command forwarding |
| `internal/server`, `internal/logger` | Server and Logger |
| `areas/apis/orion` | `.proto` files (added together with the code that implements them) and the buf config. Generated Go code is produced by `go tool buf generate` in setup and CI, and never committed |

<!-- refs:start -->
**References**

- **Decisions:** [ADR-009](10-decisions.md#adr-009-one-versioned-contract-hello-first), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime), [ADR-033](10-decisions.md#adr-033-code-conventions), [ADR-044](10-decisions.md#adr-044-the-omnibus-adapter)
- **Related sections:** [§5.1](05-wire-contract.md#51-conventions)
- **Tracker issues:** [#87](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/87) Repository Setup
- **Code (universe):** [`areas/apps/orion/internal/component/doc.go`](/areas/apps/orion/internal/component/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/delivery/doc.go`](/areas/apps/orion/internal/delivery/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/clock/doc.go`](/areas/apps/orion/internal/clock/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/backoff/doc.go`](/areas/apps/orion/internal/backoff/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/config/config.go`](/areas/apps/orion/internal/config/config.go), [`areas/apps/orion/internal/queue/doc.go`](/areas/apps/orion/internal/queue/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/console/doc.go`](/areas/apps/orion/internal/console/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/mockfault/doc.go`](/areas/apps/orion/internal/mockfault/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/canbridge/config.go`](/areas/apps/orion/internal/canbridge/config.go), [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go), [`areas/apps/orion/internal/fakesource/doc.go`](/areas/apps/orion/internal/fakesource/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/server/doc.go`](/areas/apps/orion/internal/server/doc.go) (doc.go placeholder), [`areas/apis/orion/buf.yaml`](/areas/apis/orion/buf.yaml), [`areas/apis/orion/buf.gen.yaml`](/areas/apis/orion/buf.gen.yaml), [`areas/apis/orion/.gitignore`](/areas/apis/orion/.gitignore)
<!-- refs:end -->

## 7.3 Writing a driver

A driver supplies only what is specific to its hardware:

**How it works:** A source only implements what's unique to its hardware: describe its catalog, open the device, read and emit series, and report its own counters. Commanding is an optional extra interface. Everything else is the runtime's job.

```go
// internal/component/driver.go
type Driver interface {
    // Component returns the static catalog (devices, channels, commands) and identity.
    Component() *orionv1.ComponentInfo
    // Acked says whether the source uses acked delivery (DAQ and CAN only, §7.6).
    Acked() bool
    // LostUnit is the source's one loss unit, declared in Register (§7.6 rule 3).
    LostUnit() orionv1.LostUnit
    // Open connects to the hardware. The runtime retries with backoff and sets link_state.
    Open(ctx context.Context) error
    // Run reads until ctx ends or the hardware fails. It emits series as they're ready.
    // Every hardware read inside it has a stated timeout (rule 1), so it never blocks forever.
    Run(ctx context.Context, out Emitter) error
    // Counters returns the driver's own counters (the runtime adds the shared ones).
    Counters() map[string]float64
    Close() error
}

// Emitter is how a driver hands data to the runtime.
type Emitter interface {
    Series(s Series)                      // one channel's new samples
    Lost(n uint32)                        // data the driver itself lost, in its LostUnit
    AddChannels(dev string, chs ...*orionv1.ChannelInfo) // discovered channels (CAN)
    Activity(t time.Time)                 // "the hardware said something" (for last_activity_unix)
    SharedTimes(t []time.Time, actualHz, requestedHz float64) // fixed-rate sources (DAQ): the batch's shared times and rates
    StreamRestarted()                     // DAQ: the time anchor was retaken (stream restart, reopen or short read); sets stream_restarted on the next batch (§8.2)
    Raw(f *orionv1.RawCanFrame)           // CAN: every frame that splits (RX) and every frame written (TX); the runtime sends them on the acked raw stream (§7.6)
    Link(state orionv1.LinkState, reason orionv1.StatusReason, detail string) // in-place restarts only: CONNECTING (STREAM_RESTART) while the driver restarts its hardware inside Run (DAQ stream restart, §8.2 rule 8), then UP. The runtime sets UP after Open and DOWN when Run returns (§7.9)
}

// Commander is optional: implement it only if the source owns commandable devices.
type Commander interface {
    Write(ctx context.Context, c *orionv1.GenericCommand) (WriteEvidence, error)
}
type WriteEvidence struct {
    SeqAtWrite uint64                 // the source sequence right after the write
    Written    []*orionv1.RawCanBytes // the frame(s) actually written; returned in DispatchResult.written (§7.8 rule 4a)
}

// Refused reports that no byte of the command reached the link; the executor ends it FAILED with this reason (§7.8 rule 4).
func Refused(reason orionv1.CommandReason, err error) error { return &refusal{reason: reason, err: err} }
```

The fake source is the smallest complete driver:

**How it works:** The smallest real driver: no hardware to open, a ticker that emits one random value per tick on the clock it's given (so tests can run in virtual time), and nothing else.

```go
// internal/fakesource/driver.go
type Driver struct {
    cfg   Config      // decoded from [source]
    clock clock.Clock
    rng   *rand.Rand
}

func (d *Driver) Component() *orionv1.ComponentInfo {
    return component.Info(d.cfg.ID, orionv1.SourceType_SOURCE_TYPE_FAKE, orionv1.Connection_CONNECTION_NONE).
        Device("fake").
        Number(d.cfg.ChannelID, "", component.Rate(d.cfg.RateHz)). // the catalog builder applies the defaults (7.11)
        Build()
}

func (d *Driver) Acked() bool                    { return false }                              // not acked (§8.4)
func (d *Driver) LostUnit() orionv1.LostUnit     { return orionv1.LostUnit_LOST_UNIT_SAMPLES } // one sample per tick
func (d *Driver) Open(ctx context.Context) error { return nil }

func (d *Driver) Run(ctx context.Context, out component.Emitter) error {
    tick := d.clock.Ticker(time.Duration(float64(time.Second) / d.cfg.RateHz))
    defer tick.Stop()
    for {
        select {
        case <-ctx.Done():
            return nil
        case t := <-tick.C():
            out.Series(component.Numbers("fake", d.cfg.ChannelID, []float64{d.rng.Float64()}, []time.Time{t})) // one batch per tick (§7.5 rule 1)
            out.Activity(t)
        }
    }
}

func (d *Driver) Counters() map[string]float64 { return nil }
func (d *Driver) Close() error                  { return nil }
```

**Rules:**

1. **Stated read timeouts, no watchdog.** Every hardware read a driver makes MUST have a timeout that its source's section states: the DAQ source sets LJM's stream receive timeout to max(1000 ms, 10 batch periods) ([§8.2](08-sources.md#82-daq-source-orion-daq), [§5.18](05-wire-contract.md#518-fixed-values)); serial sources (CAN, RLCS) use the port's read timeout ([§8.1](08-sources.md#81-can-source-orion-can), [§8.3](08-sources.md#83-rlcs-source-orion-rlcs)). So `Run` can't block forever on a hung device. A timeout is an ordinary read error: `Run` returns it, and the runtime closes and reopens the hardware with reason `READ_TIMEOUT` (§7.9). There's no runtime watchdog: the server's `STALE` state covers anything else ([§5.7.2](05-wire-contract.md#572-component-state)). This is the same protection Omnibus has, from LJM's and the serial port's own timeouts [ADR-026].
2. **One loss unit.** A driver MUST report all its own loss through `Lost`, in the unit `LostUnit` returns; it never changes while the process runs (§7.6 rule 3) [ADR-013].

<!-- refs:start -->
**References**

- **Decisions:** [ADR-016](10-decisions.md#adr-016-catalog-names), [ADR-020](10-decisions.md#adr-020-commands), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime), [ADR-027](10-decisions.md#adr-027-mocks)
- **Requirements:** [ORN-SW-08](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer)
- **Related sections:** [§7.8](#78-command-executor), [§7.11](#711-catalog-builder), [§8.4](08-sources.md#84-fake-source-orion-fake)
- **Tracker issues:** [#60](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/60) API & Component Prototype (fake source); [#167](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/167) DAQ read loop; [#136](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/136) CAN read loop
- **Code (universe):** [`areas/apps/orion/internal/component/doc.go`](/areas/apps/orion/internal/component/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/fakesource/doc.go`](/areas/apps/orion/internal/fakesource/doc.go) (doc.go placeholder)
<!-- refs:end -->

## 7.4 Starting a source

Every role is started the same way:

**How it works:** `main` only maps role names to their entry points. Each source entry point decodes its own typed file, so `orion daq` never even looks at CAN settings. The roles table lives here, in `cmd/orion`, so `internal/config` never needs to know the roles: each role package imports the toolkit, never the other way round.

```go
// cmd/orion/main.go
var roles = map[string]component.RoleFunc{
    "server": server.Main,
    "daq":    component.SourceMain(daqsource.Decode),
    "can":    component.SourceMain(canbridge.Decode),
    "rlcs":   component.SourceMain(rlcs.Decode),
    "fake":   component.SourceMain(fakesource.Decode),
    "logger": logger.Main,
    "replay": component.SourceMain(replay.Decode),
    "omnibus": omnibus.Main,
}

func main() { os.Exit(component.Dispatch(os.Args, roles)) } // exit codes: 0 clean, 1 runtime, 78 config (§6.1)
```

`component.SourceMain` does the same steps for every source:

1. Decode the file strictly into the role's typed config. First, for a source role (`can`, `daq`, `rlcs`, `fake`), check `[source] type` against the role: if it's missing (a file with no `[source]` table included) or names another role, print that one error and exit `78` (§6.2). Otherwise run every check; on any error, print the issues and exit `78`. With `--verify-config`, stop here.
2. Build the driver, the clock, the catalog, and the `Output`: the server sender, or the console with `--console`.
3. Start the health reporter, and the command executor if the driver is a `Commander`. Signal readiness now (systemd notify, §6.16): the config is checked and the runtime has started. Readiness never waits for the server.
4. Loop: open the hardware (backoff on failure), run the driver, and on error close and reopen. It never exits on a hardware error.
5. On a stop signal: shut down as in §7.14, then exit `0`.

<!-- refs:start -->
**References**

- **Decisions:** [ADR-002](10-decisions.md#adr-002-one-binary-the-role-is-a-subcommand), [ADR-025](10-decisions.md#adr-025-configuration), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime), [ADR-028](10-decisions.md#adr-028-lifecycle-and-diagnostic-logs)
- **Requirements:** [ORN-SW-03](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer)
- **Related sections:** [§6.1](06-configuration.md#61-command-line), [§7.13](#713-config-toolkit), [§7.14](#714-lifecycle)
- **Tracker issues:** [#174](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/174) Config loader; [#87](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/87) Repository Setup
- **Code (universe):** [`areas/apps/orion/cmd/orion/main.go`](/areas/apps/orion/cmd/orion/main.go), [`areas/apps/orion/internal/config/config.go`](/areas/apps/orion/internal/config/config.go), [`areas/apps/orion/internal/component/doc.go`](/areas/apps/orion/internal/component/doc.go) (doc.go placeholder)
<!-- refs:end -->

## 7.5 Series, batches and Output

**How it works:** Drivers emit `Series` (one channel's new samples). The runtime groups them into batches and hands them to an `Output`, which is either the server sender or the console. The driver never knows which.

```go
// What drivers emit: one channel, one typed column (mirrors ChannelSeries).
type Series struct {
    Device, Channel string
    Numbers         []float64 // exactly one of Numbers/Texts/Enums/Flags is set
    Texts, Enums    []string
    Flags           []bool
    Times           []time.Time // own times, sent as own_sample_times; nil: left out, so the batch's shared times apply (DAQ)
    Problems        []orionv1.ProblemRange
    VoltageReadings []float64 // DAQ
    SourceSeqs      []uint64  // CAN frame_seq per value
    BoardMs         []uint32  // CAN
    Simulated       bool      // set by the runtime from the source type, not by drivers
}

// Where finished batches go. Implemented by the server sender and by the console.
type Output interface {
    Publish(b *orionv1.TelemetryBatch) error
    UpdateCatalog(u *orionv1.CatalogUpdate) error
    Health(h *orionv1.HealthReport) error
    Raw(frames []*orionv1.RawCanFrame) error // CAN log view; acked and backfilled like batches; never recorded by Loggers
}
```

**Rules:**

1. **Batch builder:** it MUST put each channel's samples from one flush into one series, and flush on the source's period or size: CAN, 10 ms or 64 frames; DAQ, one LabJack read; RLCS, one packet; the fake source, one tick; the Omnibus adapter, one Omnibus message. The last three are one batch per packet or tick, as Omnibus publishes one message per packet [ADR-026].
1a. **Shared times:** each `SharedTimes` call MUST start a new batch. The `Series` that follow it with `Times = nil` use its times, so a DAQ batch is exactly one LabJack read.
1b. **Series check:** before publishing, the runtime MUST check each series against [§5.5.2](05-wire-contract.md#552-channelseries): exactly one column is set, its times come from exactly one place, and `VoltageReadings`, `SourceSeqs` and `BoardMs`, when present, have one entry per value. A series that fails MUST be dropped and counted (in `invalid_series`, §5.12.1), with the first of each kind logged (§7.12); the rest of the batch is published. So one bad series never makes the server drop the whole batch [ADR-026].
2. **`Output`:** its methods MUST return quickly, MUST be safe to call from several goroutines, and a failure MUST count in `output_errors` without stopping the read loop [ADR-026].
2a. **Call order:** the `Output` MUST deliver the calls that go on one stream in the order they were made. So a `CatalogUpdate` always reaches the server before the first batch that uses its channel ([§5.5.2](05-wire-contract.md#552-channelseries) rule 4) [ADR-016].
2b. **`Emitter`:** its methods MUST be safe to call from `Run` and from a `Commander`'s `Write` at the same time [ADR-026].
3. **Sequence:** the sender assigns it, not the driver or the builder [ADR-018].

<!-- refs:start -->
**References**

- **Decisions:** [ADR-010](10-decisions.md#adr-010-typed-columns), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime), [ADR-027](10-decisions.md#adr-027-mocks), [ADR-038](10-decisions.md#adr-038-transmitted-frames-are-logged)
- **Related sections:** [§5.5.2](05-wire-contract.md#552-channelseries), [§5.6](05-wire-contract.md#56-components-api), [§8.1.2](08-sources.md#812-reading)
- **Tracker issues:** [#154](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/154) CAN converter; [#172](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/172) DAQ converter; [#167](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/167) DAQ read loop; [#137](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/137) Console sink; [#168](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/168) DAQ console printer
- **Code (universe):** [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go), [`areas/apps/orion/internal/component/doc.go`](/areas/apps/orion/internal/component/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/console/doc.go`](/areas/apps/orion/internal/console/doc.go) (doc.go placeholder)
<!-- refs:end -->

## 7.6 Delivery

**How it works:** The sender handles the network: `Hello`, `Register`, and **reconnecting** with backoff whenever the server connection drops (every source). With `Acked` (DAQ and CAN), it keeps everything it sends to the server for 30 s until it's acknowledged and, after a reconnect, **resumes**: it re-sends everything after the server's resume point. For CAN that's batches, raw frames (on their own acked stream) and command write results. Only data from an outage longer than the window, or from a window that overflows, is given up; it's counted, held, and reported in `lost` on the first batch built after the resume. Without `Acked` (RLCS, fake, the Omnibus adapter), nothing is kept: what the driver reads while disconnected is counted and reported in `lost` on the first batch after re-registering. Nothing the server sends to the source (commands) is ever backfilled. `Publish` only queues, so a slow server never stalls the hardware read loop.

```go
// How the runtime uses internal/delivery (illustrative).
snd := delivery.New(delivery.Options{
    Server:       cfg.Orion.Server,                // "http://127.0.0.1:7400"; also the time server (§7.10)
    Hello:        hello,                           // role, build, instance_id, mode
    Register:     drv.Component(),
    LostUnit:     drv.LostUnit(),                  // declared once, in RegisterRequest.lost_unit (rule 3)
    Acked:        drv.Acked(),                     // DAQ and CAN: true [ADR-018]
    Window:       cfg.Orion.BackfillWindow,        // keep unacked items 30 s on the monotonic clock: batches; CAN also raw frames and write results
    Clock:        clk,
})                                                 // no DSCP option: every connection is marked CS1 (rule 7)
go snd.Run(ctx)                                    // connects, reconnects with backoff, re-registers; resumes if acked
_ = snd.Publish(batch)                             // queues and returns; never waits on the network
n := snd.TakeLost()                                // units lost since the last call and not yet reported; goes into the next batch built
```

**Rules:**

1. **Every stream is bound.** The sender MUST set `SourceBinding` (`component_id`, `instance_id`, `session_id`) on the first message of every source stream it opens: telemetry, raw frames, health and the command channel. Connection pooling means "the same connection" proves nothing, so the server ties each stream to its registration only through these fields. A stream refused with `UNBOUND_STREAM` (for example, its session is from before a server restart) makes the sender run `Hello` and `Register` again, as after a reconnect ([§5.6](05-wire-contract.md#56-components-api)) [ADR-018].
2. **The window's clock.** An item's backfill window (`backfill_window_s`, default 30 s) MUST be measured on the source's monotonic clock, from when the item was published (handed to the sender). It never depends on sample times, which can be re-anchored (§7.10). An item still unacknowledged when its window ends, or pushed out when the window overflows, is given up, oldest first, and counted in `dropped_<unit>` (§5.12.1) [ADR-018, ADR-048].
3. **One loss unit, carried forward.** Each source declares one loss unit in `Register` (`lost_unit`): frames for CAN, scans for DAQ, packets for RLCS, samples for the fake source ([chapter 8](08-sources.md)). Each batch records how many units it covers (`units`), so a given-up batch is reported as exactly that many units. Loss is reported in `lost` on the next batch built, in the declared unit. Loss that hasn't been reported yet carries forward to the next batch; it's never dropped. A batch may carry only `lost`, with no series. The raw-frame stream reports its own give-ups in frames, in `PublishRawCanRequest.lost` ([§5.6](05-wire-contract.md#56-components-api)) [ADR-013].
4. **Outage loss is reported after the resume.** An acked source MUST hold the loss it gives up while disconnected and report it on the first batch it builds after the resume, not on a re-sent batch (those were built before the outage). So the server's rule, "loss on the first new batch after a re-registration is an outage", sees it on the right batch and marks an `OUTAGE` gap ([§5.6](05-wire-contract.md#56-components-api), [§5.5.4](05-wire-contract.md#554-gap)). A source that isn't acked counts what it read while disconnected and reports it on its first batch after re-registering [ADR-013, ADR-018].
5. **Dead connections and holes.** Every connection uses HTTP/2 keepalive pings (interval and timeout in [§5.18](05-wire-contract.md#518-fixed-values)); a peer that misses the timeout is disconnected, and the sender reconnects with the server-reconnect backoff (§7.9). If the server closes a stream because it saw a hole in the sequence, an acked sender resumes from the server's resume point, the same path as after any reconnect ([§5.6](05-wire-contract.md#56-components-api)) [ADR-018].
6. **Refusals are told apart by their typed reason.** When the server refuses `Hello`, `Register` or a stream, the sender MUST act on the `SessionReason` in the `SessionRefusal` error detail, never on the message text:

    | Reason | What the source does |
    | --- | --- |
    | `VERSION_MISMATCH`, `MODE_MISMATCH`, `SIMULATED_IN_OPS`, `INVALID_ID`, `MISSING_FIELD`, `UNLISTED_UNIT`, `DUPLICATE_OPERATION`, `ACKED_NOT_ALLOWED` | Log the error and exit `78` (config error, not restarted, §6.1): the config or build is wrong, and only fixing it can change the answer |
    | `DUPLICATE_COMPONENT` | Retry with the server-reconnect backoff. A second registration is refused while the first is connected, even with the same `instance_id`; a reconnect over a half-open connection succeeds once keepalive drops the old one (rule 5) |
    | `OPERATIONS_MISMATCH`, `UNBOUND_STREAM`, `SEQUENCE_HOLE` | Log the error and retry with the server-reconnect backoff: each can clear by itself (a fixed operations file on the server, a new session, a resume from the hole) |
    | `UNSPECIFIED`, or a transport error (no `SessionRefusal`) | Retry with the server-reconnect backoff |

    **Operation definitions:** a source that owns commandable devices MUST check the operation definitions in `RegisterResponse` against its own RocketCAN definitions (each message, field and value exists; `confirms_via` is a channel it produces) before it opens its command channel. If one doesn't match, it treats the registration as refused with `OPERATIONS_MISMATCH`: it logs an error naming the operation, and retries with backoff. It never runs an operation it can't check ([§6.13](06-configuration.md#613-the-operations-file-operationstoml)) [ADR-035].
7. **DSCP.** Every connection the sender opens MUST mark its traffic `CS1`, a fixed value ([§5.18](05-wire-contract.md#518-fixed-values)); there's no key to set it [ADR-041].

<!-- refs:start -->
**References**

- **Decisions:** [ADR-009](10-decisions.md#adr-009-one-versioned-contract-hello-first), [ADR-013](10-decisions.md#adr-013-loss-counting-and-gaps), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-041](10-decisions.md#adr-041-pad-link-priority), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs)
- **Requirements:** [ORN-DAQ-01](appendix-c-requirements.md#daq-operator), [ORN-SW-10](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-SAFE-07](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder)
- **Related sections:** [§5.6](05-wire-contract.md#56-components-api), [§5.16](05-wire-contract.md#516-backfill), [§6.4](06-configuration.md#64-orion-every-source-the-omnibus-adapter-the-logger-and-replay), [§7.9](#79-backoff-and-link-state)
- **Tracker issues:** [#175](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/175) Source sender
- **Code (universe):** [`areas/apps/orion/internal/delivery/doc.go`](/areas/apps/orion/internal/delivery/doc.go) (doc.go placeholder)
<!-- refs:end -->

## 7.7 Health and counters

**How it works:** Health runs on its own goroutine from a latest-value slot, so even when data is backed up the server still hears "I'm alive, here's my lag" every second.

```go
rep := component.NewHealthReporter(clk, drv, linkState, snd) // ticks every 1 s on its own goroutine
rep.Inc("hardware_reconnects")                               // shared counters use the shared names
```

**Rules:**

1. **Health report:** it MUST be built from a latest-value slot, so a backed-up data path never delays it [ADR-015].
2. **`lag_ms`:** it MUST reflect how far behind live the source is, up to the hand-off to the sender: the device backlog plus the age of the oldest item not yet handed to the sender. The network and the unacked window aren't counted, so re-sending backfill never makes a source `DEGRADED` ([§8.2](08-sources.md#82-daq-source-orion-daq)) [ADR-015].
2a. **Typed reason.** With every `link_state` other than `UP`, the health report MUST carry a typed `StatusReason` (for example `OPEN_FAILED`, `READ_ERROR`, `READ_TIMEOUT`, `STREAM_RESTART`), and with a `DEGRADED` cause the source knows about, its reason (`LOG_UNWRITABLE`). The `detail` text stays, for people ([§5.7.3](05-wire-contract.md#573-status-messages)) [ADR-015].
3. **Counter names:** follow §5.12.1. Source-specific counters are listed in chapter 8.

*Example (illustrative): what a source reports and what an app sees*

**How it works:** Each source sends one small health report per second. The server turns those into a state per component (`ONLINE`, `STALE`, …) that apps show on the connection bar, and the Launch App can watch every node's warnings live (§5.15).

```text
src → ReportHealth{link_state: UP, detail: "UP: USB up", last_activity_unix: …, lag_ms: 6, rate: 412, rate_unit: "frames/s",
                    counters: {decode_errors: 0, hardware_reconnects: 1, …}, clock: {sync_state: SYNCED, offset_ms: 0.4}}
app ← WatchComponentStatus: {component_id: "can-injector", state: ONLINE, …} · node · heartbeat every 1 s
app ← WatchLogs(min_level: WARN): {host: "egse", name: "can-upper", level: WARN, message: "decode failed", …}
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-015](10-decisions.md#adr-015-one-health-core-and-state-rules), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime)
- **Requirements:** [ORN-SW-11](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer)
- **Related sections:** [§5.6](05-wire-contract.md#56-components-api), [§5.7.2](05-wire-contract.md#572-component-state)
- **Tracker issues:** [#153](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/153) CAN health reporter; [#171](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/171) DAQ health reporter
- **Code (universe):** [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go), [`areas/apps/orion/internal/component/doc.go`](/areas/apps/orion/internal/component/doc.go) (doc.go placeholder)
<!-- refs:end -->

## 7.8 Command executor

The runtime owns everything about command execution except the bytes [ADR-020, ADR-026]:

**How it works:** The executor does every safety step the same way for every source: it checks the deadline, keeps the queue and "safe state first" order, paces writes with the rate limit, writes one command at a time, and maps the result to a final state with a typed reason ([§5.10](05-wire-contract.md#510-commands-arming-and-raw-can)). The driver only turns a command into bytes, and refuses RLCS-owned actuators in operations as a second guard.

```text
Dispatch ──► executor: deadline = now_mono + remaining_ms
               queue (16) · safe-state first (cancels queued commands for that device) · rate limit 50/s, burst 10, 2 reserved
               queue full (16)          → FAILED (LINK_BUSY), nothing written; a safe-state command is always queued, at the front
               at the head of the queue, one command at a time:
               no rate-limit token      → wait for one, until the deadline
               if now > deadline        → EXPIRED (DEADLINE_PASSED), nothing written
               if link isn't UP         → FAILED (WRITE_FAILED), nothing written
               driver.Write(ctx(deadline))
                 refused                → FAILED (ENCODE_FAILED, RLCS_OWNED or WRITE_FAILED), no byte reached the link [ADR-006]
                 ok                     → WRITTEN, seq_at_write, written frames; the TX frame is logged with request and station [ADR-038]
                 any other error        → UNKNOWN (WRITE_INTERRUPTED); no link reset
safe-state command  ──► a running scripted sequence stops: remaining steps unsent → UNKNOWN (SEQUENCE_INCOMPLETE);
                        then the safe-state command is written
Cancel(ids, reason) ──► each id still queued → FAILED (CANCELLED or DISARMED); one already written keeps its real outcome
server link lost    ──► every queued command → FAILED (SERVER_LINK_LOST), none written
stop signal         ──► every queued command → FAILED (SHUTTING_DOWN); a write in progress finishes
             ◄── DispatchResult (state, reason, seq_at_write, written); later SettleUpdate when settle_after_seq is known
```

**Rules:**

1. **One at a time:** the executor MUST write one command at a time per source [ADR-020, ADR-026].
2. **Queue:** a source queues at most 16 commands. When 16 are queued, a new command that isn't a safe-state command MUST end `FAILED` (`LINK_BUSY`), nothing written; a safe-state command MUST always be queued, at the front ([§5.10](05-wire-contract.md#510-commands-arming-and-raw-can), [§5.12.2](05-wire-contract.md#5122-queues)).
2a. **Safe state first:** a safe-state command MUST go to the front of the queue and MUST end every command queued for the same device `FAILED` (`CANCELLED_BY_SAFING`), nothing written ([§5.10](05-wire-contract.md#510-commands-arming-and-raw-can)) [ADR-020].
2c. **Safe state stops a running sequence:** when a safe-state command for any device arrives while a scripted sequence (test mode only) is running, the executor MUST stop the sequence: its remaining steps aren't sent, and it ends `UNKNOWN` (`SEQUENCE_INCOMPLETE`), since some steps were written. Then the safe-state command is written. A scripted sequence never delays the way to a safe state [ADR-020, ADR-042].
2b. **`Cancel`, per ID:** the server sends `Cancel` to every source that holds a route to the device being safed, since a command for it can be queued on another link, and to end a holder's unwritten critical commands when its arm ends ([§5.10](05-wire-contract.md#510-commands-arming-and-raw-can)). For each command ID in it, the executor MUST answer with that command's result: `FAILED` with the `Cancel`'s reason (`CANCELLED` or `DISARMED`) if it was still queued, so nothing was written; otherwise its real outcome (a write in progress finishes first). An ID it has already answered needs no second result [ADR-020].
3. **Link not up:** the runtime MUST NOT call `Write` unless the link is `UP`. A command whose link isn't `UP` when it reaches the head of the queue MUST end `FAILED` (`WRITE_FAILED`), nothing written [ADR-020].
3a. **Deadline:** the executor MUST compute the deadline from `remaining_ms` on its monotonic clock, and MUST NOT write after it: a command still unwritten at its deadline ends `EXPIRED` (`DEADLINE_PASSED`), nothing written. For a scripted sequence (test mode only), the deadline bounds the first step only; later steps follow their own `delay_ms`, timed by the CAN source, and a sequence that stops partway ends `UNKNOWN` (`SEQUENCE_INCOMPLETE`) ([§8.1.3](08-sources.md#813-writing)) [ADR-020].
3b. **Rate limit:** writes are limited to 50 a second, with a burst of 10 and 2 tokens kept for safe-state commands ([§5.18](05-wire-contract.md#518-fixed-values)). A command at the head of the queue with no token available MUST wait for one until its deadline, then end `EXPIRED` (`DEADLINE_PASSED`) if none came. It never fails at once for want of a token, so a burst such as "disarm all" is paced, not cut short, as Omnibus paces its writes. A scripted sequence that would exceed the limit is refused by the server at submit (`SEQUENCE_OVER_RATE_LIMIT`, [§5.10](05-wire-contract.md#510-commands-arming-and-raw-can)) [ADR-020].
3c. **No write result is the server's to time:** the source doesn't time out a command it hasn't answered. If no `DispatchResult` arrives, the server ends the command `UNKNOWN` (`NO_WRITE_RESULT`) at its deadline plus the no-write-result grace ([§5.10](05-wire-contract.md#510-commands-arming-and-raw-can), [§5.18](05-wire-contract.md#518-fixed-values)); a result that arrives later is recorded as late and changes nothing.
4. **Refused or `UNKNOWN`:** a `Commander` MUST report a refusal (`component.Refused`) only when no byte of the command reached the link, with its reason: `ENCODE_FAILED` (binding or encoding failed), `RLCS_OWNED` (rule 5) or `WRITE_FAILED` (the link write failed before any byte left). The executor maps it to `FAILED` with that reason; `WRITE_FAILED` always means nothing was written. Any other `Write` error MUST map to `UNKNOWN` (`WRITE_INTERRUPTED`), because bytes may have left and the command may have reached the device ([§5.10](05-wire-contract.md#510-commands-arming-and-raw-can) rule 1) [ADR-020]. The executor MUST NOT close or reopen the link after an `UNKNOWN` write: reopening wouldn't tell whether the write happened, and the read loop already reopens on a real link failure (§7.9).
4a. **Written frames go back to the server:** each `DispatchResult` MUST carry, in `written`, the encoded frame(s) the source actually wrote (or may have written, for `UNKNOWN`). The server journals them with the station, so every transmitted frame is recorded on the server even when the source's `.canlog` can't be written ([§8.1](08-sources.md#81-can-source-orion-can)) [ADR-038].
5. **Second guard:** every `Commander` that can encode `ACTUATOR_CMD` (the CAN source and the Omnibus adapter) MUST, in ops, after binding and before writing, refuse `ACTUATOR_CMD` for `OX_INJECTOR_VALVE`, `FUEL_INJECTOR_VALVE` or `IGNITION`. The executor maps that refusal to `FAILED` (`RLCS_OWNED`), nothing written ([§5.10](05-wire-contract.md#510-commands-arming-and-raw-can) rule 1b) [ADR-006, ADR-044].
6. **Server link lost:** when the source's server connection drops, every queued, unwritten command MUST end `FAILED` (`SERVER_LINK_LOST`), and none of them is written; a write already in progress finishes. A command nobody can see happen shouldn't happen. The results go back with the acked source's backfill after the resume (§7.6) [ADR-020].
7. **Shutdown:** on a stop signal, every queued, unwritten command MUST end `FAILED` (`SHUTTING_DOWN`) before the sender flushes, so the flush carries those results; a write already in progress finishes (§7.14) [ADR-028].

**How it works:** The CAN driver's whole command job: bind the operation to a RocketCAN message, refuse an RLCS-owned actuator in operations, encode it, log the transmitted frame with who asked for it, write it, and return the frame it wrote.

```go
// The CAN driver's only command code: turn a generic command into a frame and write it.
func (d *Driver) Write(ctx context.Context, c *orionv1.GenericCommand) (component.WriteEvidence, error) {
    msg, err := d.binder.Bind(c)                 // e.g. set-state on an actuator → ACTUATOR_CMD
    if err != nil {
        return component.WriteEvidence{}, component.Refused(orionv1.CommandReason_COMMAND_REASON_ENCODE_FAILED, err) // FAILED, nothing written
    }
    if d.mode == ops && msg.MsgType().String() == "ACTUATOR_CMD" && rlcsOwned[msg.Metadata.String()] {
        return component.WriteEvidence{}, component.Refused(orionv1.CommandReason_COMMAND_REASON_RLCS_OWNED,
            errors.New("RLCS-owned actuator refused in ops")) // second guard (rule 5)
    }
    sid, data, err := parsley.Encode(msg)
    if err != nil {
        return component.WriteEvidence{}, component.Refused(orionv1.CommandReason_COMMAND_REASON_ENCODE_FAILED, err)
    }
    written := []*orionv1.RawCanBytes{{Sid: sid, Data: data}}
    d.logTX(written, c)                          // to the .canlog before writing, outcome after (§8.1.3); a failed log write never blocks the command
    if err := d.link.Write(ctx, usbdebug.CommandLine(sid, data)); err != nil {
        return component.WriteEvidence{Written: written}, err // after a write began: UNKNOWN (WRITE_INTERRUPTED)
    }
    return component.WriteEvidence{SeqAtWrite: d.frameSeq.Load(), Written: written}, nil
}
```

Every command goes through this executor; there's no exception path [ADR-006].

<!-- refs:start -->
**References**

- **Decisions:** [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-020](10-decisions.md#adr-020-commands), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime), [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file), [ADR-038](10-decisions.md#adr-038-transmitted-frames-are-logged), [ADR-047](10-decisions.md#adr-047-the-app-sets-the-can-priority-the-can-source-sends-it-as-given)
- **Requirements:** [ORN-SAFE-01](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-SAFE-02](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-SAFE-06](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-AV-02](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers), [ORN-SW-09](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer)
- **Related sections:** [§5.6](05-wire-contract.md#56-components-api), [§5.10](05-wire-contract.md#510-commands-arming-and-raw-can), [§5.12.2](05-wire-contract.md#5122-queues), [§8.1.3](08-sources.md#813-writing)
- **Tracker issues:** [#151](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/151) Writer; [#150](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/150) Send safety and rate limit
- **Code (universe):** [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go), [`areas/apps/orion/internal/component/doc.go`](/areas/apps/orion/internal/component/doc.go) (doc.go placeholder)
<!-- refs:end -->

## 7.9 Backoff and link state

**How it works:** Open fails? Mark the link down, wait 1, 2, 4, 8, then 10 s, and try again, forever. Once the link has stayed up for 10 s, the wait starts again from 1 s; a device that opens and then fails at once keeps backing off instead of reopening in a tight loop. If the driver's read loop fails, close, count a reconnect, and start over.

```go
b := backoff.Hardware(clk) // 1, 2, 4, 8, then every 10 s; reset after 10 s up
for ctx.Err() == nil {
    link.Set(LinkConnecting, orionv1.StatusReason_STATUS_REASON_UNSPECIFIED)
    if err := drv.Open(ctx); err != nil {
        link.Down(orionv1.StatusReason_STATUS_REASON_OPEN_FAILED, err) // detail: "DOWN: port COM4 not found; next retry in 2 s"
        b.Wait(ctx)
        continue
    }
    link.Set(LinkUp, orionv1.StatusReason_STATUS_REASON_UNSPECIFIED)
    upSince := clk.Mono()
    err := containment.Run(func() error { return drv.Run(ctx, emitter) })
    drv.Close()
    rep.Inc("hardware_reconnects")
    link.Down(readReason(err), err)  // READ_TIMEOUT for a read timeout (§7.3 rule 1), otherwise READ_ERROR
    if clk.Mono()-upSince >= backoff.ResetAfter { // 10 s up (§5.18)
        b.Reset()
    }
    b.Wait(ctx)
}
```

| Policy | Waits |
| --- | --- |
| Hardware reconnect | 1, 2, 4, 8, then every 10 s; reset once the link has stayed up for 10 s |
| Server reconnect (sources and clients) | 0.5, 1, 2, 4, then every 5 s; reset after a good `Hello`. The 5 s cap keeps a source's reconnect well inside its 30 s backfill window |

Both are fixed values ([§5.18](05-wire-contract.md#518-fixed-values)).

`link_state` rule: `UP` while working; `CONNECTING` while opening or restarting; `DOWN` when unavailable. Every `DOWN` carries a typed reason (`OPEN_FAILED`, `READ_ERROR` or `READ_TIMEOUT`), and an in-place restart's `CONNECTING` carries `STREAM_RESTART` (§7.7 rule 2a) [ADR-015].

<!-- refs:start -->
**References**

- **Decisions:** [ADR-015](10-decisions.md#adr-015-one-health-core-and-state-rules), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime)
- **Requirements:** [ORN-SW-03](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer)
- **Related sections:** [§2.7](02-terms.md#27-runtime-and-tooling), [§4.6](04-walkthrough.md#46-something-goes-wrong-a-can-cable-is-pulled), [§5.6](05-wire-contract.md#56-components-api), [§9.1](09-clients.md#91-every-client), [OQ-23](12-open-questions.md)
- **Tracker issues:** [#133](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/133) Link interface and serial reconnect; [#170](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/170) DAQ restart and reconnect; [#175](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/175) Source sender
- **Code (universe):** [`areas/apps/orion/internal/backoff/doc.go`](/areas/apps/orion/internal/backoff/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go)
<!-- refs:end -->

## 7.10 Clock

**How it works:** Everything asks this one clock for the time. Wall time is anchored to the monotonic clock, so it never jumps backwards. In tests a virtual clock lets you run ten minutes of scenario in milliseconds.

```go
type Clock interface {
    Now() time.Time            // wall clock for _unix fields: anchored to the monotonic clock at start, so it never goes backwards [ADR-014]
    Mono() time.Duration       // monotonic, for deadlines and freshness
    Ticker(d time.Duration) Ticker
    Sleep(ctx context.Context, d time.Duration) error
}

// In tests, virtual time runs a 10-minute scenario in milliseconds:
clk := clock.NewVirtual(time.Unix(1793291071, 0))
go drv.Run(ctx, rec)
clk.Advance(10 * time.Minute)
```

Every source, the sender, the health reporter and the server MUST take their time from a `Clock` [ADR-026].

**Rules:**

1. **Anchored once.** The real `Clock` MUST anchor wall time to the monotonic clock once, at process start, and MUST NOT re-anchor while the process runs; so `Now()` never jumps, even when the OS clock is stepped. Drift from the OS clock shows up only in the reported offset [ADR-014].
2. **Offset.** About every minute, the real `Clock` measures the offset of `Now()` against the time server, the host in `[orion] server` (on the pad, the EGSE PC's chrony; [§6.4](06-configuration.md#64-orion-every-source-the-omnibus-adapter-the-logger-and-replay)), with SNTP, and reports it in `ClockInfo` [ADR-014].
3. **`SYNCED`.** `ClockInfo.sync_state` is `SYNCED` exactly when the OS reports that its NTP client is synchronised; `UNSYNCED` when it reports that it isn't; `UNKNOWN` when it can't be asked. There's no offset threshold: the offset is reported as measured, for review [ADR-014].

<!-- refs:start -->
**References**

- **Decisions:** [ADR-014](10-decisions.md#adr-014-time-fields-and-clocks), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime)
- **Requirements:** [ORN-TIME-01](appendix-c-requirements.md#timing-across-devices), [ORN-TIME-02](appendix-c-requirements.md#timing-across-devices)
- **Related sections:** [§5.1](05-wire-contract.md#51-conventions), [§5.2](05-wire-contract.md#52-connecting), [§7.17](#717-test-patterns)
- **Tracker issues:** [#167](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/167) DAQ read loop (one Clock); [#165](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/165) DAQ sample timing
- **Code (universe):** [`areas/apps/orion/internal/clock/doc.go`](/areas/apps/orion/internal/clock/doc.go) (doc.go placeholder)
<!-- refs:end -->

## 7.11 Catalog builder

**How it works:** The builder fills in defaults (staleness, units) and checks IDs, so every source produces catalogs that look the same. It doesn't decide what kind of channel something is: each source's section in chapter 8 assigns every channel its staleness class, and the builder only applies it.

```go
info := component.Info("daq-main", orionv1.SourceType_SOURCE_TYPE_DAQ, orionv1.Connection_CONNECTION_LABJACK).
    Device("labjack-t7").
    Number("opt-301-ox-tank", "psi", component.Display("[OPT-301] Ox Tank"), component.Rate(1000),
        component.Range(0, 1500), component.Calibration("250*x + -125 (psi)"), component.VoltageReadings()).
    Build() // checks IDs and units, fills stale_after_ms by the default rule
```

**Default `stale_after_ms`** [ADR-017], in this order:

- a per-channel override if one is set;
- otherwise the default for the channel's class, which the source's section in [chapter 8](08-sources.md) assigns (for example, the CAN source's `state`, `commanded-state` and `board-status` channels, [§8.1.2](08-sources.md#812-reading) rule 5): 5000 ms for the about-1 Hz and on-change class, `max(3 batch periods, 250 ms)` for fixed-rate sources;
- otherwise 2000 ms (the unconfigured default; ADR-046).

**Rules:**

1. **Classes come from chapter 8.** The builder MUST apply the class each channel's source section assigns, and MUST NOT guess a class from a channel's rate or name [ADR-017].
2. **Units are binding.** The builder MUST accept only units from the unit list ([§5.11](05-wire-contract.md#511-units)); the server refuses an unlisted unit from a native source (`UNLISTED_UNIT`). Only the Omnibus adapter passes an unlisted unit through, marked `unit_unlisted` ([§8.6](08-sources.md#86-omnibus-adapter-orion-omnibus)) [ADR-011].
3. **A discovered channel it can't accept.** When a CAN source discovers a channel at run time (`AddChannels`) that the builder can't accept (a bad ID, an unlisted unit, a clash with an existing channel), the builder MUST drop that channel, count it in `decode_errors`, and log the first of each kind (§7.12). Its values are dropped with it, and the rest of the source carries on. This is Omnibus's "print and skip", counted [ADR-016, ADR-026].

<!-- refs:start -->
**References**

- **Decisions:** [ADR-011](10-decisions.md#adr-011-string-units-from-one-list), [ADR-016](10-decisions.md#adr-016-catalog-names), [ADR-017](10-decisions.md#adr-017-staleness-defaults), [ADR-025](10-decisions.md#adr-025-configuration), [ADR-046](10-decisions.md#adr-046-numbers-proposed-by-the-requirements-draft-are-adopted)
- **Requirements:** [LA-ALL-03](appendix-c-requirements.md#all-operators), [ORN-TEL-04](appendix-c-requirements.md#telemetry-operator)
- **Related sections:** [§5.7.1](05-wire-contract.md#571-catalog), [§5.11](05-wire-contract.md#511-units), [§6.6](06-configuration.md#66-can-source-orion-can), [§8.1.2](08-sources.md#812-reading)
- **Tracker issues:** [#135](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/135) Naming and catalog discovery; [#172](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/172) DAQ converter
- **Code (universe):** [`areas/apps/orion/internal/component/doc.go`](/areas/apps/orion/internal/component/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go), [`areas/apps/orion/internal/canbridge/config.go`](/areas/apps/orion/internal/canbridge/config.go)
<!-- refs:end -->

## 7.12 Containment

**How it works:** One bad frame (or value, or batch) is counted, logged once per kind, and skipped. The loop keeps going.

**Inside a process and between processes:** containment works at two levels. Inside a source, the smallest unit (a frame, a value, a batch) is contained as below. Between processes, each source is its own process (§6.16 rule 1), so a panic takes down only that process: it exits with a code other than `78`, its supervisor restarts it (§6.1, §6.16, §9.5), and the server and every other source carry on. A hung hardware read can't stall a source, because every read has a stated timeout (§7.3 rule 1) [ADR-003].

```go
// One rule everywhere: contain at the smallest unit, count it, log the first of each kind, carry on.
for _, f := range frames {
    containment.Each(log, counters, "decode_errors", func() error { return d.handle(f) })
}
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime)
- **Requirements:** [ORN-SW-01](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer)
- **Related sections:** [§8.1.2](08-sources.md#812-reading)
- **Tracker issues:** [#136](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/136) CAN read loop; [#167](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/167) DAQ read loop
- **Code (universe):** [`areas/apps/orion/internal/component/doc.go`](/areas/apps/orion/internal/component/doc.go) (doc.go placeholder)
<!-- refs:end -->

## 7.13 Config toolkit

**How it works:** Decode strictly into the typed struct (unknown keys are errors), apply defaults as a separate step, then run every check and report all problems with their paths, not just the first. Each role package owns its `Decode` and its checks, and imports `internal/config` for the toolkit (`Orion`, `Issue`, `DecodeStrict`, `ApplyDefaults`, the validators). `internal/config` imports no role package; `--verify-config` reaches a role's checks through the roles table in `cmd/orion` (§7.4).

```go
// internal/canbridge/config.go (imports internal/config; internal/config never imports canbridge)
type Config struct {
    ConfigVersion int          `toml:"config_version"`  // [source] type is checked against the role first (§6.2)
    Orion         config.Orion `toml:"orion"`
    Source        Source       `toml:"source"`
}

func Decode(path string) (*Config, []config.Issue) {
    var c Config
    issues := config.DecodeStrict(path, &c) // unknown keys → issues with paths
    config.ApplyDefaults(&c)                // a separate step; zero is not "missing"
    issues = append(issues, c.check()...)   // every issue, not just the first
    return &c, issues
}

// An issue as printed by --verify-config:
// error: source.actuator[0].critical: required when command = true
// warning: source.port: bare COM4 in an ops file; use usb:VID:PID:serial
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-025](10-decisions.md#adr-025-configuration)
- **Related sections:** [§6.15](06-configuration.md#615-typed-config-per-role)
- **Tracker issues:** [#174](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/174) Config loader
- **Code (universe):** [`areas/apps/orion/internal/config/config.go`](/areas/apps/orion/internal/config/config.go), [`areas/apps/orion/internal/config/config_test.go`](/areas/apps/orion/internal/config/config_test.go), [`areas/apps/orion/internal/canbridge/config.go`](/areas/apps/orion/internal/canbridge/config.go), [`areas/apps/orion/internal/canbridge/config_test.go`](/areas/apps/orion/internal/canbridge/config_test.go)
<!-- refs:end -->

## 7.14 Lifecycle

Every role follows this lifecycle, not only sources (the server, Loggers, replay and the Omnibus adapter too), so systemd and the Launch App backend supervise every process the same way (§6.16, §9.5) [ADR-028].

| Event | Behaviour |
| --- | --- |
| Start | `--verify-config` checks run first. Readiness is sent (systemd notify) once the config is checked and the runtime has started, without waiting for the server (the server: once it's listening). The server MUST restore the command journal, the event journal and the latest values before it accepts any connection or sends readiness (§6.16 rule 2) [ADR-020, ADR-037, ADR-039]. |
| Stop signal (SIGTERM; SIGINT and the Windows stop signal are treated the same) | Stop reading → end every queued, unwritten command `FAILED` (`SHUTTING_DOWN`), letting a write in progress finish (§7.8 rule 7) → flush the sender → close the hardware → exit `0`. The whole sequence is bounded by the 5 s shutdown bound ([§5.18](05-wire-contract.md#518-fixed-values)). Whatever isn't flushed by then is left unsent, and the process logs how many items that was (per kind: batches, raw-frame messages, command results, log records) before it exits; it still exits `0` |
| Config error, or a refusal only a config change can fix (§7.6 rule 6) | Exit `78` (not restarted) |
| Unrecoverable runtime error | Exit `1` (restarted, like every exit except `78`) |
| Hardware error | Never exit; reconnect with backoff |

**Shutdown order:** on the EGSE PC, every source and Logger unit is ordered after the server's, so stopping `orion.target` stops them first and the server last, and their final results and flushes still reach it (§6.16 rule 2) [ADR-024, ADR-028].

<!-- refs:start -->
**References**

- **Decisions:** [ADR-024](10-decisions.md#adr-024-deployment), [ADR-028](10-decisions.md#adr-028-lifecycle-and-diagnostic-logs)
- **Requirements:** [ORN-SW-03](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer)
- **Related sections:** [§3.11](03-design-doc.md#311-configuration-deployment-and-supervision), [§6.1](06-configuration.md#61-command-line)
- **Tracker issues:** [#62](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/62) Deployment
- **Code (universe):** [`areas/apps/orion/cmd/orion/main.go`](/areas/apps/orion/cmd/orion/main.go), [`areas/apps/orion/internal/component/doc.go`](/areas/apps/orion/internal/component/doc.go) (doc.go placeholder)
<!-- refs:end -->

## 7.15 Diagnostic logs

**How it works:** Structured JSON logs, with fields that say which role, component, process instance and session wrote them. They go to stderr locally, and are shipped to the server.

```go
log := slog.New(slog.NewJSONHandler(os.Stderr, nil)).With(
    "role", "can", "component_id", cfg.Source.ID, "instance_id", inst, "session_id", sess)
log.Warn("decode failed", "sid", fmt.Sprintf("%08X", sid), "first_of_kind", true)
```

Diagnostic logs go to stderr as JSON (journald collects them on the EGSE PC) **and** are shipped to the server through `LogService.ShipLogs` [ADR-028, ADR-040]. They're separate from data recordings.

**Shipping rules** ([§5.15](05-wire-contract.md#515-logs)):

1. Each record MUST carry the process's `instance_id` and a per-process record `seq` that goes up by one per record.
2. The stream is one-way, with no acks. On every reconnect, the process MUST re-send its records from the last 30 s (the log re-send window, [§5.18](05-wire-contract.md#518-fixed-values)), and the server de-duplicates by `(instance_id, seq)`. A jump in `seq` shows the server exactly which records were lost.
3. The process's local JSON log (stderr, journald) stays the complete copy.

<!-- refs:start -->
**References**

- **Decisions:** [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime), [ADR-028](10-decisions.md#adr-028-lifecycle-and-diagnostic-logs), [ADR-040](10-decisions.md#adr-040-diagnostic-logs-shipped-to-the-server)
- **Requirements:** [ORN-SW-11](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer)
- **Related sections:** [§3.8](03-design-doc.md#38-health-status-and-logs), [§5.15](05-wire-contract.md#515-logs)
- **Tracker issues:** [#62](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/62) Deployment
<!-- refs:end -->

## 7.16 Mocks and faults

**How it works:** A mock is a scenario file. Faults are scheduled by time, in the same words for every source.

```toml
# mock:<scenario> sources run in-process; faults use one vocabulary [ADR-027]
[source]
type = "daq"
id = "mock-daq"
port = "mock:cold-flow"

[[source.mock_fault]]
kind = "link_down"     # link_down | silence | stall | device_restart | corrupt | withhold_confirmation
at_s = 120             # (+ source-specific kinds, e.g. DAQ skipped_scans, short_read, voltage_reading)
for_s = 35
```

**How it works:** A mock is just another driver, whose "hardware" is the scenario. Faults wrap it, so the real runtime code is what gets tested.

```go
// A mock is a driver whose hardware is a scenario; faults wrap its reads and writes.
drv := daqsource.NewMock(scenario, clk)
drv = mockfault.Wrap(drv, cfg.Source.MockFaults, clk)
```

Python serial mocks (`areas/dev_tools/mock-hardware`) are kept only for byte-level tests against bytes Go didn't make [ADR-027].

A mock commandable actuator reports its new state `confirm_settle_ms` + 50 ms after each write (250 ms with the 200 ms default), so commands confirm; a mock that answered before the settle time could never confirm one. Mock, fake and replay data are all `SIMULATED`, and an ops server refuses them (`SIMULATED_IN_OPS`; the source exits `78`, §7.6 rule 6).

<!-- refs:start -->
**References**

- **Decisions:** [ADR-020](10-decisions.md#adr-020-commands), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime), [ADR-027](10-decisions.md#adr-027-mocks)
- **Requirements:** [ORN-SW-08](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer)
- **Related sections:** [§6.12](06-configuration.md#612-mock-scenarios-any-mock-source), [§7.17](#717-test-patterns)
- **Tracker issues:** [#142](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/142) CAN mock hardware; [#145](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/145) CAN mock fault flags; [#147](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/147) mock: label; [#155](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/155) DAQ mock LabJack; [#169](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/169) DAQ mock fault flags
- **Code (universe):** [`areas/apps/orion/internal/mockfault/doc.go`](/areas/apps/orion/internal/mockfault/doc.go) (doc.go placeholder), [`areas/dev_tools/mock-hardware/mock_hardware/__init__.py`](/areas/dev_tools/mock-hardware/mock_hardware/__init__.py)
<!-- refs:end -->

## 7.17 Test patterns

*Example (illustrative).*

**How it works:** Tests run whole fault scenarios in virtual time against a real server, and compare console output to checked-in golden files.

```go
// A whole fault scenario in virtual time: mock CAN, link drop at 120 s for 35 s.
func TestLinkDownRecovers(t *testing.T) {
    clk := clock.NewVirtual(t0)
    srv := servertest.Start(t, clk)
    src := cantest.StartMock(t, clk, srv.Addr(), "cold-flow", mockfault.LinkDown(120*time.Second, 35*time.Second))
    clk.Advance(119 * time.Second)
    require.Equal(t, orionv1.ComponentState_COMPONENT_STATE_ONLINE, srv.State(src.ID))
    clk.Advance(2 * time.Second)
    require.Equal(t, orionv1.ComponentState_COMPONENT_STATE_OFFLINE, srv.State(src.ID))
    clk.Advance(60 * time.Second)
    require.Equal(t, orionv1.ComponentState_COMPONENT_STATE_ONLINE, srv.State(src.ID))
    require.Zero(t, srv.Lost(src.ID)) // the hardware link was down: no frames existed to lose
}

// The server connection drops for 10 s: DAQ and CAN both resume with nothing lost; a 40 s drop gives an OUTAGE gap.
func TestServerDropDelivery(t *testing.T) {
    clk := clock.NewVirtual(t0)
    srv := servertest.Start(t, clk)
    daq := daqtest.StartMock(t, clk, srv.Addr(), "cold-flow")
    can := cantest.StartMock(t, clk, srv.Addr(), "cold-flow")
    srv.DropConnections(clk, 10*time.Second)
    clk.Advance(20 * time.Second)
    require.Zero(t, srv.Lost(daq.ID))                                     // re-sent from its 30 s window
    require.Zero(t, srv.Lost(can.ID))                                     // batches, raw frames and write results re-sent too
    srv.DropConnections(clk, 40*time.Second)                              // longer than the window
    clk.Advance(50 * time.Second)
    require.Equal(t, orionv1.GapReason_GAP_REASON_OUTAGE, srv.LastGap(can.ID).Reason)
}

// Golden: the console Output prints wire messages as JSON lines; compare with a checked-in file.
func TestConsoleGolden(t *testing.T) { golden.Assert(t, runConsole("mock:cold-flow", 2*time.Second), "cold-flow.jsonl") }
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-015](10-decisions.md#adr-015-one-health-core-and-state-rules), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime), [ADR-027](10-decisions.md#adr-027-mocks), [ADR-033](10-decisions.md#adr-033-code-conventions)
- **Requirements:** [ORN-SW-08](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-SW-09](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-SW-10](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer)
- **Related sections:** [§5.6](05-wire-contract.md#56-components-api), [§5.7.2](05-wire-contract.md#572-component-state), [§6.12](06-configuration.md#612-mock-scenarios-any-mock-source), [§7.10](#710-clock)
- **Tracker issues:** [#73](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/73) Integration Testing; [#155](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/155) DAQ mock LabJack
- **Code (universe):** [`areas/apps/orion/internal/canbridge/config_test.go`](/areas/apps/orion/internal/canbridge/config_test.go), [`areas/apps/orion/internal/config/config_test.go`](/areas/apps/orion/internal/config/config_test.go), [`areas/apps/orion/cmd/orion/main_test.go`](/areas/apps/orion/cmd/orion/main_test.go), [`areas/apps/orion/internal/clock/doc.go`](/areas/apps/orion/internal/clock/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/console/doc.go`](/areas/apps/orion/internal/console/doc.go) (doc.go placeholder)
<!-- refs:end -->
