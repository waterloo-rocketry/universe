# 6. Command line and configuration

> [!WARNING]
> **Draft.** This chapter is part of the draft Orion v1 specification. It has not been reviewed or approved, and anything in it may change.

Status: **Draft**

Decisions: [ADR-002] (subcommands), [ADR-003] (one source per process), [ADR-025] (TOML rules, port grammar, toolkit), [ADR-017] (staleness), [ADR-027] (mock faults).

**What's decided:** the command line, one source per file, `config_version`, strict keys, `[orion]`, `--console`, the port grammar, the staleness defaults and the fault vocabulary. Key names that didn't exist in an earlier draft (for example `journal_dir`, `log_dir`, `history_s`, `state_file`, `[server.pad_link]`, `[logger]`, `[replay]`, `[omnibus]`, and the operations file's keys) are **Considering** until the issues that build them agree. A CAN source's `log_dir` is decided: it's required (§6.6).

## 6.1 Command line

```text
orion <role> <file.toml>                   run the role with that file
orion <role> <file.toml> --verify-config   check the file and exit (short form: -t); never opens hardware
orion <role> <file.toml> --console         sources only: print what would be sent instead of sending it
orion --version                            print the build version and the API version (short form: -v)
orion --help                               print the usage on stdout and exit 0 (short form: -h)
```

- **Roles:** `server`, `daq`, `can`, `rlcs`, `fake`, `logger`, `replay`, and `omnibus` (the migration adapter) [ADR-044].
- **Exit codes:** every role MUST exit with one of these three codes ([§5.18](05-wire-contract.md#518-fixed-values)) [ADR-028]. A supervisor (systemd or the Launch App backend, §6.16) MUST restart every exit except `78`.

    | Code | Meaning | Restarted by the supervisor? |
    | --- | --- | --- |
    | `0` | Clean shutdown after a stop signal (§7.14); a verify that passed; `orion --help` and `orion --version`, which always exit `0` | Yes, unless the supervisor itself stopped it |
    | `1` | Runtime failure | Yes |
    | `78` | Config error (`EX_CONFIG`): a file that fails its checks, a verify that failed, bad arguments (the usage goes to stderr), or a server refusal that only a config change can fix (§7.6 rule 6) | No: it waits for a fixed file |

    Any other exit (a Go panic exits `2`; a process killed by a signal has no code) counts as a runtime failure and MUST be restarted like `1`. So a crash always comes back, as it does under Omnibus's Docker policy, and a config error never loops.
- **`--verify-config` output:** each problem on stderr, as `error: <path>: <message>` or `warning: <path>: <message>`. Warnings never fail the check. On success, `<file>: ok (orion <role>)` on stdout, exit `0`.
- **Version output:** `orion 1.0.0 (api v1)`: the build version, then the major version of the `orion.v1` contract. Until the contract exists, the build version alone (`orion 0.0.0`). Clients still check the API version with `Hello` [ADR-009].
- **`orion version`** (no dashes) is not a command: it's bad arguments (exit `78`). Only bad arguments exit `78`: `orion --help` (`-h`) and `orion --version` (`-v`) print their output and exit `0`.

*Example (illustrative):*

```text
$ orion --version
orion 1.0.0 (api v1)
$ orion version
usage:                            # the usage, on stderr           (exit 78)
  orion <role> <file.toml> [--verify-config | -t]
  …
```

- **Typed decoding:** each role decodes its file into its own typed struct, in its own package, using the shared config toolkit (`internal/config`, §7.13). A failed decode *is* a failed check.

<!-- refs:start -->
**References**

- **Decisions:** [ADR-002](10-decisions.md#adr-002-one-binary-the-role-is-a-subcommand), [ADR-003](10-decisions.md#adr-003-one-source-per-process), [ADR-009](10-decisions.md#adr-009-one-versioned-contract-hello-first), [ADR-025](10-decisions.md#adr-025-configuration), [ADR-028](10-decisions.md#adr-028-lifecycle-and-diagnostic-logs), [ADR-044](10-decisions.md#adr-044-the-omnibus-adapter)
- **Requirements:** [ORN-SW-02](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [LA-SW-03](appendix-c-requirements.md#software-maintainers)
- **Related sections:** [§3.11](03-design-doc.md#311-configuration-deployment-and-supervision), [§5.2](05-wire-contract.md#52-connecting), [§7.4](07-source-runtime.md#74-starting-a-source), [§7.14](07-source-runtime.md#714-lifecycle)
- **Tracker issues:** [#87](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/87) Repository Setup; [#174](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/174) Config loader
- **Code (universe):** [`areas/apps/orion/cmd/orion/main.go`](/areas/apps/orion/cmd/orion/main.go), [`areas/apps/orion/cmd/orion/main_test.go`](/areas/apps/orion/cmd/orion/main_test.go)
<!-- refs:end -->

## 6.2 Rules for every file

- **`config_version = 1`** at the top. Any other value is an error.
- **Unknown keys are errors,** reported with their path (`source.channel[1].wiring`) and the allowed choices.
- **Every issue is reported,** not just the first. Warnings don't fail the check.
- **IDs** (component, device, channel, station, operation, subsystem and Logger IDs) MUST match `^[a-z0-9]+(-[a-z0-9]+)*$` and be at most 63 characters. `--verify-config` checks every ID in the file, and the server checks every ID it receives [ADR-016].
- **`kebab()`**, wherever this specification turns a name into an ID (Omnibus labels, Omnibus hosts, RLCS fields): lowercase it, turn every run of other characters into one `-`, and trim leading and trailing `-`. For example `kebab("[OPT-301] Ox Tank")` is `opt-301-ox-tank`.
- **Paths:** a leading `~` expands to the home directory of the user the process runs as. A relative path is relative to the directory of the config file that contains it, not to the working directory. This applies to every path key (`journal_dir`, `log_dir`, `state_file`, `operations`, `[logger] dir`, `[replay] input`, `[replay] can_config`).
- **Directories a role writes** (`journal_dir`, `log_dir`, the directory of `state_file`, `[logger] dir`, a CAN source's `log_dir`) MUST exist and be writable by the process user; `--verify-config` checks it, without writing anything else.
- **Defaults** are applied as a separate step before checking. A zero value is not the same as a missing one. Every default is in the table below; a key that isn't in it has no default, so it's either required or optional with the effect its section states.
- **Source files** have an `[orion]` table with `server` and `mode`. With `--console`, only `server` MAY be left out; `mode` is still required, so the ops checks still apply (§5.4).
- **Source files name their role** in `[source]`: `type = "<role>"` (`can`, `daq`, `rlcs` or `fake`). It's required. `--verify-config` checks it against the subcommand **first**. If it's missing or names another role, the check stops with that one error and reports nothing else, so a file given to the wrong role isn't checked against the wrong rules. "Missing" includes a file with no `[source]` table at all: it gets only `source.type: missing`. This is the one exception to "every issue is reported". A value that isn't a source role at all (not `can`, `daq`, `rlcs` or `fake`, for example `foo` or `server`) gets its own message, which names the source roles and doesn't suggest running another role: `source.type is "foo", which isn't a source role (can, daq, rlcs, fake); set type = "can"`. `type` is only a cross-check: the role still comes from the subcommand, and `source_type` still comes from the port scheme (§6.3).

*Example (illustrative): the `type` check*

**How it works:** The shared config check compares `[source] type` with the subcommand before the role's own rules run.

```text
$ orion can daq-main.toml -t
error: source.type is "daq", but this is orion can; run orion daq, or set type = "can"      (exit 78)
$ orion can no-type.toml -t
error: source.type: missing; set type = "can"                                              (exit 78)
$ orion can typo.toml -t
error: source.type is "foo", which isn't a source role (can, daq, rlcs, fake); set type = "can"   (exit 78)
```

**Defaults.** The defaults step MUST apply exactly these values to a key that's missing. A key marked *Considering* keeps the status of its name (C-4); the value is the one this specification already gives. A value marked *proposed* is used until its owners agree a measured one. Values that no file can change (timeouts, caps, exit codes, the DSCP marking) are in [§5.18](05-wire-contract.md#518-fixed-values), not here.

| File | Key | Default |
| --- | --- | --- |
| Every file with `[orion]` | `backfill_window_s` | 30 (DAQ and CAN only; an error in any other role's file, §6.4) |
| Server | `heartbeat_stale_ms` | 5000: the component-`STALE` threshold ([§5.7.2](05-wire-contract.md#572-component-state)) |
| Server | `max_arm_ms` | 120000 |
| Server | `recording_retention_s` | 30 (§5.16) |
| Server | `history_s` | 600, which is also the minimum (§6.5) (*Considering*) |
| Server | `[server.pad_link] subscriber_cap_kbps` | 4000 (*Considering*, C-8) |
| CAN | `baud` | 115200 |
| CAN | `tx_board` | `"DAQ/GROUND"` |
| CAN | `default_stale_after_ms` | 2000; `state`, `commanded-state` and `board-status` channels 5000 ([§8.1.2](08-sources.md#812-reading) rule 5) [ADR-017] |
| CAN | `[[source.actuator]] confirm_settle_ms` | 200 [ADR-020] |
| CAN | `[[source.actuator]] confirm_timeout_ms` | 2000 (*proposed*) [ADR-020] |
| DAQ | `resolution_index`, `settling_us` | Unset: not written, so the device keeps its own default: resolution index 0 and settling 0 µs, both meaning "picked automatically" (*to confirm* against the T7 datasheet's stream registers) |
| DAQ | `[[source.channel]] enabled` | `true` |
| DAQ | `[[source.channel]] stale_after_ms` | `max(3 batch periods, 250 ms)` (§7.11) [ADR-017] |
| DAQ (mock) | `[source.mock] actual_rate_hz` | Unset: the configured `rate_hz` |
| DAQ (mock) | `[source.mock] seed` | Unset: a new random seed at each start, so runs differ (as for the fake source) |
| DAQ (mock) | `[source.channel.mock_signal]` | The scenario's signal for that channel; a channel the scenario doesn't name holds 0, with no noise (§6.12) |
| RLCS | `baud` | 115200 |
| Logger | `min_disk_free_mb` | 1024 |
| Replay | `speed` | 1.0 (*Considering*) |
| Omnibus adapter | `sub_port`, `pub_port` | 5076, 5075 (*Considering*) |
| Omnibus adapter | `component_prefix` | `"omnibus"` (*Considering*) |
| Omnibus adapter | `native_command_devices` | `[]`: no device is commanded natively, so the adapter commands every device (*Considering*) |
| Fake | `seed` | Unset: a new random seed at each start, so runs differ |
| Operations file | `default_ttl_ms` | 5000, which is also the maximum ([§5.10](05-wire-contract.md#510-commands-arming-and-raw-can), [§5.18](05-wire-contract.md#518-fixed-values)) [ADR-020, ADR-046] (*Considering*) |
| Operations file | `confirm_settle_ms` | 200 [ADR-020] |
| Operations file | `confirm_timeout_ms` | 2000 (*proposed*) [ADR-020] |

Keys with no default: `command_operators` (required in every server file, §6.5), `[logger] components` (required in every Logger file, §6.10) and `safe_state` (required on every actuator with `command = true`, §6.6).

<!-- refs:start -->
**References**

- **Decisions:** [ADR-002](10-decisions.md#adr-002-one-binary-the-role-is-a-subcommand), [ADR-003](10-decisions.md#adr-003-one-source-per-process), [ADR-025](10-decisions.md#adr-025-configuration)
- **Related sections:** [§5.1](05-wire-contract.md#51-conventions), [§7.4](07-source-runtime.md#74-starting-a-source), [§7.13](07-source-runtime.md#713-config-toolkit)
- **Tracker issues:** [#174](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/174) Config loader; [#92](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/92) DAQ config; [#132](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/132) CAN config (closed)
- **Code (universe):** [`areas/apps/orion/internal/config/config.go`](/areas/apps/orion/internal/config/config.go), [`areas/apps/orion/internal/config/config_test.go`](/areas/apps/orion/internal/config/config_test.go), [`areas/apps/orion/internal/canbridge/config.go`](/areas/apps/orion/internal/canbridge/config.go)
<!-- refs:end -->

## 6.3 Port grammar (sources)

`<scheme>:<rest>`. `source_type` comes from the scheme, in code.

| Scheme | Meaning | `source_type` |
|---|---|---|
| `usb:<VID>:<PID>:<serial>`, `/dev/...`, `COM4` | A real serial device | `CAN` / `RLCS` |
| `labjack:<model>:<transport>:<identifier>` | A real LabJack (`ANY:ANY` = the first T7 found; allowed, with a warning in an ops file, §6.7) | `DAQ` |
| `mock:<scenario>` | An in-process mock playing a declared scenario | `MOCK` (data `SIMULATED`; refused in ops) |
| `auto` | Pick the only USB-serial device plugged in | test mode only |

A bare `COMn` in an ops file is a warning, because Windows renumbers COM ports; use `usb:` instead.

`file:<path>` is not a source port. It's only `orion replay`'s input (`[replay] input`, §6.11), and replay registers as `REPLAY` because of its role, not a port. Every source check refuses it: `source.port: file: is for orion replay` [ADR-019].

<!-- refs:start -->
**References**

- **Decisions:** [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-025](10-decisions.md#adr-025-configuration), [ADR-027](10-decisions.md#adr-027-mocks), [ADR-031](10-decisions.md#adr-031-daq-specifics)
- **Requirements:** [ORN-SW-08](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-LOG-02](appendix-c-requirements.md#anyone-reviewing-a-test-event-history)
- **Related sections:** [§5.4](05-wire-contract.md#54-shared-types), [§6.12](#612-mock-scenarios-any-mock-source), [§8.5](08-sources.md#85-replay-orion-replay)
- **Tracker issues:** [#133](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/133) Link interface and serial link; [#147](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/147) mock: label; [#141](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/141) file: link replay; [#92](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/92) DAQ config
- **Code (universe):** [`areas/apps/orion/internal/canbridge/config.go`](/areas/apps/orion/internal/canbridge/config.go), [`areas/apps/orion/internal/canbridge/config_test.go`](/areas/apps/orion/internal/canbridge/config_test.go)
<!-- refs:end -->

## 6.4 `[orion]` (every source, the Omnibus adapter, the Logger and replay)

**How it works:** Every source, the Omnibus adapter, the Logger and replay have this table: where the server is, which mode they expect (it must match the server's), and, for the acked sources (DAQ and CAN), how long to keep unacknowledged data (`backfill_window_s`: positive, default 30). In any other role's file (RLCS, fake, Omnibus adapter, Logger, replay) `backfill_window_s` is an error: `orion.backfill_window_s: only for acked sources (daq, can)`. The Omnibus adapter has no backfill for any component, whatever its kind ([§8.6.2](08-sources.md#862-rules) rule 4).

```toml
[orion]
server = "http://egse.local:7400"   # the Orion Server
mode = "ops"                        # ops | test; must match the server
backfill_window_s = 30              # acked delivery (DAQ and CAN)
```

**Rule:** in every role's file, `server` MUST be an `http://<host>:<port>` URL. An `https://` URL is an error, because v1 connections have no TLS ([§5.1a](05-wire-contract.md#51a-transport) rules 2 and 3) [ADR-023].

**Also set by `server`:**

- **The time server:** the host in `server` (on the pad, the EGSE PC's chrony) is the one the process's clock offset is measured against ([§7.10](07-source-runtime.md#710-clock)) [ADR-014].
- **No DSCP key:** every Orion process marks its traffic `CS1`, a fixed value ([§5.18](05-wire-contract.md#518-fixed-values)), so there's nothing to configure or get out of step [ADR-041].

<!-- refs:start -->
**References**

- **Decisions:** [ADR-009](10-decisions.md#adr-009-one-versioned-contract-hello-first), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-025](10-decisions.md#adr-025-configuration)
- **Requirements:** [ORN-DAQ-01](appendix-c-requirements.md#daq-operator), [ORN-SW-10](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer)
- **Related sections:** [§5.2](05-wire-contract.md#52-connecting), [§5.6](05-wire-contract.md#56-components-api), [§5.16](05-wire-contract.md#516-backfill), [§6.15](#615-typed-config-per-role), [§7.6](07-source-runtime.md#76-delivery), [OQ-28](12-open-questions.md)
- **Tracker issues:** [#174](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/174) Config loader; [#92](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/92) DAQ config; [#132](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/132) CAN config (closed)
- **Code (universe):** [`areas/apps/orion/internal/canbridge/config.go`](/areas/apps/orion/internal/canbridge/config.go), [`areas/apps/orion/internal/canbridge/config_test.go`](/areas/apps/orion/internal/canbridge/config_test.go)
<!-- refs:end -->

## 6.5 Server

**How it works:** The server's file names it, sets the mode, lists which stations may command and arm and which components it expects, where it keeps its journals and logs, and how it treats the pad link. It's the only file that names the operations file: the server sends each source the operation definitions for its devices when it registers ([§5.6](05-wire-contract.md#56-components-api)), so CAN and Omnibus adapter files have no operations path, and Mission Control laptops never need a copy.

```toml
config_version = 1

[server]
id = "egse-main"
mode = "ops"
listen = "0.0.0.0:7400"
heartbeat_stale_ms = 5000                      # component STALE after this long with no health report
max_arm_ms = 120000
command_operators = ["mc-laptop-2-main", "mc-laptop-3-tel"]   # required in every server file; exact station IDs, or ["*"]
expect = ["can-injector", "can-upper", "daq-main", "can-ltt-1", "can-ltt-2", "rlcs"]
recording_retention_s = 30                     # backfill window for resuming Loggers (§5.16)
journal_dir = "/var/lib/orion/journal"         # command journal + event journal (shared writer)
log_dir = "/var/lib/orion/logs"                # shipped diagnostic logs, kept for the operations session
history_s = 600                                # per-channel history for GetHistory; 600 or more
state_file = "/var/lib/orion/latest.bin"       # latest values, restored as STALE after a restart
operations = "/etc/orion/operations.toml"      # the reviewed operations and subsystems file; sent to sources at Register

[server.pad_link]                              # ORN-SAFE-07; the DSCP marking is fixed (CS1), not a key
subscriber_cap_kbps = 4000                     # per subscriber across the pad link (configurable)
```

**`command_operators`:** the stations that may command, arm and force-disarm ([§5.10](05-wire-contract.md#510-commands-arming-and-raw-can)). Each entry is an exact station ID (the request's `operator_id`), or the list is exactly `["*"]`, meaning every station. There's no glob matching, and no implied "everyone": a test bench that wants every station writes `["*"]` on purpose [ADR-020].

**`heartbeat_stale_ms`:** the component-`STALE` threshold: a component with no health report for this long is `STALE` ([§5.7.2](05-wire-contract.md#572-component-state)) [ADR-015].

**`orion server --verify-config` checks:**

- `mode` is set;
- `command_operators` MUST be present in every server file, ops and test, whatever registers later (the check can't know which components will be commandable). Each entry MUST be a valid ID (§6.2), or the list MUST be exactly `["*"]`; `"*"` beside other entries, or a `*` inside an entry, is an error;
- `expect` IDs are valid (§6.2);
- `listen` parses;
- `heartbeat_stale_ms` and `max_arm_ms` are greater than 0;
- `history_s`, if set, is at least 600: a smaller value is an error, because a plot opened mid-test must reach back 10 minutes [ADR-039];
- `journal_dir`, `log_dir` and the directory of `state_file` exist and are writable (§6.2);
- there's no `[server.pad_link] dscp` key (an unknown key, §6.2);
- the operations file parses and passes its checks (§6.13); in particular, in ops it offers no operation that sends `ACTUATOR_CMD` for `OX_INJECTOR_VALVE`, `FUEL_INJECTOR_VALVE` or `IGNITION`.

<!-- refs:start -->
**References**

- **Decisions:** [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops), [ADR-015](10-decisions.md#adr-015-one-health-core-and-state-rules), [ADR-020](10-decisions.md#adr-020-commands), [ADR-025](10-decisions.md#adr-025-configuration), [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file), [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets), [ADR-039](10-decisions.md#adr-039-recent-history-and-persisted-latest-values), [ADR-040](10-decisions.md#adr-040-diagnostic-logs-shipped-to-the-server), [ADR-041](10-decisions.md#adr-041-pad-link-priority), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs)
- **Requirements:** [ORN-SAFE-07](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-SW-11](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-TEL-05](appendix-c-requirements.md#telemetry-operator), [ORN-LOG-01](appendix-c-requirements.md#anyone-reviewing-a-test-event-history), [LA-DAQ-01](appendix-c-requirements.md#daq-operator-and-chief-propulsion-engineer)
- **Related sections:** [§5.7.2](05-wire-contract.md#572-component-state), [§5.9](05-wire-contract.md#59-recording), [§5.10](05-wire-contract.md#510-commands-arming-and-raw-can), [§5.14](05-wire-contract.md#514-events), [§5.15](05-wire-contract.md#515-logs), [§6.13](#613-the-operations-file-operationstoml), [C-4](12-open-questions.md), [C-8](12-open-questions.md)
- **Tracker issues:** [#65](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/65) Telemetry Service; [#66](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/66) Command Service; [#62](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/62) Deployment
- **Code (universe):** [`areas/apps/orion/internal/server/doc.go`](/areas/apps/orion/internal/server/doc.go) (doc.go placeholder), [`areas/apps/orion/cmd/orion/main.go`](/areas/apps/orion/cmd/orion/main.go) (role stub)
<!-- refs:end -->

## 6.6 CAN source (`orion can`)

**Umbilical (EGSE PC):**

**How it works:** An umbilical source: which USB port, which boards' frames to turn into channels, which board commands are sent as (`tx_board`; the priority comes with each command from the app), and which actuators exist. The ox injector valve is listed for its status only; in operations it can never be commanded.

```toml
config_version = 1

[orion]
server = "http://127.0.0.1:7400"
mode = "ops"

[source]
type = "can"                         # must match the subcommand (orion can)
id = "can-injector"
connection = "UMBILICAL"            # UMBILICAL | LIVE_TELEMETRY | USB_DEBUG
port = "/dev/serial/by-id/usb-...-INJECTOR"
format = "usb"                      # the USB debug board protocol (the only v1 format)
baud = 115200
boards = ["INJECTOR/ROCKET"]        # boards whose frames make channels on this link
tx_board = "DAQ/GROUND"
default_stale_after_ms = 2000       # unconfigured default; state, commanded-state and board-status channels 5000; at least 100
log_dir = "/var/log/orion/canlog"   # raw log (.canlog); required for every CAN source; must be writable

[source.stale_after_ms]             # per-channel overrides, "device/channel"; each at least 100
"injector-rocket/board-status" = 5000

[[source.actuator]]
id = "ox-injector-valve"
rocketcan = "OX_INJECTOR_VALVE"
command = false                     # RLCS-owned: never commandable in ops (ORN-SAFE-06)

[[source.actuator]]
id = "canard-5v-output"             # the controls' external 5 V: enabled before launch, turned off in every abort
rocketcan = "CANARD_5V_OUTPUT"
command = true
critical = false                    # required when command = true
safe_state = "OFF"                  # required when command = true; every abort turns it off
confirm_settle_ms = 200             # default 200; always set per actuator from electrical's actuation latency
# confirm_timeout_ms = 2000         # optional; default 2000 (proposed)
```

Named operations (for example arming and disarming the altimeters) come from the shared operations file, which only the server loads. The server sends each CAN source the definitions for its devices when it registers, and the source checks them against its RocketCAN definitions ([§7.6](07-source-runtime.md#76-delivery) rule 6, §6.13). A CAN file has no operations key.

**LTT ground station (Mission Control laptop):**

**How it works:** One file per ground station. It's two-way (`LIVE_TELEMETRY`). Its actuators are status-only, and the operations it can run come from the shared operations file.

```toml
config_version = 1

[orion]
server = "http://egse.local:7400"
mode = "ops"

[source]
type = "can"                         # must match the subcommand (orion can)
id = "can-ltt-1"                    # one source per ground station (can-ltt-2 likewise)
connection = "LIVE_TELEMETRY"       # two-way
port = "usb:1209:0001:LTT1"
format = "usb"                      # the ground station's USB debug board
boards = ["INJECTOR/ROCKET", "POWER/ROCKET", "CANARD/ROCKET", "GPS/ROCKET"]
log_dir = "~/OrionLogs/canlog"      # raw log (.canlog); required. Also keeps LTT frames from a pad-link drop
                                    # longer than the 30 s backfill window

[[source.actuator]]
id = "ox-injector-valve"            # status device; it may share the umbilical's id
rocketcan = "OX_INJECTOR_VALVE"
command = false                     # RLCS-owned; LTT operations come from the operations file, routed with `via`
```

**Desk board (started by the Launch App's backend in local mode, or by hand):**

**How it works:** A USB debug board on a desk, two-way like every connection. Here it runs against a local test-mode server, so raw sends are allowed too. `port = "auto"` picks the only USB-serial device plugged in.

```toml
config_version = 1

[orion]
server = "http://127.0.0.1:7400"
mode = "test"

[source]
type = "can"                         # must match the subcommand (orion can)
id = "can-desk"
connection = "USB_DEBUG"            # two-way; same rules as every route
port = "auto"
format = "usb"
boards = ["INJECTOR/ROCKET"]
log_dir = "~/OrionLogs/canlog"      # raw log (.canlog); required for every CAN source
```

**`orion can --verify-config` checks:**

- `[source] type` is `can` (checked first; §6.2);
- `config_version = 1`; unknown keys are errors (§6.2);
- `[orion]` has `server`, an `http://` URL with a port (§6.4; it may be left out with `--console`), and `mode`, which is `ops` or `test`; a missing or unknown mode is an error, and the ops checks below still apply to it (§5.4);
- `id` is a valid ID (§6.2);
- `connection` is `UMBILICAL`, `LIVE_TELEMETRY` or `USB_DEBUG`;
- `port` is one of the §6.3 forms; `format` is present for serial, `auto` and `mock:` ports, and is `usb` (the only v1 format);
- a `file:` port is an error: `source.port: file: is for orion replay` (§6.3);
- `log_dir` is set, exists and is writable (§6.2): every CAN source keeps its own raw log. If it stops being writable while the source runs, the source keeps reading and still accepts commands, and shows `DEGRADED` (reason `LOG_UNWRITABLE`) with a warning; every frame it writes is still journalled by the server ([§8.1](08-sources.md#81-can-source-orion-can)) [ADR-038];
- `backfill_window_s` is positive (default 30);
- a `mock:` or `auto` port is refused in ops;
- a bare `COMn` port in ops is a warning (§6.3);
- `[[source.mock_fault]]` only with a `mock:` port, each with `for_s` present or absent as its kind requires (§6.12);
- in ops, no actuator with `command = true` may be `OX_INJECTOR_VALVE`, `FUEL_INJECTOR_VALVE` or `IGNITION` (operations are checked with the server's file, §6.13, and again by the source when it receives them at registration);
- `command = true` requires `critical` and `safe_state`; `confirm_settle_ms` (default 200 ms) and `confirm_timeout_ms` (default 2000 ms, *proposed*) are optional and can always be set per actuator;
- **staleness:** `default_stale_after_ms` and every `[source.stale_after_ms]` value MUST be at least 100 ms. Override keys name channels the source only discovers at run time, so `--verify-config` can't check them: a key that matches no channel within 10 minutes of the source starting gives a warning in the diagnostic log ([§8.1.2](08-sources.md#812-reading));
- `rocketcan` must be a real `actuator_id`, `boards` real board/instance pairs, and `safe_state` in `actuator_state`;
- each `rocketcan` name MUST appear in at most one `[[source.actuator]]` in the file, so every `ACTUATOR_STATUS` frame maps to one actuator device ([§8.1.2](08-sources.md#812-reading) rule 2);
- `tx_board` is not listed in `boards`.

<!-- refs:start -->
**References**

- **Decisions:** [ADR-003](10-decisions.md#adr-003-one-source-per-process), [ADR-005](10-decisions.md#adr-005-ltt-ground-stations-are-radios-plus-usb-debug-boards-two-way-one-source-each), [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops), [ADR-008](10-decisions.md#adr-008-usb-debug-connections-are-two-way-under-the-same-rules-as-every-route), [ADR-017](10-decisions.md#adr-017-staleness-defaults), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-020](10-decisions.md#adr-020-commands), [ADR-021](10-decisions.md#adr-021-ltt-is-two-way-command-routes-the-operator-picks), [ADR-025](10-decisions.md#adr-025-configuration), [ADR-038](10-decisions.md#adr-038-transmitted-frames-are-logged), [ADR-047](10-decisions.md#adr-047-the-app-sets-the-can-priority-the-can-source-sends-it-as-given)
- **Requirements:** [ORN-SAFE-06](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-AV-02](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers), [ORN-TEL-01](appendix-c-requirements.md#telemetry-operator), [ORN-SAFE-04](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder)
- **Related sections:** [§5.10](05-wire-contract.md#510-commands-arming-and-raw-can), [§6.12](#612-mock-scenarios-any-mock-source), [§8.1](08-sources.md#81-can-source-orion-can), [§8.1.1](08-sources.md#811-connections), [§8.1.2](08-sources.md#812-reading)
- **Tracker issues:** [#132](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/132) CAN config (closed); [#135](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/135) Naming and catalog; [#149](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/149) Binder; [#131](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/131) Bench bridge
- **Code (universe):** [`areas/apps/orion/internal/canbridge/config.go`](/areas/apps/orion/internal/canbridge/config.go), [`areas/apps/orion/internal/canbridge/config_test.go`](/areas/apps/orion/internal/canbridge/config_test.go), [`areas/apps/orion/internal/config/config.go`](/areas/apps/orion/internal/config/config.go), [`areas/apps/orion/configs/bench.toml`](/areas/apps/orion/configs/bench.toml)
<!-- refs:end -->

## 6.7 DAQ source (`orion daq`)

**How it works:** One file per LabJack. `[source]` says which LabJack (`port`), the DAQ's one device ID, the scan rate and how many scans each read returns. Then one `[[source.channel]]` block per LabJack input: its ID and name, which input and wiring, its range, and how to turn a voltage reading into psi, lbf or degC. These blocks *are* the DAQ's catalog: it never sends a `CatalogUpdate`, so a config change means a restart.

```toml
config_version = 1

[orion]
server = "http://127.0.0.1:7400"
mode = "ops"
backfill_window_s = 30              # acked delivery: keep unacknowledged batches 30 s (default)

[source]
type = "daq"                        # must match the subcommand (orion daq)
id = "daq-main"
port = "labjack:T7:ANY:ANY"         # labjack:<model>:<transport>:<identifier>; ANY:ANY = the first T7 found, as in Omnibus
                                    # (a warning in ops; the serial actually opened shows in status)
device = "labjack-t7"               # the DAQ's one device ID
rate_hz = 1000                      # requested scan rate; the device reports the actual one
batch_size = 25                     # scans per read = samples per channel per batch
# resolution_index = 0              # optional; unset = not written (LJM default), as in Omnibus
# settling_us = 0                   # optional; unset = not written, as in Omnibus

[[source.channel]]                  # one block per LabJack input
id = "opt-301-ox-tank"              # kebab(name): the Omnibus adapter's ID for this channel, so keys survive the cutover
name = "[OPT-301] Ox Tank"          # becomes display_name; the label in Omnibus's pad config
input = "AIN70"
wiring = "differential"             # single_ended | differential (T7 native pairs, or the Mux80 table); AIN70 with its Mux80 pair
input_range_v = 10.0                # T7: 10, 1, 0.1 or 0.01
range = [0.0, 1015.0]               # optional: a value outside it gets an OUT_OF_RANGE problem (70 bar)

[source.channel.calibration]        # belongs to the [[source.channel]] just above it
type = "linear"
slope = 203.0532                    # Kulite, 0–70 bar over 0–5 V, in psi (70 / 5 × 14.5038), as in Omnibus
offset = 0.0                        # zero is a valid coefficient; a missing one is an error
unit = "psi"

[[source.channel]]
id = "opt-101-ox-fill"
name = "[OPT-101] Ox Fill"
input = "AIN85"
wiring = "single_ended"
input_range_v = 10.0

[source.channel.calibration]
type = "linear"
slope = 1875.0                      # 4–20 mA over 100 Ω, 0–3000 psi (3000 / 0.016 / 100), as in Omnibus
offset = -750.0
unit = "psi"

[[source.channel]]
id = "example-thermistor"           # illustrative: shows the thermistor type (today's pad config has no thermistor)
name = "Example thermistor"
input = "AIN4"
wiring = "single_ended"
input_range_v = 10.0
stale_after_ms = 1000               # optional per-channel override; default max(3 batch periods, 250 ms) (§7.11)

[source.channel.calibration]
type = "thermistor"                 # the unit is always degC
supply_voltage_v = 5.0
series_resistance_ohm = 10000.0
beta_k = 3434.0
r_inf_ohm = 0.099524

[[source.channel]]
id = "spare-ain6"
name = "Spare AIN6"
input = "AIN6"
wiring = "single_ended"
input_range_v = 10.0
enabled = false                     # checked, but not in the scan list or the catalog

[source.channel.calibration]
type = "linear"
slope = 1.0
offset = 0.0
unit = "V"
```

**Calibration types** (the two curves Omnibus uses; arbitrary expressions are never evaluated) [ADR-031]:

| `type` | Fields (all required, finite) | Value from the voltage reading `v` | Unit |
| --- | --- | --- | --- |
| `linear` | `slope`, `offset`, `unit` | `slope × v + offset` | `unit`, from the unit list (§5.11) |
| `thermistor` | `supply_voltage_v`, `series_resistance_ohm`, `beta_k`, `r_inf_ohm` | `R = (supply − v) / (v / series)`, then `T = beta / ln(R / r_inf) − 273.15` (Omnibus's formula and divider orientation, unchanged) | Always `degC` |

What a calibration does when it can't give a real number is in [§8.2](08-sources.md#82-daq-source-orion-daq) rule 3.

**Mock and bench files** (test mode only):

```toml
# mock-daq.toml: the same channel blocks as daq-main.toml; voltage readings are generated, then go through the real calibration
config_version = 1
[orion]
server = "http://127.0.0.1:7400"
mode = "test"
[source]
type = "daq"
id = "mock-daq"
port = "mock:cold-flow"             # refused in ops; mock signals and faults in §6.12
device = "labjack-t7"
rate_hz = 1000
batch_size = 25
# [[source.channel]] blocks as above, each with an optional [source.channel.mock_signal]

# daq-bench.toml: any T7 on the desk, against a bench (test-mode) server
config_version = 1
[orion]
server = "http://127.0.0.1:7400"
mode = "test"
[source]
type = "daq"
id = "daq-bench"
port = "labjack:T7:ANY:ANY"
device = "labjack-t7"
rate_hz = 1000
batch_size = 25
# [[source.channel]] blocks as above
```

**`orion daq --verify-config` checks** (offline; never opens the LabJack or loads LJM):

- `[source] type` is `daq` (checked first; §6.2);
- `config_version = 1`; unknown keys at any level are errors, with their path and the allowed choices (§6.2);
- `[orion]`: `server` is an `http://` URL with a port, and `https://` is an error (§6.4; `server` may be left out with `--console`); `mode` is `ops` or `test`; `backfill_window_s` is positive (default 30). One `[source]` per file: one DAQ source per LabJack;
- `port` is `labjack:<model>:<transport>:<identifier>` or `mock:<scenario>`. `model` is `T7` in v1; `transport` is `USB`, `ETHERNET`, `WIFI` or `ANY`; `identifier` is `ANY` or a serial number or IP address (if set, LJM opens only that LabJack). A `mock:` port is refused in ops. A `file:` port is an error: `source.port: file: is for orion replay` (§6.3);
- **stream:** `rate_hz > 0`; `batch_size` is a positive integer. The batch period `batch_size / rate_hz` gives a warning above 100 ms, an error above 500 ms (live data would be half a second behind), and a warning below 10 ms (more than 100 batches a second). Scale `batch_size` with `rate_hz` to keep about 25 to 50 batches a second, for example 25 at 1 kHz and 125 at 5 kHz. `rate_hz` × enabled channels above the T7's stream limit for the chosen ranges is a warning (the device's own check at stream start is final). `resolution_index` and `settling_us` are optional, and 0 or more when set;
- **IDs:** `id`, `device` and every channel `id` are valid IDs (§6.2), and channel IDs are unique within the file. A channel whose `id` isn't `kebab(name)` gives a warning: its key won't match the Omnibus adapter's at cutover (below);
- **`ANY`:** a `labjack:` port with `ANY` as its transport or identifier gives a warning in an ops file: after a reconnect, LJM may open a different T7. It stays allowed, as in Omnibus; the serial number actually opened is shown in the component's status, and a change between opens posts a warning event ([§8.2](08-sources.md#82-daq-source-orion-daq));
- **inputs:** a valid T7 name (`AIN0` to `AIN13`, plus the Mux80 names in Omnibus's table). No input is used twice among enabled channels, counting the negative side of differential pairs;
- **wiring:** `single_ended` or `differential`. Differential uses a T7 native pair (even `AIN`*n* with *n*+1) or a Mux80 pair; anything else is refused [ADR-031];
- **input range:** `10`, `1`, `0.1` or `0.01`;
- **calibration:** `type` is `linear` or `thermistor`. Every field for that type is present (zero allowed) and finite, and no field from the other type is present. `linear` needs a `unit` from the unit list (§5.11); `thermistor` needs every parameter > 0;
- **range:** if set, `min < max`;
- **staleness:** `stale_after_ms`, if set, is at least one batch period;
- `mock_signal` and `[[source.mock_fault]]` only with a `mock:` port, each with `for_s` present or absent as its kind requires (§6.12);
- **disabled channels** (`enabled = false`) are checked by every rule above except the duplicate-input rule, then left out of the scan list and the catalog.

**Units and keys:** `unit` is a string from the unit list (§5.11), and anything else is an error; a new unit means adding it to the list. The list is binding: the server also refuses an unlisted unit from a native source (`UNLISTED_UNIT`, [§5.11](05-wire-contract.md#511-units)). If a channel's physical meaning changes (a different sensor on the same input), give it a new `id`: channel keys are never renamed [ADR-016].

**Channel IDs at cutover:** each channel's `id` MUST be the ID the Omnibus adapter gives that channel: `kebab()` of its Omnibus label ([§8.6.1](08-sources.md#861-mapping)), which the migration script below also copies into `name`. So only the component part of each key changes when `daq-main` replaces the adapter (`omnibus-daq-ljm/labjack-t7/opt-301-ox-tank` → `daq-main/labjack-t7/opt-301-ox-tank`), and saved layouts and plots keep working. A test compares the native file's channel IDs with the adapter's for the same Omnibus `config.py`; `--verify-config` warns about any `id` that isn't `kebab(name)` [ADR-016, ADR-044].

**Migrating from Omnibus's `config.py`:** a one-off script (a developer tool, not shipped) imports an Omnibus `config.py`, calls `setup()`, and writes its sensors out as `[[source.channel]]` blocks for a person to review:

- `name` → `name`, with `kebab(name)` as the `id` (the adapter's ID, above);
- `channel` → `input`; `input_range` → `input_range_v`; `Connection.SINGLE`/`DIFFERENTIAL` → `wiring`;
- `LinearCalibration(slope, offset, unit)` → the numbers it computes, with the original Python expression (for example `1/100*1450/0.016`) kept as a TOML comment;
- `ThermistorCalibration(V, R, B, r_inf)` → `thermistor`;
- `SCAN_RATE` / `SCANS_PER_READ` → `rate_hz` / `batch_size`.

<!-- refs:start -->
**References**

- **Decisions:** [ADR-003](10-decisions.md#adr-003-one-source-per-process), [ADR-011](10-decisions.md#adr-011-string-units-from-one-list), [ADR-012](10-decisions.md#adr-012-per-value-problems-enums-start-at-zero), [ADR-016](10-decisions.md#adr-016-catalog-names), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-031](10-decisions.md#adr-031-daq-specifics)
- **Requirements:** [ORN-DAQ-01](appendix-c-requirements.md#daq-operator), [ORN-DAQ-02](appendix-c-requirements.md#daq-operator)
- **Related sections:** [§6.15](#615-typed-config-per-role), [§8.2](08-sources.md#82-daq-source-orion-daq), [§8.2.1](08-sources.md#821-changes-from-the-daq-source-and-data-schema)
- **Tracker issues:** [#92](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/92) DAQ config; [#173](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/173) DAQ config.py migration
- **Code (universe):** [`areas/apps/orion/cmd/orion/main.go`](/areas/apps/orion/cmd/orion/main.go) (role stub)
<!-- refs:end -->

## 6.8 RLCS source (`orion rlcs`)

**How it works:** Just the port: RLCS's packet layout is fixed in code, and the source only reads.

```toml
config_version = 1

[orion]
server = "http://egse.local:7400"
mode = "ops"

[source]
type = "rlcs"                        # must match the subcommand (orion rlcs)
id = "rlcs"
port = "usb:2341:0043:RLCS1"        # the clientside box (115200 baud, 'W…R' packets)
baud = 115200
# Read-only: no commands, no switch → CAN path (ORN-SAFE-06) [ADR-006]
```

**`orion rlcs --verify-config` checks:**

- `[source] type` is `rlcs` (checked first; §6.2);
- `config_version = 1`; unknown keys are errors (§6.2);
- `[orion]` has `server`, an `http://` URL with a port (§6.4; it may be left out with `--console`), and `mode`, which is `ops` or `test`; a missing or unknown mode is an error (§5.4);
- `backfill_window_s` is an error: `orion.backfill_window_s: only for acked sources (daq, can)` (§6.4);
- `id` is a valid ID (§6.2);
- `port` is one of the §6.3 forms; a `file:` port is an error: `source.port: file: is for orion replay` (§6.3);
- a `mock:` or `auto` port is refused in ops, and a bare `COMn` port in ops is a warning (§6.3);
- `[[source.mock_fault]]` only with a `mock:` port, each with `for_s` present or absent as its kind requires (§6.12).

<!-- refs:start -->
**References**

- **Decisions:** [ADR-003](10-decisions.md#adr-003-one-source-per-process), [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-025](10-decisions.md#adr-025-configuration)
- **Requirements:** [ORN-SAFE-06](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-RLCS-01](appendix-c-requirements.md#control-rlcs-operator)
- **Related sections:** [§6.4](#64-orion-every-source-the-omnibus-adapter-the-logger-and-replay), [§8.3](08-sources.md#83-rlcs-source-orion-rlcs)
- **Tracker issues:** [#69](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/69) RLCS Integration
- **Code (universe):** [`areas/apps/orion/cmd/orion/main.go`](/areas/apps/orion/cmd/orion/main.go) (role stub)
<!-- refs:end -->

## 6.9 Fake source (`orion fake`)

**How it works:** Random numbers on one channel, with an optional seed for repeatable tests. Its data is marked `SIMULATED`, and an ops server refuses it, so the fake source only runs against a test-mode server.

```toml
config_version = 1

[orion]
server = "http://127.0.0.1:7400"
mode = "test"

[source]
type = "fake"                        # must match the subcommand (orion fake)
id = "fake-source"
channel_id = "random-value"
rate_hz = 10
seed = 1                            # optional, for repeatable tests
```

**`orion fake --verify-config` checks:**

- `[source] type` is `fake` (checked first; §6.2);
- `config_version = 1`; unknown keys are errors (§6.2);
- `[orion]` has `server`, an `http://` URL with a port (§6.4; it may be left out with `--console`), and `mode`, which is `ops` or `test`; a missing or unknown mode is an error (§5.4);
- `backfill_window_s` is an error: `orion.backfill_window_s: only for acked sources (daq, can)` (§6.4);
- `mode = "ops"` MUST be an error: fake data is `SIMULATED`, and an ops server refuses it [ADR-027];
- `id` and `channel_id` are valid IDs (§6.2);
- `rate_hz > 0`;
- `seed` is optional; unset means a new random seed at each start (§6.2).

<!-- refs:start -->
**References**

- **Decisions:** [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime), [ADR-027](10-decisions.md#adr-027-mocks)
- **Requirements:** [ORN-SW-08](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer)
- **Related sections:** [§6.4](#64-orion-every-source-the-omnibus-adapter-the-logger-and-replay), [§7.3](07-source-runtime.md#73-writing-a-driver), [§8.4](08-sources.md#84-fake-source-orion-fake)
- **Tracker issues:** [#60](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/60) API & Component Prototype
- **Code (universe):** [`areas/apps/orion/internal/fakesource/doc.go`](/areas/apps/orion/internal/fakesource/doc.go) (doc.go placeholder), [`areas/apps/orion/cmd/orion/main.go`](/areas/apps/orion/cmd/orion/main.go) (role stub)
<!-- refs:end -->

## 6.10 Logger (`orion logger`)

**How it works:** Where to write, which components to record, and when to warn about disk space. There's one Logger on the EGSE PC and one inside each Launch App (its backend runs it), and both record everything, so `components` is `["*"]` in operations.

```toml
config_version = 1

[orion]
server = "http://egse.local:7400"
mode = "ops"

[logger]
id = "logger-mc-1"
dir = "~/OrionLogs"
components = ["*"]                  # required: exact component IDs, or ["*"] for everything
min_disk_free_mb = 2048             # default 1024; below it the Logger keeps writing and warns
```

**`min_disk_free_mb`:** below this much free space the Logger keeps writing, and shows it in its status with a warning; it never stops recording by choice ([§9.4](09-clients.md#94-logger-orion-logger)) [ADR-019].

**`orion logger --verify-config` checks:**

- `config_version = 1`; unknown keys are errors (§6.2);
- `[orion]` has `server`, an `http://` URL with a port (§6.4), and `mode`, which is `ops` or `test`; `backfill_window_s` is an error (§6.4);
- `[logger] id` is a valid ID, and `dir` is set, exists and is writable (§6.2);
- `min_disk_free_mb`, if set, is greater than 0;
- `components` MUST be present: each entry a valid component ID (§6.2), or the list exactly `["*"]`, meaning every component. An empty list, `"*"` beside other entries, or a `*` inside an entry is an error. Nothing is implied: a Logger that records everything says so [ADR-019];

<!-- refs:start -->
**References**

- **Decisions:** [ADR-007](10-decisions.md#adr-007-launch-app-a-dumb-electron-app-with-a-bundled-go-backend), [ADR-019](10-decisions.md#adr-019-recording-and-replay)
- **Requirements:** [ORN-DAQ-05](appendix-c-requirements.md#daq-operator)
- **Related sections:** [§5.9](05-wire-contract.md#59-recording), [§6.4](#64-orion-every-source-the-omnibus-adapter-the-logger-and-replay), [§9.4](09-clients.md#94-logger-orion-logger)
- **Tracker issues:** [#71](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/71) Logging Service & Format
- **Code (universe):** [`areas/apps/orion/cmd/orion/main.go`](/areas/apps/orion/cmd/orion/main.go) (role stub)
<!-- refs:end -->

## 6.11 Replay (`orion replay`)

**How it works:** What to play back and how fast. Replay only runs against a test-mode server. It's the only replay in Orion: `file:` appears only here, as its input, and no source takes it as a port (§6.3).

```toml
config_version = 1

[orion]
server = "http://127.0.0.1:7400"
mode = "test"

[replay]
input = "file:~/OrionLogs/2026-12-05-cold-flow"   # a Logger recording or a .canlog
speed = 1.0
```

```toml
# replaying a .canlog: name the CAN source file that recorded it
[replay]
input = "file:~/OrionLogs/canlog/can-ltt-1-2026-12-05.canlog"
can_config = "~/OrionConfigs/can-ltt-1.toml"      # the original orion can file: boards and actuators, for channel names
```

**`can_config`:** a `.canlog` holds raw frames only, so replay names its channels from the CAN source file that recorded it, using the same naming as that source ([§8.1.2](08-sources.md#812-reading)). Replay also publishes the raw frames to the CAN log view ([§8.5](08-sources.md#85-replay-orion-replay)) [ADR-019].

**`orion replay --verify-config` checks:**

- `config_version = 1`; unknown keys are errors (§6.2);
- `[orion]` has `server`, an `http://` URL with a port (§6.4), and `mode`; `backfill_window_s` is an error (§6.4);
- `mode = "ops"` MUST be an error: replay data is `SIMULATED`, and an ops server refuses it [ADR-019, ADR-027];
- `[replay] input` is `file:<path>` (§6.3), and the path exists;
- `can_config` is required when `input` is a `.canlog`, and an error otherwise; the file it names MUST decode as an `orion can` file whose `boards` and `[[source.actuator]]` blocks pass their checks (§6.6). Its server, mode and paths aren't checked, since replay doesn't connect or write with them;
- `speed`, if set, is greater than 0.

<!-- refs:start -->
**References**

- **Decisions:** [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-027](10-decisions.md#adr-027-mocks)
- **Requirements:** [ORN-LOG-02](appendix-c-requirements.md#anyone-reviewing-a-test-event-history), [ORN-SAFE-01](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder)
- **Related sections:** [§6.3](#63-port-grammar-sources), [§6.4](#64-orion-every-source-the-omnibus-adapter-the-logger-and-replay), [§8.5](08-sources.md#85-replay-orion-replay)
- **Tracker issues:** [#72](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/72) Replay Service; [#141](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/141) file: link replay
- **Code (universe):** [`areas/apps/orion/cmd/orion/main.go`](/areas/apps/orion/cmd/orion/main.go) (role stub)
<!-- refs:end -->

## 6.12 Mock scenarios (any `mock:` source)

Faults use one vocabulary for every source:

**How it works:** Each fault says what goes wrong (`kind`), when (`at_s`) and for how long (`for_s`). The same words work for every mock source.

```toml
[[source.mock_fault]]
kind = "link_down"                  # link_down | silence | stall | device_restart | corrupt | withhold_confirmation
at_s = 120                          # + source-specific kinds (DAQ: skipped_scans, short_read, voltage_reading, no_ljm)
for_s = 35
```

`[[source.mock_fault]]` is refused on any port that isn't `mock:`. Every role that accepts a `mock:` port (`can`, `daq` and `rlcs`) MUST accept `[[source.mock_fault]]` on it, so failures can be added to any mock (§6.12.1) [ADR-027].

**Which faults take `for_s`:** a fault either lasts or happens once, and `for_s` has no default. `--verify-config` MUST check it:

| Kind | Lasts or once | `for_s` | What happens |
| --- | --- | --- | --- |
| `link_down` | Lasts | Required, > 0 | The hardware link is gone from `at_s` for `for_s` |
| `silence` | Lasts | Required, > 0 | The link stays up but sends nothing |
| `stall` | Lasts | Required, > 0 | Reads fall behind; on a DAQ mock the LJM backlog rises to `peak_scans` and back to 0 |
| `corrupt` | Lasts | Required, > 0 | What arrives is corrupted (bad frames, a bad board status) |
| `withhold_confirmation` | Lasts | Required, > 0 | Commandable actuators don't report their new state |
| `voltage_reading` (DAQ) | Lasts | Required, > 0 | `channel` reads `value` |
| `device_restart` | Once | Refused | The device restarts at `at_s` |
| `skipped_scans` (DAQ) | Once | Refused | The read at `at_s` has `scans` skipped scans |
| `short_read` (DAQ) | Once | Refused | The read at `at_s` returns `scans` fewer scans |
| `no_ljm` (DAQ) | From `at_s` to the end of the run | Refused | LJM can't be loaded, so the device can't be opened; the server connection stays up |

**DAQ specifics:** the earlier DAQ fault names `unplug` and `backlog` are `link_down` and `stall` here. On a DAQ mock, `stall` takes `peak_scans`: the LJM backlog rises to it and back to 0 over `for_s`. `no_ljm` (no fields other than `at_s`) means the device can't be opened at all ("libLabJackM not found"), from `at_s` to the end of the run; the server connection stays up.

**Mock confirmations:** a mock device reports the state a command asks for (an actuator's new state, an altimeter's arm state) `confirm_settle_ms` + 50 ms after the write (250 ms with the default), so commands confirm in mock tests. `withhold_confirmation` suppresses that report, to test `UNCONFIRMED` (reason `NO_CONFIRMATION`, [§5.10](05-wire-contract.md#510-commands-arming-and-raw-can)).

**Mock signals** (DAQ mocks) [ADR-027]:

- **Units:** a signal is written in the channel's unit (`psi`, `lbf`, `degC`, …), not in voltage readings. The mock turns it back into a voltage reading through the inverse of the channel's calibration, and the real calibration then runs on that reading, so the calibration code is tested too.
- **Precedence:** the shared scenario (`mock:<scenario>`, §6.12.1) defines each channel's signal. A channel's own `[source.channel.mock_signal]` overrides the scenario's. A channel that neither names holds 0, with no noise (spares).

<!-- refs:start -->
**References**

- **Decisions:** [ADR-020](10-decisions.md#adr-020-commands), [ADR-025](10-decisions.md#adr-025-configuration), [ADR-027](10-decisions.md#adr-027-mocks)
- **Requirements:** [ORN-SW-08](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer)
- **Related sections:** [§7.16](07-source-runtime.md#716-mocks-and-faults), [§7.17](07-source-runtime.md#717-test-patterns)
- **Tracker issues:** [#155](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/155) DAQ mock LabJack; [#169](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/169) DAQ mock fault flags; [#142](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/142) CAN mock hardware; [#145](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/145) CAN mock fault flags
- **Code (universe):** [`areas/apps/orion/internal/mockfault/doc.go`](/areas/apps/orion/internal/mockfault/doc.go) (doc.go placeholder)
<!-- refs:end -->


### 6.12.1 The shared `cold-flow` scenario

**How it works:** One scenario, `mock:cold-flow`, is the shared fixture for server, Launch App, DAQms and Data Studio tests [ADR-027]. Each mock is the real source on a `mock:` port, so only the data is fake. Mocks run only against a `test` server, and everything they publish is `SIMULATED`.

| Mock | Simulates | Rate | Channels and commands |
| --- | --- | --- | --- |
| `mock-daq` | The LabJack T7 on the pad (`orion daq`, `port = "mock:cold-flow"`) | 1 kHz, in 25-sample batches (40 per second) | 8 channels (below). No commands |
| `mock-can` | The injector umbilical (`orion can`, `port = "mock:cold-flow"`) | About 200 frames/s | Injector PTs (raw counts), the injector valve's reported state, the altimeters' arm state, the external 5 V state, board status. Commands: `arm` and `disarm` on the altimeters, `set-state` on `canard-5v-output`. The injector valve is read-only (RLCS owns it) |
| `mock-rlcs` | The RLCS v3 clientside (`orion rlcs`) | 10 Hz | The §8.3 channels. Read-only: no commands |

Failures are added to any of them with `[[source.mock_fault]]` (above). Recorded data is replayed with `orion replay` (§6.11), not with a mock.

**`mock-daq` channels** (device `labjack-t7`; the sensors in Omnibus's pad config, following a cold-flow fill; spare inputs are disabled):

| Channel | Unit | Signal |
| --- | --- | --- |
| `opt-301-ox-tank` | `psi` | Rises from 0 to 650 over 60 s while filling, holds ±5, then falls to 0 over 10 s at the flow |
| `fpt-301-fuel-tank` | `psi` | Tracks `opt-301-ox-tank` within ±10 |
| `cdpt-401-co2-fill` | `psi` | Equal to `opt-301-ox-tank` ±5 while filling, then 0 |
| `npt-201-n2-fill` | `psi` | Holds at 250, ±5 |
| `npt-202-pneumatics` | `psi` | Holds at 100, ±5 |
| `opt-101-ox-fill` | `psi` | Holds at 0 (no nitrous in a cold flow) |
| `flow-101-flowmeter` | `kg/s` | Holds at 0 (not modelled) |
| `anemometer` | `m/s` | Holds at 3, ±1 |

**`mock-can` channels:**

| Channel | Column | Unit | Signal |
| --- | --- | --- | --- |
| `injector-rocket/pt-channel-1` | numbers | `counts` | Tracks `opt-301-ox-tank` × 4/3 with a 5 ms lag, at 100 Hz |
| `injector-rocket/pt-channel-2` | numbers | `counts` | Holds at 660, at 100 Hz |
| `ox-injector-valve/state` | enums (`ON`, `OFF`, `UNK`, `ILLEGAL`) | | `OFF`, at 1 Hz (read-only: RLCS owns the valve) |
| `arming-ra-raven/alt-arm-status`, `arming-ra-stratologger/alt-arm-status` | enums (`ARMED`, `DISARMED`) | | `DISARMED` at 1 Hz; after an `arm` or `disarm`, the new state `confirm_settle_ms` + 50 ms later (250 ms by default) |
| `canard-5v-output/state` | enums (`ON`, `OFF`, `UNK`, `ILLEGAL`) | | `OFF` until a `set-state` command, then the new state `confirm_settle_ms` + 50 ms later; at 1 Hz and on every change |
| `canard-5v-output/commanded-state` | enums | | The last commanded state, at 1 Hz |
| `injector-rocket/board-status` | texts | | `NOMINAL` at 1 Hz; a `corrupt` or source-specific fault can change it (for example `5V_OVER_VOLT`) |

<!-- refs:start -->
**References**

- **Decisions:** [ADR-027](10-decisions.md#adr-027-mocks)
<!-- refs:end -->

## 6.13 The operations file (`operations.toml`)

One reviewed file, owned with the subsystem leads [ADR-035]. It defines the subsystems and the named operations. Only the server loads it (its `operations` key, §6.5). When a source registers, the server sends it the typed definitions of the operations for its devices; the source checks them against its own RocketCAN definitions and refuses the registration (`OPERATIONS_MISMATCH`) if one doesn't match ([§5.6](05-wire-contract.md#56-components-api), [§7.6](07-source-runtime.md#76-delivery) rule 6). So there's one copy, checked where it's used, and no source file names it.

**How it works:** Subsystems group devices. Each operation says which devices it applies to, which RocketCAN message and fields it sends, which channel and value prove it worked, and whether it needs arming or a deliberate click.

```toml
config_version = 1

[[subsystem]]
id = "remote-arming"
devices = ["arming-ra-raven", "arming-ra-stratologger"]

[[operation]]
id = "disarm"                       # operation name apps call
display_name = "Disarm altimeter"
devices = ["arming-ra-raven", "arming-ra-stratologger"]
message = "ALT_ARM_CMD"             # RocketCAN message (illustrative fields)
fields = { ALT_ARM_STATE = "DISARMED" }
metadata_from = "device"            # which altimeter: from the target device
confirms_via = "alt-arm-status"     # required: channel on the same device that proves it worked
confirm_value = "DISARMED"          # the value it must show (or state_param: the param that carries it)
critical = false                    # disarming is the safe direction
sensitive = true                    # apps require hold-to-confirm (LA-ALL-05)
default_ttl_ms = 5000               # default 5000, also the maximum
# confirm_settle_ms = 200           # optional; default 200
# confirm_timeout_ms = 2000         # optional; default 2000 (proposed)

[[operation]]
id = "arm"
display_name = "Arm altimeter"
devices = ["arming-ra-raven", "arming-ra-stratologger"]
message = "ALT_ARM_CMD"             # RocketCAN message (illustrative fields)
fields = { ALT_ARM_STATE = "ARMED" }
metadata_from = "device"
confirms_via = "alt-arm-status"
confirm_value = "ARMED"
critical = true                     # arming needs the station's arm
sensitive = true
```

**`--verify-config` checks:**

- every message, field and value exists in RocketCAN;
- **confirmation:** every operation MUST have `confirms_via`, so its outcome can be confirmed (ORN-SAFE-05, ORN-GNC-01, ORN-PAY-01, LA-GNC-02, LA-TEL-05); an operation without it is an error. It MUST also have `confirm_value` (the value `confirms_via` must show), or `state_param` (the parameter whose value it must show), or both, in which case `confirm_value` is used. `set-state` on an actuator isn't in this file: it comes from the CAN source's `[[source.actuator]]` blocks and always confirms through the actuator's `state` channel, with `state_param` its target state ([§8.1.3](08-sources.md#813-writing)) [ADR-020, ADR-035];
- every `confirms_via` channel is one the device will produce. The channels only appear at run time, but `rocketcan.yaml` fixes which fields each message has, so the check works out, from the RocketCAN messages the device sends, the channel names a CAN source would give it ([§8.1.2](08-sources.md#812-reading)) and checks `confirms_via` against them;
- `default_ttl_ms`, if set, is greater than 0 and at most 5000, the command `ttl_ms` cap ([§5.18](05-wire-contract.md#518-fixed-values)); `confirm_settle_ms` and `confirm_timeout_ms`, if set, are greater than 0;
- in ops, no operation may send `ACTUATOR_CMD` for `OX_INJECTOR_VALVE`, `FUEL_INJECTOR_VALVE` or `IGNITION` [ADR-006]. The actuator is the message's metadata ([§8.1.3](08-sources.md#813-writing)), so:
    - an `ACTUATOR_CMD` operation whose actuator would come from a parameter MUST be rejected in ops, because no check can see what it would send;
    - one that takes its actuator from the target device (`metadata_from = "device"`) is allowed: the device's actuator is fixed in the CAN source's file, whose own check rejects a commandable RLCS-owned actuator in ops ([§6.6](#66-can-source-orion-can)). The server also refuses such a command at submit ([§5.10](05-wire-contract.md#510-commands-arming-and-raw-can) rule 1b) and the CAN source before writing ([§7.8](07-source-runtime.md#78-command-executor) rule 5);
- `critical` MUST be present on every operation (`true` or `false`) [ADR-020];
- a device MUST appear in at most one `[[subsystem]]`, since a device carries one `subsystem` tag ([§5.7.1](05-wire-contract.md#571-catalog)) [ADR-035];
- operation IDs MUST be unique per device: no device may be listed in two operations with the same `id`.

*Example (illustrative): loading and checking it.*

**How it works:** The file is checked before anything starts: every message must exist in RocketCAN, `critical` and `confirms_via` must be stated, and in operations nothing may command an RLCS-owned actuator. Every problem is reported with its location.

```go
type OperationsFile struct {
    ConfigVersion int         `toml:"config_version"`
    Subsystems    []Subsystem `toml:"subsystem"`
    Operations    []Operation `toml:"operation"`
}
type Operation struct {
    ID, DisplayName, Message, MetadataFrom string
    ConfirmsVia      *string `toml:"confirms_via"`  // required
    StateParam       *string `toml:"state_param"`   // this or ConfirmValue is required
    ConfirmValue     any     `toml:"confirm_value"` // nil: absent; the value of StateParam is expected
    Devices          []string
    Fields           map[string]any
    Critical         *bool   // required
    Sensitive        bool
    DefaultTTLms     *uint32 `toml:"default_ttl_ms"`     // default 5000; 1 to 5000
    ConfirmSettleMs  *uint32 `toml:"confirm_settle_ms"`  // default 200
    ConfirmTimeoutMs *uint32 `toml:"confirm_timeout_ms"` // default 2000 (proposed)
}

// RocketCANNames is the name lookup this check needs (compare canbridge.RocketCANNames).
type RocketCANNames interface {
    HasMessage(name string) bool
}

// Check lives with the server, the only role that loads the file; it uses the internal/config toolkit (config.Issue, config.Err),
// which imports no role package (§7.2). A source checks the definitions it receives at Register against its own RocketCAN tables.
func (o *OperationsFile) Check(names RocketCANNames, mode orionv1.Mode) []config.Issue {
    var issues []config.Issue
    for i, op := range o.Operations {
        p := fmt.Sprintf("operation[%d]", i)
        if !names.HasMessage(op.Message) {
            issues = append(issues, config.Err(p+".message", "unknown RocketCAN message"))
        }
        if op.Critical == nil {
            issues = append(issues, config.Err(p+".critical", "required"))
        }
        if op.ConfirmsVia == nil {
            issues = append(issues, config.Err(p+".confirms_via", "required: every operation must be confirmable"))
        } else if op.ConfirmValue == nil && op.StateParam == nil {
            issues = append(issues, config.Err(p+".confirm_value", "required with confirms_via (or set state_param)"))
        }
        if op.DefaultTTLms != nil && (*op.DefaultTTLms == 0 || *op.DefaultTTLms > MaxTTLms) { // MaxTTLms = 5000 (§5.18)
            issues = append(issues, config.Err(p+".default_ttl_ms", "must be 1 to 5000"))
        }
        if mode == orionv1.Mode_MODE_OPS && op.Message == "ACTUATOR_CMD" && op.MetadataFrom != "device" {
            // The actuator is the message's metadata (§8.1.3). From the device, it's fixed by the CAN source's own
            // file, checked there (§6.6); from anywhere else, no check can see it, so it's refused in ops.
            issues = append(issues, config.Err(p+".metadata_from", "ACTUATOR_CMD in ops must take its actuator from the device"))
        }
    }
    return issues
}
```

Name lookups are small interfaces defined where they're used (for example `canbridge.RocketCANNames`), implemented from Parsley-go's generated tables.

<!-- refs:start -->
**References**

- **Decisions:** [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops), [ADR-020](10-decisions.md#adr-020-commands), [ADR-025](10-decisions.md#adr-025-configuration), [ADR-030](10-decisions.md#adr-030-parsley), [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file), [ADR-047](10-decisions.md#adr-047-the-app-sets-the-can-priority-the-can-source-sends-it-as-given)
- **Requirements:** [LA-ALL-05](appendix-c-requirements.md#all-operators), [ORN-SAFE-05](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-SAFE-06](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-GNC-01](appendix-c-requirements.md#controls-gnc-members), [ORN-PAY-01](appendix-c-requirements.md#payload), [ORN-TEL-03](appendix-c-requirements.md#telemetry-operator), [LA-TEL-01](appendix-c-requirements.md#telemetry-operator-1), [LA-TEL-02](appendix-c-requirements.md#telemetry-operator-1), [LA-TEL-05](appendix-c-requirements.md#telemetry-operator-1), [LA-GNC-02](appendix-c-requirements.md#gnc-operator)
- **Related sections:** [§3.7](03-design-doc.md#37-commands-and-arming), [§5.7.1](05-wire-contract.md#571-catalog), [§8.1.3](08-sources.md#813-writing), [C-4](12-open-questions.md)
<!-- refs:end -->

## 6.14 Omnibus adapter (`orion omnibus`)

**How it works:** Where the Omnibus server is, and how each Omnibus CAN instance maps to an Orion component and connection type. The adapter has no backfill (none of its components is acked), so its `[orion]` table takes no `backfill_window_s`.

```toml
config_version = 1

[orion]
server = "http://127.0.0.1:7400"
mode = "ops"                        # no backfill_window_s: the adapter isn't acked (an error here)

[omnibus]
host = "127.0.0.1"                 # the Omnibus server (or "discover" to use its UDP broadcast)
sub_port = 5076                    # Omnibus SINK_PORT (subscribe)
pub_port = 5075                    # Omnibus SOURCE_PORT (publish CAN/Commands)
component_prefix = "omnibus"       # components become omnibus-<...>

# Per target: devices a native source commands instead. The adapter still mirrors their telemetry,
# but offers no command route for them. Empty (the default) = the adapter commands every device (stage 0).
native_command_devices = []

# Map Omnibus parsley instances (<host>/<format>/<port>) to Orion components and connections.
[[omnibus.can]]
instance = "EGSE-INJECTOR/usb//dev/ttyACM0"
component = "omnibus-can-injector"
connection = "UMBILICAL"

[[omnibus.can]]
instance = "EGSE-UPPER/usb//dev/ttyACM0"
component = "omnibus-can-upper"
connection = "UMBILICAL"
```

Unknown instances are still mirrored, under `omnibus-can-<kebab(host)>`, or `omnibus-can-<kebab(host)>-<kebab(port)>` when that host has more than one instance. Each `[[omnibus.can]]` entry avoids this.

**Command ownership:** a device is commanded through the adapter **or** a native source, never both. List a device in `native_command_devices` once its native source takes over commanding it (migration stage 1); each entry must be a valid device ID. This is the only command control: the adapter has no read-only mode. See [§8.6](08-sources.md#86-omnibus-adapter-orion-omnibus). Like a CAN source, the adapter receives its operation definitions from the server when it registers (§6.13), so its file has no operations key.

**`orion omnibus --verify-config` checks:**

- `config_version = 1`; unknown keys are errors (§6.2);
- `[orion]` has `server`, an `http://` URL with a port (§6.4), and `mode`, which is `ops` or `test`; `backfill_window_s` is an error: no adapter component is acked (§6.4);
- `host` is set: a host name, an address or `"discover"`; `sub_port` and `pub_port` are valid TCP ports;
- `component_prefix` is a valid ID (§6.2);
- each `[[omnibus.can]]` has an `instance` of the form `<host>/<format>/<port>`, a `component` that is a valid ID, and a `connection` that is `UMBILICAL`, `LIVE_TELEMETRY` or `USB_DEBUG`;
- each `native_command_devices` entry is a valid device ID.

<!-- refs:start -->
**References**

- **Decisions:** [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-025](10-decisions.md#adr-025-configuration), [ADR-044](10-decisions.md#adr-044-the-omnibus-adapter)
- **Requirements:** [ORN-SW-07](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [LA-SW-02](appendix-c-requirements.md#software-maintainers)
- **Related sections:** [§3.12](03-design-doc.md#312-migration-the-omnibus-adapter), [§6.4](#64-orion-every-source-the-omnibus-adapter-the-logger-and-replay)
- **Tracker issues:** [#61](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/61) Omnibus Adapter
- **Code (universe):** [`areas/apps/orion/cmd/orion/main.go`](/areas/apps/orion/cmd/orion/main.go) (role stub), [`areas/apps/omnibus/src/omnibus/server.py`](/areas/apps/omnibus/src/omnibus/server.py) (Omnibus reference), [`areas/apps/omnibus/src/sources/parsley/main.py`](/areas/apps/omnibus/src/sources/parsley/main.py) (Omnibus reference)
<!-- refs:end -->


## 6.15 Typed config, per role

*Example (illustrative).* What each role decodes its file into. Every key above appears here. `--verify-config` decodes strictly into these types, applies defaults as a separate step, then runs the checks listed in each section. Pointer types mean presence is tracked, so a missing value is not the same as zero.

**How it works:** These are the exact shapes each role decodes. A key that isn't here is an error. A pointer field (`*int`) means "missing" is different from zero, so a forgotten value is caught.

```go
// Shared by every source, the Omnibus adapter, the Logger and replay.
type Orion struct {
    Server          string `toml:"server"`            // "http://127.0.0.1:7400"; required unless --console
    Mode            string `toml:"mode"`              // "ops" | "test"; must match the server
    BackfillWindowS *int   `toml:"backfill_window_s"` // DAQ and CAN only (positive, default 30); an error in any other role's file
}

// orion server
type ServerFile struct {
    ConfigVersion int `toml:"config_version"` // must be 1
    Server        struct {
        ID                  string   `toml:"id"`
        Mode                string   `toml:"mode"`
        Listen              string   `toml:"listen"`                // "0.0.0.0:7400"
        HeartbeatStaleMs    *uint32  `toml:"heartbeat_stale_ms"`    // default 5000; the component-STALE threshold
        MaxArmMs            *uint32  `toml:"max_arm_ms"`            // default 120000
        CommandOperators    []string `toml:"command_operators"`     // required in every server file; exact station IDs, or exactly ["*"]
        Expect              []string `toml:"expect"`
        RecordingRetentionS *int     `toml:"recording_retention_s"` // default 30 (§5.16)
        JournalDir          string   `toml:"journal_dir"`           // must exist and be writable
        LogDir              string   `toml:"log_dir"`               // must exist and be writable
        HistoryS            *int     `toml:"history_s"`             // default 600; at least 600
        StateFile           string   `toml:"state_file"`            // its directory must be writable
        Operations          string   `toml:"operations"`            // path to operations.toml; sent to sources at Register
        PadLink             struct {
            SubscriberCapKbps *uint32 `toml:"subscriber_cap_kbps"`  // default 4000 (Considering); no DSCP key: CS1 is fixed (§5.18)
        } `toml:"pad_link"`
    } `toml:"server"`
}

// orion can
type CANFile struct {
    ConfigVersion int   `toml:"config_version"`
    Orion         Orion `toml:"orion"`
    Source        struct {
        Type                string `toml:"type"` // required; must be "can" (checked first)
        ID                  string            `toml:"id"`
        Connection          string            `toml:"connection"`             // UMBILICAL | LIVE_TELEMETRY | USB_DEBUG
        Port                string            `toml:"port"`                   // see §6.3
        Format              string            `toml:"format"`                 // "usb" (required for serial and mock: ports)
        Baud                *int              `toml:"baud"`                   // default 115200
        Boards              []string          `toml:"boards"`                 // "INJECTOR/ROCKET", …
        TxBoard             string            `toml:"tx_board"`               // default "DAQ/GROUND"
        DefaultStaleAfterMs *uint32           `toml:"default_stale_after_ms"` // default 2000 (state/commanded-state/board-status: 5000); at least 100
        StaleAfterMs        map[string]uint32 `toml:"stale_after_ms"`         // "device/channel" → ms; each at least 100
        LogDir              string            `toml:"log_dir"`                // the .canlog; required, writable
        Actuators           []struct {
            ID               string  `toml:"id"`
            RocketCAN        string  `toml:"rocketcan"`          // bare actuator_id name
            Command          bool    `toml:"command"`
            Critical         *bool   `toml:"critical"`           // required when command = true
            SafeState        string  `toml:"safe_state"`         // required when command = true
            ConfirmSettleMs  *uint32 `toml:"confirm_settle_ms"`  // default 200; per actuator, from electrical
            ConfirmTimeoutMs *uint32 `toml:"confirm_timeout_ms"` // default 2000 (proposed)
        } `toml:"actuator"`
        MockFaults []MockFault `toml:"mock_fault"` // mock: ports only
    } `toml:"source"`
}

// orion daq
type DAQFile struct {
    ConfigVersion int   `toml:"config_version"`
    Orion         Orion `toml:"orion"`
    Source        struct {
        Type            string `toml:"type"` // required; must be "daq" (checked first)
        ID              string    `toml:"id"`
        Port            string    `toml:"port"`             // "labjack:T7:ANY:ANY" | "mock:<scenario>"
        Device          string    `toml:"device"`           // "labjack-t7"
        RateHz          float64   `toml:"rate_hz"`          // 1000
        BatchSize       int       `toml:"batch_size"`       // 25
        ResolutionIndex *int      `toml:"resolution_index"` // unset = not written: the device's default, index 0 (auto)
        SettlingUs      *int      `toml:"settling_us"`      // unset = not written: the device's default, 0 µs (auto)
        Channels        []struct {
            ID           string     `toml:"id"`
            Name         string     `toml:"name"`           // → display_name
            Input        string     `toml:"input"`          // "AIN0"
            Wiring       string     `toml:"wiring"`         // single_ended | differential (T7 native pairs or Mux80)
            InputRangeV  float64    `toml:"input_range_v"`  // 10 | 1 | 0.1 | 0.01
            Range        *[2]float64 `toml:"range"`         // outside → OUT_OF_RANGE
            StaleAfterMs *uint32    `toml:"stale_after_ms"`
            Enabled      *bool      `toml:"enabled"`        // default true
            Calibration  struct {
                Type                string   `toml:"type"`   // linear | thermistor
                Slope, Offset       *float64 // linear (zero allowed, missing is an error)
                Unit                string   `toml:"unit"`   // linear: from the unit list
                SupplyVoltageV      *float64 `toml:"supply_voltage_v"`      // thermistor
                SeriesResistanceOhm *float64 `toml:"series_resistance_ohm"`
                BetaK               *float64 `toml:"beta_k"`
                RInfOhm             *float64 `toml:"r_inf_ohm"`
            } `toml:"calibration"`
            MockSignal *MockSignal `toml:"mock_signal"` // mock: ports only
        } `toml:"channel"`
        Mock       *struct{ ActualRateHz *float64 `toml:"actual_rate_hz"`; Seed *int64 `toml:"seed"` } `toml:"mock"` // unset: rate_hz; a new random seed
        MockFaults []MockFault `toml:"mock_fault"`
    } `toml:"source"`
}

// orion rlcs (read-only)
type RLCSFile struct {
    ConfigVersion int   `toml:"config_version"`
    Orion         Orion `toml:"orion"`
    Source        struct {
        Type string `toml:"type"` // required; must be "rlcs" (checked first)
        ID   string `toml:"id"`   // "rlcs"
        Port string `toml:"port"` // the clientside box
        Baud *int   `toml:"baud"` // default 115200
        MockFaults []MockFault `toml:"mock_fault"` // mock: ports only
    } `toml:"source"`
}

// orion fake
type FakeFile struct {
    ConfigVersion int   `toml:"config_version"`
    Orion         Orion `toml:"orion"`
    Source        struct {
        Type      string `toml:"type"` // required; must be "fake" (checked first)
        ID        string  `toml:"id"`
        ChannelID string  `toml:"channel_id"`
        RateHz    float64 `toml:"rate_hz"`
        Seed      *int64  `toml:"seed"`       // unset = a new random seed at each start
    } `toml:"source"`
}

// orion logger
type LoggerFile struct {
    ConfigVersion int   `toml:"config_version"`
    Orion         Orion `toml:"orion"`
    Logger        struct {
        ID            string   `toml:"id"`
        Dir           string   `toml:"dir"`
        Components    []string `toml:"components"`        // required: exact component IDs, or exactly ["*"]; empty is an error
        MinDiskFreeMB *int     `toml:"min_disk_free_mb"`  // default 1024
    } `toml:"logger"`
}

// orion replay
type ReplayFile struct {
    ConfigVersion int   `toml:"config_version"`
    Orion         Orion `toml:"orion"` // mode must be "test"
    Replay        struct {
        Input     string   `toml:"input"`      // "file:<recording or .canlog>"
        CANConfig string   `toml:"can_config"` // the original orion can file; required for a .canlog, an error otherwise
        Speed     *float64 `toml:"speed"`      // default 1.0
    } `toml:"replay"`
}

// orion omnibus
type OmnibusFile struct {
    ConfigVersion int   `toml:"config_version"`
    Orion         Orion `toml:"orion"` // backfill_window_s is an error: no adapter component is acked
    Omnibus       struct {
        Host            string `toml:"host"`             // or "discover" (Omnibus UDP broadcast)
        SubPort         *int   `toml:"sub_port"`         // default 5076
        PubPort         *int   `toml:"pub_port"`         // default 5075
        ComponentPrefix string `toml:"component_prefix"` // default "omnibus"
        NativeCommandDevices []string `toml:"native_command_devices"` // commanded by a native source; no adapter route. Default empty
        CAN             []struct {
            Instance   string `toml:"instance"`   // "EGSE-INJECTOR/usb//dev/ttyACM0"
            Component  string `toml:"component"`  // "omnibus-can-injector"
            Connection string `toml:"connection"` // UMBILICAL | LIVE_TELEMETRY | USB_DEBUG
        } `toml:"can"`
    } `toml:"omnibus"`
}

// Mock faults and signals (any mock: source).
type MockFault struct {
    Kind    string   `toml:"kind"`    // link_down | silence | stall | device_restart | corrupt | withhold_confirmation | (DAQ) skipped_scans | short_read | voltage_reading | no_ljm
    AtS     float64  `toml:"at_s"`
    ForS    *float64 `toml:"for_s"`   // required for faults that last, refused for one-off faults (§6.12)
    Channel string   `toml:"channel"` // voltage_reading only
    Value   *float64 `toml:"value"`   // voltage_reading only
    Scans   *int     `toml:"scans"`   // skipped_scans, short_read
    PeakScans *int   `toml:"peak_scans"` // stall on a DAQ mock: the LJM backlog's peak
}
type MockSignal struct {
    Kind      string       `toml:"kind"`      // hold | ramp | profile | sine, in the channel's unit; overrides the scenario's signal (§6.12)
    Value     *float64     `toml:"value"`     // hold
    From      *float64     `toml:"from"`      // ramp: from → to in a straight line over over_s, then to
    To        *float64     `toml:"to"`
    OverS     *float64     `toml:"over_s"`
    Points    [][2]float64 `toml:"points"`    // profile: (time s, value); straight lines between them, then the last value
    Mean      *float64     `toml:"mean"`      // sine: mean + amplitude · sin(2π t / period_s)
    Amplitude *float64     `toml:"amplitude"`
    PeriodS   *float64     `toml:"period_s"`
    Noise     *float64     `toml:"noise"`     // ± uniform, in the channel's unit
}
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-002](10-decisions.md#adr-002-one-binary-the-role-is-a-subcommand), [ADR-017](10-decisions.md#adr-017-staleness-defaults), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-020](10-decisions.md#adr-020-commands), [ADR-025](10-decisions.md#adr-025-configuration), [ADR-027](10-decisions.md#adr-027-mocks), [ADR-031](10-decisions.md#adr-031-daq-specifics), [ADR-041](10-decisions.md#adr-041-pad-link-priority), [ADR-044](10-decisions.md#adr-044-the-omnibus-adapter), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs)
- **Related sections:** [§6.2](#62-rules-for-every-file), [§6.4](#64-orion-every-source-the-omnibus-adapter-the-logger-and-replay), [§7.13](07-source-runtime.md#713-config-toolkit), [C-4](12-open-questions.md), [C-8](12-open-questions.md)
- **Tracker issues:** [#174](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/174) Config loader; [#92](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/92) DAQ config; [#132](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/132) CAN config (closed)
- **Code (universe):** [`areas/apps/orion/internal/canbridge/config.go`](/areas/apps/orion/internal/canbridge/config.go), [`areas/apps/orion/internal/config/config.go`](/areas/apps/orion/internal/config/config.go)
<!-- refs:end -->

## 6.16 Deployment and supervision

Each Orion process is one copy of the `orion` binary running one role with one file (§6.1). A **supervisor** starts, restarts and stops the processes on each computer: systemd on the EGSE PC, and the Launch App backend on a Mission Control laptop ([§9.5](09-clients.md#95-launch-app-backend)) [ADR-024].

**Rules:**

1. **One process per role instance.** Each source process owns exactly one hardware connection: two CAN links are two files and two processes. The server, each Logger and the Omnibus adapter are processes of their own. They're never combined as goroutines in one process [ADR-001, ADR-003].
2. **On the EGSE PC:**
    - one systemd target, `orion.target`, lists one templated unit per process, `orion@<role>-<id>`. The instance name picks an environment file under `/etc/orion/units/` that gives the role and the config file;
    - every unit runs `--verify-config` before starting (`ExecStartPre`);
    - systemd MUST restart every exit except `78` (`Restart=always`, `RestartPreventExitStatus=78`): a crash, a panic or a runtime failure always comes back, and a config error waits for a fixed file (§6.1, §7.14);
    - systemd MUST never give up on a process that keeps failing: no start limit (`StartLimitIntervalSec=0`), with a restart delay that grows from 1 s to 10 s, like the Launch App backend's (§7.9, [§9.5](09-clients.md#95-launch-app-backend)). This is Omnibus's "always restart", plus a delay;
    - a failed `--verify-config` in `ExecStartPre` (exit `78`) MUST NOT be restarted either. *To be checked on the EGSE PC's systemd version:* that `RestartPreventExitStatus=78` covers an `ExecStartPre` failure as well as the main process's exit. If it doesn't, the unit drops `ExecStartPre`: the main process runs the same checks first and exits `78` on a bad file (§7.4 step 1);
    - a process signals readiness (systemd notify) once its config is checked and its runtime has started, without waiting for the server, so systemd never kills a source while the server is down and its 30 s window survives; the server signals readiness once it's listening;
    - the server MUST restore the command journal, the event journal and the latest values from disk before it accepts any connection or signals readiness, so a repeated `request_id` never runs twice ([§5.10](05-wire-contract.md#510-commands-arming-and-raw-can) rule 2, [§5.17](05-wire-contract.md#517-restarts) rule 3) [ADR-020, ADR-037, ADR-039];
    - every other unit is ordered after the server's (`After=orion@server-<id>.service`, in a per-instance drop-in), so on a stop the sources and Loggers stop first and the server last;
    - stopping the target stops every unit; each process finishes within the 5 s shutdown bound ([§5.18](05-wire-contract.md#518-fixed-values)), then exits `0` (§7.14) [ADR-024, ADR-028].
3. **`orion-ctl`** is the operator's single tool on the EGSE PC [ADR-024, ADR-043]:
    - `start`, `stop`, `restart`: the whole set (one unit is restarted with `systemctl restart orion@<role>-<id>`, for example after fixing its file);
    - `status`: every node, process, version, uptime, disk and clock-sync state, from `ServerStatus` (§5.7.3). A unit that exited `78` is shown as a config error, not restarted, with the first `--verify-config` errors from its log;
    - `rollback <version>`: switch the `current` symlink to a kept release and restart;
    - `new-session`: start a new operations session (§2.5).
4. **Releases:** each release is installed under `/opt/orion/releases/<version>`, with `/opt/orion/current` as a symlink to the running one. Old releases are kept, so a bad update is undone on site without internet. Installs and updates come from an offline Ansible bundle [ADR-043].
5. **No Docker** for Orion processes [ADR-024].
6. **On Mission Control laptops,** no systemd units are installed for Orion. The Launch App backend supervises the laptop's Orion processes ([§9.5](09-clients.md#95-launch-app-backend)).

*Example (illustrative): the unit template, an environment file and the target*

**How it works:** One template covers every role. The instance name (`can-can-injector`) picks a small environment file that says which role and which config file to run. Every exit except a config error is restarted, forever, with a delay that grows to 10 s. Starting the target starts every unit listed for this EGSE PC.

```ini
# /etc/systemd/system/orion@.service   (instance name: <role>-<id>, e.g. can-can-injector)
[Unit]
Description=Orion %i
PartOf=orion.target
After=network-online.target
StartLimitIntervalSec=0                          # never give up

[Service]
Type=notify                                      # ready = config checked and runtime started
EnvironmentFile=/etc/orion/units/%i.env          # ORION_ROLE=can  ORION_CONFIG=/etc/orion/can-injector.toml
ExecStartPre=/opt/orion/current/orion ${ORION_ROLE} ${ORION_CONFIG} --verify-config
ExecStart=/opt/orion/current/orion ${ORION_ROLE} ${ORION_CONFIG}
Restart=always                                   # every exit except 78
RestartPreventExitStatus=78                      # a config error waits for a fixed file
RestartSec=1                                     # first delay 1 s ...
RestartSteps=4                                   # ... growing in 4 steps ...
RestartMaxDelaySec=10                            # ... to 10 s (needs systemd 254 or later; older: a fixed 1 s)

# /etc/systemd/system/orion@can-can-injector.service.d/after-server.conf   (every unit except the server's)
[Unit]
After=orion@server-egse-main.service             # stops before the server

# /etc/systemd/system/orion.target
[Unit]
Description=Every Orion process on this EGSE PC
Wants=orion@server-egse-main.service orion@can-can-injector.service orion@can-can-upper.service orion@daq-daq-main.service orion@logger-logger-egse.service
```

```text
$ systemctl start orion.target
$ orion-ctl status
egse (EGSE PC)   server egse-main  1.0.0  up 3h  disk 41 GB free   clock synced (+0.0 ms)
                 can can-injector  ONLINE   can can-upper ONLINE   daq daq-main ONLINE   logger logger-egse writing
mc-laptop-3      can can-ltt-1 ONLINE   can can-ltt-2 STALE (no signal)   rlcs ONLINE   clock synced (+1.8 ms)
$ orion-ctl rollback 1.0.0       # releases kept in /opt/orion/releases/
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-001](10-decisions.md#adr-001-sourceserversink-one-server), [ADR-002](10-decisions.md#adr-002-one-binary-the-role-is-a-subcommand), [ADR-003](10-decisions.md#adr-003-one-source-per-process), [ADR-024](10-decisions.md#adr-024-deployment), [ADR-028](10-decisions.md#adr-028-lifecycle-and-diagnostic-logs), [ADR-043](10-decisions.md#adr-043-node-status-and-offline-releases)
- **Requirements:** [ORN-SW-03](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-SW-04](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-SW-05](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-SW-06](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer)
- **Related sections:** [§3.11](03-design-doc.md#311-configuration-deployment-and-supervision), [§4.1](04-walkthrough.md#41-start-up-on-the-pad), [§5.7.3](05-wire-contract.md#573-status-messages), [§6.1](#61-command-line), [§7.14](07-source-runtime.md#714-lifecycle), [§9.5](09-clients.md#95-launch-app-backend)
- **Tracker issues:** [#62](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/62) Deployment
- **Code (universe):** [`areas/apps/orion/cmd/orion/main.go`](/areas/apps/orion/cmd/orion/main.go), [`areas/apps/orion/docs/stack.md`](/areas/apps/orion/docs/stack.md)
<!-- refs:end -->
