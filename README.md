# go-zabbix

A standard-library-only Go SDK for the [Zabbix 7.4](https://www.zabbix.com/documentation/7.4/en/manual/api)
and [8.0](https://www.zabbix.com/documentation/8.0/en/manual/api) JSON-RPC APIs.
The module is `github.com/gatework/go-zabbix`, the package is `zabbix` and the
minimum Go version is **1.26**.

Upgrading to **v0.7.0** from v0.6.0 requires changes to client construction.
The [migration guide](MIGRATION.md) also covers API cookies, prototype filters
and interface replacement.
See [API coverage and version differences](docs/api-contracts.md),
[compiled examples](example_versions_test.go) and [Codex with the official Zabbix MCP server](docs/mcp.md).

## Install and select an API version

From your application's Go module, install the SDK with

```sh
go get github.com/gatework/go-zabbix@v0.7.0
```

Run `go test ./...` in the SDK checkout to check the examples.
For local development, add both modules to a Go workspace.

Choose the API line once per client. `New` never contacts the server.

```go
client, err := zabbix.New(apiURL, zabbix.Version74, zabbix.WithAPIToken(token))
```

For a mixed fleet, `Dial` sends one anonymous `apiinfo.version` request. It
rejects unknown lines. `Supports` checks the API contract independently of
the permissions and storage configured for this particular user and server.

```go
client, err := zabbix.Dial(ctx, apiURL, zabbix.WithAPIToken(token))
if err != nil { return err }
defer client.CloseIdleConnections()
if client.Version().Supports("apmtrace.get") {
    traces, err := client.APMTrace().Get(ctx, zabbix.APMTraceGetParams{
        TimeFrom: new(time.Now().Add(-5*time.Minute).Unix()),
        TimeTill: new(time.Now().Unix()),
        Output: []string{"traceid", "duration", "span_count"}, Limit: 10,
    })
    if err != nil { return err }
    fmt.Println(len(traces))
}
```

## Read hosts with an API token

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"
    "time"

    "github.com/gatework/go-zabbix"
)

func main() {
    client, err := zabbix.New(os.Getenv("ZABBIX_URL"), zabbix.Version80,
        zabbix.WithAPIToken(os.Getenv("ZABBIX_API_TOKEN")))
    if err != nil {
        log.Fatal(err)
    }
    defer client.CloseIdleConnections()

    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
    defer cancel()
    hosts, err := client.Host().Get(ctx, zabbix.HostGetParams{
        Output: []string{"hostid", "name"},
        Limit: 10,
        SelectInterfaces: "count",
    })
    if err != nil {
        log.Fatal(err)
    }
    for _, host := range hosts {
        if host.Interfaces.Count != nil {
            fmt.Println(host.HostID, host.Name, *host.Interfaces.Count)
        }
    }
}
```

Use `Host().Count(ctx, HostCountParams{...})` for a count, or
`Host().GetMap(ctx, HostGetParams{...})` for an ID-keyed map. `Get` always returns
a slice. A count-capable association such as `Interfaces` uses `Relation[T]`:
`Items` contains records and `Count` contains a selected count, including zero.

To scope item prototypes to a host group, resolve visible hosts first. The
[compiled example](example_versions_test.go) returns an empty list for empty
input or no matches. Use the resulting host IDs with `ItemPrototype().Get`,
`GetMap` or `Count`. See the [group filter migration](MIGRATION.md#item-prototypes-by-host-group).

### Read the server heartbeat on 8.0

An authorized settings lookup supplies the server UUID. The subsequent
heartbeat request runs without a bearer token or API cookies.

```go
settings, err := client.Settings().GetFields(ctx, []string{"serverid"})
if err != nil { return err }
info, err := client.ServerInfo().Get(ctx, zabbix.ServerInfoGetParams{ServerID: settings.ServerID})
if err != nil { return err }
fmt.Println(info.LastAccess)
```

## Device traffic and alert images

Device/item selection and rate processing are reusable SDK capabilities:

```go
series, err := client.Metrics().Traffic(ctx, zabbix.TrafficQuery{
    HostID: "10084", ItemID: "42001",
    From: from.Unix(), Till: till.Unix(), UseTrends: false,
})
```

Results preserve missing samples, observed peaks, staleness and truncation.
Bind a physical port using its host and inbound/outbound item IDs; Zabbix
`hostinterfaceid` describes an agent/SNMP connection endpoint.

For a circuit view, pass only authorized host/item bindings to `TrafficBatch`.
Check the batch error first and each result's error before plotting.

```go
queries := []zabbix.TrafficQuery{
    {HostID: "10084", ItemID: "42001", From: from.Unix(), Till: till.Unix()},
    {HostID: "10084", ItemID: "42002", From: from.Unix(), Till: till.Unix()},
    {HostID: "10085", ItemID: "42003", From: from.Unix(), Till: till.Unix()},
    {HostID: "10085", ItemID: "42004", From: from.Unix(), Till: till.Unix()},
}
results, err := client.Metrics().TrafficBatch(ctx, queries)
if err != nil {
    return err
}
for i, result := range results {
    if result.Err != nil {
        reportError(result.Err)
        continue
    }
    fmt.Println(queries[i].ItemID, result.Series.SampleCount)
}
```

These four series use at most six RPCs. A missing item affects its own
result. Shared lookup errors, cancellation or a credential change discard
the batch. The [monitoring guide](docs/monitoring.md) describes the limits.

Native chart PNGs use a separate frontend session.

```go
webClient, err := zabbix.NewWebClient("https://monitor.example/zabbix/", zabbix.Version80,
    zabbix.WebOptions{Timezone: time.UTC})
if err != nil { return err }
defer webClient.CloseIdleConnections()
if err := webClient.Login(ctx, username, password); err != nil { return err }
defer func() {
    cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    if err := webClient.Logout(cleanup); err != nil { reportError(err) }
}()
pngBytes, err := webClient.Chart(ctx, zabbix.ChartRequest{
    ItemIDs: []string{"42001", "42002"}, From: from, To: till,
})
```

`from` and `till` are fixed `time.Time` values; `reportError` is the application's
error handler. The timezone must match the frontend user. API tokens cannot
replace the signed frontend cookie. SSO/MFA sessions may be supplied in a real
CookieJar through `WebOptions.HTTPClient`. `GraphID` selects an existing
configured graph instead of item IDs.

See [monitoring and alert assembly](docs/monitoring.md), the
[versioned frontend contract](docs/web-7.4-contracts.md), and
[compile-checked examples](example_monitoring_test.go). Alert routing, circuit
permissions and sending attachments belong to the consuming application.

## Sessions and connection ownership

For username/password authentication, construct a client without a token and
call `client.Login(ctx, username, password)`. Call `client.Logout` with a fresh,
bounded context to revoke the session when finished. `LoginWithUserData` returns
session details. API tokens use `WithAPIToken` or `SetAPIToken`; session IDs use
`WithSessionToken` or `SetSessionToken`. Logout does not revoke an API token.

Namespace accessors return small values such as `HostAPI` and `Metrics` that
share the client. A client is safe to share across goroutines. A request
snapshots its credentials. Successful logout clears the revoked session even
if a later login is pending or has failed. A newer installed identity survives.
Local token setters and `ClearCredentials` do not revoke server sessions.
Log out a live session before replacing it when revocation is required.

API clients ignore the cookie jar on a borrowed HTTP client. If a reverse proxy
needs cookies, pass a dedicated jar with `WithAPICookieJar(jar)`. Anonymous
typed requests (`apiinfo.version`, `user.login`, `user.checkauthentication` and
`serverinfo.get`) neither read nor update that jar. Raw `Call` uses ordinary
API authentication. A custom transport controls headers it adds itself.
The frontend `WebClient` keeps its separate cookie session.

Defaults are a 30-second request timeout, TLS 1.2 minimum, a 64 MiB response cap,
and a finite idle connection timeout. `WithHTTPClient` copies a supplied client
and borrows its transport. TLS options clone compatible transports; incompatible
custom transports cause a constructor error. `CloseIdleConnections` closes only
SDK-owned pools. Option order is independent across different settings; the last
option for the same setting wins.

| Option | Purpose |
| --- | --- |
| `WithTimeout(d)` | Override the request timeout; zero disables it |
| `WithHTTPClient(client)` | Borrow caller-managed transport and connection pool |
| `WithAPICookieJar(jar)` | Opt in to proxy cookies on ordinary API calls |
| `WithAPIToken(token)` / `WithSessionToken(token)` | Select credential kind |
| `WithTLSConfig(config)` | Clone a custom TLS configuration |
| `WithInsecureSkipVerify(true)` | Explicitly disable certificate verification |
| `WithUserAgent(value)` | Set the request User-Agent |
| `WithLogger(logger)` | Log method and request ID at debug level |
| `WithMaxResponseBytes(n)` | Set a positive response-size limit |

## Write only the intended changes

Read models and write parameters are separate. Optional scalar pointers preserve
zero values. Nil collections omit a field; allocated empty collections clear an
association where the operation allows it:

```go
description := ""
receipt, err := client.Host().Update(ctx, zabbix.HostUpdateParams{
    HostID: "10084",
    Description: &description,
    Tags: []zabbix.TagInput{},
})
if err != nil {
    return err
}
id, ok := receipt.SingleID()
if !ok {
    return errors.New("expected one updated host")
}
fmt.Println(id)
```

Nested inputs and ID references have their own types. The server still enforces
permissions and state-dependent restrictions; client validation checks required
identity fields and operation shape.

Ordinary items support HTTP agent configuration and preprocessing. Ordered
`QueryFields` and `Headers` preserve repeated names; `SelectPreprocessing` reads
the configured steps. See the [migration guide](MIGRATION.md#role-service-access-and-http-items)
for partial updates, clearing lists and role service-access tags.

`IDReceipt.IDs()` and `FieldReceipt.Fields()` return owned copies. Typed writes
check receipt correspondence including ID multiplicity. `Configuration().Import`
and `Autoregistration().Update` return only an error.

Omitting an interface during replacement can remove it. Use
`HostInterface().ReplaceVerified(ctx, params, expectedIDs)` to check the full
editable set, perform one write and verify the result. Zabbix 7.4 acknowledges
interface IDs via `hostinterface.replacehostinterfaces`. Zabbix 8.0 acknowledges
the host via `host.update`. `ObservedIDs()` returns verified IDs in lexical order.
The SDK compares readable SNMP settings. `UnverifiedFields()` lists submitted
community and passphrase field names without their values. A successful readback
cannot establish that these credentials work on the device.
[Reconcile before retrying](MIGRATION.md#interface-replacement-on-80) if readback fails.

## Errors and raw calls

`RequestError` records the method and an `ErrorKind*` category while preserving
its cause. `HTTPStatusError` carries the HTTP status; `APIError` carries the
Zabbix code, message and data. Default request errors omit response bodies,
endpoint URLs and upstream error details. Inspect `APIError.Message` and `Data`
only where exposing upstream details is appropriate.

`AuthenticationError`, `MetricError` and `WebError` are comparable error values:
use `errors.Is` for a specific reason or `errors.AsType` for the category.
`ValidationError` describes local configuration and field constraints.

```go
if apiErr, ok := errors.AsType[*zabbix.APIError](err); ok {
    // Handle apiErr.Code according to the operation.
}
if errors.Is(err, zabbix.MetricErrorUnavailable) {
    // The selected host or item is missing or no longer matches its binding.
}
if metricErr, ok := errors.AsType[zabbix.MetricError](err); ok {
    // Handle the metric category without parsing its message.
    _ = metricErr
}

var result []map[string]any
err = client.Call(ctx, "maintenance.get", map[string]any{"output": "extend"}, &result)
```

`Call` retains the common timeout, response limit, envelope checks and atomic
output decoding. It does not apply typed namespace validation.

## Codex and the official MCP server

The Go client talks directly to `api_jsonrpc.php`. Codex connects separately to
the official Zabbix 8.0 MCP server at `/mcp`. Start a disposable read-only lab
with `make mcp-up`, verify all seven read tools and hidden-group isolation with
`make mcp-codex`, then remove it with `make mcp-down`. The [operator guide](docs/mcp.md)
covers the token boundary, deployment template and human approval checks.
The change profile is disabled.

## Verification

```sh
make check
make integration       # 7.4.16 and 8.0.1 with PostgreSQL
make integration-apm   # 8.0.1 with OpenTelemetry, Zabbix Proxy and ClickHouse
make integration-mcp   # 8.0.1 with disposable read and change identities
```

The integration targets require Docker Compose and run mutations only on
new disposable databases. They assign random loopback ports, report the
server version and image digests and remove each project and its volumes.
See [verification and prerequisites](docs/api-contracts.md#verification).

## License

See [LICENSE](LICENSE).
