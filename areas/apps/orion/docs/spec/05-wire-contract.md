# 5. Wire contract

> [!WARNING]
> **Draft.** This chapter is part of the draft Orion v1 specification. It has not been reviewed or approved, and anything in it may change.

Status: **Draft**

The draft `.proto` files define the shapes; every definition is quoted verbatim in this chapter. This chapter defines the meaning and the rules. [Appendix B](appendix-b-message-reference.md) lists **every** call, message, field and enum value, generated from the `.proto` files. [Chapter 13](13-implementation-guide.md) shows how each part uses them. Field numbers are draft numbers until v1 is tagged.

## 5.1 Conventions

1. **Package:** `orion.v1`. When published it lives in `areas/apis/orion` in universe [ADR-009].
2. **Transport:** ConnectRPC over TCP, the same between processes on one computer and across the network. The rules are in [§5.1a](#51a-transport) [ADR-023].
3. **Names:** fields are `snake_case`; identities end in `_id`; per-item counters end in `_seq`.
4. **Wall-clock time** is a `double` of unix seconds, ending in `_unix` and named for the event it records. It's only for display, plots and logs [ADR-014].
5. **Durations** are `uint32` milliseconds ending in `_ms`. Freshness and deadlines MUST use each machine's monotonic clock, never a wall clock from another machine [ADR-014].
6. **Enums** each start with `<NAME>_UNSPECIFIED = 0`. A receiver MUST treat `UNSPECIFIED` as the most restrictive value named in the enum's comment [ADR-012].
6a. **Required enums.** When a rule requires an enum field, the server MUST refuse a call that leaves it `UNSPECIFIED` (`INVALID_ARGUMENT`), and MUST drop a stream item that leaves it `UNSPECIFIED` and count it (`ComponentStatus.rejected` for a source's batches) [ADR-012].
7. **IDs** are lowercase words joined by `-`: every ID MUST match `^[a-z0-9]+(-[a-z0-9]+)*$` and be at most 63 characters. `--verify-config` checks every ID in a file, and the server MUST refuse a registration with an invalid ID. Names taken from Omnibus labels or RocketCAN become IDs through `kebab()` (§8.1.2) [ADR-025].
8. **Channel key:** `component/device/channel`. It's never renamed [ADR-016].
9. **Typed reasons.** Every final command state, every refusal and every component that isn't `ONLINE` MUST carry a typed reason (`CommandReason`, `SessionReason`, `StatusReason`). A `detail` string is optional text for people; no client, test or rule may depend on it. Refusals are RPC errors that carry the reason as an error detail (`SessionRefusal`, `CommandRefusal`) [ADR-012].
10. **"Amount unknown" is an absent count.** A count that may be unknown is a proto3 `optional` field: absent means unknown, present means exactly that many, 0 included. Orion never estimates a count it doesn't know [ADR-013].
10a. **No sentinel values.** A field MUST NOT use 0, `""` or an empty list to mean "none", "unknown", "default" or "all". Such a meaning is an absent `optional` field or an explicit flag (`all`, `all_components`) [ADR-012].
10b. **Resume points.** Every resume field (`from_revision`, `from_position`, `from_seq`, `after_seq`, `SubscribeRecordingRequest.resume_after`) is `optional`. Absent means "from now". Present N means "everything after N that the server still keeps"; since every counter starts at 1 (§5.3 rule 1), N = 0 means "from the oldest item kept" [ADR-048].
11. **Fixed values** (timeouts, caps, backoff steps, exit codes) are listed in [§5.18](#518-fixed-values). Configurable defaults are listed in [§6.2](06-configuration.md#62-rules-for-every-file).

<!-- refs:start -->
**References**

- **Decisions:** [ADR-009](10-decisions.md#adr-009-one-versioned-contract-hello-first), [ADR-010](10-decisions.md#adr-010-typed-columns), [ADR-012](10-decisions.md#adr-012-per-value-problems-enums-start-at-zero), [ADR-014](10-decisions.md#adr-014-time-fields-and-clocks), [ADR-016](10-decisions.md#adr-016-catalog-names), [ADR-023](10-decisions.md#adr-023-transport-and-the-benchmark-gate), [ADR-025](10-decisions.md#adr-025-configuration)
- **Requirements:** [ORN-TIME-01](appendix-c-requirements.md#timing-across-devices), [ORN-SAFE-02](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder)
- **Related sections:** [§2.3](02-terms.md#23-data), [§5.3](#53-counters-and-ids), [§5.11](#511-units), [§6.2](06-configuration.md#62-rules-for-every-file), [§7.10](07-source-runtime.md#710-clock)
- **Tracker issues:** [#59](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/59) API & Protocol Specifications; [#86](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/86) Message Validation
- **Code (universe):** [`areas/apis/orion/buf.yaml`](/areas/apis/orion/buf.yaml), [`areas/apis/orion/buf.gen.yaml`](/areas/apis/orion/buf.gen.yaml), [`areas/apis/orion/go.mod`](/areas/apis/orion/go.mod), [`areas/apis/orion/proto/orion/example/v1/example.proto`](/areas/apis/orion/proto/orion/example/v1/example.proto)
<!-- refs:end -->

## 5.1a Transport

Every link between Orion processes, and between Orion and its clients, uses the same transport, whether the two ends share a computer or not [ADR-023]. There's no second, "local" channel between processes.

**Rules:**

1. **ConnectRPC over TCP.** The server listens on `[server] listen` (§6.5), for example `0.0.0.0:7400`. Every other process connects to the address in its `[orion] server` (§6.4): `http://127.0.0.1:7400` on the EGSE PC, `http://egse.local:7400` from a Mission Control laptop. Only that address changes between the two cases; the calls and handlers are the same [ADR-023].
2. **HTTP versions:** the server MUST serve HTTP/2 without TLS (h2c), which the bidirectional and client streams need, and HTTP/1.1 for unary and server-streaming calls. Browser clients (DAQms) use only unary and server-streaming calls [ADR-023].
3. **No TLS:** the pad network is a closed, trusted network, and v1 has no operator identity (Deferred, §12.3), so connections are not encrypted.
4. **Pad link priority** (ORN-SAFE-07, ADR-041):
    - every Orion process MUST mark its traffic over the pad link with the low-priority DSCP class: every process, the server included, always uses `CS1`, a fixed value with no config key (§5.18, §7.6);
    - the server MUST cap each client process that connects over the pad link at `[server.pad_link] subscriber_cap_kbps`. The cap counts all of that process's streams together. A client is across the pad link when its connection's peer address isn't a loopback address of the EGSE PC, which the server reads from the connection. A client held back by its cap falls behind like any slow subscriber: its own buffer fills, and it gets a gap (§5.12.2). Nobody else is affected;
    - the cap's default (4000 kbps) is *Considering (C-8)*, to be set from measurements;
    - an acceptance test measures RLCS link health while DAQ and CAN run at full rate.
5. **Benchmark gate:** before the prototype is accepted, the Pi benchmark MUST pass with this transport: a fully loaded 1 Mbps CAN bus plus 20 channels × 1 kHz DAQ for 60 minutes, with apps and Loggers subscribed. It MUST meet every target below; ORN-DAQ-03 counts as met only when all of its targets are met [ADR-023]:
    - zero dropped messages (ORN-SW-10);
    - LabJack data leaves the pad at least every 250 ms (ORN-DAQ-03);
    - live values reach Mission Control within 250 ms of acquisition (ORN-DAQ-03);
    - acquisition-to-display latency ≤ 500 ms at the 95th percentile (ORN-DAQ-03, proposed);
    - the display updates at 40 Hz or more (ORN-DAQ-03);
    - memory growth ≤ 10 MB/h after 10 minutes.
6. *Considering (C-9):* if the benchmark fails over loopback TCP, links between processes on the same computer may use a Unix domain socket (Linux, macOS) or a named pipe (Windows). Only the listener and the dialer would change; the contract, the handlers and every rule in this chapter stay the same.
7. **Protocols and codecs:** the server MUST accept what connect-go serves by default: the Connect, gRPC and gRPC-Web protocols, each with the binary and JSON codecs. There's nothing to configure [ADR-023].
8. **Message size:** every Orion process MUST refuse to send or receive an RPC message larger than 16 MiB (proposed, §5.18). An oversized message fails with `RESOURCE_EXHAUSTED`.
9. **Keepalive:** every HTTP/2 connection between Orion processes, and between Orion and its HTTP/2 clients, MUST use HTTP/2 keepalive pings at both ends: a ping after 1 s with no frame received, and the connection closed if the ping isn't answered within 3 s (both proposed until measured on the pad link, §5.18). Closing the connection ends its streams, so a half-open connection is noticed within about 4 s. HTTP/1.1 clients (browsers) can't ping; they rely on the 1 s status heartbeat instead (§5.7.4 rule 2) [ADR-023].

*Example (illustrative): the same handlers over TCP or a Unix socket*

**How it works:** The server mounts its ConnectRPC handlers on one `http.Handler`. Whether that handler is served on a TCP port or on a Unix socket is a deployment detail; the client side only changes how it dials. Both ends set the same keepalive and message-size limits from §5.18.

```go
// Fixed values (§5.18), shared by every Orion process.
const (
    keepalivePing    = 1 * time.Second // ping after this long with no frame received
    keepaliveTimeout = 3 * time.Second // close the connection if the ping isn't answered
    maxMessageBytes  = 16 << 20        // 16 MiB, both directions
)

var limits = []connect.HandlerOption{connect.WithReadMaxBytes(maxMessageBytes), connect.WithSendMaxBytes(maxMessageBytes)}
var h2 = &http.HTTP2Config{SendPingTimeout: keepalivePing, PingTimeout: keepaliveTimeout}

// Server: the same mux, on whichever listener the config picks.
mux := http.NewServeMux()
mux.Handle(orionv1connect.NewComponentServiceHandler(srv, limits...))
mux.Handle(orionv1connect.NewSessionServiceHandler(srv, limits...))   // Hello
mux.Handle(orionv1connect.NewTelemetryServiceHandler(srv, limits...)) // Connect, gRPC and gRPC-Web; binary and JSON (connect-go defaults)
var p http.Protocols
p.SetHTTP1(true)            // unary and server-streaming calls from browsers and simple clients
p.SetUnencryptedHTTP2(true) // h2c, for the bidirectional streams (a trusted network, no TLS)

ln, _ := net.Listen("tcp", cfg.Server.Listen)           // decided: TCP, loopback and network alike ("0.0.0.0:7400")
// ln, _ := net.Listen("unix", "/run/orion/server.sock") // considering (C-9): same-computer links, only if the benchmark fails
_ = (&http.Server{Handler: mux, Protocols: &p, HTTP2: h2}).Serve(ln)

// Source: HTTP/2 without TLS, with the same keepalive; only the dialer differs for a Unix socket.
var cp http.Protocols
cp.SetUnencryptedHTTP2(true)
tr := &http.Transport{Protocols: &cp, HTTP2: h2 /*, DialContext: a "unix" dialer for /run/orion/server.sock */}
client := orionv1connect.NewComponentServiceClient(&http.Client{Transport: tr}, cfg.Orion.Server, // "http://127.0.0.1:7400"
    connect.WithReadMaxBytes(maxMessageBytes), connect.WithSendMaxBytes(maxMessageBytes))
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-001](10-decisions.md#adr-001-sourceserversink-one-server), [ADR-009](10-decisions.md#adr-009-one-versioned-contract-hello-first), [ADR-023](10-decisions.md#adr-023-transport-and-the-benchmark-gate), [ADR-041](10-decisions.md#adr-041-pad-link-priority)
- **Requirements:** [ORN-SAFE-07](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-SW-10](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-DAQ-03](appendix-c-requirements.md#daq-operator)
- **Related sections:** [§3.9](03-design-doc.md#39-transport-and-connections), [§5.2](#52-connecting), [§5.12.2](#5122-queues), [§6.4](06-configuration.md#64-orion-every-source-the-omnibus-adapter-the-logger-and-replay), [§6.5](06-configuration.md#65-server), [§7.6](07-source-runtime.md#76-delivery), [§9.1](09-clients.md#91-every-client), [§12.2](12-open-questions.md#122-considering)
- **Tracker issues:** [#59](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/59) API & Protocol Specifications; [#73](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/73) Integration Testing (benchmark)
- **Code (universe):** [`areas/apps/orion/cmd/connectrpc-example/main.go`](/areas/apps/orion/cmd/connectrpc-example/main.go), [`areas/apis/orion/buf.yaml`](/areas/apis/orion/buf.yaml)
<!-- refs:end -->

## 5.2 Connecting

**Schema** (verbatim from `common.proto`, `services.proto`; field-by-field reference in [Appendix B](appendix-b-message-reference.md)):

```protobuf
service SessionService {
  // Fails with FAILED_PRECONDITION (SessionRefusal VERSION_MISMATCH, or MODE_MISMATCH for a source).
  rpc Hello(HelloRequest) returns (HelloResponse);
}

// First call on every connection, from every role (sources, apps, Loggers).
// Refused with FAILED_PRECONDITION and a SessionRefusal detail.
message HelloRequest {
  uint32 api_version = 1;    // major version of this contract (1 for v1)
  string build = 2;          // e.g. "orion 1.0.0 (abc1234)"
  Role role = 3;
  string instance_id = 4;    // random per process start
  string name = 5;           // component_id, logger_id or app name
  Mode mode = 6;             // checked for sources only; apps and Loggers learn the server's mode from the reply
  string host = 7;           // the computer this process runs on
  ClockInfo clock = 8;
}

message HelloResponse {
  uint32 api_version = 1;
  string build = 2;
  string server_id = 3;
  Mode mode = 4;
  string boot_id = 5;        // changes every server start
}

// A device's clock state, for lining up recordings across devices (review only;
// never used for safety logic). Reported in Hello and refreshed about every minute.
message ClockInfo {
  ClockSyncState sync_state = 1;
  optional double offset_ms = 2;  // measured against the EGSE PC (SNTP); absent: unknown
  string source = 3;         // e.g. "sntp:egse.local"
  double measured_unix = 4;
}

// UNSPECIFIED is treated as UNKNOWN.
enum ClockSyncState {
  CLOCK_SYNC_STATE_UNSPECIFIED = 0;
  CLOCK_SYNC_STATE_SYNCED = 1;
  CLOCK_SYNC_STATE_UNSYNCED = 2;
  CLOCK_SYNC_STATE_UNKNOWN = 3;
}

// Why the server refused Hello, Register or a source stream. Sent as a
// SessionRefusal error detail. A source exits with the config-error code (78)
// on VERSION_MISMATCH, MODE_MISMATCH and SIMULATED_IN_OPS, and retries with
// the server-reconnect backoff on every other reason.
enum SessionReason {
  SESSION_REASON_UNSPECIFIED = 0;          // not set; the source treats it as retryable
  SESSION_REASON_VERSION_MISMATCH = 1;     // Hello: api_version differs from the server's
  SESSION_REASON_MODE_MISMATCH = 2;        // Hello or Register from a source: mode differs from the server's (UNSPECIFIED reads as ops)
  SESSION_REASON_SIMULATED_IN_OPS = 3;     // Register in ops: source_type is FAKE, MOCK, REPLAY or UNSPECIFIED
  SESSION_REASON_DUPLICATE_COMPONENT = 4;  // Register: this component ID is already registered and connected (any instance_id)
  SESSION_REASON_ACKED_NOT_ALLOWED = 5;    // Register: acked_delivery set by a source that isn't the native DAQ or CAN source
  SESSION_REASON_UNLISTED_UNIT = 6;        // Register: a native source's channel unit isn't on the unit list
  SESSION_REASON_OPERATIONS_MISMATCH = 7;  // the operations sent in RegisterResponse don't match the source's RocketCAN definitions (found by the source)
  SESSION_REASON_UNBOUND_STREAM = 8;       // a source stream whose first message has no SourceBinding, or names an unknown session
  SESSION_REASON_INVALID_ID = 9;           // Register: an ID breaks the ID grammar
  SESSION_REASON_MISSING_FIELD = 10;       // Register: a required field or enum is missing or UNSPECIFIED (e.g. a channel's type, lost_unit)
  SESSION_REASON_DUPLICATE_OPERATION = 11; // Register: the component offers the same (device, operation) twice
  SESSION_REASON_SEQUENCE_HOLE = 12;       // a publish stream closed because a message arrived after a hole in its sequence
}

// Error detail on every Hello, Register and source-stream refusal.
message SessionRefusal {
  SessionReason reason = 1;  // why, as a typed code
  string detail = 2;         // optional, for people
}
```


1. Every client (source, app, Logger) MUST call `SessionService.Hello` first, on every connection and after every reconnect [ADR-009].
2. The server MUST answer `FAILED_PRECONDITION` with a `SessionRefusal`:
    - `VERSION_MISMATCH` when `api_version` differs, for every role;
    - `MODE_MISMATCH` when a **source** role (`DAQ`, `CAN`, `RLCS`, `FAKE`, `REPLAY`, `OMNIBUS_ADAPTER`) declares a different `mode`, after reading `UNSPECIFIED` as ops. Apps and Loggers aren't checked: they learn the server's mode from `HelloResponse.mode`, so the Launch App can connect to its own local test server.

   The client MUST then stop and show both versions (or both modes).
2a. **Typed refusals.** Every refusal of `Hello`, `Register` or a source stream MUST carry a `SessionRefusal` error detail with its `SessionReason`:

    | Reason | Call | Code | What the source does |
    | --- | --- | --- | --- |
    | `VERSION_MISMATCH` | `Hello` | `FAILED_PRECONDITION` | exits with 78 |
    | `MODE_MISMATCH` | `Hello`, `Register` | `FAILED_PRECONDITION` | exits with 78 |
    | `SIMULATED_IN_OPS` | `Register` | `FAILED_PRECONDITION` | exits with 78 |
    | `INVALID_ID`, `MISSING_FIELD`, `UNLISTED_UNIT`, `ACKED_NOT_ALLOWED` | `Register` | `INVALID_ARGUMENT` | exits with 78 |
    | `DUPLICATE_OPERATION` | `Register` | `ALREADY_EXISTS` | exits with 78 |
    | `DUPLICATE_COMPONENT` | `Register` | `ALREADY_EXISTS` | retries with backoff (clears when the old connection is dropped) |
    | `UNBOUND_STREAM` | any source stream | `FAILED_PRECONDITION` | registers again, then retries |
    | `SEQUENCE_HOLE` | `PublishTelemetry`, `PublishRawCan` | `ABORTED` | registers again and resumes (§5.6 rule 2b) |
    | `OPERATIONS_MISMATCH` | found by the source in `RegisterResponse` | — | reports it in health and retries with backoff (§5.6 rule 4d) |

2b. **Exit or retry.** A refusal that means "the config is wrong" can't clear by itself: on `VERSION_MISMATCH`, `MODE_MISMATCH`, `SIMULATED_IN_OPS`, `INVALID_ID`, `MISSING_FIELD`, `UNLISTED_UNIT`, `DUPLICATE_OPERATION` or `ACKED_NOT_ALLOWED` a source MUST exit with the config-error code 78, which supervisors don't restart (§5.17 rule 8). Only the refusals that can clear by themselves are retried with the server-reconnect backoff (§5.18): `DUPLICATE_COMPONENT`, `OPERATIONS_MISMATCH`, `UNBOUND_STREAM` and `SEQUENCE_HOLE`. It MUST tell them apart by the typed reason, never by the error text.
3. *Considering (C-3):* every request also carries an `Orion-Api-Version` header, so a mismatched call is refused without state.

| `HelloRequest` field | Type | Meaning |
| --- | --- | --- |
| `api_version` | uint32 | Major version of this contract (1) |
| `build` | string | For example `orion 1.0.0 (abc1234)` |
| `role` | `Role` | `ROLE_SERVER` … `ROLE_APP` |
| `instance_id` | string | Random per process start |
| `name` | string | The component ID, Logger ID or app name |
| `mode` | `Mode` | `MODE_OPS` or `MODE_TEST` (unspecified = ops). Checked for sources only |
| `host` | string | The computer this process runs on |
| `clock` | `ClockInfo` | `sync_state`, `offset_ms` (measured against the EGSE PC by SNTP; absent when unknown), `source`, `measured_unix`. For review only [ADR-014] |

| `HelloResponse` field | Type | Meaning |
| --- | --- | --- |
| `api_version`, `build` | | The server's |
| `server_id` | string | `egse-main` |
| `mode` | `Mode` | The server's mode |
| `boot_id` | string | Changes at every server start |

*Example (illustrative): the server handles Hello*

**How it works:** The server checks the contract version for every client, and the mode (ops or test) for sources only. If either differs, the client gets an error with a typed reason naming both sides, and stops. On success the server records which computer and process connected.

```go
// sessionRefusal builds an RPC error carrying its typed reason as a SessionRefusal detail.
func sessionRefusal(code connect.Code, reason orionv1.SessionReason, detail string) error {
    err := connect.NewError(code, errors.New(detail))
    if d, e := connect.NewErrorDetail(&orionv1.SessionRefusal{Reason: reason, Detail: detail}); e == nil {
        err.AddDetail(d)
    }
    return err
}

// isSourceRole: the roles whose mode the server checks (apps and Loggers learn it from the reply).
func isSourceRole(r orionv1.Role) bool {
    switch r {
    case orionv1.Role_ROLE_DAQ, orionv1.Role_ROLE_CAN, orionv1.Role_ROLE_RLCS, orionv1.Role_ROLE_FAKE,
        orionv1.Role_ROLE_REPLAY, orionv1.Role_ROLE_OMNIBUS_ADAPTER:
        return true
    }
    return false
}

// Server: the first call on every connection.
func (s *Server) Hello(ctx context.Context, r *connect.Request[orionv1.HelloRequest]) (*connect.Response[orionv1.HelloResponse], error) {
    h := r.Msg
    if h.ApiVersion != apiVersion {
        return nil, sessionRefusal(connect.CodeFailedPrecondition, orionv1.SessionReason_SESSION_REASON_VERSION_MISMATCH,
            fmt.Sprintf("Orion API v%d (client %s) vs v%d (server %s)", h.ApiVersion, h.Build, apiVersion, build))
    }
    if isSourceRole(h.Role) && mode(h.Mode) != s.mode { // UNSPECIFIED reads as ops
        return nil, sessionRefusal(connect.CodeFailedPrecondition, orionv1.SessionReason_SESSION_REASON_MODE_MISMATCH,
            fmt.Sprintf("mode %s vs server %s", h.Mode, s.mode))
    }
    s.nodes.seen(h.Host, h.Role, h.Name, h.Build, h.Clock) // NodeStatus; clock offset recorded
    s.events.post(connectionEvent(h, "connected"))
    return connect.NewResponse(&orionv1.HelloResponse{
        ApiVersion: apiVersion, Build: build, ServerId: s.id, Mode: s.mode, BootId: s.bootID,
    }), nil
}
```

*Example (illustrative): a source connects*

**How it works:** Every client, whatever its role, calls `Hello` first and again after every reconnect. A source reads the typed reason of a refusal: one that means its config is wrong exits with 78 and isn't restarted; one that can clear by itself is retried. The `boot_id` tells the client whether the server restarted, in which case it should take fresh snapshots.

```go
const exitConfigError = 78 // EX_CONFIG: supervisors don't restart it (§5.18)

// refusalReason reads the typed reason from a refusal; UNSPECIFIED if there is none.
func refusalReason(err error) orionv1.SessionReason {
    var ce *connect.Error
    if !errors.As(err, &ce) {
        return orionv1.SessionReason_SESSION_REASON_UNSPECIFIED
    }
    for _, d := range ce.Details() {
        if v, e := d.Value(); e == nil {
            if r, ok := v.(*orionv1.SessionRefusal); ok {
                return r.Reason
            }
        }
    }
    return orionv1.SessionReason_SESSION_REASON_UNSPECIFIED
}

// isConfigRefusal: refusals that retrying can't fix (§5.2 rule 2b). Used for Hello and Register alike.
func isConfigRefusal(r orionv1.SessionReason) bool {
    switch r {
    case orionv1.SessionReason_SESSION_REASON_VERSION_MISMATCH, orionv1.SessionReason_SESSION_REASON_MODE_MISMATCH,
        orionv1.SessionReason_SESSION_REASON_SIMULATED_IN_OPS, orionv1.SessionReason_SESSION_REASON_INVALID_ID,
        orionv1.SessionReason_SESSION_REASON_MISSING_FIELD, orionv1.SessionReason_SESSION_REASON_UNLISTED_UNIT,
        orionv1.SessionReason_SESSION_REASON_DUPLICATE_OPERATION, orionv1.SessionReason_SESSION_REASON_ACKED_NOT_ALLOWED:
        return true
    }
    return false // DUPLICATE_COMPONENT, OPERATIONS_MISMATCH, UNBOUND_STREAM, SEQUENCE_HOLE: retry with backoff
}

// Source: call Hello first, after every (re)connect; exit on a config refusal, retry otherwise.
hello, err := session.Hello(ctx, connect.NewRequest(&orionv1.HelloRequest{
    ApiVersion: 1, Build: build, Role: orionv1.Role_ROLE_CAN, InstanceId: inst,
    Name: "can-injector", Mode: orionv1.Mode_MODE_OPS, Host: hostname(), Clock: clk.Info(),
}))
if err != nil {
    if r := refusalReason(err); isConfigRefusal(r) {
        log.Error("incompatible server", "reason", r, "detail", err) // shows both versions or modes
        os.Exit(exitConfigError)
    }
    return err // the caller retries with the server-reconnect backoff
}
bootID := hello.Msg.BootId // a change means: drop stored statuses, take new snapshots
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-009](10-decisions.md#adr-009-one-versioned-contract-hello-first), [ADR-014](10-decisions.md#adr-014-time-fields-and-clocks), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets), [ADR-043](10-decisions.md#adr-043-node-status-and-offline-releases)
- **Requirements:** [ORN-SW-02](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-TIME-02](appendix-c-requirements.md#timing-across-devices), [LA-SW-03](appendix-c-requirements.md#software-maintainers)
- **Related sections:** [§2.5](02-terms.md#25-delivery-and-identity), [§5.7.3](#573-status-messages), [§5.14](#514-events), [§7.10](07-source-runtime.md#710-clock), [§9.1](09-clients.md#91-every-client)
- **Tracker issues:** [#59](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/59) API & Protocol Specifications; [#65](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/65) Telemetry Service; [#175](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/175) Source sender
- **Code (universe):** [`areas/apps/orion/internal/delivery/doc.go`](/areas/apps/orion/internal/delivery/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/server/doc.go`](/areas/apps/orion/internal/server/doc.go) (doc.go placeholder)
<!-- refs:end -->

## 5.3 Counters and IDs

| Name | Scope | Assigned by | Resets | Format |
| --- | --- | --- | --- | --- |
| `server_id` | system | server config | never | `egse-main` |
| `boot_id` | server process | server, at start | every server start | random |
| `component_id` | server | source config | never | `can-injector` |
| `instance_id` | source process | source, at start | every process start | random |
| `session_id` | registration | server, at `Register` | new instance, or after a server restart | `s-8f2a`. A component's registration, used for delivery; not the operations session |
| `sequence` | instance | the source's sender | never within an instance | uint64, +1 per batch |
| `frame_seq` | CAN instance | CAN source | never within an instance | uint64, +1 per received frame that splits OK. A transmitted frame carries the `frame_seq` of the last received frame before the write (its command's `seq_at_write`), so it sorts right after that frame; TX frames that share a value are ordered by `received_unix`. Frames carry their `instance_id`, so within a component they sort by instance (in registration order), then `frame_seq` |
| raw-frame `sequence` | CAN instance | the CAN source's raw sender | never within an instance | uint64, +1 per `PublishRawCanRequest`; separate from the batch `sequence` |
| `revision` | server boot | server | every server start | uint64, +1 per batch taken in |
| `stream_seq` | one stream | server | per stream | uint64, +1 per message |
| `recording_seq` | server boot | server | every server start | uint64, +1 per recording item |
| raw view `position` | server boot | server | every server start | uint64, +1 per raw frame the server takes in, from any component (a backfilled frame gets its position when it arrives); resume point for `SubscribeRawCan`, like `revision` for telemetry |
| `event_seq` | operations session | server | never within the operations session; continues across server restarts | uint64, +1 per event; resume point for `WatchEvents` |
| `LogRecord.seq` | operations session | server | never within the operations session; continues across server restarts | uint64, +1 per stored log record; resume point for `WatchLogs` |
| `LogRecord.record_seq` | process instance | the process that logs | never within an instance | uint64, +1 per log record; with `instance_id`, the key the server de-duplicates shipped logs by (§5.15) |
| `status_version` | channel key per boot | server | every server start | uint64 |
| `request_id` | system | app | never; re-sends reuse it | `<operator_id>-<hex>` |
| `command_id` | server, journalled | server | survives restarts | `cmd-17` |
| `operator_id` | system | app | never | hostname plus station; never a person's name |
| `logger_id` | system | Logger config | never | `logger-egse` |

**Rules:**

1. Every counter in this table (each `uint64` one: `sequence`, `frame_seq`, raw-frame `sequence`, `revision`, `stream_seq`, `recording_seq`, raw view `position`, `event_seq`, `LogRecord.seq`, `LogRecord.record_seq` and `status_version`) MUST start at 1, and each time it resets it starts at 1 again. So a resume point of 0 means "before the first item": present 0 in `from_revision`, `from_position`, `from_seq`, `after_seq` or `RecordingPosition.recording_seq` asks for everything still kept (§5.1 rule 10b). No field uses 0 to mean "none" or "unknown".
2. **De-duplication keys.** `(instance_id, sequence)` identifies a batch, and `(instance_id, raw-frame sequence)` a raw-frame message, for the server (§5.6 rule 2d); Loggers add `component_id` (§5.9 rule 4). `command_id` identifies a write result, and `(instance_id, record_seq)` a shipped log record.

<!-- refs:start -->
**References**

- **Decisions:** [ADR-009](10-decisions.md#adr-009-one-versioned-contract-hello-first), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-020](10-decisions.md#adr-020-commands), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime), [ADR-040](10-decisions.md#adr-040-diagnostic-logs-shipped-to-the-server), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs)
- **Related sections:** [§5.5.5](#555-rawcanframe), [§5.6](#56-components-api), [§5.8](#58-telemetry), [§5.9](#59-recording), [§5.15](#515-logs), [§8.1.2](08-sources.md#812-reading)
- **Tracker issues:** [#59](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/59) API & Protocol Specifications; [#175](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/175) Source sender; [#176](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/176) Server acks; [#136](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/136) Read loop (frame_seq)
- **Code (universe):** [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go)
<!-- refs:end -->

## 5.4 Shared types

**Schema** (verbatim from `common.proto`; field-by-field reference in [Appendix B](appendix-b-message-reference.md)):

```protobuf
// Run mode. UNSPECIFIED is treated as OPS (the stricter mode).
enum Mode {
  MODE_UNSPECIFIED = 0;
  MODE_OPS = 1;
  MODE_TEST = 2;
}

// What a process is. Matches the CLI subcommand `orion <role>`.
enum Role {
  ROLE_UNSPECIFIED = 0;
  ROLE_SERVER = 1;
  ROLE_DAQ = 2;
  ROLE_CAN = 3;
  ROLE_RLCS = 4;
  ROLE_FAKE = 5;
  ROLE_LOGGER = 6;
  ROLE_REPLAY = 7;
  ROLE_APP = 8;              // Launch App backend, DAQms, other clients
  ROLE_OMNIBUS_ADAPTER = 9;  // CLI role `orion omnibus`
}

// Where a source's data really comes from. Set by code from the port scheme,
// never by config text. UNSPECIFIED is refused in ops.
enum SourceType {
  SOURCE_TYPE_UNSPECIFIED = 0;
  SOURCE_TYPE_CAN = 1;
  SOURCE_TYPE_DAQ = 2;
  SOURCE_TYPE_RLCS = 3;
  SOURCE_TYPE_FAKE = 4;      // random numbers for development; data is SIMULATED; refused in ops
  SOURCE_TYPE_MOCK = 5;      // mock:<scenario> ports; data is SIMULATED; refused in ops
  SOURCE_TYPE_REPLAY = 6;    // the replay role (orion replay, its file: input); data is SIMULATED; refused in ops
  SOURCE_TYPE_OMNIBUS_ADAPTER = 7;
}

// What kind of link a source talks over. Shown on the connection bar and used
// by send rules. UNSPECIFIED is treated as read-only.
enum Connection {
  CONNECTION_UNSPECIFIED = 0;
  CONNECTION_UMBILICAL = 1;       // pad support board on the rocket's CAN bus
  CONNECTION_LIVE_TELEMETRY = 2;  // LTT ground station (radio + USB debug board); two-way
  CONNECTION_USB_DEBUG = 3;       // a USB debug board on a desk or laptop; two-way, same rules as every route
  CONNECTION_LABJACK = 4;
  CONNECTION_RLCS_CLIENTSIDE = 5;
  CONNECTION_NONE = 6;            // fake, replay
  CONNECTION_OMNIBUS = 7;         // the Omnibus adapter (migration)
}

// Value type of a channel or parameter. UNSPECIFIED is invalid.
enum ValueType {
  VALUE_TYPE_UNSPECIFIED = 0;
  VALUE_TYPE_NUMBER = 1;
  VALUE_TYPE_TEXT = 2;
  VALUE_TYPE_ENUM = 3;
  VALUE_TYPE_FLAG = 4;
}

// How far to trust a whole series. Per-value failures are `problems`, not quality.
// UNSPECIFIED is treated as invalid.
enum Quality {
  QUALITY_UNSPECIFIED = 0;
  QUALITY_VALID = 1;
  QUALITY_SIMULATED = 2;     // fake, mock or replay: must never look like live data
}

// Unit of a loss count. Each source declares one in Register.
// UNSPECIFIED is allowed only where the count is absent (amount unknown).
enum LostUnit {
  LOST_UNIT_UNSPECIFIED = 0;  // not set; allowed only where the count is absent (amount unknown)
  LOST_UNIT_FRAMES = 1;      // CAN frames
  LOST_UNIT_SCANS = 2;       // DAQ scans (one sample on every channel)
  LOST_UNIT_SAMPLES = 3;
  LOST_UNIT_BATCHES = 4;
  LOST_UNIT_PACKETS = 5;     // RLCS packets
}

// One value. Used for command parameters, snapshots and catalog defaults.
// Bulk telemetry uses typed columns instead (telemetry.proto).
message Value {
  oneof kind {
    double number = 1;
    string text = 2;
    string enum_value = 3;   // a name from the catalog's enum_values
    bool flag = 4;
  }
}

message Range {
  double min = 1;
  double max = 2;
}
```


| Enum | Values | `UNSPECIFIED` means |
| --- | --- | --- |
| `Mode` | `OPS`, `TEST` | ops |
| `Role` | `SERVER`, `DAQ`, `CAN`, `RLCS`, `FAKE`, `LOGGER`, `REPLAY`, `APP`, `OMNIBUS_ADAPTER` | invalid |
| `SourceType` | `CAN`, `DAQ`, `RLCS`, `FAKE`, `MOCK`, `REPLAY`, `OMNIBUS_ADAPTER` | refused in ops |
| `Connection` | `UMBILICAL`, `LIVE_TELEMETRY`, `USB_DEBUG`, `LABJACK`, `RLCS_CLIENTSIDE`, `NONE`, `OMNIBUS` | read-only |
| `ValueType` | `NUMBER`, `TEXT`, `ENUM`, `FLAG` | invalid |
| `Quality` | `VALID`, `SIMULATED` | invalid |
| `LostUnit` | `FRAMES`, `SCANS`, `SAMPLES`, `BATCHES`, `PACKETS` (RLCS) | allowed only where the count is absent (amount unknown, §5.5.4); invalid anywhere else |

- **`Value`:** exactly one of `number` (double), `text`, `enum_value` (a name from the catalog's `enum_values`) or `flag` (bool). Used for params, snapshots and catalog defaults. Bulk telemetry uses typed columns instead [ADR-010].
- **`Range`:** `min` and `max` (doubles).

<!-- refs:start -->
**References**

- **Decisions:** [ADR-002](10-decisions.md#adr-002-one-binary-the-role-is-a-subcommand), [ADR-010](10-decisions.md#adr-010-typed-columns), [ADR-012](10-decisions.md#adr-012-per-value-problems-enums-start-at-zero), [ADR-013](10-decisions.md#adr-013-loss-counting-and-gaps), [ADR-025](10-decisions.md#adr-025-configuration), [ADR-027](10-decisions.md#adr-027-mocks), [ADR-044](10-decisions.md#adr-044-the-omnibus-adapter)
- **Requirements:** [ORN-SW-08](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-LOG-02](appendix-c-requirements.md#anyone-reviewing-a-test-event-history)
- **Related sections:** [§2.2](02-terms.md#22-processes-and-roles), [§6.1](06-configuration.md#61-command-line), [§6.3](06-configuration.md#63-port-grammar-sources), [§8.4](08-sources.md#84-fake-source-orion-fake)
- **Tracker issues:** [#59](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/59) API & Protocol Specifications; [#86](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/86) Message Validation
<!-- refs:end -->

## 5.5 Telemetry data

<!-- refs:start -->
**References**

- **Decisions:** [ADR-010](10-decisions.md#adr-010-typed-columns), [ADR-012](10-decisions.md#adr-012-per-value-problems-enums-start-at-zero), [ADR-013](10-decisions.md#adr-013-loss-counting-and-gaps), [ADR-014](10-decisions.md#adr-014-time-fields-and-clocks)
- **Related sections:** [§2.3](02-terms.md#23-data), [§7.5](07-source-runtime.md#75-series-batches-and-output)
- **Tracker issues:** [#59](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/59) API & Protocol Specifications; [#172](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/172) DAQ converter; [#154](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/154) CAN converter
- **Code (universe):** [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go), [`areas/apps/orion/internal/component/doc.go`](/areas/apps/orion/internal/component/doc.go) (doc.go placeholder)
<!-- refs:end -->

### 5.5.1 `TelemetryBatch`

**Schema** (verbatim from `telemetry.proto`; field-by-field reference in [Appendix B](appendix-b-message-reference.md)):

```protobuf
message TelemetryBatch {
  string component_id = 1;
  string instance_id = 2;
  string session_id = 3;
  uint64 sequence = 4;               // +1 per batch within an instance; assigned by the sender
  double batch_built_unix = 5;       // when the source finished building this batch
  repeated double sample_times_unix = 6;  // shared times (DAQ: anchor + scan / actual rate)
  double requested_rate_hz = 7;      // fixed-rate sources only
  double actual_rate_hz = 8;         // the rate the device reported at stream start
  uint32 lost = 9;                   // given up at the source since the previous batch, in lost_unit; exact (0 = none)
  LostUnit lost_unit = 10;           // must equal the unit the source declared in Register
  repeated ChannelSeries series = 11;  // may be empty if only `lost` is reported
  bool backfill = 12;                // re-sent after the server missed it (§5.16); live subscribers slot it in by sample time
  uint32 units = 13;                 // how many loss units this batch covers (DAQ: scans; CAN: frames; RLCS: packets)
  bool stream_restarted = 14;        // first batch after the source re-anchored its sample times (DAQ: a stream restart, a reopen, or a short read): data before it is missing, amount unknown
  repeated Gap replayed_gaps = 15;   // REPLAY components only: gaps recorded in the file just before this batch's samples, re-sent with their recorded reason and count
}
```


| Field | Type | Meaning |
| --- | --- | --- |
| `component_id`, `instance_id`, `session_id` | string | Who sent it |
| `sequence` | uint64 | +1 per batch within the instance; assigned by the sender |
| `batch_built_unix` | double | When the source finished building the batch |
| `sample_times_unix` | repeated double | Shared sample times (DAQ: anchor + scan ÷ `actual_rate_hz`) |
| `requested_rate_hz`, `actual_rate_hz` | double | Fixed-rate sources only. `actual` is the rate the device reported at stream start. |
| `lost`, `lost_unit` | uint32, `LostUnit` | Given up at the source since the previous batch, exactly (0 = none), in the unit the source declared in `Register` (§5.5.4) |
| `series` | repeated `ChannelSeries` | Zero or more; empty only when reporting `lost` |
| `backfill` | bool | Re-sent after the server missed it (§5.16). Live subscribers and the 10-minute history get it too; apps slot it in by sample time instead of appending |
| `units` | uint32 | How many loss units the batch covers (DAQ: scans; CAN: frames; RLCS: packets), so a sender that gives the batch up knows how much to report |
| `stream_restarted` | bool | The first batch after the source re-anchored its sample times (DAQ: a stream restart, a reopen, or a short read): data before it is missing, and nobody knows how much |
| `replayed_gaps` | repeated `Gap` | Replay only: the gaps recorded in the file just before this batch's samples, with their recorded reason and count |

**Rules:**

1. `lost_unit` MUST equal the `lost_unit` the source declared in `Register` (§5.6 rule 2f). The server MUST drop a batch whose unit differs (counted in `rejected`, §5.5.2 rule 5).
2. `units` MUST be the number of loss units the batch covers: the scans in a DAQ batch, the frames behind a CAN batch, the packets behind an RLCS batch.
3. **Re-anchors.** A source MUST set `stream_restarted` on the first batch it builds after every re-anchor of its sample times: for DAQ, a stream restart, a reopen of the device, or a short read (fewer scans than asked for), since each takes a new time anchor. It MUST NOT estimate how much was missed. The server MUST then send a `Gap { reason: STREAM_RESTART }` with no count, in the source's declared unit, ahead of that batch to every subscriber whose keys include the component and to every Logger (§5.5.4) [ADR-013].
4. **Replayed gaps.** Replay re-sends the gaps recorded in a file in `replayed_gaps`, on the batch that follows them. Only a component with `source_type` `REPLAY` may set it: the server MUST drop a batch from any other component that carries `replayed_gaps`, and count it in `rejected` (§5.5.2 rule 5). For a replay batch, the server MUST forward each replayed gap, ahead of the batch's samples, to every subscriber whose keys include the component and to every Logger, with the batch's `component_id` and the recorded `reason`, `count` (absent when the recording didn't know it) and `unit` [ADR-013, ADR-019].

<!-- refs:start -->
**References**

- **Decisions:** [ADR-010](10-decisions.md#adr-010-typed-columns), [ADR-013](10-decisions.md#adr-013-loss-counting-and-gaps), [ADR-014](10-decisions.md#adr-014-time-fields-and-clocks), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs)
- **Requirements:** [ORN-DAQ-01](appendix-c-requirements.md#daq-operator), [ORN-DAQ-02](appendix-c-requirements.md#daq-operator)
- **Related sections:** [§5.6](#56-components-api), [§7.5](07-source-runtime.md#75-series-batches-and-output)
- **Tracker issues:** [#172](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/172) DAQ converter; [#154](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/154) CAN converter; [#59](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/59) API & Protocol Specifications
- **Code (universe):** [`areas/apps/orion/internal/component/doc.go`](/areas/apps/orion/internal/component/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/delivery/doc.go`](/areas/apps/orion/internal/delivery/doc.go) (doc.go placeholder)
<!-- refs:end -->

### 5.5.2 `ChannelSeries`

**Schema** (verbatim from `telemetry.proto`; field-by-field reference in [Appendix B](appendix-b-message-reference.md)):

```protobuf
// All samples of one channel in one batch. Never split.
message ChannelSeries {
  string device_id = 1;
  string channel_id = 2;
  oneof values {
    NumberColumn numbers = 3;
    TextColumn texts = 4;
    EnumColumn enums = 5;
    FlagColumn flags = 6;
  }
  SampleTimes own_sample_times = 7;        // this series' own times (CAN: when the source received each frame); absent: the batch's sample_times_unix apply (DAQ)
  Quality quality = 8;
  repeated ProblemRange problems = 9;
  repeated double voltage_readings = 10;   // DAQ: the voltage reading behind each value
  repeated uint64 source_seqs = 11;        // per-sample source sequence (CAN: frame_seq); used to confirm commands
  repeated uint32 board_ms = 12;           // CAN: raw 16-bit board clock; analysis only, never sort by it
}

// A list of sample times, one per value (wall clock, unix seconds).
message SampleTimes {
  repeated double times_unix = 1;  // one per value, in order
}

message NumberColumn { repeated double values = 1; }   // NaN allowed only where a problem covers it

message TextColumn { repeated string values = 1; }

message EnumColumn { repeated string values = 1; }

message FlagColumn { repeated bool values = 1; }
```


| Field | Type | Meaning |
| --- | --- | --- |
| `device_id`, `channel_id` | string | The channel |
| `values` (oneof) | `numbers` / `texts` / `enums` / `flags` | One typed column, matching the channel's `type` |
| `own_sample_times` | `SampleTimes { times_unix }` | Own times, one per value (CAN: receive time per frame). Absent means the batch's `sample_times_unix` apply (DAQ) |
| `quality` | `Quality` | `VALID` or `SIMULATED` |
| `problems` | repeated `ProblemRange` | Bad values, by index range |
| `voltage_readings` | repeated double | DAQ: the voltage reading behind each value |
| `source_seqs` | repeated uint64 | Per-value source sequence (CAN `frame_seq`); used for confirmation |
| `board_ms` | repeated uint32 | CAN: raw 16-bit board clock; analysis only |

**Rules:**

1. A batch MUST carry at most one series per channel. A series MUST NOT be split [ADR-010].
2. A series MUST take its times from exactly one place: its own `own_sample_times` when present, or the batch's `sample_times_unix` when it's absent. `voltage_readings`, `source_seqs` and `board_ms`, when present, MUST have one entry per value. A server MUST drop a batch that breaks this rule (counted in `rejected`) and keep the stream open [ADR-014].
3. `NaN` MAY appear in `numbers` or `voltage_readings` only where a problem covers it. JSON encoders MUST write `NaN` as the string `"NaN"` [ADR-010].
4. A source MUST send a `CatalogUpdate` before the first batch that uses a new channel [ADR-016].
5. **What the server drops:** the server MUST drop a batch that breaks any rule in this section, or that names a component, a channel or a column type that doesn't match the registration (its `Register` catalog plus every `CatalogUpdate` since). It MUST count the batch in `rejected`, keep the stream open, ack it as arrived (§5.6 rule 2b), and give it no revision [ADR-010, ADR-016].
6. A series for a channel named in any `CommandInfo.confirms_via` MUST carry `source_seqs`, one per value, from the same counter the source reports as `seq_at_write` (CAN: `frame_seq`). Without them the command can't be confirmed (§5.10) [ADR-020].

*Example (illustrative): building batches in a source*

**How it works:**

**DAQ:** all channels share one list of sample times. Each value has its voltage reading, and a skipped scan is `NaN`, marked by a problem.

**CAN:** each channel has its own times (when each frame arrived), plus `source_seqs`, which later prove a command took effect.

The sender fills in `sequence`.

```go
// Source side: what a DAQ batch and a CAN batch look like when built (the runtime's batch builder does this).
daq := &orionv1.TelemetryBatch{
    ComponentId: "daq-main", InstanceId: inst, SessionId: sess, // Sequence is set by the sender
    BatchBuiltUnix: 1793291071.026,
    SampleTimesUnix: []float64{1793291071.000, 1793291071.001, 1793291071.002}, // shared by every series
    RequestedRateHz: 1000, ActualRateHz: 1000,
    Series: []*orionv1.ChannelSeries{{
        DeviceId: "labjack-t7", ChannelId: "opt-301-ox-tank", Quality: orionv1.Quality_QUALITY_VALID,
        Values:          &orionv1.ChannelSeries_Numbers{Numbers: &orionv1.NumberColumn{Values: []float64{612.4, math.NaN(), 612.5}}},
        VoltageReadings: []float64{2.9496, math.NaN(), 2.9500},
        Problems:        []*orionv1.ProblemRange{{Problem: orionv1.Problem_PROBLEM_SKIPPED_SCAN, First: 1, Count: 1}},
    }},
}
can := &orionv1.TelemetryBatch{
    ComponentId: "can-injector", InstanceId: inst, SessionId: sess, BatchBuiltUnix: 1793291071.204,
    Series: []*orionv1.ChannelSeries{{
        DeviceId: "ox-injector-valve", ChannelId: "state", Quality: orionv1.Quality_QUALITY_VALID,
        Values:          &orionv1.ChannelSeries_Enums{Enums: &orionv1.EnumColumn{Values: []string{"OFF"}}},
        OwnSampleTimes:  &orionv1.SampleTimes{TimesUnix: []float64{1793291071.196}}, // own times: when each frame was received
        SourceSeqs:      []uint64{55033},            // frame_seq, used to confirm commands
        BoardMs:         []uint32{37600},
    }},
}
```

*Example (illustrative): reading samples in a client*

**How it works:** `EachSample` hides the difference between shared and per-series times. The app only decides how to draw a good value, and how to show one that a problem covers.

```go
// Consumer side: walk every sample without caring whether times are shared or per series.
orion.EachSample(batch, func(key string, t float64, v orion.Sample, invalid bool) {
    if invalid {
        plot.MarkBad(key, t) // covered by a problem: show it as bad, never as a reading
        return
    }
    plot.Add(key, t, v.Number())
})
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-010](10-decisions.md#adr-010-typed-columns), [ADR-012](10-decisions.md#adr-012-per-value-problems-enums-start-at-zero), [ADR-014](10-decisions.md#adr-014-time-fields-and-clocks), [ADR-016](10-decisions.md#adr-016-catalog-names), [ADR-020](10-decisions.md#adr-020-commands), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime)
- **Requirements:** [ORN-GNC-02](appendix-c-requirements.md#controls-gnc-members), [ORN-DAQ-02](appendix-c-requirements.md#daq-operator), [ORN-SAFE-05](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-TEL-01](appendix-c-requirements.md#telemetry-operator)
- **Related sections:** [§5.5.3](#553-problemrange), [§5.10](#510-commands-arming-and-raw-can), [§7.5](07-source-runtime.md#75-series-batches-and-output), [§8.1.2](08-sources.md#812-reading), [§8.2](08-sources.md#82-daq-source-orion-daq), [§9.2](09-clients.md#92-reading-telemetry)
- **Tracker issues:** [#172](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/172) DAQ converter; [#154](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/154) CAN converter; [#166](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/166) DAQ quality and problems
- **Code (universe):** [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go), [`areas/apps/orion/internal/component/doc.go`](/areas/apps/orion/internal/component/doc.go) (doc.go placeholder)
<!-- refs:end -->

### 5.5.3 `ProblemRange`

**Schema** (verbatim from `telemetry.proto`; field-by-field reference in [Appendix B](appendix-b-message-reference.md)):

```protobuf
message ProblemRange {
  Problem problem = 1;
  uint32 first = 2;          // index into this series' samples
  uint32 count = 3;          // how many samples in a row
  string detail = 4;         // optional, for people
}

// Why a single value is bad. A value is INVALID exactly when a problem covers it.
enum Problem {
  PROBLEM_UNSPECIFIED = 0;
  PROBLEM_SKIPPED_SCAN = 1;         // DAQ: the scan never happened; value (and voltage reading) NaN
  PROBLEM_NO_CALIBRATED_VALUE = 2;  // DAQ: calibration gave no real number; value NaN, voltage reading kept
  PROBLEM_OUT_OF_RANGE = 3;         // outside the catalog range; number kept
  PROBLEM_UNDECODABLE = 4;          // CAN: field did not decode (e.g. unknown enum id); text holds the raw form
}
```


| Field | Type | Meaning |
| --- | --- | --- |
| `problem` | `Problem` | `SKIPPED_SCAN` (value and voltage reading `NaN`), `NO_CALIBRATED_VALUE` (value `NaN`, voltage reading kept), `OUT_OF_RANGE` (number kept), `UNDECODABLE` (the raw form in `texts`) |
| `first`, `count` | uint32 | Index range into the series |
| `detail` | string | Optional, for people |

<!-- refs:start -->
**References**

- **Decisions:** [ADR-012](10-decisions.md#adr-012-per-value-problems-enums-start-at-zero)
- **Requirements:** [ORN-SW-01](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer)
- **Related sections:** [§2.3](02-terms.md#23-data), [§8.1.2](08-sources.md#812-reading), [§8.2](08-sources.md#82-daq-source-orion-daq)
- **Tracker issues:** [#166](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/166) DAQ quality and problems; [#135](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/135) Naming and catalog (UNDECODABLE)
<!-- refs:end -->

### 5.5.4 `Gap`

**Schema** (verbatim from `telemetry.proto`; field-by-field reference in [Appendix B](appendix-b-message-reference.md)):

```protobuf
message Gap {
  string component_id = 1;
  optional uint32 count = 2;  // absent: amount unknown; present: exactly this many (0 included)
  LostUnit unit = 3;          // UNSPECIFIED only when count is absent
  GapReason reason = 4;
}

enum GapReason {
  GAP_REASON_UNSPECIFIED = 0;
  GAP_REASON_LOST_AT_SOURCE = 1;     // the source couldn't keep it (its unacked window overflowed while connected); from TelemetryBatch.lost or PublishRawCanRequest.lost
  GAP_REASON_LOST_IN_TRANSIT = 2;    // this subscriber's buffer overflowed
  GAP_REASON_OUTAGE = 3;             // lost to an outage: an acked source's backfill window ran out, or a source that isn't acked couldn't send while disconnected; from lost on the first newly built message after a (re)registration
  GAP_REASON_RESYNC = 4;             // after a resume that's no longer possible, a server restart, or a component restart (new instance_id); amount unknown
  GAP_REASON_STREAM_RESTART = 5;     // the source re-anchored its sample times (DAQ: a stream restart, a reopen, or a short read); amount unknown
}
```


| Field | Type | Meaning |
| --- | --- | --- |
| `component_id` | string | Whose data is missing |
| `count` | optional uint32 | How much: absent means the amount is unknown; present means exactly that many, 0 included (§5.1 rule 10) |
| `unit` | `LostUnit` | The unit of `count`. `UNSPECIFIED` only when `count` is absent |
| `reason` | `GapReason` | `LOST_AT_SOURCE` (the source's unacked window overflowed while connected), `LOST_IN_TRANSIT` (this subscriber's buffer overflowed), `OUTAGE` (lost to an outage: an acked source's window ran out, or a source that isn't acked couldn't send while disconnected), `RESYNC` (a resume that's no longer possible, a server restart, or a component restart with a new `instance_id`; amount unknown), `STREAM_RESTART` (the source re-anchored its sample times, DAQ: a stream restart, a reopen or a short read; amount unknown) |

**Rules:**

1. The server MUST send a `Gap` to every subscriber whose keys include that component, even if the batch itself would have been filtered out [ADR-013].
2. A `Gap` MUST set `count` exactly when the amount is known, and leave it out when it isn't. `unit` MAY be `UNSPECIFIED` only when `count` is absent; a receiver MUST treat any other `UNSPECIFIED` unit as invalid [ADR-012, ADR-013].
3. `RESYNC` and `STREAM_RESTART` gaps never carry a count. A gap re-sent by replay keeps the count it was recorded with, present or absent.

**Who counts lost data:**

- **The source** (any source) counts what it had to give up, in the one unit it declared in `Register`, and reports the count in `lost` on a later batch. Loss it hasn't reported yet carries forward to the next batch it builds:
    - an acked source (DAQ, CAN): data from an outage that outlasted its 30 s backfill window, or its window overflowing while connected. An outage shorter than the window loses nothing: the source re-sends after it resumes. Loss given up during an outage MUST be held and reported on the **first newly built batch** after the resume, never on a re-sent one;
    - a source that isn't acked (RLCS, fake, the Omnibus adapter): what it read but couldn't send while disconnected (RLCS: `PACKETS`; fake: `SAMPLES`), reported on its first batch after re-registering.

  The server tells an outage from an overflow the same way for every source: `lost` on the first batch with `backfill = false` after a registration (a reconnect, or a server restart) is `OUTAGE`; any other `lost` is `LOST_AT_SOURCE` (§5.6 rule 2e).
- **The source, when it re-anchors** (DAQ: a stream restart, a reopen, or a short read): it sets `stream_restarted` on the next batch, and the server sends a `Gap { reason: STREAM_RESTART }` with no count (§5.5.1 rule 3). Orion never estimates the hole from the clock.
- **Replay:** the gaps recorded in the file are re-sent in `replayed_gaps` and forwarded as recorded, reason and count unchanged (§5.5.1 rule 4).
- **The server, when a component restarts:** a registration with a new `instance_id` means the old instance's unacknowledged data is gone, and nobody knows how much. The server MUST send every telemetry subscriber whose keys include that component, and every Logger, a `Gap { reason: RESYNC }` with no count for it (§5.6).
- **The server** counts per subscriber: when one slow client's buffer overflows, only that client gets a `Gap` (`LOST_IN_TRANSIT`, with the count of batches it missed).
- **After a server restart** or a resume that's no longer possible, recording subscribers get `RESYNC`.
- **Loggers** record every gap, so a recording always shows where it has a hole.

<!-- refs:start -->
**References**

- **Decisions:** [ADR-013](10-decisions.md#adr-013-loss-counting-and-gaps), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs)
- **Requirements:** [ORN-DAQ-01](appendix-c-requirements.md#daq-operator), [ORN-SW-10](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer)
- **Related sections:** [§5.6](#56-components-api), [§5.8](#58-telemetry), [§5.9](#59-recording), [§5.12.2](#5122-queues), [§5.16](#516-backfill)
- **Tracker issues:** [#65](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/65) Telemetry Service; [#71](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/71) Logging Service & Format; [#175](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/175) Source sender; [#176](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/176) Server acks
<!-- refs:end -->

### 5.5.5 `RawCanFrame`

**Schema** (verbatim from `telemetry.proto`; field-by-field reference in [Appendix B](appendix-b-message-reference.md)):

```protobuf
// One raw CAN frame, received or transmitted, for the CAN log view (backfilled after a reconnect; never recorded by Loggers; the CAN source's .canlog is the raw record).
message RawCanFrame {
  string component_id = 1;
  string instance_id = 10;   // the CAN source instance that read or wrote it; frame_seq counts within it
  uint64 frame_seq = 2;
  double received_unix = 3;  // RX: when received. TX: when written
  uint32 sid = 4;            // 29-bit
  bytes data = 5;            // 0-8 bytes
  string decoded_text = 6;   // Parsley-go FormatLine, unpadded; for people, never parsed
  FrameDirection direction = 7;
  string request_id = 8;     // TX: the command or raw send that caused it
  string operator_id = 9;    // TX: the requesting station
}

// UNSPECIFIED is treated as RX.
enum FrameDirection {
  FRAME_DIRECTION_UNSPECIFIED = 0;
  FRAME_DIRECTION_RX = 1;
  FRAME_DIRECTION_TX = 2;
}
```


| Field | Type | Meaning |
| --- | --- | --- |
| `component_id` | string | Which link |
| `instance_id` | string | The CAN source instance that read or wrote it; `frame_seq` counts within it |
| `frame_seq` | uint64 | The CAN source's frame sequence |
| `received_unix` | double | RX: when the source received it. TX: when it was written |
| `sid` | uint32 | 29-bit CAN ID |
| `data` | bytes | 0–8 bytes |
| `decoded_text` | string | Parsley-go `FormatLine`, unpadded. For people; never parsed. |
| `direction` | `FrameDirection` | `RX` (received) or `TX` (transmitted) [ADR-038] |
| `request_id`, `operator_id` | string | TX only: the command or raw send that caused it, and the requesting station |

**Order:** within one component, frames MUST be ordered by instance first (an earlier instance's frames before a later one's, in the order the server saw the instances register), then by `frame_seq`, with TX frames that share a `frame_seq` ordered by `received_unix`. `frame_seq` restarts with each instance, so it's never compared across instances. Across components, frames are ordered by `received_unix` [ADR-038].

<!-- refs:start -->
**References**

- **Decisions:** [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-030](10-decisions.md#adr-030-parsley), [ADR-038](10-decisions.md#adr-038-transmitted-frames-are-logged), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs)
- **Requirements:** [ORN-AV-02](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers), [LA-TEL-06](appendix-c-requirements.md#telemetry-operator-1), [LA-AV-01](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers-bench-mode)
- **Related sections:** [§5.3](#53-counters-and-ids), [§5.8](#58-telemetry), [§8.1.2](08-sources.md#812-reading), [§9.2a](09-clients.md#92a-the-can-log-view-and-the-log-view)
- **Tracker issues:** [#154](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/154) CAN converter; [#119](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/119) Parsley-go FormatLine; [#136](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/136) Read loop
- **Code (universe):** [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go)
<!-- refs:end -->

## 5.6 Components API

**Schema** (verbatim from `command.proto`, `common.proto`, `services.proto`, `status.proto`; field-by-field reference in [Appendix B](appendix-b-message-reference.md)):

```protobuf
service ComponentService {
  rpc Register(RegisterRequest) returns (RegisterResponse);  // Declare the component's catalog after Hello; returns the session, and the resume point when acked_delivery is set.
  // Batches and catalog updates up; acks down (acks only when acked_delivery).
  rpc PublishTelemetry(stream PublishTelemetryRequest) returns (stream PublishTelemetryResponse);
  rpc PublishRawCan(stream PublishRawCanRequest) returns (stream PublishRawCanResponse);  // Raw CAN frames (RX and TX) from a CAN source, for the CAN log view; acked and backfilled like batches, never recorded by Loggers.
  rpc ReportHealth(stream ReportHealthRequest) returns (ReportHealthResponse);  // One health report about every second; latest value only, never acked.
  // Dispatches down; results up. Only sources that own commandable devices open it.
  rpc CommandChannel(stream CommandChannelRequest) returns (stream CommandChannelResponse);
}

message RegisterRequest {
  ComponentInfo component = 1;
  string instance_id = 2;     // random per process start: tells a restart from a reconnect
  Mode mode = 3;              // must match the server
  bool acked_delivery = 4;    // acks, backfill and resume: true for the native DAQ and CAN sources only (never the Omnibus adapter)
  LostUnit lost_unit = 5;     // the one unit this source counts loss in (DAQ: SCANS; CAN: FRAMES; RLCS: PACKETS); required
}

message RegisterResponse {
  string session_id = 1;
  optional DeliveryPoint resume_after = 2;  // acked sources only: last batch the server has from this instance
  optional DeliveryPoint raw_resume_after = 3;  // acked CAN sources only: last raw-frame message the server has
  repeated OperationDefinition operations = 4;  // the operations file's named operations for this component's devices; the source checks them
}

message DeliveryPoint {
  string session_id = 1;
  uint64 sequence = 2;
}

// One named operation from the reviewed operations file, as the server sends
// it to a source in RegisterResponse. The source checks it against its own
// RocketCAN definitions.
message OperationDefinition {
  repeated string device_ids = 1;  // the registering component's devices it applies to
  CommandInfo info = 2;            // the operation as it appears in the catalog
  string message = 3;              // the RocketCAN message it sends, e.g. "ALT_ARM_CMD"
  map<string, Value> fields = 4;   // the RocketCAN field values it sets
  string metadata_from = 5;        // where the message's metadata comes from, as in the operations file (e.g. "device")
}

// Set on the first message of every source stream (PublishTelemetry,
// PublishRawCan, ReportHealth, CommandChannel); ties the stream to a Register.
message SourceBinding {
  string component_id = 1;   // the registered component
  string instance_id = 2;    // the registering process instance
  string session_id = 3;     // from RegisterResponse
}

message PublishTelemetryRequest {
  oneof item {
    TelemetryBatch batch = 1;
    CatalogUpdate catalog_update = 2;  // always before the first batch that uses the new channel
  }
  SourceBinding binding = 3;  // first message of the stream only
}

message PublishTelemetryResponse {
  oneof item {
    Ack ack = 1;
  }
}

// Cumulative: every message on this stream (batches on PublishTelemetry, raw-frame messages on PublishRawCan)
// up to and including acked_through has arrived.
message Ack {
  string session_id = 1;
  uint64 acked_through = 2;
}

message PublishRawCanRequest {
  repeated RawCanFrame frames = 1;
  string session_id = 2;     // the session the frames were read in (the original one when backfilled)
  uint64 sequence = 3;       // +1 per message, set by the sender, never resets within an instance
  bool backfill = 4;         // re-sent after a reconnect
  uint32 lost = 5;           // raw frames given up at the source since the previous message (unit: frames; exact). On the first
                             // newly built message after a (re)registration it's an outage (OUTAGE); otherwise LOST_AT_SOURCE
  SourceBinding binding = 6; // first message of the stream only
}

message PublishRawCanResponse {
  oneof item {
    Ack ack = 1;             // cumulative, on the raw-frame sequence
  }
}

message ReportHealthRequest {
  HealthReport report = 1;
  SourceBinding binding = 2;  // first message of the stream only
}

// Sent by every source about once a second. One core for every source kind.
message HealthReport {
  string component_id = 1;
  string instance_id = 2;
  string session_id = 3;
  LinkState link_state = 4;
  string detail = 5;                 // optional, for people, e.g. "next retry in 4 s"
  double last_activity_unix = 6;     // last data from the hardware; display only
  uint32 lag_ms = 7;                 // from reading to hand-off to the sender (the network isn't counted); drives DEGRADED
  double rate = 8;                   // measured throughput
  string rate_unit = 9;              // "frames/s", "scans/s", "packets/s"
  map<string, double> counters = 10; // shared names (output_errors, hardware_reconnects, server_reconnects, ...) + source-specific
  ClockInfo clock = 11;              // refreshed about every minute
  StatusReason reason = 12;          // why the link isn't UP, or why the source is degraded; UNSPECIFIED while all is well
  optional string hardware_id = 13;  // the device actually opened, e.g. the LabJack serial number; absent: none is open
}

// The hardware link of a source. UNSPECIFIED is treated as DOWN.
enum LinkState {
  LINK_STATE_UNSPECIFIED = 0;
  LINK_STATE_UP = 1;
  LINK_STATE_CONNECTING = 2;
  LINK_STATE_DOWN = 3;
}

message CommandChannelRequest {   // source -> server
  oneof item {
    DispatchResult result = 1;
    SettleUpdate settle = 2;
    QueryReply query_reply = 3;
    Heartbeat heartbeat = 4;
  }
  SourceBinding binding = 5;  // first message of the stream only
}

message CommandChannelResponse {  // server -> source
  oneof item {
    Dispatch dispatch = 1;
    Cancel cancel = 2;
    Query query = 3;
    Heartbeat heartbeat = 4;
  }
}

// Server -> source.
message Dispatch {
  string command_id = 1;
  string request_id = 2;
  string session_id = 3;
  uint32 remaining_ms = 4;   // the source sets its local monotonic deadline from this
  bool safe_state = 5;       // jumps the queue; cancels queued commands for the same target; stops a running scripted sequence
  oneof body {
    GenericCommand command = 6;
    RawCanSend raw_can = 7;
    RawCanSequence raw_sequence = 8;  // scripted steps; the CAN source times them
  }
}

message GenericCommand {
  string target = 1;
  string operation = 2;
  map<string, Value> params = 3;
  string prio = 4;           // from CommandRequest.prio; the CAN source builds the frame with it as given
}

// Source -> server.
message DispatchResult {
  string command_id = 1;
  WriteOutcome outcome = 2;
  uint64 seq_at_write = 3;       // the source's sequence right after the write
  optional uint64 settle_after_seq = 4;  // only samples with source_seqs above this can confirm; absent: not yet known (a SettleUpdate follows)
  string detail = 5;             // optional, for people
  CommandReason reason = 6;      // why, for FAILED, EXPIRED and UNKNOWN outcomes
  repeated RawCanBytes written = 7;  // every frame written for this command (and, for UNKNOWN, the one that may have been); empty for FAILED and EXPIRED
}

// UNSPECIFIED is treated as UNKNOWN.
enum WriteOutcome {
  WRITE_OUTCOME_UNSPECIFIED = 0;
  WRITE_OUTCOME_WRITTEN = 1;   // becomes DISPATCHED
  WRITE_OUTCOME_FAILED = 2;
  WRITE_OUTCOME_EXPIRED = 3;
  WRITE_OUTCOME_UNKNOWN = 4;
}

// Sent later when settle_after_seq was not yet known at write time.
message SettleUpdate {
  string command_id = 1;
  uint64 settle_after_seq = 2;
}

message Cancel {
  repeated string command_ids = 1;
  CommandReason reason = 2;  // what each unwritten command ends with: CANCELLED or DISARMED
}

// What a Query asks a source for. UNSPECIFIED is answered with unknown_kind.
enum QueryKind {
  QUERY_KIND_UNSPECIFIED = 0;       // not set; answered with unknown_kind
  QUERY_KIND_RAW_CAN_MESSAGES = 1;  // every message the CAN source can encode (for ListRawCanMessages)
}

message Query {
  string query_id = 1;
  QueryKind kind = 2;
}

message QueryReply {
  string query_id = 1;
  bytes opaque = 2;           // the server never interprets it
  bool unknown_kind = 3;      // the source doesn't serve this kind; opaque is empty
}

message Heartbeat {
  uint64 heartbeat_seq = 1;
}
```


| RPC | Kind | Meaning |
| --- | --- | --- |
| `Register` | unary | Declares the catalog; returns a session, and a resume point for acked sources |
| `PublishTelemetry` | bidirectional | Batches and catalog updates up; acks down (DAQ and CAN) |
| `PublishRawCan` | bidirectional | Raw CAN frames up (RX and TX), numbered by their own `sequence`; acks down. Backfilled like batches, for the CAN log view; never recorded by Loggers [ADR-018, ADR-038] |
| `ReportHealth` | client stream | One health report about every second |
| `CommandChannel` | bidirectional | Dispatches down; results up. Opened only by sources that own commandable devices. |

| `RegisterRequest` field | Meaning |
| --- | --- |
| `component` | The full `ComponentInfo` ([§5.7.1](#571-catalog)) |
| `instance_id` | Random per process start |
| `mode` | Must match the server |
| `acked_delivery` | Acks, backfill and resume. True for the native DAQ and CAN sources only; false for every other source, including every Omnibus adapter component [ADR-018, ADR-044] |
| `lost_unit` | The one unit the source counts loss in: DAQ `SCANS`, CAN `FRAMES`, RLCS `PACKETS`, fake `SAMPLES`. Required (rule 2f) |

| `RegisterResponse` field | Meaning |
| --- | --- |
| `session_id` | The session for this registration |
| `resume_after` | `DeliveryPoint { session_id, sequence }`: the last batch the server has from this instance. Only for `acked_delivery`; absent if none |
| `raw_resume_after` | The same, for raw CAN frame messages (`PublishRawCan`). CAN sources only; absent if none |
| `operations` | `OperationDefinition { device_ids, info, message, fields, metadata_from }` for every named operation in the operations file that applies to one of the component's devices. The source checks them (rule 4d) [ADR-035] |

| Source stream message | Binding |
| --- | --- |
| `PublishTelemetryRequest`, `PublishRawCanRequest`, `ReportHealthRequest`, `CommandChannelRequest` | `binding` (`SourceBinding { component_id, instance_id, session_id }`) on the first message of the stream only (rule 0) |

**Delivery rules** [ADR-018]:

Two words used below:

- **Reconnect:** the source re-establishes its connection to the server after it drops. Every source does this by itself, with the server-reconnect backoff (0.5, 1, 2, 4, then every 5 s, §5.18; the short cap keeps the reconnect well inside the 30 s backfill window). This is separate from a hardware reconnect (reopening the USB port or the LabJack).
- **Backfill** is defined once, for both legs, in §5.16; this section is leg 1 (source → server).
- **Resume:** continuing the same session after a reconnect. The server says where to restart (`resume_after`, and `raw_resume_after` for raw CAN frames), and the source re-sends what wasn't acknowledged. Sources with `acked_delivery` (DAQ and CAN) resume.

0. **Binding.** Every source stream's first message MUST carry `binding` (`SourceBinding`) with the component, instance and session that `Register` returned. The server MUST refuse a stream whose first message has no binding, or names a session it doesn't know or one that belongs to another instance (`FAILED_PRECONDITION`, `UNBOUND_STREAM`). The binding holds for the whole stream; later messages leave it out. The server ties state to the session, never to the HTTP connection, since connection pooling and browsers make "per connection" unreliable [ADR-018].
1. A source MUST assign `sequence` in its sender, +1 per batch, never resetting within an instance.
2. **Acked delivery (DAQ and CAN)** covers everything that goes **source → server**:
    - the server MUST send cumulative `Ack { session_id, acked_through }` about every 100 ms or every 16 batches, on `PublishTelemetry` and, for CAN, separately on `PublishRawCan` (raw frame messages have their own `sequence`);
    - the source MUST keep each unacked batch for `backfill_window_s` (30 s by default), measured on its own monotonic clock from when the batch was handed to the sender, never from sample times (which can be re-anchored);
    - after a reconnect, the source MUST re-send every batch after `resume_after`, with `backfill: true` and its original `session_id` and `sequence`;
    - if there's no `resume_after` (a server restart), the source MUST re-send its whole window, and the server MUST accept it because the `instance_id` matches;
    - a batch still unacked past the window MUST be given up: its `units` counted in `dropped_<unit>` and added to the next newly built batch's `lost` (rule 2e). Data is lost only when an outage outlasts the window, or the window overflows. The Pi benchmark MUST show zero drops at full load (ORN-SW-10) [ADR-023];
    - **raw CAN frames** (`PublishRawCan`, RX and TX) follow the same rules, with their own message `sequence` (separate from the batch `sequence`) and `raw_resume_after`. This fills the hole an outage would leave in an open CAN log view: the server forwards re-sent frames to `SubscribeRawCan` subscribers marked `backfill`, and apps insert them by instance, then `frame_seq`, within a component (ties by `received_unix`, §5.5.5) instead of appending. Loggers don't record raw frames; the CAN source's `.canlog` is the raw record [ADR-038]. The server keeps only a 30 s resume buffer for the CAN log view (§5.16), so a view opened fresh mid-test starts empty;
    - **command write results** (`DispatchResult`, `SettleUpdate`): the source MUST keep every result it sent within the window and re-send them after it resumes on a new `CommandChannel`; the server MUST de-duplicate them by `command_id` (and kind).
2a. **Sources without acked delivery** (RLCS, fake, replay, the Omnibus adapter) MUST NOT keep data while disconnected. They MUST count what they read but couldn't send (in `dropped_<unit>`), and report it in `lost` on their first batch after re-registering, so the server turns it into an `OUTAGE` gap with a count (§5.5.4). The server sends no acks on their streams; a replay that publishes raw CAN frames does so live only, the same way.
2b. **What an ack means, and holes:** on each stream (`PublishTelemetry`, and `PublishRawCan` with its own `sequence`), the first message the server receives starts a run. The source sends from `resume_after` + 1, or from the oldest message it still holds if it gave up the ones before, so a jump at the start of a stream is normal: the messages skipped were given up, and their loss is reported in `lost`. After that, every message MUST be exactly one above the previous one. The server MUST set `acked_through` to the last message of the run. A batch the server drops (§5.5.2 rule 5) counts as arrived. When a message arrives after a hole in the same stream, the server MUST NOT take it in or ack it, and MUST close the stream (`ABORTED`, `SEQUENCE_HOLE`). The source then registers again and resumes from `resume_after`, which is the last message before the hole. A source MUST match acks to its window by sequence only, not by `session_id` [ADR-018].
2c. **What's marked backfill:** after a reconnect, every batch and raw message the source sends from its window MUST carry `backfill: true`, whether or not it was sent before. Batches and raw messages built after the window has drained MUST NOT [ADR-018, ADR-048].
2d. **Duplicates.** The server MUST discard a batch whose `(instance_id, sequence)` it has already taken in during this boot, and a raw-frame message whose `(instance_id, sequence)` it has already taken in, and MUST still ack it. A discarded duplicate gets no revision, isn't forwarded, and its `lost` is ignored. So history, the board-error tracker and plots never count anything twice [ADR-018].
2e. **Outage loss.** An acked source MUST hold the loss it gives up while disconnected and report it in `lost` on its first **newly built** batch after the resume, never on a re-sent one. The server MUST turn `lost` on the first batch with `backfill = false` after a registration into an `OUTAGE` gap, and any other `lost` (including the original `lost` of a re-sent batch it hadn't taken in yet) into `LOST_AT_SOURCE`. For a source that isn't acked, every batch has `backfill = false`, so this is its first batch after re-registering. Raw-frame messages follow the same rule with `PublishRawCanRequest.lost` [ADR-013, ADR-018].
2f. **Loss units.** Each source counts loss in one unit, declared once as `RegisterRequest.lost_unit`. The server MUST refuse a registration whose `lost_unit` is `UNSPECIFIED` (`INVALID_ARGUMENT`, `MISSING_FIELD`), and check each batch's `lost_unit` against it (§5.5.1 rule 1). Raw-frame loss is always in frames [ADR-013].
3. **Never backfilled:**
    - anything that goes **server → source**: `Dispatch` (commands and raw sends), `Cancel` and `Query`. A command is never re-sent (rule 3 of §5.10), and one not written before its deadline ends `EXPIRED`;
    - health reports and heartbeats (latest-value only, rule 5).
4. A new `instance_id` MUST get a new session. The server MUST NOT return an old `resume_after` to a new instance. Every source sends an `instance_id`, acked or not. When the server already had a different instance of that component, it MUST send telemetry subscribers and Loggers a `Gap { reason: RESYNC }` with no count for the component: the old instance's unacknowledged data is lost, amount unknown (§5.5.4).
4a. On every registration (the first, a reconnect, or after a server restart), `RegisterRequest.component` MUST contain every device and channel the instance has declared so far, including those it added with `CatalogUpdate`. A channel is never removed while the instance runs [ADR-016].
4b. **What `Register` checks:** the server MUST refuse a registration, with a `SessionRefusal`:
    - `INVALID_ARGUMENT`, `INVALID_ID`: an ID breaks §5.1 rule 7;
    - `INVALID_ARGUMENT`, `MISSING_FIELD`: a `ChannelInfo` leaves out what §5.7.1 requires (`type`; `enum_values` for an enum; `stale_after_ms`), a `CommandInfo` has no `confirms_via` (§5.7.1 rule 5), or `lost_unit` is `UNSPECIFIED`;
    - `INVALID_ARGUMENT`, `UNLISTED_UNIT`: a native source's `unit` isn't on the unit list (§5.11). The one exception is an Omnibus adapter component: an unlisted Omnibus unit is passed through, and the server MUST set `unit_unlisted = true` on that channel's catalog entry (§5.7.1 rule 4);
    - `INVALID_ARGUMENT`, `ACKED_NOT_ALLOWED`: `acked_delivery` is set and `source_type` isn't `DAQ` or `CAN` (config mistakes should be loud);
    - `FAILED_PRECONDITION`, `MODE_MISMATCH`: its `mode` doesn't match the server's, after reading `UNSPECIFIED` as ops (§5.1 rule 6);
    - `FAILED_PRECONDITION`, `SIMULATED_IN_OPS`: in ops, `source_type` is `FAKE`, `MOCK`, `REPLAY` or `UNSPECIFIED`;
    - `ALREADY_EXISTS`, `DUPLICATE_COMPONENT`: the component ID is already registered and connected (rule 4c);
    - `ALREADY_EXISTS`, `DUPLICATE_OPERATION`: the component offers the same (device, operation) twice (§5.7.1 rule 1) [ADR-016, ADR-025, ADR-027].
4c. **One live registration per component.** A component counts as connected from its `Register` until its `ReportHealth` stream ends, or until `heartbeat_stale_ms` after `Register` if that stream never opens. While it's connected, the server MUST refuse any other registration with the same `component_id`, whatever its `instance_id` (`ALREADY_EXISTS`, `DUPLICATE_COMPONENT`). A source reconnecting over a half-open connection is therefore refused until keepalive drops the old connection (§5.1a rule 9); its retry with backoff then succeeds. Two processes never publish as one component [ADR-018].
4d. **Operations.** In `RegisterResponse.operations`, the server MUST send the definition of every named operation in the operations file that applies to one of the registering component's devices, and MUST add those operations to the catalog for that component (§5.7.1 rule 5). The source MUST check every definition against its own RocketCAN definitions (the message, its fields and values exist, and the metadata source fits the device). If one doesn't match, the source MUST NOT publish data or open `CommandChannel` for that session. It MUST report health with `link_state` `DOWN` and reason `OPERATIONS_MISMATCH`, log each mismatch, and retry `Register` with the server-reconnect backoff [ADR-035].
5. Health is latest-value only. It is never acked or backfilled. `lag_ms` measures from reading the hardware to handing the data to the sender; the network isn't counted, so re-sending backfill never makes a source `DEGRADED`.

**`HealthReport`** [ADR-015]:

| Field | Meaning |
| --- | --- |
| `component_id`, `instance_id`, `session_id` | Who |
| `link_state` | `UP`, `CONNECTING` or `DOWN` (unspecified = down) |
| `reason` | `StatusReason`: why the link isn't `UP` (`OPEN_FAILED`, `READ_ERROR`, `READ_TIMEOUT`, `STREAM_RESTART`, `OMNIBUS_UNREACHABLE`, `OPERATIONS_MISMATCH`), or why the source is degraded while `UP` (`LOG_UNWRITABLE`). `UNSPECIFIED` while all is well (§5.7.2, §5.7.3) |
| `hardware_id` | Optional: the device actually opened, for example the LabJack serial number; absent when none is open |
| `detail` | Optional, for people, for example `"next retry in 4 s"` |
| `last_activity_unix` | Last data from the hardware; display only |
| `lag_ms` | From reading the hardware to handing the data to the sender; the network isn't counted |
| `rate`, `rate_unit` | Measured throughput: `frames/s`, `scans/s`, `packets/s` |
| `counters` | `map<string, double>`: the shared names (§5.12.1), plus source-specific ones |
| `clock` | `ClockInfo`, refreshed about every minute [ADR-014] |

**`CommandChannel` messages:**

| Message | Direction | Fields |
| --- | --- | --- |
| `Dispatch` | server → source | `command_id`, `request_id`, `session_id`, `remaining_ms`, `safe_state`, and one of `command` (`GenericCommand { target, operation, params, prio }`), `raw_can` (`RawCanSend`) or `raw_sequence` (`RawCanSequence { steps }`, timed by the source) |
| `Cancel` | server → source | `command_ids`, and the `reason` each unwritten one ends with (`CANCELLED` or `DISARMED`) |
| `Query` / `QueryReply` | both | `query_id`, `kind` (`QueryKind`, for example `RAW_CAN_MESSAGES`), opaque `bytes` (for example the raw-CAN message list); the server never interprets the bytes. A source that doesn't serve the kind (or gets `UNSPECIFIED`) replies with `unknown_kind = true` |
| `DispatchResult` | source → server | `command_id`, `outcome` (`WRITTEN`, `FAILED`, `EXPIRED`, `UNKNOWN`), `seq_at_write`, `settle_after_seq` (optional; absent = not yet known), `reason` (`CommandReason`), `written` (the frames written), `detail` |
| `SettleUpdate` | source → server | `command_id`, `settle_after_seq`, when it wasn't known at write time |
| `Heartbeat` | both | `heartbeat_seq`, about every 1 s |

*Example (illustrative): the server registers a component (sessions and instances).*

**How it works:**

1. The server checks IDs, required fields, units, delivery mode and run mode, and refuses fake, mock and replay data in operations. Every refusal carries a typed reason.
2. A component that's still connected can't be registered again, by any instance: the new one is refused until the old connection is gone.
3. If the same process instance reconnects, it keeps its session. An acked source (DAQ, CAN) is also told where to resume (for CAN, its raw frames too).
4. A **new** instance (a restart) gets a new session. Anything still pending for the old one ends with reason `SOURCE_RESTARTED`, and subscribers and Loggers get a `RESYNC` gap with no count, since the old instance's unacknowledged data is gone.
5. Command routes are claimed, the catalog only grows, and the source gets the named operations for its devices to check.

```go
type session struct {
    componentID, instanceID, sessionID string
    info        *orionv1.ComponentInfo
    acked       bool               // acked_delivery (DAQ and CAN)
    lostUnit    orionv1.LostUnit   // declared once in Register
    lastAcked   uint64             // last message of the current run on PublishTelemetry (0 = none yet)
    newlyBuilt  bool               // false until the first batch with backfill = false after this registration
    healthOpen  bool               // its ReportHealth stream is open (rule 4c)
    registered  time.Duration      // monotonic time of Register
    seen        map[uint64]bool    // sequences taken in this boot, for duplicates (rule 2d)
}

// connected: from Register until the health stream ends, or heartbeat_stale_ms if it never opens (rule 4c).
func (s *Server) connected(old *session, now time.Duration) bool {
    return old != nil && (old.healthOpen || now-old.registered < s.cfg.HeartbeatStale)
}

// checkRegistration returns the first rule-4b refusal, or nil.
func (s *Server) checkRegistration(req *orionv1.RegisterRequest) error {
    c := req.Component
    if err := validateIDs(c); err != nil { // §5.1 rule 7
        return sessionRefusal(connect.CodeInvalidArgument, orionv1.SessionReason_SESSION_REASON_INVALID_ID, err.Error())
    }
    if err := requiredFields(c, req.LostUnit); err != nil { // ChannelInfo type, enum_values, stale_after_ms; lost_unit
        return sessionRefusal(connect.CodeInvalidArgument, orionv1.SessionReason_SESSION_REASON_MISSING_FIELD, err.Error())
    }
    if c.SourceType != orionv1.SourceType_SOURCE_TYPE_OMNIBUS_ADAPTER && unlistedUnit(c) != "" { // the adapter passes them through, flagged
        return sessionRefusal(connect.CodeInvalidArgument, orionv1.SessionReason_SESSION_REASON_UNLISTED_UNIT, unlistedUnit(c))
    }
    if req.AckedDelivery && c.SourceType != orionv1.SourceType_SOURCE_TYPE_DAQ && c.SourceType != orionv1.SourceType_SOURCE_TYPE_CAN {
        return sessionRefusal(connect.CodeInvalidArgument, orionv1.SessionReason_SESSION_REASON_ACKED_NOT_ALLOWED, c.SourceType.String())
    }
    if mode(req.Mode) != s.mode { // UNSPECIFIED reads as ops (§5.1 rule 6)
        return sessionRefusal(connect.CodeFailedPrecondition, orionv1.SessionReason_SESSION_REASON_MODE_MISMATCH, errMode(req.Mode, s.mode))
    }
    if s.mode == orionv1.Mode_MODE_OPS && (simulated(c.SourceType) || c.SourceType == orionv1.SourceType_SOURCE_TYPE_UNSPECIFIED) {
        return sessionRefusal(connect.CodeFailedPrecondition, orionv1.SessionReason_SESSION_REASON_SIMULATED_IN_OPS, c.SourceType.String())
    }
    return nil
}

// Register: a new instance gets a new session; the same instance reconnecting keeps its session.
func (s *Server) Register(ctx context.Context, req *orionv1.RegisterRequest) (*orionv1.RegisterResponse, error) {
    if err := s.checkRegistration(req); err != nil {
        return nil, err
    }
    c := req.Component
    s.mu.Lock()
    defer s.mu.Unlock()
    now := s.clock.Mono()
    old := s.sessions[c.ComponentId]
    if s.connected(old, now) { // even the same instance: wait until keepalive drops the old connection
        return nil, sessionRefusal(connect.CodeAlreadyExists, orionv1.SessionReason_SESSION_REASON_DUPLICATE_COMPONENT, c.ComponentId)
    }
    ops := s.ops.forDevices(c) // named operations for this component's devices (rule 4d)
    if old != nil && old.instanceID == req.InstanceId { // reconnect
        old.info, old.newlyBuilt, old.registered = c, false, now // its first newly built batch's `lost` is an OUTAGE
        resp := &orionv1.RegisterResponse{SessionId: old.sessionID, Operations: ops}
        if req.AckedDelivery {
            resp.ResumeAfter, resp.RawResumeAfter = point(old), rawPoint(old) // raw: CAN only
        }
        return resp, nil
    }
    if old != nil { // restart: the old instance's in-flight commands end with SOURCE_RESTARTED
        s.cmds.endInstance(old.instanceID, orionv1.CommandReason_COMMAND_REASON_SOURCE_RESTARTED) // UNKNOWN, or UNCONFIRMED if dispatched
        s.fanout.gap(c.ComponentId, nil, orionv1.LostUnit_LOST_UNIT_UNSPECIFIED, orionv1.GapReason_GAP_REASON_RESYNC) // no count: amount unknown
    }
    if err := s.routes.claim(c); err != nil { // each (device, operation) once per component
        return nil, sessionRefusal(connect.CodeAlreadyExists, orionv1.SessionReason_SESSION_REASON_DUPLICATE_OPERATION, err.Error())
    }
    ns := &session{componentID: c.ComponentId, instanceID: req.InstanceId, sessionID: newID("s-"), info: c,
        acked: req.AckedDelivery, lostUnit: req.LostUnit, registered: now, seen: map[uint64]bool{}}
    s.sessions[c.ComponentId] = ns
    s.catalog.add(c, ops, s.ops.subsystems) // only ever adds within a boot; unlisted adapter units flagged unit_unlisted
    s.events.post(componentEvent(c.ComponentId, "registered"))
    return &orionv1.RegisterResponse{SessionId: ns.sessionID, Operations: ops}, nil // no resume point: an acked source re-sends its whole window
}
```

After a **server** restart the session table is empty. A source re-registers with its old `instance_id` and gets a new session. An acked source (DAQ, CAN) re-sends its window, including CAN's raw frames and command write results, under the **old** session IDs. The ingest path accepts those batches because the instance matches (see the ingest example below).

*Example (illustrative): the server ingests batches and acks them.*

**How it works:**

1. The first message binds the stream to a registration; a stream without a binding is refused.
2. A duplicate (already taken in this boot) is acked and discarded. A message after a hole in the stream closes the stream, so the source resumes from the hole.
3. Each batch is checked (times, lengths, component, known channels and types, loss unit). A bad batch is counted and skipped, but still acked; the stream stays open.
4. Every other batch, live or re-sent, gets a revision, goes into the 10-minute history (kept by arrival, ordered by sample time) and the board-error tracker, and fans out to subscribers and Loggers. A re-sent batch is marked `backfill`, so apps slot it in by sample time; it never refreshes freshness (§5.8).
5. `lost` on the first newly built batch after a registration becomes an `OUTAGE` gap; any other `lost` is `LOST_AT_SOURCE`. A re-anchor becomes a `STREAM_RESTART` gap with no count, and a replay's recorded gaps are forwarded as recorded. Raw CAN frames follow the same rules on `PublishRawCan`.
6. For acked sources (DAQ and CAN), the server acks cumulatively about every 100 ms or every 16 batches.

```go
// bindStream checks the first message's SourceBinding (rule 0).
func (s *Server) bindStream(b *orionv1.SourceBinding) (*session, error) {
    sess := s.sessionByID(b.GetSessionId())
    if b == nil || sess == nil || sess.instanceID != b.InstanceId || sess.componentID != b.ComponentId {
        return nil, sessionRefusal(connect.CodeFailedPrecondition, orionv1.SessionReason_SESSION_REASON_UNBOUND_STREAM, "register first")
    }
    return sess, nil
}

// takeLost turns a batch's `lost` into a gap: OUTAGE on the first newly built batch after a registration (rule 2e).
func (s *Server) takeLost(sess *session, b *orionv1.TelemetryBatch) {
    firstNew := !b.Backfill && !sess.newlyBuilt
    if !b.Backfill {
        sess.newlyBuilt = true
    }
    if b.Lost == 0 {
        return
    }
    reason := orionv1.GapReason_GAP_REASON_LOST_AT_SOURCE // given up while connected
    if firstNew {
        reason = orionv1.GapReason_GAP_REASON_OUTAGE // given up during the outage, held until now
    }
    s.fanout.gap(b.ComponentId, proto.Uint32(b.Lost), b.LostUnit, reason) // to subscribers and Loggers
}

// ingest takes in one new batch.
func (s *Server) ingest(sess *session, b *orionv1.TelemetryBatch) {
    if err := checkBatch(b, sess, s.catalog); err != nil { // §5.5.1, §5.5.2: time rule, lengths, component, channels, types, lost_unit, replayed_gaps
        s.reject(sess, err) // counted in ComponentStatus.rejected, acked, no revision; the stream stays open
        return
    }
    if b.StreamRestarted { // a re-anchor: amount unknown, never estimated (§5.5.1 rule 3)
        s.fanout.gap(b.ComponentId, nil, sess.lostUnit, orionv1.GapReason_GAP_REASON_STREAM_RESTART)
    }
    for _, g := range b.ReplayedGaps { // only REPLAY components get this far with any (checkBatch, §5.5.1 rule 4)
        s.fanout.gap(b.ComponentId, g.Count, g.Unit, g.Reason) // as recorded; Count stays nil when unknown
    }
    s.mu.Lock()
    rev := s.nextRevision()                          // revision and latest values change under one lock
    s.latest.apply(b, sess.instanceID, s.clock.Mono()) // newer samples only (within an instance); backfill never refreshes freshness
    s.history.insert(b, s.clock.Mono())              // per channel: trimmed by arrival (10 min), ordered by sample time, with problems and quality
    s.errors.observe(b, s.events)                    // error-set channels → first/last seen, by sample time
    s.mu.Unlock()
    s.fanout.batch(rev, b)          // live subscribers, each through its own buffer; b.Backfill tells apps to slot it in
    s.recording.append(recBatch(b)) // Loggers get live and backfill
    s.takeLost(sess, b)
}

func (s *Server) PublishTelemetry(ctx context.Context, st *connect.BidiStream[orionv1.PublishTelemetryRequest, orionv1.PublishTelemetryResponse]) error {
    first, err := st.Receive()
    if err != nil {
        return nil
    }
    sess, err := s.bindStream(first.Binding)
    if err != nil {
        return err // UNBOUND_STREAM
    }
    ackEvery := time.NewTicker(100 * time.Millisecond)
    var sinceAck int
    var runStarted bool
    for req := first; ; {
        switch it := req.Item.(type) {
        case *orionv1.PublishTelemetryRequest_CatalogUpdate:
            s.catalog.add(it.CatalogUpdate)
            s.fanout.catalog(it.CatalogUpdate)
        case *orionv1.PublishTelemetryRequest_Batch:
            b := it.Batch
            switch {
            case sess.seen[b.Sequence]: // a duplicate in this boot: ack, don't take in (rule 2d)
            case runStarted && b.Sequence != sess.lastAcked+1: // a hole in this stream (rule 2b)
                return sessionRefusal(connect.CodeAborted, orionv1.SessionReason_SESSION_REASON_SEQUENCE_HOLE,
                    fmt.Sprintf("expected %d, got %d", sess.lastAcked+1, b.Sequence))
            default:
                runStarted, sess.lastAcked, sess.seen[b.Sequence] = true, b.Sequence, true // a jump at the start is normal
                s.ingest(sess, b)
            }
            sinceAck++
        }
        if sess.acked && (sinceAck >= 16 || drained(ackEvery)) { // DAQ and CAN
            st.Send(ack(sess.sessionID, sess.lastAcked))
            sinceAck = 0
        }
        if req, err = st.Receive(); err != nil {
            return nil // the source reconnects; nothing to clean up
        }
    }
}
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-009](10-decisions.md#adr-009-one-versioned-contract-hello-first), [ADR-013](10-decisions.md#adr-013-loss-counting-and-gaps), [ADR-014](10-decisions.md#adr-014-time-fields-and-clocks), [ADR-015](10-decisions.md#adr-015-one-health-core-and-state-rules), [ADR-016](10-decisions.md#adr-016-catalog-names), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-020](10-decisions.md#adr-020-commands), [ADR-021](10-decisions.md#adr-021-ltt-is-two-way-command-routes-the-operator-picks), [ADR-023](10-decisions.md#adr-023-transport-and-the-benchmark-gate), [ADR-025](10-decisions.md#adr-025-configuration), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime), [ADR-027](10-decisions.md#adr-027-mocks), [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file), [ADR-038](10-decisions.md#adr-038-transmitted-frames-are-logged), [ADR-044](10-decisions.md#adr-044-the-omnibus-adapter), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs)
- **Requirements:** [ORN-SW-10](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-DAQ-01](appendix-c-requirements.md#daq-operator), [ORN-SAFE-02](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder)
- **Related sections:** [§2.5](02-terms.md#25-delivery-and-identity), [§5.5.4](#554-gap), [§5.7.2](#572-component-state), [§5.12.2](#5122-queues), [§7.6](07-source-runtime.md#76-delivery), [§8.1.2](08-sources.md#812-reading), [§8.2](08-sources.md#82-daq-source-orion-daq), [§8.3](08-sources.md#83-rlcs-source-orion-rlcs)
- **Tracker issues:** [#65](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/65) Telemetry Service; [#175](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/175) Source sender; [#176](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/176) Server acks; [#154](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/154) CAN converter; [#172](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/172) DAQ converter; [#153](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/153) CAN health reporter; [#171](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/171) DAQ health reporter
- **Code (universe):** [`areas/apps/orion/internal/delivery/doc.go`](/areas/apps/orion/internal/delivery/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/server/doc.go`](/areas/apps/orion/internal/server/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go)
<!-- refs:end -->

## 5.7 Discovery and status

<!-- refs:start -->
**References**

- **Decisions:** [ADR-015](10-decisions.md#adr-015-one-health-core-and-state-rules), [ADR-016](10-decisions.md#adr-016-catalog-names)
- **Related sections:** [§3.5](03-design-doc.md#35-telemetry), [§3.8](03-design-doc.md#38-health-status-and-logs)
- **Tracker issues:** [#65](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/65) Telemetry Service
- **Code (universe):** [`areas/apps/orion/internal/server/doc.go`](/areas/apps/orion/internal/server/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go)
<!-- refs:end -->

### 5.7.1 Catalog

**Schema** (verbatim from `catalog.proto`; field-by-field reference in [Appendix B](appendix-b-message-reference.md)):

```protobuf
message ComponentInfo {
  string component_id = 1;   // e.g. "can-injector"; unique on the server
  SourceType source_type = 2;
  Connection connection = 3;
  string display_name = 4;
  repeated DeviceInfo devices = 5;
}

message DeviceInfo {
  string device_id = 1;      // e.g. "injector-rocket", "labjack-t7", "ox-injector-valve"
  string display_name = 2;
  repeated ChannelInfo channels = 3;
  repeated CommandInfo commands = 4;  // the commands this component offers for the device (one route)
  string subsystem = 5;      // from the reviewed operations file, e.g. "remote-arming", "canards"
}

message ChannelInfo {
  string channel_id = 1;     // e.g. "opt-301-ox-tank"; the key component/device/channel is never renamed
  string display_name = 2;   // e.g. "[OPT-301] Ox Tank"
  ValueType type = 3;
  string unit = 4;           // from the documented unit list, where "" is the listed unit "no unit" (text/enum/flag, unitless numbers); Omnibus adapter: may be unlisted, see unit_unlisted
  repeated string enum_values = 5;
  uint32 stale_after_ms = 6; // always set
  optional double nominal_rate_hz = 7;
  optional Range range = 8;  // outside -> OUT_OF_RANGE problem (set by the source)
  string calibration = 9;    // for people, e.g. "250*x + -125 (psi)"; never parsed
  string input = 10;         // for people, e.g. "AIN0, single-ended, ±10 V"; never parsed
  bool has_voltage_readings = 11;
  bool error_set = 12;       // the value is a set of active error names ("A|B", "NOMINAL"); the server keeps per-name history
  bool unit_unlisted = 13;   // the unit isn't on the unit list; only ever true for Omnibus adapter channels (passed through from Omnibus)
}

message CommandInfo {
  string operation = 1;      // e.g. "set-state"
  repeated ParamInfo params = 2;
  SafetyClass safety_class = 3;
  optional Value safe_state = 4;   // commanding this value needs no arming
  optional string state_param = 5;   // the param that carries the target state; absent: none
  optional string confirms_via = 6;  // channel key that proves the command worked; always present: the server refuses to load an operation, or register a command, without it
  uint32 default_ttl_ms = 7;       // used when a request has no ttl_ms; 1 to 5000 (the delivery window), default 5000
  uint32 confirm_timeout_ms = 8;   // starts at DISPATCHED; no confirmation by then -> UNCONFIRMED; default 2000
  // Expected value on confirms_via. Absent: the value of state_param.
  optional Value confirm_value = 9;
  string display_name = 10;        // e.g. "Disarm Raven"
  bool sensitive = 11;             // apps require a deliberate action (hold-to-confirm)
  uint32 confirm_settle_ms = 12;   // only samples arriving this long after the write can confirm; default 200
}

message ParamInfo {
  string name = 1;
  ValueType type = 2;
  repeated string enum_values = 3;
  optional Range range = 4;
  string unit = 5;
}

// UNSPECIFIED is treated as CRITICAL.
enum SafetyClass {
  SAFETY_CLASS_UNSPECIFIED = 0;
  SAFETY_CLASS_NORMAL = 1;
  SAFETY_CLASS_CRITICAL = 2;
}

// Channels added after registration (CAN discovers them). The catalog never removes within a server boot.
message CatalogUpdate {
  string component_id = 1;
  string session_id = 2;
  repeated DeviceChannels added = 3;
}

message DeviceChannels {
  string device_id = 1;
  repeated ChannelInfo channels = 2;
}
```


| Message | Fields |
| --- | --- |
| `ComponentInfo` | `component_id`, `source_type` (set by code from the port scheme), `connection`, `display_name`, `devices` |
| `DeviceInfo` | `device_id`, `display_name`, `channels`, `commands` (this component's route), `subsystem` (from the operations file) [ADR-035] |
| `ChannelInfo` | `channel_id`, `display_name`, `type` (MUST be set), `unit` (from §5.11; `""` for text, enum and flag), `enum_values` (MUST be set for enum), `stale_after_ms` (MUST be set), `nominal_rate_hz`, `range` (outside it → `OUT_OF_RANGE`, set by the source), `calibration` and `input` (for people; never parsed), `has_voltage_readings`, `error_set` (the value is a set of active error names), `unit_unlisted` (only ever true for an Omnibus adapter channel whose unit isn't on the list) [ADR-036] |
| `CommandInfo` | `operation`, `display_name`, `params`, `safety_class` (unspecified = critical), `safe_state`, `state_param` (optional; absent = none), `confirms_via` (the channel key that proves it worked; always present, rule 5), `confirm_value` (expected value; absent = the `state_param` value), `default_ttl_ms` (1 to 5000; default 5000), `confirm_timeout_ms` (default 2000, proposed), `confirm_settle_ms` (default 200), `sensitive` (apps require a deliberate action) [ADR-035] |
| `ParamInfo` | `name`, `type`, `enum_values`, `range`, `unit` |
| `CatalogUpdate` | `component_id`, `session_id`, `added` (a list of `DeviceChannels { device_id, channels }`). It never removes. |

**Rules:**

1. A device MAY have several command **routes**, one per component (link). A component MUST NOT offer the same operation for the same device twice. Status-only devices MAY share an ID across components [ADR-021].
2. **The catalog only grows within a server boot.** A channel MUST NOT be removed during a session. A registration by a new instance adds the devices and channels it declares; a device or channel the new instance no longer declares stays listed until the server restarts (its channels go `STALE`). A channel the new instance declares again keeps its key, and its entry takes the new declaration [ADR-016].
3. **Error sets:** an `error_set` channel's values are texts: the active error names joined by `|` (`"A|B"`), or `NOMINAL` when none is active [ADR-036].
4. **Units are checked.** The unit list (§5.11) is binding: the server refuses an unlisted unit from a native source (§5.6 rule 4b), which `--verify-config` already catches. An Omnibus adapter channel is the one exception: its unit passes through from Omnibus, and `unit_unlisted = true` marks it when it isn't on the list [ADR-011, ADR-044].
5. **Where commands come from.** A device's named operations come from the operations file: the server adds them to the catalog for every component that registers the device, and sends their definitions to that component (§5.6 rule 4d). An actuator's `set-state` comes from the source's own file. `default_ttl_ms` MUST be between 1 and 5000 ms (the delivery window, §5.10 rule 4a). `confirm_timeout_ms` and `confirm_settle_ms` take their defaults from §6.2 when the file doesn't set them; every `CommandInfo` the server publishes carries the values in force, never 0 for "default". Every command MUST have `confirms_via`, with `state_param` or `confirm_value` so the expected value is defined: every named operation must end confirmed or unconfirmed from board telemetry (ORN-GNC-01, ORN-PAY-01, LA-GNC-02, LA-TEL-05), and "sent" must be distinguishable from "confirmed" (ORN-SAFE-05). The server MUST refuse to load an operations file with an operation that has no `confirms_via` (§6.13), and MUST refuse a registration whose `commands` include one without it (`INVALID_ARGUMENT`, `MISSING_FIELD`). An actuator's `set-state` confirms through the actuator's `state` channel. The field is `optional` in the schema only so that a missing one is detectable; it is never absent in a published catalog. `DISPATCHED` is final only for raw sends and raw sequences (§5.10) [ADR-020, ADR-035].

<!-- refs:start -->
**References**

- **Decisions:** [ADR-010](10-decisions.md#adr-010-typed-columns), [ADR-011](10-decisions.md#adr-011-string-units-from-one-list), [ADR-012](10-decisions.md#adr-012-per-value-problems-enums-start-at-zero), [ADR-016](10-decisions.md#adr-016-catalog-names), [ADR-017](10-decisions.md#adr-017-staleness-defaults), [ADR-020](10-decisions.md#adr-020-commands), [ADR-021](10-decisions.md#adr-021-ltt-is-two-way-command-routes-the-operator-picks), [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file), [ADR-036](10-decisions.md#adr-036-error-set-channels-and-error-history), [ADR-047](10-decisions.md#adr-047-the-app-sets-the-can-priority-the-can-source-sends-it-as-given)
- **Requirements:** [ORN-SW-01](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-SAFE-05](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-TEL-03](appendix-c-requirements.md#telemetry-operator), [LA-ALL-05](appendix-c-requirements.md#all-operators), [LA-ALL-09](appendix-c-requirements.md#all-operators)
- **Related sections:** [§6.13](06-configuration.md#613-the-operations-file-operationstoml), [§7.11](07-source-runtime.md#711-catalog-builder), [§8.1.2](08-sources.md#812-reading)
- **Tracker issues:** [#65](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/65) Telemetry Service; [#135](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/135) Naming and catalog discovery; [#172](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/172) DAQ converter
- **Code (universe):** [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go), [`areas/apps/orion/internal/component/doc.go`](/areas/apps/orion/internal/component/doc.go) (doc.go placeholder)
<!-- refs:end -->

### 5.7.2 Component state

**Schema** (verbatim from `status.proto`; field-by-field reference in [Appendix B](appendix-b-message-reference.md)):

```protobuf
// Worked out by the server. UNSPECIFIED is treated as STALE.
enum ComponentState {
  COMPONENT_STATE_UNSPECIFIED = 0;
  COMPONENT_STATE_ONLINE = 1;
  COMPONENT_STATE_DEGRADED = 2;
  COMPONENT_STATE_STALE = 3;
  COMPONENT_STATE_OFFLINE = 4;
  COMPONENT_STATE_MISSING = 5;
}
```


The server MUST work out each component's state as follows [ADR-015]. Precedence: `OFFLINE` > `STALE` > `DEGRADED` > `ONLINE`.

| State | When | `reason` |
| --- | --- | --- |
| `ONLINE` | Registered, health arriving, `UP` with no reason, data arriving | `UNSPECIFIED` |
| `DEGRADED` | `lag_ms` > 250 for 2 consecutive reports (clears after 2 reports < 150); or the source reports `UP` with a reason | `LAG_HIGH`, or the source's (for example `LOG_UNWRITABLE`) |
| `STALE` | No health for `heartbeat_stale_ms` (default 5000, §6.2); or no data for 5000 ms while `UP`; or an LTT component with no frame for 3000 ms, shown as "no signal" [ADR-017] | `NO_HEALTH`, `NO_DATA`, `NO_SIGNAL` |
| `OFFLINE` | `DOWN` or `CONNECTING`, or disconnected. A new registration starts here until its first health report. | the source's (`OPEN_FAILED`, `READ_ERROR`, `READ_TIMEOUT`, `STREAM_RESTART`, `OMNIBUS_UNREACHABLE`, `OPERATIONS_MISMATCH`), or `SERVER_LINK_DOWN` when disconnected |
| `MISSING` | In the server's `expect`, never registered | `UNSPECIFIED` |

For component state, a `CONNECTING` link MUST count as `DOWN`: the component is `OFFLINE` until its source reports `UP` (for example `daq-main` while the LabJack connects, §8.2) [ADR-015].

**Rules:**

1. The server MUST set `ComponentStatus.reason` with every state except `ONLINE` and `MISSING`, as in the table: the source's own reason when the source reported one, otherwise the server's [ADR-015].
1a. A source that reports link `UP` with reason `LOG_UNWRITABLE` (its `.canlog` can't be written) MUST show `DEGRADED` with that reason. It isn't `OFFLINE`: it keeps reading and keeps accepting commands (§5.10 rule 5d) [ADR-015, ADR-038].
2. A component that isn't in `expect` and disconnects MUST stay listed as `OFFLINE` (reason `SERVER_LINK_DOWN`) for the rest of the server's boot; it is never removed [ADR-015].

*Example (illustrative): the server's state sweep.*

**How it works:** Every 100 ms the server looks at each component (heard from recently? link up? lagging?) and at each channel (live sample within its stale limit?), and publishes only the changes, each with a typed reason. It uses its own monotonic clock, so other computers' clocks never matter.

```go
// componentState applies the table above: OFFLINE > STALE > DEGRADED > ONLINE, each with its reason.
func (s *Server) componentState(c *comp, now time.Duration) (orionv1.ComponentState, orionv1.StatusReason) {
    h := c.health
    switch {
    case !c.connected:
        return orionv1.ComponentState_COMPONENT_STATE_OFFLINE, orionv1.StatusReason_STATUS_REASON_SERVER_LINK_DOWN
    case h.LinkState != orionv1.LinkState_LINK_STATE_UP: // DOWN, CONNECTING or UNSPECIFIED
        return orionv1.ComponentState_COMPONENT_STATE_OFFLINE, h.Reason // e.g. OPEN_FAILED
    case now-c.lastHealth > s.cfg.HeartbeatStale: // heartbeat_stale_ms
        return orionv1.ComponentState_COMPONENT_STATE_STALE, orionv1.StatusReason_STATUS_REASON_NO_HEALTH
    case c.ltt && now-c.lastData > 3*time.Second:
        return orionv1.ComponentState_COMPONENT_STATE_STALE, orionv1.StatusReason_STATUS_REASON_NO_SIGNAL
    case now-c.lastData > 5*time.Second:
        return orionv1.ComponentState_COMPONENT_STATE_STALE, orionv1.StatusReason_STATUS_REASON_NO_DATA
    case c.lagHigh(): // > 250 ms for 2 reports; clears after 2 reports < 150 ms
        return orionv1.ComponentState_COMPONENT_STATE_DEGRADED, orionv1.StatusReason_STATUS_REASON_LAG_HIGH
    case h.Reason != orionv1.StatusReason_STATUS_REASON_UNSPECIFIED: // UP, but the source reports a problem
        return orionv1.ComponentState_COMPONENT_STATE_DEGRADED, h.Reason // e.g. LOG_UNWRITABLE
    default:
        return orionv1.ComponentState_COMPONENT_STATE_ONLINE, orionv1.StatusReason_STATUS_REASON_UNSPECIFIED
    }
}

// Every 100 ms on the monotonic clock.
func (s *Server) sweep(now time.Duration) {
    for _, c := range s.components() {
        st, why := s.componentState(c, now)
        s.status.set(c.ID, st, why) // posts a COMPONENT_STATE event on a change
    }
    for key, l := range s.latest.all() {
        up := s.status.get(l.component).Up() // ONLINE or DEGRADED
        next := channelState(l, up, now)      // §5.8 transitions: live arrivals only, STALE over INVALID
        if next != l.state {
            l.state, l.statusVersion = next, l.statusVersion+1
            s.fanout.status(key, next, l.statusVersion)
        }
    }
}
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-014](10-decisions.md#adr-014-time-fields-and-clocks), [ADR-015](10-decisions.md#adr-015-one-health-core-and-state-rules), [ADR-017](10-decisions.md#adr-017-staleness-defaults), [ADR-046](10-decisions.md#adr-046-numbers-proposed-by-the-requirements-draft-are-adopted)
- **Requirements:** [ORN-TEL-04](appendix-c-requirements.md#telemetry-operator), [LA-ALL-04](appendix-c-requirements.md#all-operators), [LA-FD-02](appendix-c-requirements.md#flight-director)
- **Related sections:** [§2.4](02-terms.md#24-freshness-and-health), [§5.6](#56-components-api), [§5.14](#514-events)
- **Tracker issues:** [#65](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/65) Telemetry Service
- **Code (universe):** [`areas/apps/orion/internal/server/doc.go`](/areas/apps/orion/internal/server/doc.go) (doc.go placeholder)
<!-- refs:end -->

### 5.7.3 Status messages

**Schema** (verbatim from `status.proto`; field-by-field reference in [Appendix B](appendix-b-message-reference.md)):

```protobuf
message ComponentStatus {
  string component_id = 1;
  ComponentState state = 2;
  LinkState link_state = 3;
  string detail = 4;
  double rate = 5;
  string rate_unit = 6;
  uint32 lag_ms = 7;
  string host = 8;             // where the source process runs
  map<string, double> counters = 9;
  StatusReason reason = 10;    // why the state isn't ONLINE (the source's reason, or the server's); UNSPECIFIED when ONLINE
  optional string hardware_id = 11;  // the device the source has open, e.g. the LabJack serial number; absent: none is open
  uint64 rejected = 12;        // batches the server dropped from this component this boot (rule breaks); counted by the server
}

// Why a component is not fully healthy, as a typed code. Set by the source in
// HealthReport, or by the server in ComponentStatus. UNSPECIFIED means no
// problem to report.
enum StatusReason {
  STATUS_REASON_UNSPECIFIED = 0;          // no problem to report
  STATUS_REASON_OPEN_FAILED = 1;          // the source couldn't open its hardware
  STATUS_REASON_READ_ERROR = 2;           // a hardware read returned an error
  STATUS_REASON_READ_TIMEOUT = 3;         // a hardware read hit its stated timeout
  STATUS_REASON_STREAM_RESTART = 4;       // the device's stream is restarting or being reopened (DAQ)
  STATUS_REASON_LAG_HIGH = 5;             // lag_ms over the DEGRADED threshold
  STATUS_REASON_LOG_UNWRITABLE = 6;       // the source's raw log (.canlog) can't be written
  STATUS_REASON_OMNIBUS_UNREACHABLE = 7;  // Omnibus adapter: no message on any mirrored channel for 5 s
  STATUS_REASON_SERVER_LINK_DOWN = 8;     // server: the source's connection is gone (OFFLINE)
  STATUS_REASON_NO_HEALTH = 9;            // server: no health report for heartbeat_stale_ms (STALE)
  STATUS_REASON_NO_DATA = 10;             // server: no data for 5 s while the link is UP (STALE)
  STATUS_REASON_NO_SIGNAL = 11;           // server: an LTT component received no frame for 3 s (STALE)
  STATUS_REASON_OPERATIONS_MISMATCH = 12; // the source refused the operations sent at Register; it publishes nothing
}

// A Logger's own health (Loggers are sinks, not components).
message LoggerStatus {
  string logger_id = 1;
  string host = 2;
  bool writing = 3;            // false on a write error, a full disk, or no report for 5 s
  uint64 disk_free_bytes = 4;
  uint64 dropped = 5;          // records the Logger could not write
  string detail = 6;
  double last_written_unix = 7;
  ClockInfo clock = 8;
}

// One computer running Orion processes (EGSE PC, Mission Control laptops).
message NodeStatus {
  string host = 1;
  repeated NodeProcess processes = 2;
  uint64 disk_free_bytes = 3;
  ClockInfo clock = 4;
  double last_seen_unix = 5;
}

message NodeProcess {
  Role role = 1;
  string name = 2;           // component_id, logger_id or app name
  string build = 3;
  uint64 uptime_s = 4;
  bool connected = 5;
}

message ServerStatus {
  string server_id = 1;
  Mode mode = 2;
  uint64 uptime_s = 3;
  string boot_id = 4;
  string build = 5;
  uint32 api_version = 6;
  repeated string expected_components = 7;
  repeated string missing_components = 8;
  string config_name = 9;
  string config_hash = 10;     // first 8 hex chars of the config file's SHA-256
  repeated LoggerStatus loggers = 11;
  repeated NodeStatus nodes = 12;
  uint64 disk_free_bytes = 13;
}
```


| Message | Fields |
| --- | --- |
| `ComponentStatus` | `component_id`, `state`, `reason` (`StatusReason`, §5.7.2), `link_state`, `detail` (optional, for people), `rate`, `rate_unit`, `lag_ms`, `host`, `counters`, `hardware_id` (optional: the device the source has open, for example the LabJack serial number; absent when none), `rejected` (batches the server dropped from this component this boot) |
| `StatusReason` | `OPEN_FAILED`, `READ_ERROR`, `READ_TIMEOUT`, `STREAM_RESTART`, `LAG_HIGH`, `LOG_UNWRITABLE`, `OMNIBUS_UNREACHABLE`, `SERVER_LINK_DOWN`, `NO_HEALTH`, `NO_DATA`, `NO_SIGNAL`, `OPERATIONS_MISMATCH`; `UNSPECIFIED` = no problem to report |
| `LoggerStatus` | `logger_id`, `host`, `writing`, `disk_free_bytes`, `dropped`, `detail`, `last_written_unix`, `clock` |
| `ServerStatus` | `server_id`, `mode`, `uptime_s`, `boot_id`, `build`, `api_version`, `expected_components`, `missing_components`, `config_name`, `config_hash` (first 8 hex characters of the config's SHA-256), `loggers`, `nodes`, `disk_free_bytes` |
| `NodeStatus` | `host`, `processes` (`role`, `name`, `build`, `uptime_s`, `connected`), `disk_free_bytes`, `clock`, `last_seen_unix` [ADR-043] |

**Rules:**

1. **Hardware identity.** A source MUST report in `HealthReport.hardware_id` the device it actually opened (for example the LabJack serial number), and the server MUST copy it into `ComponentStatus.hardware_id`. Each time a component's link goes `UP`, the server MUST post a `COMPONENT_STATE` event naming the `hardware_id`; when it differs from the one at the previous open, the event MUST say so, naming both, so a different device behind the same channel names is visible [ADR-015].
2. **`rejected`** is counted by the server, per component, for the server's boot: every batch it drops under §5.5.2 rule 5 or §5.1 rule 6a. A source can't see rejections, so it isn't a source counter (§5.12.1).
3. **A silent Logger.** When a Logger hasn't called `ReportLoggerStatus` for 5 s, the server MUST show it with `writing = false` in `ServerStatus.loggers` (§5.18).

<!-- refs:start -->
**References**

- **Decisions:** [ADR-014](10-decisions.md#adr-014-time-fields-and-clocks), [ADR-015](10-decisions.md#adr-015-one-health-core-and-state-rules), [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-043](10-decisions.md#adr-043-node-status-and-offline-releases)
- **Requirements:** [ORN-SW-04](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-DAQ-05](appendix-c-requirements.md#daq-operator), [LA-SW-03](appendix-c-requirements.md#software-maintainers)
- **Related sections:** [§5.9](#59-recording), [§5.12.2](#5122-queues)
- **Tracker issues:** [#65](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/65) Telemetry Service; [#71](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/71) Logging Service & Format (LoggerStatus); [#62](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/62) Deployment (NodeStatus)
- **Code (universe):** [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go), [`areas/apps/orion/internal/server/doc.go`](/areas/apps/orion/internal/server/doc.go) (doc.go placeholder)
<!-- refs:end -->

### 5.7.4 RPCs

**Schema** (verbatim from `services.proto`; field-by-field reference in [Appendix B](appendix-b-message-reference.md)):

```protobuf
service DiscoveryService {
  rpc GetServerInfo(GetServerInfoRequest) returns (GetServerInfoResponse);  // The server's status: mode, build, Loggers, nodes, expected and missing components.
  rpc ListComponents(ListComponentsRequest) returns (ListComponentsResponse);  // Every component, including MISSING ones (which carry only their ID).
  rpc ListChannels(ListChannelsRequest) returns (ListChannelsResponse);  // Every channel with its catalog entry, optionally for some components.
  rpc ListCommands(ListCommandsRequest) returns (ListCommandsResponse);  // Every command route: (component, device, operation) with its CommandInfo.
  rpc WatchCatalog(WatchCatalogRequest) returns (stream WatchCatalogResponse);  // Catalog changes: a full reset first, then registrations and added channels.
  // Includes MISSING components, server status, and a heartbeat every 1 s.
  rpc WatchComponentStatus(WatchComponentStatusRequest) returns (stream WatchComponentStatusResponse);
}

message ListChannelsRequest {
  repeated string component_ids = 1;       // limit to these components (or set all_components)
  bool all_components = 2;  // every component, including later ones; component_ids must then be empty. Empty component_ids without it -> INVALID_ARGUMENT
}

message ChannelEntry {
  string key = 1;
  string component_id = 2;
  string device_id = 3;
  ChannelInfo info = 4;
}

message CommandEntry {
  string component_id = 1;
  string target = 2;
  CommandInfo info = 3;
}

message WatchCatalogResponse {
  bool reset = 1;             // true: full current state follows
  oneof item {
    ComponentInfo registered = 2;
    CatalogUpdate update = 3;
  }
  bool burst_end = 4;         // true: the full state that followed reset is complete (sent alone, with no item)
}

message WatchComponentStatusResponse {
  bool reset = 1;
  oneof item {
    ComponentStatus status = 2;
    ServerStatus server = 3;
    Heartbeat heartbeat = 4;
    NodeStatus node = 5;
  }
  bool burst_end = 6;         // true: the full state that followed reset is complete (sent alone, with no item)
}
```


| RPC | Kind | Returns |
| --- | --- | --- |
| `GetServerInfo` | unary | `ServerStatus` |
| `ListComponents` | unary | Every `ComponentInfo`. `MISSING` ones carry only `component_id`. |
| `ListChannels(component_ids or all_components)` | unary | `ChannelEntry { key, component_id, device_id, info }` |
| `ListCommands` | unary | `CommandEntry { component_id, target, info }` |
| `WatchCatalog` | server stream | `reset`, the full catalog, `burst_end`, then `registered` or `update` |
| `WatchComponentStatus` | server stream | `reset`, the full state, `burst_end`, then `status`, `server`, `node`, or a `heartbeat` every 1 s |

**Rules:**

1. **Full state first.** Every `Watch*` stream (`WatchCatalog`, `WatchComponentStatus`, `WatchChannelStatus`, `WatchErrors`) MUST send the full current state first: the first message has `reset = true`, and a message with `burst_end = true` and nothing else follows the last message of that state. A client MUST treat its state as complete only after `burst_end`. On overflow the stream MUST resync the same way; it is never gapped.
2. **An app losing its server.** `WatchComponentStatus` sends a `heartbeat` every 1 s. When an app's connection to the server is down, or this stream has carried no heartbeat for 3 s, the app MUST show every value from that server as not live. This is the one freshness judgement an app makes itself (§5.18) [ADR-015].

*Example (illustrative): an app builds its screen and follows status*

**How it works:** Apps build their screens from the catalog: every channel with its name, unit and type, and every command with its route. Then they follow status changes. The full state ends with `burst_end`, and a once-a-second heartbeat tells a quiet stream from a dead one: after 3 s without one, every value from that server is shown as not live.

```go
// App side: build the screen from the catalog, then follow status.
disc := orionv1connect.NewDiscoveryServiceClient(hc, base)
chs, _ := disc.ListChannels(ctx, connect.NewRequest(&orionv1.ListChannelsRequest{}))
for _, c := range chs.Msg.Channels {
    ui.AddChannel(c.Key, c.Info.DisplayName, c.Info.Unit, c.Info.Type, c.Info.UnitUnlisted) // nothing is hard-coded
}
cmds, _ := disc.ListCommands(ctx, connect.NewRequest(&orionv1.ListCommandsRequest{}))
for _, c := range cmds.Msg.Commands {
    ui.AddButton(c.Target, c.Info.Operation, c.ComponentId /* the route */, c.Info.Sensitive)
}
alive := time.AfterFunc(3*time.Second, func() { ui.MarkServerNotLive() }) // no heartbeat for 3 s (rule 2)
st, _ := disc.WatchComponentStatus(ctx, connect.NewRequest(&orionv1.WatchComponentStatusRequest{}))
for st.Receive() {
    m := st.Msg()
    if m.Reset {
        connBar.BeginReset() // the full state follows
    }
    switch it := m.Item.(type) {
    case *orionv1.WatchComponentStatusResponse_Status:
        connBar.Set(it.Status.ComponentId, it.Status.State, it.Status.Reason) // e.g. can-ltt-1 STALE, NO_SIGNAL
    case *orionv1.WatchComponentStatusResponse_Node:
        nodes.Set(it.Node.Host, it.Node)
    case *orionv1.WatchComponentStatusResponse_Heartbeat:
        alive.Reset(3 * time.Second)
        ui.MarkServerLive()
    }
    if m.BurstEnd {
        connBar.EndReset() // the full state is complete
    }
}
ui.MarkServerNotLive() // the stream ended: the connection is down
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-015](10-decisions.md#adr-015-one-health-core-and-state-rules), [ADR-016](10-decisions.md#adr-016-catalog-names), [ADR-021](10-decisions.md#adr-021-ltt-is-two-way-command-routes-the-operator-picks), [ADR-043](10-decisions.md#adr-043-node-status-and-offline-releases)
- **Requirements:** [ORN-SW-01](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-SW-04](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [LA-ALL-04](appendix-c-requirements.md#all-operators)
- **Related sections:** [§5.7.1](#571-catalog), [§5.7.3](#573-status-messages), [§5.16](#516-backfill)
- **Tracker issues:** [#65](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/65) Telemetry Service; [#70](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/70) App Integration
- **Code (universe):** [`areas/apps/orion/internal/server/doc.go`](/areas/apps/orion/internal/server/doc.go) (doc.go placeholder)
<!-- refs:end -->

## 5.8 Telemetry

**Schema** (verbatim from `services.proto`, `telemetry.proto`; field-by-field reference in [Appendix B](appendix-b-message-reference.md)):

```protobuf
service TelemetryService {
  rpc GetSnapshot(GetSnapshotRequest) returns (GetSnapshotResponse);  // Latest value, state and age of each key (or of every channel in some subsystems), with the revision to subscribe from.
  rpc SubscribeTelemetry(SubscribeTelemetryRequest) returns (stream SubscribeTelemetryResponse);  // Every later batch that contains a key, cut down to the keys, plus gaps; re-sent batches marked backfill (§5.16).
  rpc WatchChannelStatus(WatchChannelStatusRequest) returns (stream WatchChannelStatusResponse);  // Channel state changes (LIVE, STALE, INVALID, NO_DATA); a full reset first.
  rpc SubscribeRawCan(SubscribeRawCanRequest) returns (stream SubscribeRawCanResponse);  // Raw CAN frames (RX and TX), batched about every 50 ms, for the CAN log view; resumable within 30 s (§5.16).
  // What arrived in the last 10 min per channel, selected and ordered by sample time, raw or min/max-decimated, with the same problems, quality and gaps as live telemetry.
  rpc GetHistory(GetHistoryRequest) returns (GetHistoryResponse);
  // Board errors (error-set channels): current and historical, first/last seen.
  rpc ListErrors(ListErrorsRequest) returns (ListErrorsResponse);
  rpc WatchErrors(WatchErrorsRequest) returns (stream WatchErrorsResponse);  // Board-error changes: a full reset first, then each appearance and clearance.
}

message GetSnapshotRequest {
  repeated string keys = 1;         // these channels
  repeated string subsystems = 2;   // and every channel of every device tagged with these subsystems
  bool all = 3;                     // every channel; keys and subsystems must then be empty. All three empty -> INVALID_ARGUMENT
}

message GetSnapshotResponse {
  uint64 revision = 1;
  string boot_id = 2;
  repeated SnapshotEntry entries = 3;
}

message SnapshotEntry {
  string key = 1;            // component/device/channel
  optional Value value = 2;  // absent when there is no sample yet
  optional double voltage_reading = 3;
  optional double sample_time_unix = 4;  // when the latest sample was taken; absent when there is no sample yet
  Quality quality = 5;
  repeated Problem problems = 6;   // problems covering the latest value
  ChannelState state = 7;
  uint32 age_ms = 8;               // since the latest sample arrived, on the serving server's monotonic clock
  uint64 status_version = 9;
  bool age_approximate = 10;       // true: restored from disk after a server restart, so age_ms comes from the wall clock
}

// Freshness, judged by the server the client is connected to.
// UNSPECIFIED is treated as STALE.
enum ChannelState {
  CHANNEL_STATE_UNSPECIFIED = 0;
  CHANNEL_STATE_LIVE = 1;
  CHANNEL_STATE_STALE = 2;
  CHANNEL_STATE_INVALID = 3;
  CHANNEL_STATE_NO_DATA = 4;
}

message ChannelStatus {
  string key = 1;
  ChannelState state = 2;
  uint32 age_ms = 3;
  uint64 status_version = 4; // +1 per change for this key; compare only within one boot_id
  string boot_id = 5;
}

message SubscribeTelemetryRequest {
  repeated string keys = 1;   // unknown keys are accepted and listed in pending_keys until they appear
  optional uint64 from_revision = 2;  // absent: from now; N: every batch after revision N still kept (0: from the oldest kept)
  string boot_id = 3;         // required with from_revision: a different boot -> FAILED_PRECONDITION, take a new snapshot
  bool all = 4;               // every channel; keys must then be empty. Empty keys without all -> INVALID_ARGUMENT
}

message SubscribeTelemetryResponse {
  uint64 stream_seq = 1;      // +1 per message on this stream; a skip means this stream lost something
  uint64 revision = 2;        // resume point; a message with no batch repeats the last revision sent
  oneof item {
    TelemetryBatch batch = 3; // cut down to the subscribed keys; batch.backfill = re-sent late, slot in by sample time
    Gap gap = 4;
  }
  repeated string pending_keys = 5;  // the asked-for keys that don't exist yet; the full current list on every message
}

message WatchChannelStatusRequest {
  repeated string keys = 1;   // unknown keys are accepted and listed in pending_keys until they appear
  bool all = 2;               // every channel; keys must then be empty. Empty keys without all -> INVALID_ARGUMENT
}

message WatchChannelStatusResponse {
  bool reset = 1;
  repeated ChannelStatus statuses = 2;
  bool burst_end = 3;         // true: the full state that followed reset is complete (sent alone, with no statuses)
  repeated string pending_keys = 4;  // the asked-for keys that don't exist yet; the full current list on every message
}

message SubscribeRawCanRequest {
  repeated string component_ids = 1;  // limit to these components (or set all_components)
  optional uint64 from_position = 2;  // absent: from now; N: every frame after N still kept (0: from the oldest kept)
  string boot_id = 3;         // required with from_position: a different boot, or N > 0 older than the 30 s resume buffer -> FAILED_PRECONDITION
  bool all_components = 4;  // every component, including later ones; component_ids must then be empty. Empty component_ids without it -> INVALID_ARGUMENT
}

message SubscribeRawCanResponse {
  uint64 stream_seq = 1;
  repeated RawCanFrame frames = 2;   // batched about every 50 ms; RX and TX
  bool backfill = 3;  // re-sent frames that arrived late; within a component place them by instance, then frame_seq (ties by received_unix), across components by received_unix
  uint64 position = 4;  // position of the last frame in this message (a message with no frames repeats the last position sent); pass it as from_position to resume
  Gap gap = 5;          // frames missing before this message (unit FRAMES): OUTAGE or LOST_AT_SOURCE from the source's lost,
                        // or LOST_IN_TRANSIT when this subscriber's buffer overflowed. Views mark the hole
}

message GetHistoryRequest {
  repeated string keys = 1;
  double since_unix = 2;             // sample time; only samples that arrived in the last 10 min are kept (replay: ask within the replay's times)
  optional uint32 max_points = 3;    // above this many points per channel, the server decimates (min/max per bucket); absent: the server's maximum; 0 or above it -> INVALID_ARGUMENT
}

// Recent history of one channel.
message ChannelHistory {
  string key = 1;
  bool decimated = 2;        // true: min/max pairs per bucket, not raw samples
  repeated double sample_times_unix = 3;
  oneof values {
    NumberColumn numbers = 4;
    TextColumn texts = 5;
    EnumColumn enums = 6;
    FlagColumn flags = 7;
  }
  repeated double mins = 8;  // decimated only
  repeated double maxs = 9;  // decimated only
  Quality quality = 10;      // as in live telemetry; SIMULATED if any returned sample was
  repeated ProblemRange problems = 11;  // as in live telemetry; decimated: indexes buckets, and a bucket is covered if any of its samples was
  repeated HistoryGap gaps = 12;        // the gaps live subscribers got for this channel's component, placed in time
}

// A gap in one channel's history, placed after the last sample before it.
message HistoryGap {
  optional double after_sample_unix = 1;  // the gap follows the sample at this time; absent: before the first sample returned
  Gap gap = 2;                            // how much is missing and why, as sent live
}

message ListErrorsRequest {
  repeated string component_ids = 1; // limit to these components (or set all_components)
  bool active_only = 2;
  bool all_components = 3;  // every component, including later ones; component_ids must then be empty. Empty component_ids without it -> INVALID_ARGUMENT
}

// One error name on an error-set channel, with its history (operations session).
message BoardError {
  string key = 1;            // channel key of the error-set channel
  string name = 2;           // e.g. "5V_OVER_VOLT"
  bool active = 3;
  double first_seen_unix = 4;
  double last_seen_unix = 5;
  uint32 occurrences = 6;
}

message WatchErrorsResponse {
  bool reset = 1;
  repeated BoardError errors = 2;
  bool burst_end = 3;         // true: the full state that followed reset is complete (sent alone, with no errors)
}
```


| RPC | Kind | Meaning |
| --- | --- | --- |
| `GetSnapshot(keys, subsystems or all)` | unary | `revision`, `boot_id`, one `SnapshotEntry` per selected channel (rule 5) |
| `SubscribeTelemetry(keys or all, from_revision, boot_id)` | server stream | `stream_seq`, `revision`, `pending_keys`, and a `batch` (cut down to the keys; re-sent batches marked `backfill`) or a `gap`. Resumes from `from_revision` within 30 s (§5.16) |
| `WatchChannelStatus(keys or all)` | server stream | `reset`, `statuses`, `burst_end`, `pending_keys` |
| `GetSnapshot(subsystems)` | unary | The same, for every channel of every device tagged with those subsystems; combined with `keys`, the union [ADR-035] |
| `SubscribeRawCan(component_ids or all_components, from_position, boot_id)` | server stream | `stream_seq`, `frames`, RX and TX (batched about every 50 ms), and `backfill` for re-sent frames that arrived late (apps insert them by instance, then `frame_seq`, within a component, ties by `received_unix`, and by `received_unix` across components, §5.5.5), and `position`. Resumes from `from_position` within 30 s (§5.16). A fresh view leaves `from_position` out and starts empty, or passes 0 to get the frames still in the 30 s resume buffer; there's no raw-frame history beyond it |
| `GetHistory(keys, since_unix, max_points)` | unary | What arrived in the last 10 min per channel, from `since_unix` in sample time (rule 7): raw, or min/max-decimated (`decimated = true`) above `max_points` (optional; absent = the server's maximum, 10 000 points, §5.18), with `quality`, `problems` and `gaps` (`HistoryGap { after_sample_unix, gap }`) as in live telemetry (rule 6) [ADR-039] |
| `ListErrors`, `WatchErrors` | unary, server stream | `BoardError { key, name, active, first_seen_unix, last_seen_unix, occurrences }` for every error-set channel, history for the operations session (rebuilt from the journal's `ERROR` events after a server restart) [ADR-036] |

| `SnapshotEntry` field | Meaning |
| --- | --- |
| `key` | The channel key |
| `value` | Absent if no sample yet (`state = NO_DATA`) |
| `voltage_reading` | DAQ |
| `sample_time_unix` | Optional: when the latest sample was taken; absent if there's no sample yet |
| `quality` | Of the latest sample's series |
| `problems` | The problems covering the latest value |
| `state`, `age_ms`, `status_version` | Worked out by the serving server. `age_ms` is the time since the latest live sample **arrived**, on the serving server's monotonic clock, never the sample's own age |
| `age_approximate` | True for a value restored from disk after a server restart: its `age_ms` comes from the wall clock, so it's approximate |

**Rules:**

1. `from_revision` is optional and exclusive (§5.1 rule 10b): absent means from now; N means every batch after revision N that the server still keeps, so 0 means from the oldest kept. The server keeps 30 s of revisions to resume from (§5.16). When `from_revision` is present, `boot_id` MUST be set. If revision N + 1 (for N > 0) is no longer kept, or `boot_id` is another boot, the server MUST answer `FAILED_PRECONDITION` (the gap), and the app takes a new snapshot and refills its plots from `GetHistory` [ADR-018, ADR-048].
1a. Batches marked `backfill` are data that reached the server late (a source re-sent it after an outage). Apps MUST slot them in by sample time instead of appending [ADR-048].
1b. `SubscribeRawCan` resumes the same way: the app passes the `position` of the last frame it has as `from_position` (absent: from now; 0: from the oldest kept). The server keeps 30 s of raw frames for this; older, or another `boot_id`, → `FAILED_PRECONDITION`, and the app restarts from now and marks the hole in its log [ADR-048].
1c. **Which components.** `ListChannels`, `ListErrors`, `WatchErrors`, `SubscribeRawCan` and `SubscribeRecording` take either a list of `component_ids` or `all_components = true`, which means every component, including ones that register later. The server MUST refuse an empty list without `all_components`, and `all_components` with a non-empty list (`INVALID_ARGUMENT`), as for keys (rule 5) [ADR-016].
2. On a filtered stream, skips in `revision` and `sequence` are normal. Only a skip in `stream_seq` means the stream lost something.
2a. **Every message carries its resume point.** A `SubscribeTelemetryResponse` with no batch (a gap, or only a change to `pending_keys`) MUST repeat the last `revision` sent on that stream, and a `SubscribeRawCanResponse` with no frames MUST repeat the last `position` sent. A client can then always resume from the last message it has [ADR-048].
3. Apps SHOULD open `WatchChannelStatus` before `GetSnapshot`, keep whichever status has the higher `status_version`, and drop stored statuses when `boot_id` changes.
4. **Board errors:** for every `error_set` channel (§5.7.1 rule 3), the server MUST treat `NOMINAL` as the empty set, and MUST record each name's appearance and clearance, and its first and last seen times, by sample time [ADR-036].
5. **Which keys.** `SubscribeTelemetry` and `WatchChannelStatus` take either a list of `keys` or `all = true`, which means every channel, including channels that appear later. `GetSnapshot` takes `keys`, `subsystems` (the union of both), or `all = true`. The server MUST refuse a request that selects nothing (empty lists without `all`), and `all` together with a non-empty list (`INVALID_ARGUMENT`). It MUST accept keys that don't exist yet, list them in `pending_keys` on every message until they appear, and start delivering each one when its channel appears. Unknown keys stay accepted so that every app's resume works after a server restart, before the sources have registered again [ADR-016].
6. **History is as complete as live.** `GetHistory` MUST return the same `quality`, problems and gaps as live telemetry: every problem range that covered a returned sample, and every gap a live subscriber to that channel got, placed after the last sample before it (`HistoryGap.after_sample_unix`, absent when the gap comes before the first sample returned). In decimated history, problem ranges index buckets: a bucket is covered when any of its samples was, and its `mins` and `maxs` come only from samples no problem covers (`NaN` if there are none). A plot refilled from history then shows bad and simulated values, and holes, as live did [ADR-039].
6a. **History size.** `max_points` is optional: absent means the server's maximum (10 000 points per channel, *proposed*, §5.18); 0 or a value above the maximum is refused (`INVALID_ARGUMENT`). Above `max_points` the server decimates [ADR-039].
7. **What history keeps, and how it's asked for.** The server MUST trim each channel's history by **arrival time** on its own monotonic clock: it keeps every sample that arrived in the last 10 minutes, whatever its sample time. It MUST order and select history by **sample time**: `GetHistory.since_unix` is a sample time, and samples come back in sample-time order (backfill lands in its place). Replayed data keeps its original sample times (§8.5), so it stays in history for 10 minutes after it arrives; an app viewing a replay asks with `since_unix` inside the replay's time range, not "now minus 10 minutes" [ADR-039].

**What "stale" means:** a **channel** is stale when the server hasn't received a new live sample for longer than the channel's `stale_after_ms`. The server measures this on its own monotonic clock, from when the last live sample *arrived*, so no other computer's clock matters. The last value is kept, but marked `STALE`, until a fresh one arrives. This is separate from a **component** being `STALE` (its health reports stop for `heartbeat_stale_ms`, or its data stops for 5 s while its link is up, §5.7.2), and from an LTT source's "no signal" (no frame for 3 s).

**Freshness rules:**

1. **Freshness is judged by arrival, never by sample age.** Only the arrival time on the serving server counts. A sample's own time (`sample_times_unix`, `own_sample_times`) never makes a channel `LIVE` or `STALE`. Replay keeps the original sample times of a recording (§8.5); because freshness is judged by arrival, a replayed channel is `LIVE` while its samples keep arriving, exactly like a live one [ADR-014, ADR-017].
2. **Backfill never refreshes freshness.** Samples in a batch with `backfill = true` MUST NOT count as arrivals: they never move a channel to `LIVE`, never restart its stale timer and never reset `age_ms`. They still go into history, to subscribers and to Loggers, and may change the latest value (§5.16 rule 3), which keeps its current state. Re-sent data up to 30 s old must never make a stale channel look live [ADR-048].
3. **Latest values within an instance.** The server MUST change a channel's latest value only for a sample newer than the current one, comparing sample times only within one source instance. The first sample from a new instance always replaces the latest value, so a replay (with old sample times) or a restarted source replaces a value restored from disk or left by an earlier instance [ADR-039].
4. **Restored values.** Latest values restored after a server restart MUST be `STALE`, with `age_ms` worked out from the wall clock and `age_approximate = true`, until a live sample arrives [ADR-039].

**How "stale" shows up:**

- **On the wire:** the server sends a `ChannelStatus` on `WatchChannelStatus` each time a channel's state changes (`LIVE` → `STALE` and back), with `age_ms`. Every `SnapshotEntry` also carries `state` and `age_ms`. Clients never work staleness out for themselves, so every screen agrees. The one exception is losing the server itself (§5.7.4 rule 2).
- **In apps:** the last value stays on screen, greyed out, with its age ("12 s ago"). A plot shows a stale stretch as a break, not a flat line. A component going `STALE` shows on the connection bar ("can-ltt-2: no signal").
- **In recordings and the journal:** Loggers record every channel and component status change (`channel_status` and `component_status` in the recording stream, §5.9). Component state changes also go into the event journal, so every station sees "can-ltt-2 STALE: no signal". Channel state changes don't, because they would flood it.

**Channel state** is worked out by the serving server, with a 100 ms sweep on its monotonic clock [ADR-015]:

| From | To | When |
| --- | --- | --- |
| `NO_DATA` | `LIVE` | The first live sample (or `INVALID` if a problem covers it) |
| `LIVE` or `INVALID` | `STALE` | No live sample within `stale_after_ms`, or the component isn't `ONLINE`/`DEGRADED`. `STALE` takes precedence over `INVALID` once the stale limit passes |
| `STALE` | `LIVE` | While the component is up: two separate live arrivals within one stale window, or one live arrival whose enum value changed |
| `LIVE` | `INVALID` | The latest live value is covered by a problem |
| `INVALID` | `LIVE` | The next live value not covered by a problem |

"Live" here means a sample in a batch with `backfill = false` (freshness rule 2).

*Example (illustrative): the server fans batches out with per-subscriber gaps.*

**How it works:** Each subscriber gets only its channels, through its own small buffer. If a slow app's buffer fills, only that app loses data. It's told exactly how much with a `Gap` before its next message, and nobody else is slowed down.

```go
type subscriber struct {
    keys      map[string]bool
    all       bool              // all = true: every channel, including later ones
    buf       *queue.Bounded[*orionv1.SubscribeTelemetryResponse] // ~500 ms of batches
    streamSeq uint64
    lastRev   uint64            // the last revision sent: repeated on messages with no batch (rule 2a)
    pending   map[string]uint32 // component → batches dropped for this subscriber
    waiting   []string          // asked-for keys that don't exist yet (pending_keys)
}

// stamp numbers every message, and gives it the resume point and the pending keys.
func (sub *subscriber) stamp(m *orionv1.SubscribeTelemetryResponse) *orionv1.SubscribeTelemetryResponse {
    sub.streamSeq++
    m.StreamSeq = sub.streamSeq
    if m.GetBatch() != nil {
        sub.lastRev = m.Revision
    } else {
        m.Revision = sub.lastRev // a gap repeats the last revision sent
    }
    m.PendingKeys = sub.waiting // the full current list, on every message
    return m
}

func (f *fanout) batch(rev uint64, b *orionv1.TelemetryBatch) {
    for _, sub := range f.subs {
        cut := cutToKeys(b, sub.keys) // only the subscriber's channels
        if cut == nil {
            continue
        }
        if !sub.buf.TryPush(msg(rev, cut)) { // full: drop the whole batch for this subscriber
            sub.pending[b.ComponentId]++
        }
    }
}

// The subscriber's sender goroutine sends pending gaps before its next message.
func (sub *subscriber) next() *orionv1.SubscribeTelemetryResponse {
    for comp, n := range sub.pending {
        delete(sub.pending, comp)
        return sub.stamp(gapMsg(comp, proto.Uint32(n), orionv1.LostUnit_LOST_UNIT_BATCHES, orionv1.GapReason_GAP_REASON_LOST_IN_TRANSIT)) // exact count
    }
    return sub.stamp(sub.buf.Pop())
}
```

*Example (illustrative): the server tracks board errors.*

**How it works:** For a board-status channel the value is the set of active error names. When a name appears, the server records first seen and posts an event; while it stays, last seen moves; when it disappears, it's marked cleared but kept in the history.

```go
// For channels with error_set = true, the value is "A|B" or "NOMINAL".
func (t *errorTracker) observe(key string, text string, at float64, events *journal) {
    active := splitNames(text) // "NOMINAL" → empty set
    for name := range active {
        e := t.get(key, name)
        if !e.Active {
            e.Active, e.Occurrences = true, e.Occurrences+1
            if e.FirstSeenUnix == 0 {
                e.FirstSeenUnix = at
            }
            events.post(errorEvent(e, "appeared"))
        }
        e.LastSeenUnix = at
    }
    for _, e := range t.activeOn(key) {
        if !active[e.Name] {
            e.Active = false
            events.post(errorEvent(e, "cleared"))
        }
    }
}
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-010](10-decisions.md#adr-010-typed-columns), [ADR-013](10-decisions.md#adr-013-loss-counting-and-gaps), [ADR-014](10-decisions.md#adr-014-time-fields-and-clocks), [ADR-015](10-decisions.md#adr-015-one-health-core-and-state-rules), [ADR-017](10-decisions.md#adr-017-staleness-defaults), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file), [ADR-036](10-decisions.md#adr-036-error-set-channels-and-error-history), [ADR-038](10-decisions.md#adr-038-transmitted-frames-are-logged), [ADR-039](10-decisions.md#adr-039-recent-history-and-persisted-latest-values), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs)
- **Requirements:** [ORN-TEL-03](appendix-c-requirements.md#telemetry-operator), [ORN-TEL-05](appendix-c-requirements.md#telemetry-operator), [ORN-DAQ-03](appendix-c-requirements.md#daq-operator), [ORN-GNC-03](appendix-c-requirements.md#controls-gnc-members), [LA-ALL-03](appendix-c-requirements.md#all-operators), [LA-DAQ-01](appendix-c-requirements.md#daq-operator-and-chief-propulsion-engineer), [LA-TEL-06](appendix-c-requirements.md#telemetry-operator-1), [LA-AV-01](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers-bench-mode), [LA-FD-02](appendix-c-requirements.md#flight-director)
- **Related sections:** [§5.5.4](#554-gap), [§5.12.2](#5122-queues), [§9.2](09-clients.md#92-reading-telemetry), [§9.2a](09-clients.md#92a-the-can-log-view-and-the-log-view), [§9.3b](09-clients.md#93b-history-subsystems-and-errors)
- **Tracker issues:** [#65](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/65) Telemetry Service; [#70](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/70) App Integration
- **Code (universe):** [`areas/apps/orion/internal/server/doc.go`](/areas/apps/orion/internal/server/doc.go) (doc.go placeholder)
<!-- refs:end -->

## 5.9 Recording

**Schema** (verbatim from `services.proto`; field-by-field reference in [Appendix B](appendix-b-message-reference.md)):

```protobuf
service RecordingService {
  // Everything a recording needs, including backfill, gaps, catalog, status,
  // command and arm events. Resumable from the last position written.
  rpc SubscribeRecording(SubscribeRecordingRequest) returns (stream SubscribeRecordingResponse);
  rpc ReportLoggerStatus(ReportLoggerStatusRequest) returns (ReportLoggerStatusResponse);  // A Logger's own health, about once a second; shown in ServerStatus.
}

message RecordingPosition {
  string boot_id = 1;
  uint64 recording_seq = 2;
}

message SubscribeRecordingRequest {
  string logger_id = 1;
  repeated string component_ids = 2;        // limit to these components (or set all_components)
  optional RecordingPosition resume_after = 3;  // absent: from now; recording_seq N: every item after N still kept (0: from the oldest kept); too old or another boot -> starts with a RESYNC gap
  bool all_components = 4;  // every component, including later ones; component_ids must then be empty. Empty component_ids without it -> INVALID_ARGUMENT
}

message SubscribeRecordingResponse {
  RecordingPosition position = 1;
  oneof item {
    TelemetryBatch batch = 2;   // live and backfill
    Gap gap = 4;
    ComponentInfo registered = 5;
    CatalogUpdate catalog_update = 6;
    ComponentStatus component_status = 7;
    CommandEvent command = 8;
    ArmEvent arm = 9;
    ServerStatus server = 10;
    Event event = 11;
    ChannelStatus channel_status = 12;  // a channel's state changed (LIVE, STALE, INVALID, NO_DATA); changes only
  }
}

message CommandEvent {
  double at_unix = 1;
  oneof request_kind {          // set on the first event for a command, and on a refusal
    CommandRequest request = 2;                  // a named command
    SendRawCanRequest raw_send = 4;              // a raw CAN send (test mode)
    SendRawCanSequenceRequest raw_sequence = 5;  // a scripted raw CAN sequence (test mode)
  }
  CommandReceipt receipt = 3;   // absent on a refusal
  CommandRefused refused = 6;   // set only on a COMMAND_REFUSED event
}

// What Orion refused, and why (EVENT_KIND_COMMAND_REFUSED).
message CommandRefused {
  uint32 rpc_code = 1;          // the Connect/gRPC code number returned, e.g. 9 = FAILED_PRECONDITION
  CommandReason reason = 2;     // the refusal reason sent in the error's CommandRefusal
  string detail = 3;            // optional, for people
  string operator_id = 4;       // the station that sent the request
  string target = 5;            // the device (named command) or target component (raw send)
}

// What happened to an arm. UNSPECIFIED is invalid.
enum ArmAction {
  ARM_ACTION_UNSPECIFIED = 0;       // not set; invalid
  ARM_ACTION_ARM = 1;               // a station took the arm
  ARM_ACTION_EXTEND = 2;            // the holder armed again: same token, new end time
  ARM_ACTION_DISARM = 3;            // the holder ended it
  ARM_ACTION_FORCE_DISARM = 4;      // another station ended it
  ARM_ACTION_EXPIRED = 5;           // its duration ran out, or 2 s passed with no heartbeat
  ARM_ACTION_SERVER_RESTARTED = 6;  // the server restarted; arms are not kept across restarts
}

message ArmEvent {
  double at_unix = 1;
  ArmState state = 2;
  ArmAction action = 3;         // what happened to the arm
  string requested_by = 4;
}
```


`RecordingService.SubscribeRecording(logger_id, component_ids or all_components, resume_after)` streams `SubscribeRecordingResponse { position, item }` [ADR-019]:

| Item | Meaning |
| --- | --- |
| `batch` | Every batch, live and backfill |
| `gap` | Missing data, with a reason |
| `registered`, `catalog_update` | The full catalog at the start (rule 1a), then catalog changes |
| `component_status`, `server` | The full status at the start (rule 1a), then each component's status about once a second and on every change (rule 3a) |
| `channel_status` | Channel state changes (`LIVE`, `STALE`, `INVALID`, `NO_DATA`), as the server judged them; changes only, so a recording shows what operators saw marked stale, and when |
| `command` | `CommandEvent { at_unix, request_kind, receipt, refused }`: the request (a named command, `raw_send` or `raw_sequence`) with the first event, then every receipt; a refusal carries `refused` (`CommandRefused { rpc_code, reason, detail, operator_id, target }`) and no receipt |
| `arm` | `ArmEvent { at_unix, state, action, requested_by }`, with `action` an `ArmAction`: `ARM`, `EXTEND`, `DISARM`, `FORCE_DISARM`, `EXPIRED`, `SERVER_RESTARTED` |
| `event` | Every server journal event (§5.14) |

**Rules:**

1. `position` is `RecordingPosition { boot_id, recording_seq }`. `resume_after` follows §5.1 rule 10b: absent means from now; `{ boot_id, recording_seq: N }` means every item after N still kept. A Logger SHOULD resume after the last position it wrote. A fresh Logger MUST pass `recording_seq = 0` with the current `boot_id` (from `HelloResponse`), so it starts from the oldest item the server still keeps and catches as much as possible. If item N + 1 (for N > 0) is no longer kept, or `boot_id` is another boot, the stream MUST start with a `RESYNC` gap and then continue from the oldest item still kept [ADR-019, ADR-048].
1a. **A recording can be read on its own.** At a fresh start and after every `RESYNC` gap, the server MUST send the full catalog (a `registered` item for every component) and the current status (a `component_status` for every component, and `server`) before any other item [ADR-019].
2. The server keeps `recording_retention_s` (30 s) of recording history to resume from (§5.16). The Launch App's Logger is therefore complete for pad-link drops up to 30 s; beyond that it gets a `RESYNC` gap. The EGSE PC's Logger, on the same machine as the server, isn't affected [ADR-048].
2a. **A connected Logger falling behind.** When a connected Logger's position falls out of the kept history (it reads too slowly), the server MUST send it a `RESYNC` gap and continue from the oldest item still kept, with the catalog and status first (rule 1a) [ADR-019].
3. Loggers MUST call `ReportLoggerStatus` about once a second. The server MUST include it in `ServerStatus.loggers`, and MUST show a Logger that hasn't reported for 5 s with `writing = false` (§5.7.3 rule 3).
3a. **Status is recorded continuously.** The server MUST put each component's `ComponentStatus` (counters included) into the recording stream about once a second, as well as on every change, so counters are recorded over time, not only at state changes [ADR-019].
4. A Logger MUST discard a batch whose `(component_id, instance_id, sequence)` it has already written: backfill and resume can deliver the same batch twice [ADR-018].

*Example (illustrative): the server serves a recording subscription.*

**How it works:** A Logger says where it last stopped. If the server still has that point, the stream continues from there. A fresh Logger asks for everything after 0 in the current boot, so it starts from the oldest item the server keeps. If the point is gone (too old, the server restarted, or the Logger fell behind), the stream starts with a `RESYNC` gap, so the recording shows exactly where it has a hole. After a fresh start or a resync, the catalog and status come first, so the file can be read on its own.

```go
// sendHeader sends the full catalog and current status (rule 1a).
func (s *Server) sendHeader(out *connect.ServerStream[orionv1.SubscribeRecordingResponse], ids []string) error {
    for _, item := range s.recording.header(ids) { // registered for every component, then component_status and server
        if err := out.Send(item); err != nil {
            return err
        }
    }
    return nil
}

func (s *Server) SubscribeRecording(ctx context.Context, r *orionv1.SubscribeRecordingRequest, out *connect.ServerStream[orionv1.SubscribeRecordingResponse]) error {
    ids, err := componentFilter(r.ComponentIds, r.AllComponents) // empty list without all_components -> INVALID_ARGUMENT
    if err != nil {
        return err
    }
    var from uint64
    switch p := r.ResumeAfter; {
    case p == nil: // from now
        from = s.recording.next()
        if err := s.sendHeader(out, ids); err != nil {
            return err
        }
    case p.BootId == s.bootID && (p.RecordingSeq == 0 || s.recording.kept(p.RecordingSeq+1)): // 0: a fresh Logger, from the oldest kept
        from = max(p.RecordingSeq+1, s.recording.oldest())
        if p.RecordingSeq == 0 {
            if err := s.sendHeader(out, ids); err != nil {
                return err
            }
        }
    default: // too old, or another boot
        out.Send(recGap(orionv1.GapReason_GAP_REASON_RESYNC)) // the Logger knows it has a hole; no count
        if err := s.sendHeader(out, ids); err != nil {
            return err
        }
        from = s.recording.oldest()
    }
    for item := range s.recording.from(ctx, from, ids) { // a Logger that falls behind gets a RESYNC gap, the header, then the oldest item kept (rule 2a)
        if err := out.Send(item); err != nil { // each item carries its RecordingPosition
            return err
        }
    }
    return nil
}
```

*Example (illustrative): a Logger reads it*

**How it works:** The Logger writes each item and remembers its position, so after any disconnect it resumes from the last thing it actually wrote.

```go
// Logger side (full loop in §9.4): resume after the last position written; a fresh file asks from 0 in this boot.
pos := file.LastPosition()
if pos == nil {
    pos = &orionv1.RecordingPosition{BootId: hello.Msg.BootId, RecordingSeq: 0} // from the oldest item kept
}
st, _ := rec.SubscribeRecording(ctx, connect.NewRequest(&orionv1.SubscribeRecordingRequest{
    LoggerId: "logger-mc-1", AllComponents: true, ResumeAfter: pos,
}))
for st.Receive() {
    file.Append(st.Msg())               // batches (live + backfill), gaps, catalog, status, events (raw CAN: each source's .canlog)
    file.SetPosition(st.Msg().Position) // resume point
}
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-020](10-decisions.md#adr-020-commands), [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets), [ADR-038](10-decisions.md#adr-038-transmitted-frames-are-logged), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs)
- **Requirements:** [ORN-DAQ-01](appendix-c-requirements.md#daq-operator), [ORN-DAQ-05](appendix-c-requirements.md#daq-operator), [ORN-DAQ-06](appendix-c-requirements.md#daq-operator), [ORN-LOG-01](appendix-c-requirements.md#anyone-reviewing-a-test-event-history), [ORN-PAY-02](appendix-c-requirements.md#payload), [ORN-AV-02](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers)
- **Related sections:** [§5.5.4](#554-gap), [§5.12.2](#5122-queues), [§8.1.2](08-sources.md#812-reading)
- **Tracker issues:** [#71](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/71) Logging Service & Format; [#65](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/65) Telemetry Service
- **Code (universe):** [`areas/apps/orion/internal/server/doc.go`](/areas/apps/orion/internal/server/doc.go) (doc.go placeholder)
<!-- refs:end -->

## 5.10 Commands, arming and raw CAN

**Schema** (verbatim from `command.proto`, `services.proto`; field-by-field reference in [Appendix B](appendix-b-message-reference.md)):

```protobuf
service CommandService {
  // ACCEPTED, or the existing state for a repeated request_id. Orion refusing the request is an RPC error, never a receipt (§5.10).
  rpc SubmitCommand(SubmitCommandRequest) returns (SubmitCommandResponse);
  rpc WatchCommand(WatchCommandRequest) returns (stream WatchCommandResponse);  // Receipts for one request until the receipt with final = true.
  rpc ListRawCanMessages(ListRawCanMessagesRequest) returns (ListRawCanMessagesResponse);  // Every message a CAN source can encode, with field types and allowed values, for the CAN sender.
  rpc SendRawCan(SendRawCanRequest) returns (SendRawCanResponse);              // test mode only
  rpc SendRawCanSequence(SendRawCanSequenceRequest) returns (SendRawCanSequenceResponse); // test mode only
}

message CommandRequest {
  string request_id = 1;     // one per button press; a resend reuses it and never runs twice
  string target = 2;         // a device_id
  string operation = 3;
  map<string, Value> params = 4;
  optional uint32 ttl_ms = 5;  // total budget from when the server receives it; absent = the operation's default_ttl_ms; 0 or above 5000 refused
  string operator_id = 6;    // hostname + station, e.g. "mc-laptop-2-main"
  string arm_token = 7;      // needed for CRITICAL operations (except the safe state)
  // The route: the component that sends it (e.g. "can-injector", "can-ltt-1").
  // Absent: the target's only route. Absent when the target has more than one route -> INVALID_ARGUMENT (MISSING_VIA).
  optional string via = 8;
  // The CAN priority (a msg_prio name, e.g. "HIGHEST"), set by the app and
  // sent exactly as given. Required: a command without it fails with INVALID_ARGUMENT (MISSING_PRIO).
  string prio = 9;
}

message CommandReceipt {
  string command_id = 1;
  string request_id = 2;
  CommandState state = 3;
  bool final = 4;
  string detail = 5;         // optional, for people
  uint32 age_ms = 6;
  string via = 7;            // the component that sends it (the resolved route), e.g. "can-ltt-1"
  CommandReason reason = 8;  // why it ended this way; UNSPECIFIED for ACCEPTED, DISPATCHED and CONFIRMED
}

// UNSPECIFIED is treated as UNKNOWN.
enum CommandState {
  COMMAND_STATE_UNSPECIFIED = 0;
  COMMAND_STATE_ACCEPTED = 1;
  COMMAND_STATE_DISPATCHED = 3;  // the source wrote it to the link
  COMMAND_STATE_CONFIRMED = 4;   // the device reported the new state
  COMMAND_STATE_FAILED = 5;      // nothing written
  COMMAND_STATE_EXPIRED = 6;     // deadline passed; nothing written
  COMMAND_STATE_UNKNOWN = 7;     // may have been written; no answer
  COMMAND_STATE_UNCONFIRMED = 8; // written to the link; no confirmation within confirm_timeout_ms
}

// Why a command ended as it did, or why Orion refused a request. Final-state
// reasons go in CommandReceipt.reason and DispatchResult.reason; refusal
// reasons go in CommandRefusal. UNSPECIFIED means no reason applies
// (ACCEPTED, DISPATCHED, CONFIRMED).
enum CommandReason {
  COMMAND_REASON_UNSPECIFIED = 0;          // no reason applies (ACCEPTED, DISPATCHED, CONFIRMED)
  // Final states.
  COMMAND_REASON_DEADLINE_PASSED = 1;      // EXPIRED: not written before the deadline (including waiting for a rate-limit token)
  COMMAND_REASON_NO_WRITE_RESULT = 2;      // UNKNOWN: no write result by the deadline plus the 2 s grace
  COMMAND_REASON_NO_CONFIRMATION = 3;      // UNCONFIRMED: written, but no confirming sample within confirm_timeout_ms
  COMMAND_REASON_SERVER_RESTARTED = 4;     // UNKNOWN: the server restarted before the command was final
  COMMAND_REASON_SOURCE_RESTARTED = 5;     // UNKNOWN: the route's source restarted (new instance_id) before the command was final
  COMMAND_REASON_SERVER_LINK_LOST = 6;     // FAILED: the source lost its server link while holding the command; not written
  COMMAND_REASON_CANCELLED_BY_SAFING = 7;  // FAILED: a safe-state command for the same device on this route replaced it; not written
  COMMAND_REASON_CANCELLED = 8;            // FAILED: cancelled by the server (a safe-state command went through another route); not written
  COMMAND_REASON_DISARMED = 9;             // FAILED: a critical command whose holder's arm ended before it was written
  COMMAND_REASON_SHUTTING_DOWN = 10;       // FAILED: the source shut down before writing it
  COMMAND_REASON_LINK_BUSY = 11;           // FAILED: the source's writer queue was full; not written
  COMMAND_REASON_WRITE_FAILED = 12;        // FAILED: the link write returned an error before any byte left; nothing written
  COMMAND_REASON_ENCODE_FAILED = 13;       // FAILED: the source couldn't encode the frame (e.g. an unknown prio name); not written
  COMMAND_REASON_RLCS_OWNED = 14;          // an RLCS-owned actuator in ops: refused by the server (PERMISSION_DENIED), or FAILED by the source's own guard (not written)
  COMMAND_REASON_SEQUENCE_INCOMPLETE = 15; // UNKNOWN: a scripted raw sequence stopped partway (a write failed, or a safe-state command stopped it)
  // Refusals (RPC errors; nothing is journalled or dispatched).
  COMMAND_REASON_ROUTE_OFFLINE = 16;       // UNAVAILABLE: the route's source has no open command channel
  COMMAND_REASON_MISSING_PRIO = 17;        // INVALID_ARGUMENT: no prio
  COMMAND_REASON_MISSING_VIA = 18;         // INVALID_ARGUMENT: the target has more than one route and no via
  COMMAND_REASON_MISSING_REASON = 19;      // INVALID_ARGUMENT: a raw send with no reason
  COMMAND_REASON_BAD_PARAMS = 20;          // INVALID_ARGUMENT: bad parameters or message shape (e.g. an empty request_id, an arm duration of 0 or above max_arm_ms)
  COMMAND_REASON_UNKNOWN_TARGET = 21;      // NOT_FOUND: no such device or target component
  COMMAND_REASON_UNKNOWN_ROUTE = 22;       // NOT_FOUND: via names no route for the target
  COMMAND_REASON_UNKNOWN_OPERATION = 23;   // NOT_FOUND: the target has no such operation
  COMMAND_REASON_NOT_COMMAND_OPERATOR = 24; // PERMISSION_DENIED: the station isn't in command_operators
  COMMAND_REASON_NOT_ARMED = 25;           // FAILED_PRECONDITION: a critical command without the station's live arm
  COMMAND_REASON_RAW_SEND_IN_OPS = 26;     // FAILED_PRECONDITION: a raw or scripted send in ops
  COMMAND_REASON_REQUEST_ID_CONFLICT = 27; // ALREADY_EXISTS: the request_id is in use with different content
  COMMAND_REASON_TTL_OUT_OF_RANGE = 28;    // INVALID_ARGUMENT: ttl_ms set to 0, or above the 5000 ms cap
  COMMAND_REASON_SEQUENCE_OVER_RATE_LIMIT = 29; // INVALID_ARGUMENT: a scripted sequence would exceed the source's rate limit
  COMMAND_REASON_JOURNAL_UNAVAILABLE = 30; // UNAVAILABLE: the command journal can't be written
  COMMAND_REASON_ARM_HELD = 31;            // ALREADY_EXISTS: another station holds the arm
  COMMAND_REASON_ARM_FORCE_DISARMED = 32;  // ABORTED: the arm token was ended by a force-disarm
  COMMAND_REASON_ARM_EXPIRED = 33;         // FAILED_PRECONDITION: the arm token has expired
  COMMAND_REASON_UNKNOWN_ARM_TOKEN = 34;   // NOT_FOUND: no such arm token
  COMMAND_REASON_WRITE_INTERRUPTED = 35;   // UNKNOWN: the link write returned an error after bytes may have left
}

// Error detail on every command, raw-send and arming refusal.
message CommandRefusal {
  CommandReason reason = 1;  // a refusal reason
  string detail = 2;         // optional, for people
}

service ArmingService {
  rpc Arm(ArmRequest) returns (ArmResponse);  // Take the single arm for a limited time; returns the arm token. ALREADY_EXISTS if someone else holds it; the holder arming again keeps its token.
  rpc ArmHeartbeat(ArmHeartbeatRequest) returns (ArmHeartbeatResponse);  // about every 1 s while armed
  rpc Disarm(DisarmRequest) returns (DisarmResponse);  // End your own arm.
  rpc ForceDisarm(ForceDisarmRequest) returns (ForceDisarmResponse);  // End someone else's arm (for a frozen app); recorded loudly.
  rpc WatchArmState(WatchArmStateRequest) returns (stream WatchArmStateResponse);  // Every arm, always as the full set.
}

// Arming: unary calls, so browser clients can arm too.
message ArmState {
  string operator_id = 1;
  bool armed = 2;
  uint32 remaining_ms = 3;
}

message ArmRequest {
  string operator_id = 1;
  uint32 duration_ms = 2;       // required: 1 to max_arm_ms; 0 or above max_arm_ms -> INVALID_ARGUMENT
  string reason = 3;
}

message ArmResponse {
  string arm_token = 1;
  ArmState state = 2;
}

message ForceDisarmResponse {
  ArmState state = 1;
  bool was_armed = 2;           // false: nobody held the arm (not an error)
}

// Raw CAN sends (the CAN sender).
message RawCanSend {
  oneof form {
    RawCanMessage message = 1;   // encoded by the CAN source with Parsley-go
    RawCanBytes bytes = 2;       // exact bytes
  }
}

message RawCanMessage {
  string msg_type = 1;
  Value metadata = 2;
  map<string, Value> fields = 3;
  optional string board_type = 4;  // absent: the source's tx_board
  optional string board_inst = 5;  // absent: the source's tx_board instance
  string prio = 6;           // required; sent exactly as given (the source has no default)
}

message RawCanBytes {
  uint32 sid = 1;
  bytes data = 2;
}

message RawCanMessageSpec {
  string msg_type = 1;
  ParamSpec metadata = 2;
  repeated ParamSpec fields = 3;
  bool protected = 4;          // *_CMD, CONFIG_SET, TELEMETRY_STATE_SWITCH: allowed in test mode, but apps MUST require a deliberate action (hold-to-confirm naming the message and target) before sending it
  repeated string board_types = 5;
  repeated string board_insts = 6;
  repeated string prios = 7;
}

message ParamSpec {
  string name = 1;
  ValueType type = 2;
  repeated string enum_values = 3;
  optional Range range = 4;
}

message SendRawCanRequest {
  string request_id = 1;
  string operator_id = 2;
  string arm_token = 3;
  string target_component = 4;
  string reason = 5;            // required; recorded
  optional uint32 ttl_ms = 6;   // absent = 5000; 0 or above 5000 refused
  RawCanSend send = 7;
}

// A scripted, timed sequence (HIL). Each step is sent `delay_ms` after the previous one.
message RawCanStep {
  uint32 delay_ms = 1;
  RawCanSend send = 2;
}

// The steps of a scripted sequence, as dispatched to the CAN source.
message RawCanSequence {
  repeated RawCanStep steps = 1;
}

message SendRawCanSequenceRequest {
  string request_id = 1;
  string operator_id = 2;
  string target_component = 3;
  string reason = 4;
  repeated RawCanStep steps = 5;
  optional uint32 ttl_ms = 6;   // bounds the first step only; absent = 5000; 0 or above 5000 refused
}
```


| RPC | Kind | Meaning |
| --- | --- | --- |
| `SubmitCommand(CommandRequest)` | unary | `CommandReceipt`: `ACCEPTED`, or the existing state for a repeated `request_id`. If Orion refuses the request, an RPC error with a `CommandRefusal` instead (rule 0) |
| `WatchCommand(request_id)` | server stream | Receipts until `final` |
| `ListRawCanMessages(target_component)` | unary | `RawCanMessageSpec` list |
| `SendRawCan(...)` | unary | `ACCEPTED` (or the existing state for a repeated `request_id`); the outcome is watched by `request_id` with `WatchCommand`, as for named commands. No confirmation. **Test mode only** [ADR-042] |
| `SendRawCanSequence(...)` | unary | Timed steps (`RawCanStep { delay_ms, send }`), ≤ 10 ms timing error, timed by the CAN source. Returns `ACCEPTED`; it ends `DISPATCHED` when every step was written. `ttl_ms` bounds the first step only. **Test mode only** [ADR-042] |
| `Arm`, `ArmHeartbeat`, `Disarm` | unary | `ArmState` |
| `ForceDisarm` | unary | `ArmState`, and `was_armed` (false when nobody held the arm; not an error) |
| `WatchArmState` | server stream | The full set of arms, always |

| `CommandRequest` field | Meaning |
| --- | --- |
| `request_id` | One per button press; re-sends reuse it |
| `target` | A `device_id` |
| `operation`, `params` | Must match the device's `CommandInfo` |
| `ttl_ms` | Optional. Total budget from when the server receives it. Absent: the operation's `default_ttl_ms`. Present: 1 to 5000 ms; 0 or more than 5000 is refused (rule 4a) |
| `operator_id` | Hostname plus station |
| `arm_token` | Needed for critical operations, except the safe state |
| `via` | Optional: the route (component ID). Absent means the target's only route; required when the target has more than one route [ADR-021] |
| `prio` | The CAN priority (a `msg_prio` name). Required, set by the app, and sent by the CAN source exactly as given; sources have no priority setting. Apps offer the RocketCAN `msg_prio` values as a choice, pre-selecting the first (`HIGHEST`) [ADR-047] |

| `CommandReceipt` field | Meaning |
| --- | --- |
| `command_id`, `request_id` | IDs |
| `state` | `CommandState` |
| `final` | True once it won't change |
| `reason` | `CommandReason`: why it ended this way. `UNSPECIFIED` for `ACCEPTED`, `DISPATCHED` and `CONFIRMED` |
| `detail` | Optional, for people |
| `age_ms` | Since the server received it |
| `via` | The component that sends it: the route the server resolved, even when the request left `via` out because there was only one |

**Lifecycle** [ADR-020]:

```text
SubmitCommand ─┬─► RPC error + CommandRefusal, no receipt   (Orion refused it: rule 0; posted as a COMMAND_REFUSED event)
               └─► ACCEPTED ─┬─► EXPIRED      DEADLINE_PASSED: not written before the deadline (rate-limit wait included)
                             ├─► FAILED       nothing written: LINK_BUSY, WRITE_FAILED, ENCODE_FAILED, RLCS_OWNED,
                             │                CANCELLED_BY_SAFING, CANCELLED, DISARMED, SHUTTING_DOWN, SERVER_LINK_LOST
                             ├─► UNKNOWN      may have been written: NO_WRITE_RESULT, WRITE_INTERRUPTED, SEQUENCE_INCOMPLETE,
                             │                SOURCE_RESTARTED, SERVER_RESTARTED
                             └─► DISPATCHED ─┬─► CONFIRMED     a confirms_via sample with source_seqs above settle_after_seq
                                             │                 (raw sends and raw sequences only: DISPATCHED is final)
                                             └─► UNCONFIRMED   written, never confirmed: NO_CONFIRMATION (confirm_timeout_ms),
                                                               SOURCE_RESTARTED, SERVER_RESTARTED
```

`UNKNOWN` means only "may have been written". A command known to be written that can no longer be confirmed is always `UNCONFIRMED`, so an operator can always tell "sent but not confirmed" from "don't know if it was sent" (ORN-SAFE-05).

**Rules:**

0. **Orion's refusals are RPC errors; receipts describe the hardware path.** If the server refuses a request, `SubmitCommand` MUST fail with an RPC error carrying a `CommandRefusal` detail (its typed `CommandReason`), and MUST NOT create a receipt or journal a command. A receipt means the command entered the hardware path, and its state says what that path did. So an app can always tell "Orion said no" (an error) from "this is what happened on the way to the device" (a state) [ADR-020].

    | Refusal | Code | `CommandReason` |
    | --- | --- | --- |
    | Missing `prio` | `INVALID_ARGUMENT` | `MISSING_PRIO` |
    | Missing `via` when the target has more than one route | `INVALID_ARGUMENT` | `MISSING_VIA` |
    | A raw send with no `reason` | `INVALID_ARGUMENT` | `MISSING_REASON` |
    | Bad params or shapes (including an empty `request_id`, an `UNSPECIFIED` required enum, an arm `duration_ms` of 0 or above `max_arm_ms`) | `INVALID_ARGUMENT` | `BAD_PARAMS` |
    | `ttl_ms` set to 0, or above 5000 | `INVALID_ARGUMENT` | `TTL_OUT_OF_RANGE` |
    | A scripted sequence that would exceed the source's rate limit | `INVALID_ARGUMENT` | `SEQUENCE_OVER_RATE_LIMIT` |
    | Unknown target, route (`via`) or operation | `NOT_FOUND` | `UNKNOWN_TARGET`, `UNKNOWN_ROUTE`, `UNKNOWN_OPERATION` |
    | Not a permitted command operator | `PERMISSION_DENIED` | `NOT_COMMAND_OPERATOR` |
    | An RLCS-owned actuator in ops | `PERMISSION_DENIED` | `RLCS_OWNED` |
    | Not armed (or the arm expired) for a critical operation | `FAILED_PRECONDITION` | `NOT_ARMED` |
    | A raw or scripted send in ops | `FAILED_PRECONDITION` | `RAW_SEND_IN_OPS` |
    | A `request_id` already used with different content | `ALREADY_EXISTS` | `REQUEST_ID_CONFLICT` |
    | The route's source has no open `CommandChannel` | `UNAVAILABLE` | `ROUTE_OFFLINE` |
    | The command journal can't be written | `UNAVAILABLE` | `JOURNAL_UNAVAILABLE` |

    The server MUST post every refusal as a `COMMAND_REFUSED` event whose `CommandEvent.refused` carries the code number, the reason, the detail, the station and the target, so every station and the review log see the attempt [ADR-037]. The one exception is `JOURNAL_UNAVAILABLE` (rule 2b). A re-send of a refused `request_id` is checked again from scratch, since nothing happened.
1. `EXPIRED` and `FAILED` MUST mean nothing was written, and their `DispatchResult.written` MUST be empty.
1′. **A write error.** When the link write returns an error, the source MUST report `FAILED` (`WRITE_FAILED`) only if it knows no byte left (the error came before any was written), and `UNKNOWN` (`WRITE_INTERRUPTED`) if bytes may have left. `WRITE_FAILED` never goes with `UNKNOWN` [ADR-020].
1a. `via` is optional: absent means the target's only route. The server MUST refuse a command whose target has more than one route and no `via` (`INVALID_ARGUMENT`, `MISSING_VIA`), or an unknown `via` (`NOT_FOUND`, `UNKNOWN_ROUTE`) [ADR-021].
    **Which direction carries `via`:** only the request (app → server, `CommandRequest.via`). The server resolves it to one component and dispatches over that component's `CommandChannel`, so `Dispatch` needs no route field. Going back, the route shows in three places: `CommandReceipt.via` and the command's events name the component that sent it, and telemetry names its path in the channel key's component part (`can-ltt-1/arming-ra-raven/…` vs `can-injector/arming-ra-raven/…`).
1a′. The server MUST refuse a command with no `prio` (`INVALID_ARGUMENT`, `MISSING_PRIO`), the same way it refuses a missing `via` [ADR-047]. The server checks only that `prio` is present: apps offer it as a choice from the RocketCAN `msg_prio` definitions, so they always send a valid name (an unknown name would still fail when the CAN source encodes, ending the command `FAILED` (`ENCODE_FAILED`)). It passes `prio` on to the source in `GenericCommand.prio`, and the CAN source uses it as given.
1b. In ops, the server MUST refuse anything that would send `ACTUATOR_CMD` for `OX_INJECTOR_VALVE`, `FUEL_INJECTOR_VALVE` or `IGNITION` (`PERMISSION_DENIED`, `RLCS_OWNED`), whatever the client sends. The CAN source MUST refuse it again before writing, as a second guard; that ends the command `FAILED` (`RLCS_OWNED`), nothing written [ADR-006].
1c. The server MUST post every request and receipt as an event (§5.14), so every station sees it within 1 s [ADR-037].
2. The server MUST return the existing command for a repeated `request_id`, and MUST keep this working across restarts (command journal).
2a. **The `request_id` lookup comes first.** The server MUST look up `request_id` before any other check, as one atomic step, so two requests with the same ID never both create a command. An existing command MUST return its current receipt, even if the station is no longer armed, but only if the request has the same content: for a named command the same `target`, `operation`, `params` and `via`; for a raw send the same `target_component` and `send` (or `steps`). Different content MUST be refused (`ALREADY_EXISTS`, `REQUEST_ID_CONFLICT`), which catches app bugs. A request with an empty `request_id` MUST be refused (`INVALID_ARGUMENT`, `BAD_PARAMS`) [ADR-020].
2b. **Journal before dispatch.** The server MUST durably write an accepted command to the command journal before it returns `ACCEPTED` and before it sends `Dispatch`, and MUST journal each later state change before posting it. If the journal write fails, the server MUST refuse the request (`UNAVAILABLE`, `JOURNAL_UNAVAILABLE`), so the client can retry once the journal recovers, and MUST NOT dispatch it. No `COMMAND_REFUSED` event can be posted, because the event journal shares the journal's writer (§6.5); the failure goes to the diagnostic log (§5.15) [ADR-020].
2c. **An offline route.** When the route's source has no open `CommandChannel` at submit, the server MUST refuse the request (`UNAVAILABLE`, `ROUTE_OFFLINE`) and post the `COMMAND_REFUSED` event. Nothing is accepted for later sending [ADR-020].
3. The server MUST NOT retry a command, and commands are never backfilled (§5.6).
3a. **Final states never change.** A backfilled `DispatchResult`, `SettleUpdate` or status sample that arrives after its command is already final (for example `UNKNOWN` after the no-write-result grace, or `UNCONFIRMED` after `confirm_timeout_ms`) MUST NOT change it. The server records it and posts an event saying it arrived late. Within the timeout, backfilled status confirms normally (the `settle_after_seq` rule is unchanged). A result already received (a duplicate after a resume) is ignored.
3b. **`WatchCommand`** MUST first send the command's current receipt, then each later state change in order, and MUST end after the receipt with `final = true`. For a command that is already final, it sends that receipt and ends. An unknown `request_id` fails with `NOT_FOUND` (§5.13).
3c. **A restarted source.** On a registration with a new `instance_id`, the server MUST end every non-final command dispatched to the old instance with reason `SOURCE_RESTARTED`: `UNCONFIRMED` if it was `DISPATCHED` (it was written), otherwise `UNKNOWN`. It MUST post an event for each (§5.17 rule 2a) [ADR-018].
3d. **A restarted server.** When the server starts, it MUST end every command the journal holds as non-final with reason `SERVER_RESTARTED`: `UNCONFIRMED` if it was `DISPATCHED`, otherwise `UNKNOWN`. Nothing is sent late (ORN-SAFE-02) (§5.17 rule 3) [ADR-020].
4. The server MUST send `remaining_ms` in `Dispatch`. The source MUST NOT write after its local deadline.
4a. **`ttl_ms` and the 5 s cap.** No command may be written later than the delivery window, 5000 ms after the server receives it (ORN-SAFE-02, §5.18). `ttl_ms` is optional: when it's absent, the server MUST use the operation's `default_ttl_ms` (raw sends: 5000). When it's present, it MUST be between 1 and 5000: the server MUST refuse 0 or a larger value (`INVALID_ARGUMENT`, `TTL_OUT_OF_RANGE`). For `SendRawCanSequence`, `ttl_ms` bounds the first step only; later steps follow their own `delay_ms`, so a hardware-in-the-loop script can run longer than 5 s (ORN-AV-04) [ADR-020, ADR-046].
4b. **Order.** The server MUST dispatch commands to each component in the order it accepted them, and the source's executor MUST write them in the order they were dispatched, except that safe-state commands go first (§7.8).
4c. **No write result.** A command still `ACCEPTED` 2 s after its deadline (the no-write-result grace, §5.18) MUST end `UNKNOWN` (`NO_WRITE_RESULT`). A result that arrives later is recorded as late (rule 3a) [ADR-020].
4d. **Settle point and confirmation.** The source MUST set `settle_after_seq` to the last source sequence it had received when `confirm_settle_ms` had passed since the write. When that isn't known yet at the write, `DispatchResult` leaves `settle_after_seq` out and the source MUST send a `SettleUpdate` as soon as it is known. When the server gets the `SettleUpdate`, it MUST re-check the `confirms_via` samples it has already received for that command, so a confirming sample that arrived first isn't missed. A command `DISPATCHED` with no confirming sample within `confirm_timeout_ms` MUST end `UNCONFIRMED` (`NO_CONFIRMATION`) [ADR-020].
5. **Safe state.** A safe-state command MUST cancel every queued command for that device on its own route (each ends `FAILED`, `CANCELLED_BY_SAFING`). The server MUST also send a `Cancel` (reason `CANCELLED`) with the device's non-final commands to every other route that owns the device. Each source answers with one result per ID: `FAILED` (`CANCELLED`) if it wasn't written yet, otherwise its real outcome. So an "open" queued on another link can't follow a "safe". *Considering (C-2):* a newer command replaces an older unwritten one for the same device, which would end `FAILED` with a reason of its own.
5a. **Writer queue full.** When a CAN source's writer queue already holds 16 commands, a new command that isn't a safe-state command MUST end `FAILED` (`LINK_BUSY`), nothing written. A safe-state command MUST always be queued, at the front (§5.12.2, §7.8).
5b. **A source losing its server link** MUST end every command it holds but hasn't written `FAILED` (`SERVER_LINK_LOST`), and write none of them: a command nobody can see happen shouldn't happen (ORN-SAFE-08). It reports those results after it resumes (§5.6 rule 2) [ADR-020].
5c. **A source shutting down** MUST end every queued, unwritten command `FAILED` (`SHUTTING_DOWN`) and send those results before it flushes and exits; a write already in progress finishes (§5.17 rule 7).
5d. **Every written frame is recorded on the server.** Every `DispatchResult` MUST carry in `written` the frames the source wrote for that command, plus, for an `UNKNOWN` outcome, the frame whose write may have happened. The server MUST journal them with the command and its station. So every transmitted frame is on record even when a CAN source's `.canlog` can't be written (ORN-AV-02). A CAN source whose `.canlog` can't be written MUST keep accepting and writing commands, because disarm and safing must work in an abort (ORN-TEL-02, LA-TEL-02); it shows `DEGRADED` with reason `LOG_UNWRITABLE` [ADR-038].
5e. **`Cancel` and `Query`.** A source MUST answer a `Cancel` with one result per listed ID, as in rule 5. It MUST answer a `Query` whose `kind` it doesn't serve (or `UNSPECIFIED`) with `unknown_kind = true` and empty bytes.
6. **Arming:**
    - `Arm` returns an `arm_token`, kept alive with `ArmHeartbeat` about every 1 s;
    - with no heartbeat for 2 s, the arm ends;
    - there's one holder at a time: `Arm` by another station fails (`ALREADY_EXISTS`, `ARM_HELD`). The holder arming again keeps its token, and the arm is extended (an `ARM` event with action `EXTEND`);
    - `ForceDisarm` ends someone else's arm and is recorded;
    - commanding the safe state never needs an arm.
6a. The server MUST refuse a critical command (`FAILED_PRECONDITION`, `NOT_ARMED`) unless its `arm_token` names the current live arm, and that arm's `operator_id` equals the request's `operator_id` [ADR-020].
6b. **`duration_ms` is required.** The server MUST refuse an `Arm` whose `duration_ms` is 0 or above `max_arm_ms` (`INVALID_ARGUMENT`, `BAD_PARAMS`). It MUST end an arm at whichever comes first: the end of its duration, or 2 s without a heartbeat. It MUST then post an `ARM` event with action `EXPIRED` [ADR-020, ADR-037].
6c. **Ending an arm cancels the holder's critical commands.** When an arm ends for any reason, the server MUST end every critical command of that holder that isn't written yet `FAILED` (`DISARMED`), by sending a `Cancel` with reason `DISARMED` to each route holding one [ADR-020].
6d. **Arms don't survive a server restart.** Arms are not persisted: a restarted server starts with no arm, and MUST post an `ARM` event with action `SERVER_RESTARTED` for each arm that was live, so a restart never leaves anything armed unseen [ADR-020, ADR-037].
6e. **Arming errors** carry a `CommandRefusal`:

    | Case | Code | `CommandReason` |
    | --- | --- | --- |
    | `ArmHeartbeat` or `Disarm` with a token ended by a force-disarm | `ABORTED` | `ARM_FORCE_DISARMED` |
    | … with an expired token | `FAILED_PRECONDITION` | `ARM_EXPIRED` |
    | … with an unknown token | `NOT_FOUND` | `UNKNOWN_ARM_TOKEN` |
    | `Arm` while another station holds the arm | `ALREADY_EXISTS` | `ARM_HELD` |
    | `Arm`, `ForceDisarm` from a station not in `command_operators` | `PERMISSION_DENIED` | `NOT_COMMAND_OPERATOR` |

    `ForceDisarm` when nobody holds the arm is not an error: the reply's `was_armed` is false.
7. **Who may command.** Only stations in `command_operators` may command, send raw frames, arm or force-disarm (`PERMISSION_DENIED`, `NOT_COMMAND_OPERATOR`). Each entry is an exact `operator_id`, or the list is exactly `["*"]` for every station. The key is required in both modes, so nothing is implied; `--verify-config` checks it (§6.5) [ADR-020].
8. **Raw sends** (`SendRawCan`, `SendRawCanSequence`):
    - they MUST be refused in ops, on every link (`FAILED_PRECONDITION`, `RAW_SEND_IN_OPS`) [ADR-042];
    - in test mode, a reason is required and each transmitted frame is recorded with its station [ADR-038];
    - a `message` send MUST carry `prio`, or the call fails (`INVALID_ARGUMENT`, `MISSING_PRIO`) [ADR-047]. A `bytes` send already holds the priority inside its SID;
    - **a safe-state command stops a running sequence:** when a safe-state command for any device reaches a CAN source that is running a scripted sequence, the source MUST stop the sequence at once, send none of its remaining steps, end it `UNKNOWN` (`SEQUENCE_INCOMPLETE`), and only then write the safe-state command;
    - they report their outcome the same way as named commands: the call returns `ACCEPTED`, and the outcome is watched by `request_id`. A sequence ends `DISPATCHED` when every step was written; one that stops partway ends `UNKNOWN` (`SEQUENCE_INCOMPLETE`). The CAN source times the steps, which is how the ≤ 10 ms timing is reached (§8.1.3);
    - **protected messages** (`RawCanMessageSpec.protected`: `*_CMD`, `CONFIG_SET`, `TELEMETRY_STATE_SWITCH`): in test mode every raw send is allowed, protected or not, and the server doesn't refuse them. Apps MUST require a deliberate action before sending a protected message (hold-to-confirm, naming the message and the target component), as for sensitive operations (LA-ALL-05) [ADR-042].
8a. **Raw-send refusals** are RPC errors with rule 0's codes and reasons, never receipts: a missing `reason` (`MISSING_REASON`) or `prio` (`MISSING_PRIO`), or a bad shape (`BAD_PARAMS`), is `INVALID_ARGUMENT`; an unknown `target_component` is `NOT_FOUND` (`UNKNOWN_TARGET`); a raw or scripted send in ops is `FAILED_PRECONDITION` (`RAW_SEND_IN_OPS`). The server MUST post each one as a `COMMAND_REFUSED` event, as in rule 0. The server MUST ignore `SendRawCanRequest.arm_token` [ADR-020, ADR-037, ADR-042].
9. **Rate limit:** every CAN source limits writes to 50/s (burst 10, 2 tokens kept for safe-state commands; §5.18). With no token available, a write MUST wait for one until the command's deadline, then end `EXPIRED` (`DEADLINE_PASSED`), as Omnibus paces its writes rather than refusing them; a "disarm all" burst is paced, never partly dropped (LA-TEL-02). The server MUST refuse a scripted sequence that would exceed the limit at submit (`INVALID_ARGUMENT`, `SEQUENCE_OVER_RATE_LIMIT`).

| Raw CAN message | Fields |
| --- | --- |
| `RawCanSend` | One of `message` (`RawCanMessage { msg_type, metadata, fields, board_type, board_inst, prio }`; `prio` is required and sent exactly as given; `board_type` and `board_inst` are optional: absent means the source's `tx_board`) or `bytes` (`RawCanBytes { sid, data }`) |
| `SendRawCanRequest` | `request_id`, `operator_id`, `arm_token` (ignored), `target_component`, `reason`, `ttl_ms` (optional; absent = 5000), `send` |
| `SendRawCanSequenceRequest` | `request_id`, `operator_id`, `target_component`, `reason`, `steps` (`RawCanStep { delay_ms, send }`), `ttl_ms` (optional; bounds the first step only) |
| `RawCanMessageSpec` | `msg_type`, `metadata`, `fields` (`ParamSpec`), `protected` (apps require a deliberate action before sending it; rule 8), `board_types`, `board_insts`, `prios` |

*Example (illustrative): the server validates, journals, dispatches and confirms.*

**How it works:**

1. A repeated request ID returns the existing command (never runs twice), if the request is the same; different content is refused.
2. Checks run in order: TTL, route (`via` needed if ambiguous), priority present, parameters valid, station allowed, not an RLCS-owned actuator in ops, armed if critical, route online. A failed check is an RPC error with a typed reason plus a `COMMAND_REFUSED` event (rule 0).
3. The command is written to the journal on disk, posted as an event, and dispatched with the time left.
4. The source's result moves it to `DISPATCHED` (or `FAILED`/`EXPIRED`/`UNKNOWN`, with the source's reason), and the frames it wrote are journalled. After an outage, CAN re-sends its results; a duplicate is ignored, and one for a command that's already final is only recorded, with a "late" event.
5. The matcher confirms it when a status sample arrives **after** the settle point with the expected value. A `SettleUpdate` re-checks samples already received. Timers end it `UNKNOWN` (`NO_WRITE_RESULT`) 2 s after its deadline with no result, or `UNCONFIRMED` (`NO_CONFIRMATION`) after `confirm_timeout_ms`.

```go
var rlcsOwned = map[string]bool{"OX_INJECTOR_VALVE": true, "FUEL_INJECTOR_VALVE": true, "IGNITION": true}

const (
    ttlCap        = 5000            // ms: the delivery window (ORN-SAFE-02, §5.18)
    noResultGrace = 2 * time.Second // after the deadline (§5.18)
)

// refusalError is the RPC error for a refusal, carrying its typed reason as a CommandRefusal detail.
func refusalError(code connect.Code, reason orionv1.CommandReason, detail string) error {
    err := connect.NewError(code, errors.New(detail))
    if d, e := connect.NewErrorDetail(&orionv1.CommandRefusal{Reason: reason, Detail: detail}); e == nil {
        err.AddDetail(d)
    }
    return err
}

// refuse posts the attempt for every station, then returns the refusal. Nothing is journalled or dispatched.
func (s *Server) refuse(c *orionv1.CommandRequest, code connect.Code, reason orionv1.CommandReason, detail string) error {
    s.events.post(commandRefusedEvent(c, &orionv1.CommandRefused{ // EVENT_KIND_COMMAND_REFUSED
        RpcCode: uint32(code), Reason: reason, Detail: detail, OperatorId: c.OperatorId, Target: c.Target,
    }))
    return refusalError(code, reason, detail)
}

// ttlOf applies rule 4a: absent = the operation's default; present = 1 to 5000.
func ttlOf(c *orionv1.CommandRequest, info *orionv1.CommandInfo) (uint32, bool) {
    if c.TtlMs == nil {
        return info.DefaultTtlMs, true
    }
    return *c.TtlMs, *c.TtlMs >= 1 && *c.TtlMs <= ttlCap
}

func (s *Server) SubmitCommand(ctx context.Context, r *orionv1.SubmitCommandRequest) (*orionv1.SubmitCommandResponse, error) {
    c := r.Command
    if c.RequestId == "" {
        return nil, s.refuse(c, connect.CodeInvalidArgument, orionv1.CommandReason_COMMAND_REASON_BAD_PARAMS, "empty request_id")
    }
    if prev := s.journal.byRequest(c.RequestId); prev != nil { // first, atomically: a re-send never runs twice
        if !prev.sameContent(c) { // target, operation, params, via
            return nil, s.refuse(c, connect.CodeAlreadyExists, orionv1.CommandReason_COMMAND_REASON_REQUEST_ID_CONFLICT, c.RequestId)
        }
        return resp(prev.receipt()), nil
    }
    route, code, why := s.routes.resolve(c.Target, c.Operation, c.Via) // UNKNOWN_TARGET / UNKNOWN_ROUTE / UNKNOWN_OPERATION; MISSING_VIA
    if why != orionv1.CommandReason_COMMAND_REASON_UNSPECIFIED {
        return nil, s.refuse(c, code, why, "")
    }
    ttl, ok := ttlOf(c, route.info)
    switch {
    case !ok:
        return nil, s.refuse(c, connect.CodeInvalidArgument, orionv1.CommandReason_COMMAND_REASON_TTL_OUT_OF_RANGE, fmt.Sprint(ttl))
    case c.Prio == "":
        return nil, s.refuse(c, connect.CodeInvalidArgument, orionv1.CommandReason_COMMAND_REASON_MISSING_PRIO, "") // the app sets it
    case validateParams(route.info, c.Params) != nil:
        return nil, s.refuse(c, connect.CodeInvalidArgument, orionv1.CommandReason_COMMAND_REASON_BAD_PARAMS, "")
    case !s.operators.allowed(c.OperatorId): // exact operator_id, or ["*"]
        return nil, s.refuse(c, connect.CodePermissionDenied, orionv1.CommandReason_COMMAND_REASON_NOT_COMMAND_OPERATOR, c.OperatorId)
    case s.mode == orionv1.Mode_MODE_OPS && rlcsOwned[route.rocketcanActuator]:
        return nil, s.refuse(c, connect.CodePermissionDenied, orionv1.CommandReason_COMMAND_REASON_RLCS_OWNED, route.rocketcanActuator) // ORN-SAFE-06
    case needsArm(route.info, c.Params) && !s.arms.valid(c.ArmToken, c.OperatorId):
        return nil, s.refuse(c, connect.CodeFailedPrecondition, orionv1.CommandReason_COMMAND_REASON_NOT_ARMED, "")
    case !s.commandChannelOpen(route.component):
        return nil, s.refuse(c, connect.CodeUnavailable, orionv1.CommandReason_COMMAND_REASON_ROUTE_OFFLINE, route.component)
    }
    cmd, err := s.journal.accept(c, route, ttl, s.clock.Mono()) // persisted before dispatch; command_id assigned
    if err != nil { // the event journal shares this writer, so no COMMAND_REFUSED event (rule 2b)
        slog.Error("command journal write failed", "request_id", c.RequestId, "err", err)
        return nil, refusalError(connect.CodeUnavailable, orionv1.CommandReason_COMMAND_REASON_JOURNAL_UNAVAILABLE, err.Error())
    }
    s.events.post(commandEvent(cmd)) // every station sees it (ORN-SAFE-08)
    s.dispatch(route.component, &orionv1.Dispatch{
        CommandId: cmd.id, RequestId: c.RequestId, SessionId: route.sessionID,
        RemainingMs: cmd.remainingMs(s.clock.Mono()), SafeState: isSafeState(route.info, c.Params),
        Body: &orionv1.Dispatch_Command{Command: generic(c)},
    })
    cmd.after(cmd.deadline+noResultGrace, func() { // still ACCEPTED: no write result (rule 4c)
        cmd.finalIf(orionv1.CommandState_COMMAND_STATE_ACCEPTED, orionv1.CommandState_COMMAND_STATE_UNKNOWN,
            orionv1.CommandReason_COMMAND_REASON_NO_WRITE_RESULT)
    })
    return resp(cmd.receipt()), nil // ACCEPTED
}

// confirmIfMatches ends a DISPATCHED command CONFIRMED when a sample after its settle point has the expected value.
func (s *Server) confirmIfMatches(cmd *command, key string, v *orionv1.Value, sourceSeq uint64) {
    if cmd.settleAfterSeq != nil && sourceSeq > *cmd.settleAfterSeq && equal(v, cmd.expected) { // nil: settle point not yet known
        cmd.final(orionv1.CommandState_COMMAND_STATE_CONFIRMED, orionv1.CommandReason_COMMAND_REASON_UNSPECIFIED)
        s.events.post(commandEvent(cmd))
    }
}

// Results from the source's CommandChannel.
func (s *Server) onResult(r *orionv1.DispatchResult) {
    cmd := s.journal.get(r.CommandId)
    if cmd.hasResult() { // a backfilled duplicate after a resume
        return
    }
    s.journal.recordWritten(cmd, r.Written) // every frame written, with the station (rule 5d)
    if cmd.isFinal() { // e.g. already UNKNOWN (NO_WRITE_RESULT): final states never change
        cmd.recordLateResult(r)
        s.events.post(lateResultEvent(cmd, r)) // "result for cmd-31 arrived late (after UNKNOWN)"
        return
    }
    switch r.Outcome {
    case orionv1.WriteOutcome_WRITE_OUTCOME_WRITTEN:
        cmd.dispatched(r.SeqAtWrite, r.SettleAfterSeq) // DISPATCHED; the confirm timer starts; SettleAfterSeq may be nil (not yet known)
        cmd.after(cmd.dispatchedAt+cmd.confirmTimeout, func() { // rule 4d
            cmd.finalIf(orionv1.CommandState_COMMAND_STATE_DISPATCHED, orionv1.CommandState_COMMAND_STATE_UNCONFIRMED,
                orionv1.CommandReason_COMMAND_REASON_NO_CONFIRMATION)
        })
        for _, smp := range s.journal.samplesSince(cmd) { // samples that arrived before the result
            s.confirmIfMatches(cmd, smp.key, smp.value, smp.sourceSeq)
        }
    case orionv1.WriteOutcome_WRITE_OUTCOME_FAILED:
        cmd.final(orionv1.CommandState_COMMAND_STATE_FAILED, r.Reason) // e.g. LINK_BUSY
    case orionv1.WriteOutcome_WRITE_OUTCOME_EXPIRED:
        cmd.final(orionv1.CommandState_COMMAND_STATE_EXPIRED, r.Reason) // DEADLINE_PASSED
    default:
        cmd.final(orionv1.CommandState_COMMAND_STATE_UNKNOWN, r.Reason) // e.g. WRITE_INTERRUPTED, SEQUENCE_INCOMPLETE
    }
    s.events.post(commandEvent(cmd))
}

// onSettle: the settle point arrived after the write; re-check what's already here (rule 4d).
func (s *Server) onSettle(u *orionv1.SettleUpdate) {
    cmd := s.journal.get(u.CommandId)
    if cmd.isFinal() || cmd.settleAfterSeq != nil {
        return
    }
    cmd.settleAfterSeq = proto.Uint64(u.SettleAfterSeq)
    for _, smp := range s.journal.samplesSince(cmd) {
        s.confirmIfMatches(cmd, smp.key, smp.value, smp.sourceSeq)
    }
}

// Confirmation matcher: called from ingest for every sample on a channel some pending command watches.
func (s *Server) onSample(key string, v *orionv1.Value, sourceSeq uint64) {
    for _, cmd := range s.journal.waitingOn(key) { // DISPATCHED commands whose confirms_via == key
        s.journal.keepSample(cmd, key, v, sourceSeq) // for a later SettleUpdate
        s.confirmIfMatches(cmd, key, v, sourceSeq)
    }
}
```

*Example (illustrative): an app arms and sends a command*

**How it works:** Arming is plain calls: take the arm for a stated time, keep it alive with a heartbeat every second, and it ends by itself 2 s after the heartbeats stop. The command names its route and its CAN priority (the app always sets it), leaves `ttl_ms` out to use the operation's default, and the app watches receipts until the final one. A refusal is an error whose typed reason the app shows.

```go
// commandRefusal reads the typed reason from a refused call; UNSPECIFIED if there is none.
func commandRefusal(err error) orionv1.CommandReason {
    var ce *connect.Error
    if errors.As(err, &ce) {
        for _, d := range ce.Details() {
            if v, e := d.Value(); e == nil {
                if r, ok := v.(*orionv1.CommandRefusal); ok {
                    return r.Reason
                }
            }
        }
    }
    return orionv1.CommandReason_COMMAND_REASON_UNSPECIFIED
}

// App side: arm (critical operations only), submit with a route, watch until final.
a, _ := arm.Arm(ctx, connect.NewRequest(&orionv1.ArmRequest{OperatorId: me, DurationMs: 60000, Reason: "fill"})) // required; ≤ max_arm_ms
go keepAlive(ctx, arm, a.Msg.ArmToken) // ArmHeartbeat every 1 s
r, err := cmd.SubmitCommand(ctx, connect.NewRequest(&orionv1.SubmitCommandRequest{Command: &orionv1.CommandRequest{
    RequestId: me + "-" + randHex(4), Target: "arming-ra-raven", Operation: "disarm",
    Via: proto.String("can-ltt-1"), Prio: "HIGHEST", OperatorId: me, ArmToken: a.Msg.ArmToken, // no TtlMs: the operation's default_ttl_ms
}}))
if err != nil {
    show(connect.CodeOf(err), commandRefusal(err)) // e.g. UNAVAILABLE, ROUTE_OFFLINE
    return
}
w, _ := cmd.WatchCommand(ctx, connect.NewRequest(&orionv1.WatchCommandRequest{RequestId: r.Msg.Receipt.RequestId}))
for w.Receive() && !w.Msg().Receipt.Final {
    show(w.Msg().Receipt) // ACCEPTED → DISPATCHED → CONFIRMED (or UNCONFIRMED / UNKNOWN / FAILED / EXPIRED, each with its reason)
}
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops), [ADR-008](10-decisions.md#adr-008-usb-debug-connections-are-two-way-under-the-same-rules-as-every-route), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-020](10-decisions.md#adr-020-commands), [ADR-021](10-decisions.md#adr-021-ltt-is-two-way-command-routes-the-operator-picks), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime), [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file), [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets), [ADR-038](10-decisions.md#adr-038-transmitted-frames-are-logged), [ADR-042](10-decisions.md#adr-042-raw-and-scripted-sends-are-test-only), [ADR-047](10-decisions.md#adr-047-the-app-sets-the-can-priority-the-can-source-sends-it-as-given), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs)
- **Requirements:** [LA-ALL-05](appendix-c-requirements.md#all-operators), [ORN-SAFE-06](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-SAFE-08](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-SAFE-01](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-SAFE-02](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-SAFE-04](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-SAFE-05](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-AV-03](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers), [ORN-AV-04](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers), [LA-AV-02](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers-bench-mode), [LA-AV-03](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers-bench-mode)
- **Related sections:** [§2.6](02-terms.md#26-commands), [§5.13](#513-errors), [§6.5](06-configuration.md#65-server), [§7.8](07-source-runtime.md#78-command-executor), [§8.1.3](08-sources.md#813-writing), [§9.3](09-clients.md#93-sending-a-command)
- **Tracker issues:** [#66](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/66) Command Service; [#148](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/148) Writing: commands and raw sends; [#149](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/149) Binder; [#150](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/150) Send safety; [#151](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/151) Writer; [#125](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/125) Parsley-go Messages() for the CAN sender
- **Code (universe):** [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go), [`areas/apps/orion/internal/component/doc.go`](/areas/apps/orion/internal/component/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/server/doc.go`](/areas/apps/orion/internal/server/doc.go) (doc.go placeholder)
<!-- refs:end -->

## 5.11 Units

`psi`, `bar`, `kPa`, `lbf`, `N`, `kg`, `kg/s` (the pad's flowmeter), `degC`, `K`, `V`, `mV`, `A`, `mA`, `ohm`, `m`, `m/s`, `m/s2`, `deg`, `Hz`, `ms`, `s`, `%`, `counts`, and `""` (no unit). CAN numbers without a yaml unit use `counts` [ADR-011]. *Considering (C-5):* the exact list.

The list is binding: `--verify-config` and the server refuse a native source's channel whose unit isn't on it. The Omnibus adapter is the one exception: it passes Omnibus's units through, and the catalog marks an unlisted one with `unit_unlisted = true` (§5.7.1 rule 4) [ADR-011, ADR-044].

**Staleness defaults** [ADR-017]:

- unconfigured channels: 2000 ms;
- about-1 Hz and on-change channels: 5000 ms;
- fixed-rate sources: `max(3 batch periods, 250 ms)`;
- an LTT component with no frame for 3 s: `STALE` ("no signal").

<!-- refs:start -->
**References**

- **Decisions:** [ADR-011](10-decisions.md#adr-011-string-units-from-one-list), [ADR-017](10-decisions.md#adr-017-staleness-defaults), [ADR-046](10-decisions.md#adr-046-numbers-proposed-by-the-requirements-draft-are-adopted)
- **Requirements:** [LA-ALL-03](appendix-c-requirements.md#all-operators), [LA-ALL-09](appendix-c-requirements.md#all-operators), [ORN-TEL-04](appendix-c-requirements.md#telemetry-operator)
- **Related sections:** [§6.6](06-configuration.md#66-can-source-orion-can), [§7.11](07-source-runtime.md#711-catalog-builder), [§8.1.2](08-sources.md#812-reading)
- **Tracker issues:** [#59](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/59) API & Protocol Specifications; [#135](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/135) Naming and catalog; [#92](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/92) DAQ config; [#164](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/164) DAQ calibration
- **Code (universe):** [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go)
<!-- refs:end -->

## 5.12 Counters and queues

<!-- refs:start -->
**References**

- **Decisions:** [ADR-013](10-decisions.md#adr-013-loss-counting-and-gaps), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime)
- **Related sections:** [§7.7](07-source-runtime.md#77-health-and-counters)
- **Tracker issues:** [#59](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/59) API & Protocol Specifications
- **Code (universe):** [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go), [`areas/apps/orion/internal/queue/doc.go`](/areas/apps/orion/internal/queue/doc.go) (doc.go placeholder)
<!-- refs:end -->

### 5.12.1 Counter names

- **Shared counters,** which every source MUST report [ADR-026]:
    - `output_errors`;
    - `hardware_reconnects`;
    - `server_reconnects`;
    - `dropped_<unit>`;
    - `invalid_series`: series the runtime dropped before publishing because they broke §5.5.2 (§7.5 rule 1b).
- **Source-specific counters** are listed in [chapter 8](08-sources.md).
- **Server-side counts:** `rejected` (batches the server dropped) is counted by the server per component and shown in `ComponentStatus.rejected` (§5.7.3 rule 2). It isn't a source counter, because a source can't see rejections.

<!-- refs:start -->
**References**

- **Decisions:** [ADR-013](10-decisions.md#adr-013-loss-counting-and-gaps), [ADR-015](10-decisions.md#adr-015-one-health-core-and-state-rules), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime)
- **Requirements:** [ORN-SW-11](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer)
- **Related sections:** [§7.7](07-source-runtime.md#77-health-and-counters), [§8.1.4](08-sources.md#814-counters), [§8.2](08-sources.md#82-daq-source-orion-daq), [§8.3](08-sources.md#83-rlcs-source-orion-rlcs), [§8.6](08-sources.md#86-omnibus-adapter-orion-omnibus)
- **Tracker issues:** [#153](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/153) CAN health reporter; [#171](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/171) DAQ health reporter
- **Code (universe):** [`areas/apps/orion/internal/canbridge/types.go`](/areas/apps/orion/internal/canbridge/types.go), [`areas/apps/orion/internal/component/doc.go`](/areas/apps/orion/internal/component/doc.go) (doc.go placeholder)
<!-- refs:end -->

### 5.12.2 Queues

A **queue** here is a bounded buffer inside one process, between a fast producer and a slower consumer. It lets the producer keep going for a while when the consumer falls behind. Every queue has a fixed limit, a rule for what happens when it's full, and a counter or gap that reports any loss, so nothing is ever lost silently.

| Queue | Where | What it's for | Bound | When full | Loss reported as |
| --- | --- | --- | --- | --- | --- |
| Source unacked window (DAQ and CAN) | DAQ and CAN sources | Holds everything sent to the server (batches; for CAN also raw frames and command write results) until it's acknowledged, so it can be re-sent after a reconnect | 30 s | give up oldest | `dropped_<unit>`, `lost` (then an `OUTAGE` or `LOST_AT_SOURCE` gap) |
| CAN writer | CAN source | Commands waiting to be written to the CAN link (each waits for a rate-limit token until its deadline, §5.10 rule 9) | 16 requests | the new command ends `FAILED` (`LINK_BUSY`); safe-state jumps the queue | `write_failures` |
| CAN raw log writer | CAN source | Frames waiting to be written to `.canlog` | 4 MB, flush every 100 ms | drop lines | `log_dropped` |
| Per telemetry subscriber | Server | Batches waiting to go to one app, so a slow app can't slow anyone else | 500 ms of batches | drop whole batches | `Gap LOST_IN_TRANSIT` (that subscriber only) |
| Control streams | Server | Status, catalog and arm changes waiting to go to one client | small | resync with `reset = true` | never gapped |
| Revision history | Server | Recent revisions, so an app can subscribe from its snapshot or resume after a drop (§5.16) | 30 s | — | `FAILED_PRECONDITION` |
| Per raw-view subscriber | Server | Raw frames waiting to go to one CAN log view, so a slow view can't slow anyone else | 500 ms of frames | drop the oldest whole messages | `Gap LOST_IN_TRANSIT` in `SubscribeRawCanResponse.gap` (that subscriber only) |
| Raw-frame resume buffer | Server | Recent raw CAN frames, so a CAN log view can resume after a drop (§5.16) | 30 s | oldest out | `FAILED_PRECONDITION` |
| Recording history | Server | Recent recording items, so a Logger can resume after a break (§5.16) | `recording_retention_s` (30 s) | oldest out | `Gap RESYNC`, then the oldest item kept (§5.9 rule 2a) |
| Logger write queue | Logger | Items waiting to be written to disk | 4 MB | drop records | `LoggerStatus.dropped` |
| Channel history | Server | What arrived in the last 10 minutes on each channel, ordered by sample time, for plots opened mid-test (§5.8 rule 7) | 10 min of arrivals per channel | oldest arrival out | — |
| Event journal | Server | Every event of the operations session | the operations session, on disk | never dropped | — |
| Client log re-send buffer | Every process | The last records shipped, to re-send after a reconnect (§5.15 rule 2) | 30 s of records (the local JSON log is the complete copy) | oldest out | a jump in `record_seq`, which the server records with the count (§5.15 rule 2a) |

<!-- refs:start -->
**References**

- **Decisions:** [ADR-013](10-decisions.md#adr-013-loss-counting-and-gaps), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-026](10-decisions.md#adr-026-the-shared-source-runtime), [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets), [ADR-038](10-decisions.md#adr-038-transmitted-frames-are-logged), [ADR-039](10-decisions.md#adr-039-recent-history-and-persisted-latest-values), [ADR-040](10-decisions.md#adr-040-diagnostic-logs-shipped-to-the-server), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs)
- **Requirements:** [ORN-SW-10](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-DAQ-01](appendix-c-requirements.md#daq-operator)
- **Related sections:** [§5.5.4](#554-gap), [§5.8](#58-telemetry), [§5.9](#59-recording), [§7.8](07-source-runtime.md#78-command-executor)
- **Tracker issues:** [#136](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/136) Read loop and output queue; [#140](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/140) Raw .canlog writer; [#151](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/151) Writer; [#175](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/175) Source sender; [#65](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/65) Telemetry Service; [#71](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/71) Logging Service & Format
- **Code (universe):** [`areas/apps/orion/internal/queue/doc.go`](/areas/apps/orion/internal/queue/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/delivery/doc.go`](/areas/apps/orion/internal/delivery/doc.go) (doc.go placeholder)
<!-- refs:end -->

## 5.13 Errors

Every refusal carries a typed reason as an error detail: a `SessionRefusal` for `Hello`, `Register` and source streams (§5.2 rule 2a), a `CommandRefusal` for commands, raw sends and arming (§5.10 rule 0, rule 6e). Clients act on the code and the reason, never on the text.

| ConnectRPC code | When |
| --- | --- |
| `INVALID_ARGUMENT` | Bad parameters, IDs or shapes; an `UNSPECIFIED` required enum (§5.1 rule 6a); missing `prio`, `via` (when the target has more than one route) or raw-send `reason`; `ttl_ms` of 0 or above 5000; an arm `duration_ms` of 0 or above `max_arm_ms`; a scripted sequence over the rate limit; a registration with a missing field, an unlisted unit or `acked_delivery` it isn't allowed; an empty key list without `all`, or an empty `component_ids` without `all_components`; a present filter with an empty list; `max_points` or `limit` of 0 or above the server's maximum |
| `NOT_FOUND` | Unknown key, request, component, target, route (`via`), operation or arm token |
| `FAILED_PRECONDITION` | `Hello` or `Register` version or mode mismatch; fake, mock or replay registration in ops; a source stream with no valid binding; `from_revision` or `from_position` too old or from another boot; a critical command without a valid arm; an expired arm token; a raw or scripted send in ops |
| `ALREADY_EXISTS` | Someone else holds the arm; a component already registered and connected; a component offering the same (device, operation) twice; a `request_id` reused with different content |
| `PERMISSION_DENIED` | Not a command operator; an RLCS-owned actuator in ops |
| `ABORTED` | An arm token ended by a force-disarm; a publish stream closed at a hole in its sequence (the source resumes, §5.6 rule 2b) |
| `RESOURCE_EXHAUSTED` | A message larger than 16 MiB (§5.1a rule 8) |
| `UNAVAILABLE` | The server isn't ready (clients retry with the server-reconnect backoff, §7.9); the route's source is offline; the command journal can't be written |

<!-- refs:start -->
**References**

- **Decisions:** [ADR-006](10-decisions.md#adr-006-rlcs-is-read-only-in-orion-rlcs-owned-actuators-refused-in-ops), [ADR-009](10-decisions.md#adr-009-one-versioned-contract-hello-first), [ADR-020](10-decisions.md#adr-020-commands), [ADR-021](10-decisions.md#adr-021-ltt-is-two-way-command-routes-the-operator-picks), [ADR-042](10-decisions.md#adr-042-raw-and-scripted-sends-are-test-only), [ADR-047](10-decisions.md#adr-047-the-app-sets-the-can-priority-the-can-source-sends-it-as-given), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs)
- **Requirements:** [ORN-SW-02](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-SAFE-04](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-SAFE-06](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [LA-AV-03](appendix-c-requirements.md#electrical-avionics-and-firmware-engineers-bench-mode)
- **Related sections:** [§5.2](#52-connecting), [§5.8](#58-telemetry), [§5.10](#510-commands-arming-and-raw-can)
- **Tracker issues:** [#59](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/59) API & Protocol Specifications; [#66](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/66) Command Service
<!-- refs:end -->

## 5.14 Events

**Schema** (verbatim from `services.proto`; field-by-field reference in [Appendix B](appendix-b-message-reference.md)):

```protobuf
service EventService {
  // History since the operations session started (from_seq = 0), then live. Filter by kind/subsystem.
  rpc WatchEvents(WatchEventsRequest) returns (stream WatchEventsResponse);
  rpc PostEvent(PostEventRequest) returns (PostEventResponse);           // markers and notes
  rpc SetZeroOffset(SetZeroOffsetRequest) returns (SetZeroOffsetResponse);  // Set (or clear, with 0) a shared zero offset for one channel; recorded as an event.
  rpc ListZeroOffsets(ListZeroOffsetsRequest) returns (ListZeroOffsetsResponse);  // Every zero offset currently in force.
}

enum EventKind {
  EVENT_KIND_UNSPECIFIED = 0;
  EVENT_KIND_COMMAND = 1;          // a command request or receipt (with station and outcome)
  EVENT_KIND_ARM = 2;
  EVENT_KIND_COMPONENT_STATE = 3;  // ONLINE / OFFLINE / ... changes
  EVENT_KIND_CONNECTION = 4;       // clients and Loggers connecting and leaving
  EVENT_KIND_ERROR = 5;            // board errors appearing and clearing
  EVENT_KIND_ZERO_OFFSET = 6;
  EVENT_KIND_MARKER = 7;           // test start/end, notes
  EVENT_KIND_CLOCK = 8;            // a device's clock sync state or offset changed
  EVENT_KIND_COMMAND_REFUSED = 9;  // Orion refused a command request (CommandEvent.refused: code, reason, station, target); nothing was dispatched
}

message Event {
  uint64 event_seq = 1;            // +1 per event within the operations session; continues across server restarts
  double at_unix = 2;
  EventKind kind = 3;
  optional string subsystem = 4;   // absent: a server-wide event (passes every subsystem filter)
  string component_id = 5;
  string operator_id = 6;          // who caused it, when a station did
  string text = 7;                 // for people
  CommandEvent command = 8;
  ArmEvent arm = 9;
  ZeroOffset zero_offset = 10;
  BoardError error = 11;
}

// A shared zero offset for one channel. Apps subtract it for display; raw data never changes.
message ZeroOffset {
  string key = 1;
  double offset = 2;               // in the channel's unit
  string set_by = 3;               // operator_id
  double set_unix = 4;
}

message WatchEventsRequest {
  optional uint64 from_seq = 1;    // absent: live from now; N: every event after N (0: the whole operations session), then live
  EventKindFilter kinds = 2;       // absent: every kind
  StringFilter subsystems = 3;     // absent: every subsystem; server-wide events always pass
}

// A filter on event kinds: only these. Absent where it's used: not filtered. An empty list is refused (INVALID_ARGUMENT).
message EventKindFilter {
  repeated EventKind kinds = 1;    // the kinds to keep; at least one
}

// A filter on names (subsystems, hosts, process names): only these. Absent where it's used: not filtered. An empty list is refused (INVALID_ARGUMENT).
message StringFilter {
  repeated string values = 1;      // the names to keep; at least one
}

message PostEventRequest {
  EventKind kind = 1;              // MARKER only, from apps
  string text = 2;
  string operator_id = 3;
  optional string subsystem = 4;   // absent: a server-wide marker
}

message SetZeroOffsetRequest {
  string key = 1;
  double offset = 2;
  string operator_id = 3;
}
```


`EventService` serves the server's event journal [ADR-037].

| RPC | Kind | Meaning |
| --- | --- | --- |
| `WatchEvents(from_seq, kinds, subsystems)` | server stream | Events after `from_seq`, the last `event_seq` the app has (absent: live from now; 0: from the start of the operations session), then live (rule 1a). After a drop or a server restart, the app resumes from the last event it has; the journal is on disk for the whole operations session and `event_seq` continues across restarts, so there's never a gap (§5.16) |
| `PostEvent(kind = MARKER, text, operator_id, subsystem)` | unary | Adds a marker or note (test start and end, notes) |
| `SetZeroOffset(key, offset, operator_id)` | unary | Sets a shared zero offset for one channel |
| `ListZeroOffsets` | unary | Every current zero offset |

| `Event` field | Meaning |
| --- | --- |
| `event_seq` | +1 per event within the operations session; continues across server restarts (§5.3) |
| `at_unix` | When it happened |
| `kind` | `COMMAND`, `COMMAND_REFUSED`, `ARM`, `COMPONENT_STATE`, `CONNECTION`, `ERROR`, `ZERO_OFFSET`, `MARKER`, `CLOCK` |
| `subsystem`, `component_id`, `operator_id` | Where and who. `subsystem` is optional: absent means a server-wide event |
| `text` | For people |
| `command`, `arm`, `zero_offset`, `error` | The details, by kind. `command` is a `CommandEvent` for named commands, raw sends (`raw_send`, `raw_sequence`) and refusals (`refused`) |

**Rules:**

1. The server MUST keep the journal on disk for the operations session (§2.5), so it survives client crashes and server restarts. After a restart it MUST continue `event_seq` from the last stored event, never from 1. A new operations session (an operator action, for example `orion-ctl new-session`) starts a new journal.
1a. **Resuming `WatchEvents`.** `from_seq` is the last `event_seq` the app has. The server MUST send every matching event with `event_seq` above `from_seq`, in order, then continue live, with no gap and no duplicate between history and live. `from_seq` is optional (§5.1 rule 10b): absent means live from now; since `event_seq` starts at 1, `from_seq = 0` sends the whole operations session. The server MUST NOT drop events for a slow subscriber: it re-reads them from the journal instead [ADR-037, ADR-048].
2. Every command request, refusal (`COMMAND_REFUSED`, §5.10 rule 0) and receipt, arm change, component state change, connection change, board-error change, zero-offset change and clock event MUST become an event.
2a. **Raw sends are commands too.** A raw send or scripted sequence MUST appear as a `COMMAND` event whose `CommandEvent` carries the `raw_send` or `raw_sequence` request, then its receipts, so every station sees raw sends as well (ORN-SAFE-08) [ADR-037, ADR-042].
2b. **What a refusal event carries.** A `COMMAND_REFUSED` event MUST carry `CommandEvent.refused`: the RPC code number, the `CommandReason`, the optional detail, the station and the target, plus the refused request. Apps and reviewers filter on the typed fields, never on `text` [ADR-037].
1b. **Filters.** `kinds` (`EventKindFilter`) and `subsystems` (`StringFilter`) are message fields: absent means not filtered; present means only the listed kinds or subsystems. The server MUST refuse a present filter with an empty list (`INVALID_ARGUMENT`) [ADR-037].
2c. **Server-wide events pass subsystem filters.** An event with `subsystem` absent (connections, restarts, server events) MUST pass every `subsystems` filter of `WatchEvents`, because it matters to every station [ADR-037].
3. Apps MUST apply zero offsets for display only. Recordings keep raw values plus the zero-offset events.
3a. **Checking posted events and zero offsets.** The server MUST refuse a `PostEvent` whose kind isn't `MARKER` (`INVALID_ARGUMENT`). It MUST refuse a `SetZeroOffset` for an unknown channel key (`NOT_FOUND`) or with an offset that isn't finite (`INVALID_ARGUMENT`). An offset of 0 clears the channel's zero offset [ADR-037].

*Example (illustrative): the server's event journal.*

**How it works:** Every event gets the next number in the operations session and is written to disk before it goes out. After a server restart the journal reopens and numbering continues from the last stored event. A new watcher first receives the history it asked for, then live events, so every station has the same, complete log.

```go
type journal struct {
    w    *writer.Writer // the shared writer, on disk (survives restarts)
    seq  uint64         // the operations session's counter
    subs []*eventSub
}

// openJournal reopens the operations session's journal after a restart: event_seq continues, never resets.
func openJournal(dir string) *journal {
    w := writer.Open(dir)
    return &journal{w: w, seq: w.LastEventSeq()} // 0 for a new operations session
}

func (j *journal) post(e *orionv1.Event) {
    j.seq++
    e.EventSeq, e.AtUnix = j.seq, unix(j.clock.Now())
    j.w.Append(e)
    for _, s := range j.subs {
        s.push(e) // control stream: on overflow it resyncs from the journal, never gaps
    }
}

func (s *Server) WatchEvents(ctx context.Context, r *orionv1.WatchEventsRequest, out *connect.ServerStream[orionv1.WatchEventsResponse]) error {
    if r.FromSeq != nil { // absent: live only
        for _, e := range s.events.since(*r.FromSeq, r.Kinds, r.Subsystems) { // history first; 0 = the whole operations session
            out.Send(&orionv1.WatchEventsResponse{Event: e})
        }
    }
    return s.events.follow(ctx, r, out) // then live
}
```

*Example (illustrative): an app watches and posts events*

**How it works:** Apps show the journal (filtered by subsystem if they like), add markers such as "test start", and set shared zero offsets. Raw data is never changed: apps subtract the offset only for display.

```go
// App side: every station's command log and markers.
ev := orionv1connect.NewEventServiceClient(hc, base)
s, _ := ev.WatchEvents(ctx, connect.NewRequest(&orionv1.WatchEventsRequest{FromSeq: proto.Uint64(0), Subsystems: &orionv1.StringFilter{Values: []string{"remote-arming"}}}))
for s.Receive() {
    log.Add(s.Msg().Event) // "mc-laptop-3-tel: disarm arming-ra-raven via can-ltt-1 → CONFIRMED"
}
_, _ = ev.PostEvent(ctx, connect.NewRequest(&orionv1.PostEventRequest{
    Kind: orionv1.EventKind_EVENT_KIND_MARKER, Text: "test start", OperatorId: me,
}))
_, _ = ev.SetZeroOffset(ctx, connect.NewRequest(&orionv1.SetZeroOffsetRequest{
    Key: "daq-main/labjack-t7/opt-301-ox-tank", Offset: 3.2, OperatorId: me, // apps show raw − offset; raw never changes
}))
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-014](10-decisions.md#adr-014-time-fields-and-clocks), [ADR-020](10-decisions.md#adr-020-commands), [ADR-035](10-decisions.md#adr-035-named-operations-and-subsystems-from-one-reviewed-file), [ADR-036](10-decisions.md#adr-036-error-set-channels-and-error-history), [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs)
- **Requirements:** [ORN-SAFE-08](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-LOG-01](appendix-c-requirements.md#anyone-reviewing-a-test-event-history), [ORN-DAQ-04](appendix-c-requirements.md#daq-operator), [ORN-DAQ-06](appendix-c-requirements.md#daq-operator), [LA-ALL-06](appendix-c-requirements.md#all-operators)
- **Related sections:** [§5.9](#59-recording), [§5.10](#510-commands-arming-and-raw-can), [§9.3a](09-clients.md#93a-watching-every-stations-commands-and-setting-zero-offsets)
- **Code (universe):** [`areas/apps/orion/internal/server/doc.go`](/areas/apps/orion/internal/server/doc.go) (doc.go placeholder)
<!-- refs:end -->

## 5.15 Logs

**Schema** (verbatim from `services.proto`; field-by-field reference in [Appendix B](appendix-b-message-reference.md)):

```protobuf
service LogService {
  // Client stream, no acks; after a reconnect the client re-sends its last 30 s of records, and the server de-duplicates.
  rpc ShipLogs(stream ShipLogsRequest) returns (ShipLogsResponse);
  rpc QueryLogs(QueryLogsRequest) returns (QueryLogsResponse);  // Stored log records by time range, host, name and level.
  rpc WatchLogs(WatchLogsRequest) returns (stream WatchLogsResponse);  // Log records matching a filter, live; resumable from the operations session's stored logs (§5.16).
}

enum LogLevel {
  LOG_LEVEL_UNSPECIFIED = 0;
  LOG_LEVEL_DEBUG = 1;
  LOG_LEVEL_INFO = 2;
  LOG_LEVEL_WARN = 3;
  LOG_LEVEL_ERROR = 4;
}

message LogRecord {
  double at_unix = 1;
  LogLevel level = 2;
  string host = 3;
  Role role = 4;
  string name = 5;                 // component_id, logger_id or app name
  string instance_id = 6;
  string message = 7;
  map<string, string> attrs = 8;
  uint64 seq = 9;                  // assigned by the server when stored; +1 per record within the operations session; continues across server restarts
  uint64 record_seq = 10;          // set by the process: +1 per record within its instance; (instance_id, record_seq) is the de-duplication key
}

message LogFilter {
  optional double since_unix = 1;  // absent: no lower bound
  optional double until_unix = 2;  // absent: no upper bound
  StringFilter hosts = 3;          // absent: every host
  StringFilter names = 4;          // absent: every process (component_id, logger_id or app name)
  optional LogLevel min_level = 5; // absent: every level
}

message QueryLogsRequest {
  LogFilter filter = 1;
  optional uint32 limit = 2;       // at most this many records, oldest first; absent: the server's maximum; 0 or above it -> INVALID_ARGUMENT
}

message QueryLogsResponse {
  repeated LogRecord records = 1;
  bool more = 2;                   // true: more records matched than were returned
}
```


`LogService` collects every process's and app's diagnostic logs [ADR-040].

| RPC | Kind | Meaning |
| --- | --- | --- |
| `ShipLogs` | client stream | Batches of `LogRecord { at_unix, level, host, role, name, instance_id, record_seq, message, attrs }`. One-way: no acks |
| `QueryLogs(filter, limit)` | unary | Records by time range, host, name and minimum level, oldest first, at most `limit` (optional; absent = the server's maximum, 10 000 records, §5.18), with `more = true` when more matched |
| `WatchLogs(filter, after_seq)` | server stream | Records matching the filter, live. With `after_seq` present, it first re-sends the stored records after that `seq` (0: the whole operations session), then continues live (§5.16) |

**Rules:**

0. **Data and diagnostic logs are separate streams** [ADR-028, ADR-040]:
    - **data** (telemetry batches, raw frames, catalog, health, events, command receipts) travels only over the data calls of this chapter, and Loggers record it;
    - **diagnostic logs** (what a process did: errors, warnings, restarts, reconnects, decode errors, dropped or late data) travel only over `LogService`, and Loggers don't record them;
    - **counters** (decode errors, reconnects, lost data, …) travel in the health report (§5.6), so they're both visible live and recorded. A log line may mention a counter, but it never replaces it.
0a. **Every process writes structured JSON logs** (`log/slog`): sources, the server, Loggers, replay, the Omnibus adapter and the Launch App backend. Each record carries `role`, the process's name (component ID, Logger ID or app name), `instance_id` and, once registered, `session_id`. Locally they go to stderr (journald collects them on the EGSE PC); they're also shipped as below [ADR-028].
1. Every process and the Launch App MUST ship their warnings and errors (and SHOULD ship info) within 5 s.
2. **Shipping is one-way, keyed by `(instance_id, record_seq)`.** Each record MUST carry the process's `instance_id` and its `record_seq` (+1 per record within the instance). After every reconnect, the process MUST re-send its last 30 s of records (§5.18); the server MUST store each `(instance_id, record_seq)` once and discard repeats. There are no acks. Each process's local JSON log stays the complete copy [ADR-040].
2a. **Loss is explicit.** When `record_seq` jumps for an instance, the server MUST store a record of its own (level `WARN`) naming the process and how many records are missing, so the log view shows the hole and its size [ADR-040].
3. The server MUST keep the logs for the operations session (§2.5), across restarts, and give each stored record a `seq` (+1 per record within the operations session, continuing across restarts).
3a. **`LogFilter`.** Every part of the filter is optional, and an absent part doesn't filter: `since_unix` and `until_unix` (absent: unbounded on that side), `hosts` and `names` (`StringFilter`; absent: every host or process; present with an empty list: refused, `INVALID_ARGUMENT`), `min_level` (absent: every level). An absent `filter` matches every record [ADR-040].
3b. **`QueryLogs` size.** `limit` is optional: absent means the server's maximum (10 000 records, *proposed*, §5.18); 0 or a value above it is refused (`INVALID_ARGUMENT`). When more records match, the reply has `more = true`, so a truncated answer is never mistaken for a complete one [ADR-040].
4. A log view resumes after a reconnect by passing the `seq` of the last record it has as `after_seq`. The server re-sends from its stored logs, so the view has no hole, however long the drop [ADR-048].

*Example (illustrative): every process ships logs; the Launch App watches them*

**How it works:** Each process writes its logs locally as before (the complete copy), numbers each record, and ships it to the server. It keeps the last 30 s of records, and re-sends them after every reconnect; the server drops the ones it already has. If a drop lasted longer, the gap in the numbers tells the server exactly how many records it missed, and it says so in the log. The Launch App can then show warnings from every computer in one view. After its own connection drops, the view resumes from the last record it has, so it has no hole either.

```go
// Every process: an slog handler that writes locally and ships to the server.
type shipHandler struct {
    local  slog.Handler          // JSON to stderr (journald on the EGSE PC): the complete copy
    seq    atomic.Uint64         // record_seq, +1 per record within this instance
    recent *ring.ByAge[*orionv1.LogRecord] // the last 30 s, re-sent after every reconnect (§5.18)
    out    chan *orionv1.LogRecord          // drained by a goroutine via LogService.ShipLogs
}

func (h *shipHandler) Handle(ctx context.Context, r slog.Record) error {
    _ = h.local.Handle(ctx, r)
    rec := toLogRecord(r, host, role, name, inst)
    rec.RecordSeq = h.seq.Add(1)
    h.recent.Push(rec)
    select {
    case h.out <- rec:
    default: // disconnected or slow: the reconnect re-sends the last 30 s; older records stay in the local log
    }
    return nil
}

// Launch App: the on-site engineer's log view.
w, _ := logs.WatchLogs(ctx, connect.NewRequest(&orionv1.WatchLogsRequest{
    Filter:   &orionv1.LogFilter{MinLevel: orionv1.LogLevel_LOG_LEVEL_WARN.Enum()},
    AfterSeq: view.LastSeq(), // *uint64: nil the first time (live from now); after a reconnect, the server re-sends what the view missed
}))
for w.Receive() {
    view.Add(w.Msg().Record) // host, component, level, time, message; Record.Seq is the resume point
}
```

*Example (illustrative): the server stores logs and persists latest values.*

**How it works:** The server keeps shipped logs for the operations session. Separately, it saves the latest value of every channel every few seconds, so after a restart the last known values (like the final GPS fix) are back, marked stale.

```go
func (s *Server) ShipLogs(ctx context.Context, st *connect.ClientStream[orionv1.ShipLogsRequest]) (*connect.Response[orionv1.ShipLogsResponse], error) {
    for st.Receive() {
        for _, r := range st.Msg().Records {
            last := s.logs.lastRecordSeq(r.InstanceId)
            switch {
            case r.RecordSeq <= last: // a re-send after a reconnect: already stored
                continue
            case last != 0 && r.RecordSeq > last+1: // records missing: say how many (rule 2a)
                s.logs.appendOwn(orionv1.LogLevel_LOG_LEVEL_WARN, "log records missing",
                    "name", r.Name, "instance_id", r.InstanceId, "missing", r.RecordSeq-last-1)
            }
            s.logs.append(r) // stored for the operations session, seq continuing; WatchLogs subscribers get it live
        }
    }
    return connect.NewResponse(&orionv1.ShipLogsResponse{}), nil
}

// Every few seconds: save latest values; on start: restore them as STALE, with an approximate age (ORN-TEL-05).
func (s *Server) persistLatest() { s.stateFile.Save(s.latest.snapshot()) }
func (s *Server) restoreLatest() {
    for _, l := range s.stateFile.Load() {
        l.state, l.ageApproximate = stale, true // age from the wall clock (§5.8 freshness rule 4)
        s.latest.put(l)
    }
}
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-028](10-decisions.md#adr-028-lifecycle-and-diagnostic-logs), [ADR-039](10-decisions.md#adr-039-recent-history-and-persisted-latest-values), [ADR-040](10-decisions.md#adr-040-diagnostic-logs-shipped-to-the-server), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs)
- **Requirements:** [ORN-TEL-05](appendix-c-requirements.md#telemetry-operator), [ORN-SW-11](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [LA-SW-03](appendix-c-requirements.md#software-maintainers)
- **Related sections:** [§3.8](03-design-doc.md#38-health-status-and-logs), [§7.15](07-source-runtime.md#715-diagnostic-logs), [§9.2a](09-clients.md#92a-the-can-log-view-and-the-log-view)
- **Code (universe):** [`areas/apps/orion/internal/server/doc.go`](/areas/apps/orion/internal/server/doc.go) (doc.go placeholder)
<!-- refs:end -->

## 5.16 Backfill

**Definition** [ADR-048]:

> **Backfill:** after a connection drops and comes back, the **receiver** says the last thing it has, and the **sender** re-sends everything after that, as long as it still holds it. What the sender no longer holds is reported to the receiver as a **gap**, with how much is missing. Backfill only re-sends data that already happened. It never repeats an action, so commands (and anything server → source) are never backfilled.

Orion has two legs. Each names its sender, how the receiver says what it has, and the **backfill window** (how long the sender keeps data to re-send):

| Leg | Sender → receiver | How the sender learns what's missing | Window |
| --- | --- | --- | --- |
| **1. Source → server** (§5.6) | DAQ or CAN source → server | The server acks as it goes, and gives `resume_after` (and `raw_resume_after`) on reconnect | 30 s (`backfill_window_s`) |
| **2. Server → client** | Server → Launch App, its Logger, DAQms | The client passes its own last position when it re-subscribes. No acks: the server keeps a time window for everyone | 30 s, except where noted below |

**Streams on each leg:**

| Stream | Leg | Receiver's position | Backfilled? | Beyond the window |
| --- | --- | --- | --- | --- |
| Telemetry batches (`PublishTelemetry`) | 1 | `resume_after` | Yes, 30 s (acked sources). A source that isn't acked sends live data only and reports what it couldn't send in `lost` | given up: `lost`, `OUTAGE` gap |
| Raw CAN frames (`PublishRawCan`) | 1 | `raw_resume_after` | Yes, 30 s | given up: `lost` on the next raw message, then a `Gap` in open CAN log views |
| Command write results (`DispatchResult`, `SettleUpdate`) | 1 | — (re-sent in full after a resume; de-duplicated by `command_id`) | Yes, 30 s | given up; the command ends `UNKNOWN` (`NO_WRITE_RESULT`) 2 s after its deadline |
| Health, heartbeats | 1 | — | No (latest value only) | — |
| Diagnostic logs (`ShipLogs`) | process → server | — (the process re-sends its last 30 s after every reconnect; de-duplicated by `(instance_id, record_seq)`) | Yes, 30 s, without acks | the server records how many are missing; the process's local JSON log has them (§5.15) |
| Commands, cancels, queries (`Dispatch`, `Cancel`, `Query`) | server → source | — | **Never** (not data; repeating them would repeat an action) | — |
| Live telemetry (`SubscribeTelemetry`) | 2 | `from_revision` | Yes, 30 s | `FAILED_PRECONDITION`: take a new snapshot and refill plots from `GetHistory` (10 min) |
| Raw CAN log view (`SubscribeRawCan`) | 2 | `from_position` | Yes, 30 s | `FAILED_PRECONDITION`: restart from now and mark the hole |
| Recording subscription (`SubscribeRecording`) | 2 | `resume_after` (`RecordingPosition`) | Yes, 30 s (`recording_retention_s`) | `RESYNC` gap |
| Event journal (`WatchEvents`) | 2 | `from_seq` | Yes, the whole operations session (on disk) | never |
| Diagnostic log view (`WatchLogs`) | 2 | `after_seq` | Yes, the whole operations session (the stored logs) | never |
| Status (`WatchComponentStatus`, `WatchChannelStatus`, arm state) | 2 | — | No: it's current state, so the full state is re-sent on reconnect (`reset = true`) | — |
| Command outcomes | 2 | — | No: re-send `SubmitCommand` with the same `request_id`, or `WatchCommand`, to learn the state | — |

**Rules:**

1. A receiver MUST resume from the last item it actually has, never from an earlier one it assumes.
2. A sender MUST re-send in the original order, and MUST mark what it re-sends as backfill where the message has a `backfill` flag.
3. **Late data crosses both legs.** When a leg-1 source re-sends after an outage (for example `can-ltt-1` after a pad-link drop), that data reaches the server late. The server MUST:
    - insert it into the 10-minute history in sample-time order (history is trimmed by arrival, so late data stays its full 10 minutes, §5.8 rule 7);
    - forward it to live subscribers (`SubscribeTelemetry`, `SubscribeRawCan`) marked `backfill`, so apps slot it in by sample time instead of appending;
    - change a channel's latest value only where the re-sent sample is newer than the current one from the same instance;
    - never let it refresh freshness: it doesn't make a channel `LIVE` or reset its age (§5.8 freshness rule 2);
    - pass it to Loggers.
4. A gap MUST say how much is missing and why (§5.5.4). Receivers MUST show it (a break in a plot, a marked hole in a log, a `RESYNC` in a recording).
5. A final command state never changes because of backfill. A late write result or status is recorded and posted as a "late" event (§5.10 rule 3a).
6. **Arrival, not sample age, decides freshness.** Backfill and replay both deliver samples whose times lie in the past. Freshness is judged only by when live samples arrive at the server (§5.8 freshness rule 1), so backfilled data never looks live, and replayed data, which keeps its original times, is live while it keeps arriving.

*Example (illustrative): the pad link drops for 20 s and comes back.*

**How it works:** Both legs recover independently. The LTT source re-sends what the radio received during the drop (leg 1), and the Launch App resumes each of its streams from where it was (leg 2). The data the LTT source re-sends reaches the server late, so it also reaches the Launch App late, marked `backfill`, and its plots fill the hole.

```text
 can-ltt-1 (laptop)        Orion Server (EGSE PC)                    Launch App (laptop)
 keeps 20 s of frames  ─►  re-sent batches + raw frames (leg 1)
                           history: inserted by sample time
                           ──────────────────────────────────────►   SubscribeTelemetry(from_revision): missed batches,
                                                                     then the late LTT batches marked backfill (leg 2)
                           ──────────────────────────────────────►   SubscribeRawCan(from_position): missed frames,
                                                                     then the late LTT frames marked backfill
                           ──────────────────────────────────────►   WatchEvents(from_seq), WatchLogs(after_seq): complete
                           ──────────────────────────────────────►   its Logger: SubscribeRecording(resume_after): complete
 status streams: full state again (reset)                            command outcomes: ask by request_id
```

<!-- refs:start -->
**References**

- **Decisions:** [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-020](10-decisions.md#adr-020-commands), [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets), [ADR-039](10-decisions.md#adr-039-recent-history-and-persisted-latest-values), [ADR-040](10-decisions.md#adr-040-diagnostic-logs-shipped-to-the-server), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs)
- **Requirements:** [ORN-DAQ-01](appendix-c-requirements.md#daq-operator), [ORN-SW-10](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-SAFE-01](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [LA-TEL-06](appendix-c-requirements.md#telemetry-operator-1)
- **Related sections:** [§2.5](02-terms.md#25-delivery-and-identity), [§3.10](03-design-doc.md#310-delivery-reconnects-and-restarts), [§4.7](04-walkthrough.md#47-mission-control-loses-the-pad), [§5.8](#58-telemetry), [§5.9](#59-recording), [§5.14](#514-events), [§5.15](#515-logs), [§9.2](09-clients.md#92-reading-telemetry), [§9.2a](09-clients.md#92a-the-can-log-view-and-the-log-view), [§9.4](09-clients.md#94-logger-orion-logger)
- **Tracker issues:** [#175](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/175) Source sender; [#176](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/176) Server acks and backfill routing; [#65](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/65) Telemetry Service; [#71](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/71) Logging Service & Format
- **Code (universe):** [`areas/apps/orion/internal/delivery/doc.go`](/areas/apps/orion/internal/delivery/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/server/doc.go`](/areas/apps/orion/internal/server/doc.go) (doc.go placeholder)
<!-- refs:end -->

## 5.17 Restarts

Any one process can restart, or any one link can drop, without the data becoming inconsistent [ADR-009, ADR-018, ADR-048]. Three things make this work: every process is started from the same `orion` binary; every connection checks versions first (`Hello`, §5.2); and every stream either resumes (§5.16) or reports a gap. This section says what each restart does. §5.16 covers dropped links.

**Rules:**

1. **A restarted source** MUST pick a new `instance_id`, so the server can tell a restart from a reconnect, and MUST send its catalog again in `Register` (§5.6).
2. **On a registration with a new `instance_id`,** the server MUST send subscribers and Loggers a `Gap { reason: RESYNC }` with no count for that component: data read before the restart and not yet acknowledged is gone, and the amount is unknown (§5.5.4, §5.6 rule 4).
2a. **On the same registration,** the server MUST end every non-final command dispatched to the old instance with reason `SOURCE_RESTARTED` (`UNCONFIRMED` if it was written, otherwise `UNKNOWN`), and post an event for each (§5.10 rule 3c) [ADR-018].
3. **A restarted server** MUST pick a new `boot_id`. It MUST restore the command journal, the event journal, the stored logs and the latest values (as `STALE`, with `age_approximate = true`) from disk, MUST rebuild the zero offsets in force and the board-error history from the journal's `ZERO_OFFSET` and `ERROR` events [ADR-036, ADR-037], and continue the operations session: `event_seq` and log `seq` carry on from the last stored item (§2.5). Every command that wasn't final ends with reason `SERVER_RESTARTED` (`UNCONFIRMED` if it was `DISPATCHED`, otherwise `UNKNOWN`, §5.10 rule 3d). Every arm ends, with an `ARM` event (`SERVER_RESTARTED`, §5.10 rule 6d). It MUST NOT re-send anything toward the hardware.
4. **A client or Logger that reconnects** resumes from its own last position (§5.16). If `boot_id` changed, it MUST drop stored statuses and take new snapshots (§9.1).
5. **Commands, in every case,** are never re-sent or backfilled, and a repeated `request_id` never runs twice, even across a server restart (§5.10).
6. **Without a server,** a source keeps reading its hardware and, if it's acked (DAQ, CAN), holds its 30 s window. It doesn't record: recording is the Loggers' job [ADR-019]. The one exception is each CAN source's raw `.canlog` [ADR-038]. Commands it holds but hasn't written end `FAILED` (`SERVER_LINK_LOST`, §5.10 rule 5b).
7. **Shutdown.** On SIGTERM, every Orion process MUST shut down within 5 s (§5.18). SIGINT and the Windows stop signal MUST be treated as SIGTERM, as Omnibus treats SIGINT and SIGTERM alike. A source MUST first end its queued, unwritten commands `FAILED` (`SHUTTING_DOWN`) and send those results, let a write already in progress finish, then flush and exit 0. Whatever isn't flushed when the 5 s bound runs out (unsent batches, results, log records, `.canlog` lines) MUST be logged with its count, per kind, before the process exits; failures stay explicit. On the EGSE PC, sources are ordered after the server, so they stop first [ADR-028].
8. **Exit codes.** Every Orion process MUST exit with 0 after a clean shutdown, 78 (`EX_CONFIG`) for a config error (a file that fails its checks, or a refusal from §5.2 rule 2b), and 1 for any other failure, a Go panic included. Supervisors (systemd, the Launch App backend) MUST restart a process after every exit except 78, so a crash always comes back and a config error never loops [ADR-028].

| What restarts or drops | What happens | What's lost |
| --- | --- | --- |
| **A source process** | New `instance_id`, so the server knows it's a restart, not a reconnect. Its catalog is sent again in `Register`. | Data read before the restart and not yet acknowledged: a `RESYNC` gap with no count for the component (amount unknown). CAN frames are still in the source's `.canlog`. Its unfinished commands end with reason `SOURCE_RESTARTED`. |
| **A source's link to the server** (server down, pad link drop) | An acked source (DAQ, CAN) keeps reading and keeps every unacknowledged batch for the 30 s window. RLCS, the fake source and the Omnibus adapter send live data only, and count what they read while disconnected. On reconnect, `Hello`, then `Register` with the same `instance_id`; the server answers `resume_after` (CAN: also `raw_resume_after`), and the source re-sends what's after it (CAN: batches, raw frames and command write results). | Acked sources: nothing for outages up to 30 s; older data is reported as an `OUTAGE` gap. Sources that aren't acked: what they read during the outage, reported in `lost` on their first batch after re-registering (an `OUTAGE` gap with a count). |
| **The server** | New `boot_id`. Sources re-register and re-send their windows; the command journal, event journal, latest values and stored logs survive on disk, and the zero offsets and board-error history are rebuilt from the journal. The operations session continues: `event_seq` and log `seq` carry on from the last stored item. | Unfinished commands end `UNKNOWN` or `UNCONFIRMED` (`SERVER_RESTARTED`); every arm ends. Nothing is re-sent toward the hardware. |
| **A client or Logger** | It re-subscribes with its own last position. The server re-sends from its 30 s window, then continues live. | Beyond 30 s: telemetry restarts from a snapshot, recordings get a `RESYNC` gap, the raw CAN view restarts from now and marks the hole. |
| **Commands, in every case** | Never re-sent and never backfilled. A repeated `request_id` never runs twice, even across a server restart. | — |

<!-- refs:start -->
**References**

- **Decisions:** [ADR-009](10-decisions.md#adr-009-one-versioned-contract-hello-first), [ADR-013](10-decisions.md#adr-013-loss-counting-and-gaps), [ADR-018](10-decisions.md#adr-018-delivery-and-identity), [ADR-019](10-decisions.md#adr-019-recording-and-replay), [ADR-020](10-decisions.md#adr-020-commands), [ADR-037](10-decisions.md#adr-037-the-server-event-journal-and-shared-zero-offsets), [ADR-038](10-decisions.md#adr-038-transmitted-frames-are-logged), [ADR-039](10-decisions.md#adr-039-recent-history-and-persisted-latest-values), [ADR-040](10-decisions.md#adr-040-diagnostic-logs-shipped-to-the-server), [ADR-048](10-decisions.md#adr-048-backfill-one-definition-for-both-legs)
- **Requirements:** [ORN-SAFE-03](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-SW-03](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-SW-10](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer), [ORN-DAQ-05](appendix-c-requirements.md#daq-operator)
- **Related sections:** [§2.5](02-terms.md#25-delivery-and-identity), [§3.10](03-design-doc.md#310-delivery-reconnects-and-restarts), [§4.8](04-walkthrough.md#48-the-server-restarts), [§5.5.4](#554-gap), [§5.6](#56-components-api), [§5.16](#516-backfill), [§6.16](06-configuration.md#616-deployment-and-supervision), [§9.5](09-clients.md#95-launch-app-backend)
- **Tracker issues:** [#175](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/175) Source sender; [#176](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/176) Server acks and backfill routing; [#65](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/65) Telemetry Service; [#66](https://github.com/waterloo-rocketry/2026-2027-software-issues/issues/66) Command Service
- **Code (universe):** [`areas/apps/orion/internal/delivery/doc.go`](/areas/apps/orion/internal/delivery/doc.go) (doc.go placeholder), [`areas/apps/orion/internal/server/doc.go`](/areas/apps/orion/internal/server/doc.go) (doc.go placeholder)
<!-- refs:end -->

## 5.18 Fixed values

Every fixed value the wire contract and the processes behind it rely on, in one place. These are constants in the code, not config keys; values marked *proposed* stand until they're measured or agreed. Defaults that a config file can change (for example `heartbeat_stale_ms`, `backfill_window_s`, `max_arm_ms`, `confirm_timeout_ms`, `confirm_settle_ms`) are listed in [§6.2](06-configuration.md#62-rules-for-every-file).

| Value | Fixed at | Used by |
| --- | --- | --- |
| HTTP/2 keepalive ping | after 1 s with no frame received (*proposed*) | [§5.1a](#51a-transport) rule 9 |
| HTTP/2 keepalive timeout | 3 s for the ping's answer, then the connection closes (*proposed*) | [§5.1a](#51a-transport) rule 9; [§5.6](#56-components-api) rule 4c |
| Maximum RPC message | 16 MiB, both directions (*proposed*) | [§5.1a](#51a-transport) rule 8 |
| DSCP class | `CS1`, every Orion process (server and sources), no config key | [§5.1a](#51a-transport) rule 4; [§7.6](07-source-runtime.md#76-delivery) |
| ID length | at most 63 characters | [§5.1](#51-conventions) rule 7 |
| Server-reconnect backoff | 0.5, 1, 2, 4, then every 5 s | [§5.2](#52-connecting) rule 2b; [§5.6](#56-components-api) (Reconnect); [§7.9](07-source-runtime.md#79-backoff-and-link-state) |
| Ack cadence | about every 100 ms, or every 16 messages | [§5.6](#56-components-api) rule 2 |
| `DEGRADED` lag | above 250 ms for 2 reports; clears after 2 reports below 150 ms | [§5.7.2](#572-component-state) |
| Component no data | `STALE` after 5000 ms with no data while `UP`; an LTT component after 3000 ms with no frame ("no signal") | [§5.7.2](#572-component-state) |
| Status heartbeat | every 1 s on `WatchComponentStatus` | [§5.7.4](#574-rpcs) rule 2 |
| App "not live" | connection down, or 3 s with no status heartbeat | [§5.7.4](#574-rpcs) rule 2 |
| Logger silent | `writing = false` after 5 s with no `ReportLoggerStatus` | [§5.7.3](#573-status-messages) rule 3; [§5.9](#59-recording) rule 3 |
| Server resume buffers | 30 s of revisions and of raw CAN frames | [§5.8](#58-telemetry) rules 1, 1b; [§5.16](#516-backfill) |
| Command `ttl_ms` cap | 5000 ms: the ORN-SAFE-02 delivery window (*proposed* by the requirements draft, used as given) | [§5.10](#510-commands-arming-and-raw-can) rule 4a |
| Default `ttl_ms` | 5000 ms (the operations file's `default_ttl_ms` default; raw sends) | [§5.7.1](#571-catalog) rule 5; [§5.10](#510-commands-arming-and-raw-can) rule 4a |
| No-write-result grace | 2 s after the deadline, then `UNKNOWN` (`NO_WRITE_RESULT`) | [§5.10](#510-commands-arming-and-raw-can) rule 4c |
| `confirm_timeout_ms` default | 2000 ms (*proposed*; a config default, listed again in §6.2) | [§5.10](#510-commands-arming-and-raw-can) rule 4d |
| `confirm_settle_ms` default | 200 ms (a config default, listed again in §6.2) | [§5.10](#510-commands-arming-and-raw-can) rule 4d |
| CAN writer queue | 16 commands | [§5.10](#510-commands-arming-and-raw-can) rule 5a; [§5.12.2](#5122-queues) |
| CAN write rate limit | 50 writes/s, burst 10, 2 tokens kept for safe-state commands | [§5.10](#510-commands-arming-and-raw-can) rule 9 |
| Arm heartbeat | about every 1 s; the arm ends after 2 s without one | [§5.10](#510-commands-arming-and-raw-can) rules 6, 6b |
| `GetHistory` maximum | 10 000 points per channel when `max_points` is absent, and the most it may ask for (*proposed*) | [§5.8](#58-telemetry) rule 6a |
| `QueryLogs` maximum | 10 000 records when `limit` is absent, and the most it may ask for (*proposed*) | [§5.15](#515-logs) rule 3b |
| Log re-send window | the last 30 s of records, after every reconnect | [§5.15](#515-logs) rule 2 |
| Shutdown bound | 5 s from SIGTERM (or SIGINT, or the Windows stop signal) | [§5.17](#517-restarts) rule 7 |
| Exit codes | 0 clean shutdown; 1 runtime failure (a panic included); 78 config error. Every exit except 78 is restarted | [§5.2](#52-connecting) rule 2b; [§5.17](#517-restarts) rule 8 |
| Hardware-reconnect backoff | 1, 2, 4, 8, then every 10 s; back to the first step only after the link has stayed up for 10 s | [§7.9](07-source-runtime.md#79-backoff-and-link-state) |
| LJM stream receive timeout | max(1000 ms, 10 batch periods), written to `LJM_STREAM_RECEIVE_TIMEOUT_MS` before the stream starts | [§8.2](08-sources.md#82-daq-source-orion-daq) |
| CAN and RLCS serial read timeout | 100 ms per read (*proposed*), so a hung port never blocks the read loop | [§8.1](08-sources.md#81-can-source-orion-can) rule 1b; [§8.3](08-sources.md#83-rlcs-source-orion-rlcs) rule 7 |
| Replay silence skip | a silence longer than 5 s in a recording is skipped, not waited out (*proposed*) | [§8.5](08-sources.md#85-replay-orion-replay) rule 3 |
| CAN line-length cap | 256 bytes per USB debug line (*proposed*); a longer line is rejected and kept in the `.canlog` as a framing error | [§8.1.2](08-sources.md#812-reading) |
| Omnibus adapter `DOWN` | 5 s with no message on any mirrored channel (`OMNIBUS_UNREACHABLE`) | [§8.6.2](08-sources.md#862-rules) |

<!-- refs:start -->
**References**

- **Decisions:** [ADR-020](10-decisions.md#adr-020-commands), [ADR-023](10-decisions.md#adr-023-transport-and-the-benchmark-gate), [ADR-028](10-decisions.md#adr-028-lifecycle-and-diagnostic-logs), [ADR-041](10-decisions.md#adr-041-pad-link-priority), [ADR-046](10-decisions.md#adr-046-numbers-proposed-by-the-requirements-draft-are-adopted)
- **Requirements:** [ORN-SAFE-02](appendix-c-requirements.md#vehicle-and-pad-safety-the-vehicle-as-stakeholder), [ORN-SW-03](appendix-c-requirements.md#software-maintainers-and-on-site-software-engineer)
- **Related sections:** [§6.2](06-configuration.md#62-rules-for-every-file), [§7.9](07-source-runtime.md#79-backoff-and-link-state), [§8.1.2](08-sources.md#812-reading), [§8.2](08-sources.md#82-daq-source-orion-daq), [§8.6.2](08-sources.md#862-rules)
<!-- refs:end -->
