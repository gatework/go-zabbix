# go-zabbix

A standard-library-only Go SDK for the [Zabbix 7.4](https://www.zabbix.com/documentation/7.4/en/manual/api)
and [8.0](https://www.zabbix.com/documentation/8.0/en/manual/api) JSON-RPC APIs.
The module is `github.com/gatework/go-zabbix`, the package is `zabbix` and the
minimum Go version is **1.27**.

**v0.14.0** adds local [monitoring coverage and incident reports](docs/assessment.md).
See the [migration guide](MIGRATION.md) for changes to problem time windows,
cause updates and unsigned trend maxima.
See [API coverage and version differences](docs/api-contracts.md),
[the module review](docs/domain-review.md), [compiled examples](example_versions_test.go)
and [Codex with the official Zabbix MCP server](docs/mcp.md).

## Install

Run this command in your application's Go module.

```sh
go get github.com/gatework/go-zabbix@v0.14.0
```

Custom traffic sources must provide host monitoring and maintenance flags.
Supply the verified key for queries that set `ExpectedInterface`.

## Read hosts with an API token

Set `ZABBIX_URL` to the JSON-RPC endpoint, such as
`https://monitor.example/zabbix/api_jsonrpc.php`, and `ZABBIX_API_TOKEN`
to a token with host read access. This program lists up to ten monitored
hosts and the number of configured interfaces on each. Choose `Version74`
or `Version80` for your server. `New` performs no network I/O.

```go
package main

import (
    "context"
    "errors"
    "fmt"
    "log"
    "os"
    "time"

    "github.com/gatework/go-zabbix"
)

func main() {
    if err := listHosts(); err != nil {
        log.Fatal(err)
    }
}

func listHosts() error {
    client, err := zabbix.New(os.Getenv("ZABBIX_URL"), zabbix.Version80,
        zabbix.WithAPIToken(os.Getenv("ZABBIX_API_TOKEN")))
    if err != nil {
        return err
    }
    defer client.CloseIdleConnections()

    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
    defer cancel()
    hosts, err := client.Host().Get(ctx, zabbix.HostGetParams{
        Output:           zabbix.Fields("hostid", "name"),
        Filter:           zabbix.Filter{"status": zabbix.Scalar(0)},
        SelectInterfaces: zabbix.Count(),
        Limit:            10,
    })
    if errors.Is(err, context.DeadlineExceeded) {
        return fmt.Errorf("list hosts timed out: %w", err)
    }
    if err != nil {
        return err
    }
    for _, host := range hosts {
        if host.Interfaces.Count != nil {
            fmt.Println(host.HostID, host.Name, *host.Interfaces.Count)
        }
    }
    return nil
}
```

### Choose records, keys or counts

`Host().Get` returns `[]zabbix.Host`. `Host().GetMap` returns
`map[zabbix.HostID]zabbix.Host`. `Host().Count` accepts `HostCountParams`
and returns a total. Use `Event().GroupByObject` for grouped events or
`Event().CountByObject` for counts per object.

| Intent | Parameter |
| --- | --- |
| Limit the lookup to known hosts | `HostIDs: []zabbix.HostID{"10084", "10085"}` |
| Select properties | `Output: zabbix.Fields("hostid", "name")` |
| Request an explicit empty projection | `Output: zabbix.Fields()` |
| Read all available properties | `Output: zabbix.Extend()` |
| Match any exact value | `Filter: zabbix.Filter{"host": zabbix.Values("edge-a", "edge-b")}` |
| Search text | `Search: zabbix.Search{"name": zabbix.Text("edge")}` |
| Select related records | `SelectInterfaces: zabbix.Fields("interfaceid", "ip")` |
| Count related records | `SelectInterfaces: zabbix.Count()` |

An omitted selector leaves selection to the server. `Count()` fits only
count-capable associations. Their `Relation[T]` values distinguish an omitted
relation from an empty `Items` list or a `Count` of zero. Search accepts
`Texts(...)` for multiple patterns.

### Select an API line at runtime

For a mixed fleet, `Dial` sends one anonymous `apiinfo.version` request and
rejects unknown lines. `Supports` checks the API contract. Access permissions
and backend availability still depend on the server.

```go
func recentTraces(ctx context.Context, apiURL, token string) error {
    client, err := zabbix.Dial(ctx, apiURL, zabbix.WithAPIToken(token))
    if err != nil {
        return err
    }
    defer client.CloseIdleConnections()
    if !client.Version().Supports("apmtrace.get") {
        return nil
    }
    end := time.Now()
    traces, err := client.APMTrace().Get(ctx, zabbix.APMTraceGetParams{
        TimeFrom: new(end.Add(-5 * time.Minute).Unix()),
        TimeTill: new(end.Unix()),
        Output:   zabbix.Fields("traceid", "duration", "span_count"),
        Limit:    10,
    })
    if err != nil {
        return err
    }
    fmt.Println(len(traces))
    return nil
}
```

On 8.0, `client.Settings().GetFields(ctx, zabbix.Fields("serverid"))`
can supply the server UUID. Pass it to `client.ServerInfo().Get` in
`ServerInfoGetParams.ServerID`. That heartbeat request runs without a
bearer token or API cookies.

## Common read-only workflows

Each lookup makes at most two API requests and fails if the credentials change between them.

| Method | Inputs and results |
| --- | --- |
| `client.ItemPrototype().GetByHostGroups(ctx, groupIDs)` | Resolves `[]zabbix.HostGroupID` to visible hosts and returns `[]zabbix.ItemPrototype`. Empty input or no visible hosts returns an empty result without an unrestricted lookup. |
| `client.Metrics().ResolveRateBindings(ctx, bindings)` | Checks up to 64 `zabbix.RateBinding{HostID: "10084", ItemID: "42001"}` pairs and returns `[]zabbix.RateBindingResult` in input order. Check each result's `Err` before using `Host` and `Item`. `Sampleable` reports collection eligibility without reading samples. |
| `client.Event().TriggerItems(ctx, id)` | Resolves one `zabbix.EventID` to a `zabbix.TriggerItemsResult` containing `EventID`, `TriggerID` and `Items` (`[]zabbix.Item`). The application selects the relevant items. |

## Read numeric history

When you know the SNMP ifIndex, use `client.Metrics().InterfaceItems(ctx, hostID, ifIndex)`
to list exact inbound, outbound and operational status candidates. Select a
rate item explicitly and revalidate the binding before a traffic read.

```go
func readHistory(ctx context.Context, m zabbix.Metrics, item zabbix.MonitoredItem, from, till time.Time) error {
    result, err := m.History(ctx, zabbix.HistoryQuery{
        ItemID: item.ID, ValueType: item.ValueType,
        Window: zabbix.MetricWindow{From: from.Unix(), Till: till.Unix()},
    })
    if err != nil {
        return err
    }
    fmt.Println(len(result.Samples), result.Truncated)
    return nil
}
```

## Observe one monitored port

Pass the exact item IDs already authorized for one host. The SDK obtains host
and maintenance state, item metadata and latest values, related triggers,
unresolved problems and trigger events within the inclusive window.

```go
func observe(ctx context.Context, client *zabbix.Client, from, till time.Time) error {
    o, err := client.Metrics().Observe(ctx, zabbix.ObservationQuery{
        HostID: "10084", ItemIDs: []zabbix.ItemID{"42001", "42002", "42003"},
        From: from.Unix(), Till: till.Unix(),
    })
    if err != nil {
        return err
    }
    fmt.Println(o.Host.Status, o.Host.MaintenanceStatus, o.Partial, len(o.Problems), len(o.Events))
    // Check the binding saved when this port was selected.
    sample, err := o.InterfaceSample(zabbix.InterfaceBinding{
        HostID: "10084", ItemID: "42003",
        Key: zabbix.InterfaceItemKey{IfIndex: 7, Role: zabbix.InterfaceItemOperStatus},
    })
    if err != nil {
        return err
    }
    if sample.OperStatus.Valid() {
        fmt.Println(sample.At, sample.OperStatus)
    }
    coverage, err := o.AssessCoverage(time.Now(), 5*time.Minute)
    if err != nil {
        return err
    }
    for _, item := range coverage.Items {
        fmt.Println(item.ItemID, item.Status, item.State, item.SampleQuality, item.InternalCoverage)
    }
    report, err := o.Incidents()
    if err != nil {
        return err
    }
    for _, incident := range report.Incidents {
        fmt.Println(incident.TriggerID, incident.EventID, incident.State, incident.RecoveryID)
    }
    fmt.Println(report.Partial, report.Coverage, len(report.UnpairedOK))
    return nil
}
```

Use `client.HostInterface().MatchSNMP(ctx, hostID, address)` to check the
host's management IP and `client.Metrics().DiscoverySource(ctx, hostID, itemID)`
to verify a rule and its direct template. [Examples](docs/interface-evidence.md)
cover DNS, multiple endpoints and local discovery.

Latest values can predate the window. Inspect discovery ownership, coverage
and each sample timestamp before deciding whether a port recovered. A trigger
can reference more than one host. See the [monitoring guide](docs/monitoring.md).

## Device traffic and alert images

Bind a physical port using its host and inbound/outbound item IDs.
`hostinterfaceid` describes an agent or SNMP connection endpoint. Use
`client.Metrics().Traffic(ctx, query)` for a single rate series or pass
authorized bindings to `TrafficBatch` for a circuit view. Check the batch
error first and each result's error before plotting.

```go
func showTraffic(ctx context.Context, client *zabbix.Client, from, till time.Time) error {
    queries := []zabbix.TrafficQuery{
        {HostID: "10084", ItemID: "42001", From: from.Unix(), Till: till.Unix()},
        {HostID: "10084", ItemID: "42002", From: from.Unix(), Till: till.Unix()},
        {HostID: "10085", ItemID: "42003", From: from.Unix(), Till: till.Unix()},
        {HostID: "10085", ItemID: "42004", From: from.Unix(), Till: till.Unix()},
    }
    // These two items were bound to high-capacity counters on port 7.
    queries[0].ExpectedInterface = zabbix.InterfaceItemKey{
        IfIndex: 7, Role: zabbix.InterfaceItemInbound, HighCapacity: true,
    }
    queries[1].ExpectedInterface = zabbix.InterfaceItemKey{
        IfIndex: 7, Role: zabbix.InterfaceItemOutbound, HighCapacity: true,
    }
    results, err := client.Metrics().TrafficBatch(ctx, queries)
    if err != nil {
        return err
    }
    for i, result := range results {
        if result.Err != nil {
            fmt.Println(queries[i].ItemID, result.Err)
            continue
        }
        fmt.Println(queries[i].ItemID, result.Series.SampleCount, result.Series.Partial, result.Series.LatestInvalid)
    }
    return nil
}
```

These four history series use at most six RPCs. With `UseTrends`, complete
UTC hours come from trends and up to two boundary fragments from history.
`Truncated`, `Invalid` or `Missing` each imply `Partial`. `LatestInvalid` identifies
a malformed current rate independently. A missing item affects its own result. Shared lookup errors, cancellation or a credential change discard
the batch. The [monitoring guide](docs/monitoring.md) describes the limits.

Native chart PNGs use a separate frontend session. The timezone must
match the frontend user. A real cookie jar supplied through
`WebOptions.HTTPClient` can carry an existing SSO/MFA session. Use
`GraphID` for a configured graph or `ItemIDs` for a list of items.

```go
func chart(ctx context.Context, web *zabbix.WebClient, from, till time.Time) ([]byte, error) {
    return web.Chart(ctx, zabbix.ChartRequest{
        ItemIDs: []zabbix.ItemID{"42001", "42002"},
        From:    from,
        To:      till,
    })
}
```

Create `web` with `NewWebClient`, authenticate with `web.Login`, and use a
fresh bounded context for `web.Logout`. A chart request uses the signed cookie
for its own URL. Configured graphs require the same session on both chart
paths. Chart responses cannot replace or renew the installed session.
See [monitoring and alert assembly](docs/monitoring.md), the
[versioned frontend contract](docs/web-7.4-contracts.md), and
[compile-checked examples](example_monitoring_test.go). Alert routing, circuit
permissions and sending attachments belong to the consuming application.

## Sessions and connection ownership

For username/password authentication, construct a client without a token and
call `client.Login(ctx, username, password)`. Call `client.Logout` with a fresh,
bounded context to revoke the session when finished. `LoginWithUserData` returns
session details. API tokens use `WithAPIToken` or `SetAPIToken`. Session IDs use
`WithSessionToken` or `SetSessionToken`. Logout does not revoke an API token.

Namespace accessors return small values such as `HostAPI` and `Metrics` that
share the client. A client is safe to share across goroutines. A request
snapshots its credentials. Successful logout clears the revoked session even
if a later login is pending or has failed. A newer installed identity survives.
`LoginWithUserData` requires a positive decimal user ID. When a login fails
after receiving a new session, the client attempts a bounded logout of that
session. Cleanup skips a session ID held at login start or cleanup time.
Local token setters and `ClearCredentials` do not revoke server sessions.
Serialize changes to the same token if another goroutine could reinstall it
while logout is already in flight. Log out before replacing a live session
when revocation is required.

API clients ignore the cookie jar on a borrowed HTTP client. If a reverse proxy
needs cookies, pass a dedicated jar with `WithAPICookieJar(jar)`. Anonymous
typed requests (`apiinfo.version`, `user.login`, `user.checkauthentication` and
`serverinfo.get`) neither read nor update that jar. Raw `Call` uses ordinary
API authentication. A custom transport controls headers it adds itself.
The frontend `WebClient` keeps its separate cookie session.

Defaults are a 30-second request timeout, TLS 1.2 minimum, a 64 MiB response cap,
and a finite idle connection timeout. `WithHTTPClient` copies a supplied client
and borrows its transport. TLS options clone compatible transports. Incompatible
custom transports cause a constructor error. `CloseIdleConnections` closes only
SDK-owned pools. Option order is independent across different settings. The last
option for the same setting wins.

| Option | Purpose |
| --- | --- |
| `WithTimeout(d)` | Override the request timeout. Zero disables it |
| `WithHTTPClient(client)` | Borrow caller-managed transport and connection pool |
| `WithAPICookieJar(jar)` | Opt in to proxy cookies on ordinary API calls |
| `WithAPIToken(token)` / `WithSessionToken(token)` | Select credential kind |
| `WithTLSConfig(config)` | Clone a custom TLS configuration |
| `WithInsecureSkipVerify(true)` | Explicitly disable certificate verification |
| `WithUserAgent(value)` | Set the request User-Agent |
| `WithLogger(logger)` | Log one safe debug event per dispatched RPC |
| `WithMaxResponseBytes(n)` | Set a positive response-size limit |

## Write only the intended changes

Read models and mutation parameters are separate. A nil scalar pointer
omits a field. A pointer to its zero value sends that value. Nil collections
omit an association. An allocated empty collection clears it where the
operation allows replacement.

This example clears a host's description and tags, leaving its monitoring
assignment unchanged. The returned ID has the same `HostID` type as the
input. A receipt acknowledges the operation. Read back the object to verify
its stored state.

```go
func clearHost(ctx context.Context, client *zabbix.Client, id zabbix.HostID) error {
    receipt, err := client.Host().Update(ctx, zabbix.HostUpdateParams{
        HostID:      id,
        Description: new(""),
        Tags:        []zabbix.TagInput{},
    })
    if err != nil {
        return err
    }
    updated, ok := receipt.SingleID()
    if !ok {
        return fmt.Errorf("expected one updated host")
    }
    fmt.Println(updated)
    return nil
}
```

Use resource-specific string types such as `HostID`, `ItemID` and `EventID`
throughout your application to avoid mixing identifiers. Keep decimal IDs
as text, including when reading them from JSON.

- Set `HostUpdateParams.Monitoring` with `MonitorByServer()`,
  `MonitorByProxy(id)` or `MonitorByProxyGroup(id)`.
- Select a history destination with `ByItemID(id)` or `ByHostKey(host, key)`.
  Inspect each `HistoryPushResult.Error` even if the call itself succeeded.
- Set event effects such as `Acknowledged: new(true)` and
  `Message: new("Investigating")`. The SDK derives the action mask.
- Use `CorrelationNewEventHostGroup` with a `*HostGroupID` to match the
  new event's group. Choose `CorrelationCloseOldEvent` or
  `CorrelationCloseNewEvent` for each operation. See the
  [disabled correlation example](example_versions_test.go).
- Pick a maintenance schedule or a map element target by type. For example,
  `zabbix.MapElementInput{Target: zabbix.HostRef{HostID: id}, IconIDOff: "2"}`
  supplies both the element type and its references.

Ordinary items support HTTP agent configuration and preprocessing. Ordered
`QueryFields` and `Headers` preserve repeated names. `SelectPreprocessing` reads
the configured steps. See the [migration guide](MIGRATION.md#role-service-access-and-http-items)
for partial updates, clearing lists and role service-access tags.

`IDReceipt[I].IDs()` and `FieldReceipt.Fields()` return owned copies. Typed writes
check receipt correspondence including ID multiplicity. `Configuration().Import`
and `Autoregistration().Update` return only an error.

Omitting an interface during replacement can remove it. Use
`HostInterface().ReplaceVerified(ctx, params, expectedIDs)` to check the full
editable set, perform one write and verify the result. Before writing, the
combined settings must select a nonblank address on each interface and
exactly one default per represented interface type. Zabbix 7.4 acknowledges
interface IDs via `hostinterface.replacehostinterfaces`. Zabbix 8.0 acknowledges
the host via `host.update`. `ObservedIDs()` returns verified IDs in lexical order.
The SDK compares readable SNMP settings. `UnverifiedFields()` lists submitted
community and passphrase field names without their values. A successful readback
cannot establish that these credentials work on the device.
[Reconcile before retrying](MIGRATION.md#interface-replacement-on-80) if readback fails.

## Errors and raw calls

In v0.10.0, `RequestError` records the method, stage and error kind
while preserving its cause. `Stage` distinguishes a local failure before
HTTP dispatch (`preflight`), a failed HTTP call (`dispatch`) and a failure
while handling a reply or receipt (`response`).
`ValidationError` indicates invalid local input. `ErrorKindProtocol` covers
ambiguous results such as duplicate identity keys or inconsistent receipts.
`HTTPStatusError` carries the HTTP status. `APIError` carries the Zabbix
code, message and data. Default request errors omit response bodies,
endpoint URLs and upstream details. Treat raw API messages and result
payloads as potentially sensitive.

Use `errors.Is(err, zabbix.MetricErrorUnavailable)` for a particular cause or
`errors.AsType[*zabbix.APIError](err)` to inspect a Zabbix error. For example,
a missing or mismatched traffic binding can make a metric unavailable.

`Client.Call` accepts extensions and unmodeled parameters. It retains the
common timeout, response limit, envelope checks and atomic output decoding.
The caller owns parameter validation, the response shape and the outcome
of a raw write. Arbitrary extension names appear as `raw` in default logs
and error text. An injected logger gets one debug event per HTTP dispatch.
Its duration and status describe the JSON-RPC exchange. A typed receipt may
still fail subsequent validation.

For typed mutations, check for an uncertain outcome before deciding on any
further action. Reconcile the affected object through a read. Even a valid
acknowledgement requires separate runtime evidence to establish recovery.

```go
func updateGroup(ctx context.Context, client *zabbix.Client, group zabbix.HostGroupID) error {
    _, err := client.HostGroup().Update(ctx, zabbix.HostGroupUpdateParams{
        GroupID: group, Name: new("edge"),
    })
    if errors.Is(err, zabbix.ErrWriteUnconfirmed) {
        return fmt.Errorf("verify group state before any further change: %w", err)
    }
    return err
}
```

```go
func readMaintenance(ctx context.Context, client *zabbix.Client) ([]zabbix.Maintenance, error) {
    var rows []zabbix.Maintenance
    err := client.Call(ctx, "maintenance.get", map[string]any{"output": "extend"}, &rows)
    return rows, err
}
```

## Codex and the official MCP server

The Go client talks directly to `api_jsonrpc.php`. Codex connects separately to
the official Zabbix 8.0 MCP server at `/mcp`. Start a disposable read-only lab
with `make mcp-up`, verify all seven read tools and hidden-group isolation with
`make mcp-codex`, then remove it with `make mcp-down`. The [operator guide](docs/mcp.md)
covers the token boundary, deployment template and human approval checks.
The change profile is disabled.

## Verification

Use a patched Go 1.27.x toolchain for verification and release builds.
To select a specific compiler without changing the machine default, run
`make GOTOOLCHAIN=go1.27.5 check`.

```sh
make check
make integration       # 7.4.16 and 8.0.1 with PostgreSQL
make integration-apm   # 8.0.1 with OpenTelemetry, Zabbix Proxy and ClickHouse
make integration-mcp   # 8.0.1 with disposable read and change identities
```

`make check` includes `make check-examples`. It compiles the Go blocks from
this README and the current migration section as an offline consumer of the
checkout. It does not run the examples or require credentials.

The integration targets require Docker Compose and run mutations only on
new disposable databases. They assign random loopback ports, report the
server version and image digests and remove each project and its volumes.
See [verification and prerequisites](docs/api-contracts.md#verification).

## License

See [LICENSE](LICENSE).
