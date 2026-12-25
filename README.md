# go-zabbix

A standard-library-only Go client for the [Zabbix 7.4 JSON-RPC API](https://www.zabbix.com/documentation/7.4/en/manual/api).
Requires **Go 1.26 or later**. The module is `github.com/gatework/go-zabbix` and
the imported package is `zabbix`.

Version `v0.6.0` includes **breaking changes** for callers of `v0.5.0`. See the
[migration table](MIGRATION.md), [runnable migration examples](example_migration_test.go)
and [SDK review](docs/sdk-review.md) before updating.
The [namespace matrix](docs/api-7.4-contracts.md)
records the supported parameters, selectors and result shapes; the
[mutation matrix](docs/api-7.4-mutations.md) records write contracts. Coverage concerns
the typed methods exposed by this library; it does not imply every Zabbix method
or field is wrapped. `Client.Call` handles additional protocol operations.

## Install

```sh
go get github.com/gatework/go-zabbix@v0.6.0
```

Keep the version pinned in the consuming application's `go.mod`. When
upgrading, migrate namespace types and write receipts together.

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
    client, err := zabbix.New(os.Getenv("ZABBIX_URL"),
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
webClient, err := zabbix.NewWebClient("https://monitor.example/zabbix/",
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
snapshots its credentials and
a late login or logout cannot overwrite newer authentication state. Local token
setters and `ClearCredentials` do not revoke server sessions. Log out a live
session before replacing it when revocation is required.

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

`HostInterface().ReplaceHostInterfaces` sends one full replacement. Omitted
interfaces can be removed. Use `ReplaceVerified(ctx, params, expectedIDs)`
to check the complete reviewed ID set and read back the result. The operation
spans three RPCs. A readback failure preserves the receipt. Review the
[recovery rules](MIGRATION.md#replacing-all-interfaces) before retrying.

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

## Verification

```sh
make check
make integration
```

Unit tests use local HTTP fixtures. The integration script requires Docker and
creates a separate Zabbix 7.4/PostgreSQL stack with random loopback ports. It
prints the server version and image digests, runs read/write round trips, then
removes its containers and volumes. Use only disposable databases for integration
tests. CI runs the minimum Go version, stable Go, lint and the Docker suite.

## License

See [LICENSE](LICENSE).
