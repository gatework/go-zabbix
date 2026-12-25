# v0.7.0

Migrate a v0.6.0 client by selecting its server version first. Keep existing
7.4 installations on `Version74`. The module path, package, Go 1.26 minimum and
standard-library dependency policy stay the same. The [compiled examples](example_versions_test.go)
cover explicit and detected versions.

| v0.6.0 call or field | v0.7.0 equivalent |
| --- | --- |
| `New(url, opts...)` | `New(url, Version74, opts...)` or `New(url, Version80, opts...)` for a known API line |
| Version unknown at startup | `Dial(ctx, url, opts...)` makes one anonymous probe. Check `err` before using the client. |
| `NewWebClient(base, opts)` | `NewWebClient(base, client.Version(), opts)`. Continue to authenticate the frontend separately. |
| `ReplaceVerified` returns `IDReceipt` | Returns `InterfaceReplacement`. Inspect `InterfaceReceipt` on 7.4 or `HostReceipt` on 8.0 and `ObservedIDs()` after successful verification. |
| `WithHTTPClient(hc)` implicitly uses `hc.Jar` | Use `WithAPICookieJar(jar)` for proxy cookies on ordinary API calls. Anonymous typed calls bypass cookies even with this option. `WebClient` retains its separate session. |
| `ItemPrototypeGetParams.GroupIDs` and `ItemPrototypeCountParams.GroupIDs` | Removed. Resolve host IDs with `Host().Get` first. See the [migration below](#item-prototypes-by-host-group). |
| `DiscoveryRule.LLDRuleOverrides` and `DiscoveryRulePrototype.LLDRuleOverrides` | The Go names stay the same. The JSON key is `overrides`. Update stored JSON and fixtures that used `lld_rule_overrides`. |
| `HostInterface().Create/Update/Delete/MassAdd/MassRemove/ReplaceHostInterfaces` | 7.4 only. On 8.0 supply interfaces during host creation or replace the complete set on the host. |
| `TriggerGetParams.MinSeverity` and `TriggerCountParams.MinSeverity` as `int` | Use `*Severity`. Omit with `nil`, or use `new(SeverityNotClassified)` to include zero. |
| `MaxRepetitions` as `*int` in SNMP create/update details | Use `new("10")`. 8.0 also supports macros and `Retries`. |
| `Session.MFAID` as `int` | Use its decimal string. A returned `"0"` means no MFA. |
| `MapUser.Permission` and `MapUserGroup.Permission` as `string` | Use `json.Number.String()` for the decimal text. The frontend can send numbers or strings. |
| Positional literals of SDK structs | Use named fields. New selectors and read properties change struct layouts. |
| Raw calls to 7.4 `massupdate` | Typed `MassUpdate` exists only on 7.4 for hosts, host groups, templates and template groups. On 8.0 select an explicit update or link operation. |

## Item prototypes by host group

The 7.4.16 and 8.0.1 services ignore `groupids` in `itemprototype.get`.
A successful request could previously include unrelated prototypes. Resolve
the visible hosts with a client dedicated to one identity. Stop before the
next request when the group list or matching host set is empty.

```go
func prototypesForGroups(ctx context.Context, client *zabbix.Client, groupIDs []string) ([]zabbix.ItemPrototype, error) {
    if len(groupIDs) == 0 {
        return []zabbix.ItemPrototype{}, nil
    }
    hosts, err := client.Host().Get(ctx, zabbix.HostGetParams{GroupIDs: groupIDs, Output: []string{"hostid"}})
    if err != nil { return nil, err }
    if len(hosts) == 0 {
        return []zabbix.ItemPrototype{}, nil
    }
    hostIDs := make([]string, len(hosts))
    for i, host := range hosts {
        if host.HostID == "" { return nil, errors.New("missing host ID") }
        hostIDs[i] = host.HostID
    }
    return client.ItemPrototype().Get(ctx, zabbix.ItemPrototypeGetParams{HostIDs: hostIDs})
}
```

For a count, use `client.ItemPrototype().Count(ctx, zabbix.ItemPrototypeCountParams{HostIDs: hostIDs})`
and return zero on either empty branch. `GetMap` takes the same parameters
as `Get`. If the caller already has a host filter, intersect both sets first.
The [example and scope checks](example_versions_test.go) cover the empty cases.

## Interface replacement on 8.0

`host.update` acknowledges host IDs. The SDK keeps this receipt separate
from the interfaces observed by the following `host.get`. Read the complete
editable interface list first, review all removals and pass the reviewed
IDs separately. An empty, non-nil expected list means the host must have no
interfaces. An empty replacement requests removal of every interface.

```go
result, err := client.HostInterface().ReplaceVerified(ctx, replacement, expectedIDs)
if err != nil {
    if failure, ok := errors.AsType[*zabbix.InterfaceReplaceError](err); ok &&
        failure.Stage == zabbix.InterfaceReplaceStageReadback {
        // The write was acknowledged. Re-read the host before any retry.
        fmt.Println(result.HostReceipt.Len(), result.InterfaceReceipt.Len())
    }
    return err
}
verifiedIDs := result.ObservedIDs()
unverified := result.UnverifiedFields()
```

The operation uses a single credential generation and three RPCs. Concurrent
writers can still intervene. Verification checks retained IDs, new interface
membership, type, main flag, address mode, IP, DNS and port. Both API lines
verify readable SNMP settings, including version, bulk mode, applicable repetition
and SNMPv3 settings, and retries on 8.0. After acknowledgement, `UnverifiedFields()`
returns a sorted copy of the supplied secret field names (`community`,
`authpassphrase`, `privpassphrase`), including on readback failure. The SDK
does not compare these values. Returned IDs are sorted lexically and have no
positional mapping to the requested interfaces. A write transport failure can
leave the outcome unknown.

## Version-specific behavior

- `Version.Supports` checks method availability. For typed calls use
  `errors.Is` with `ErrUnsupportedVersion`, `ErrUnsupportedMethod` or
  `ErrUnsupportedParameter` and `errors.AsType[*CompatibilityError]` to inspect
  the failed check. `Call` retains its raw protocol behavior.
- The existing `Output`, `Select…`, `Filter` and `Search` forms remain available.
  `ItemValueTypeJSON` and `ItemTypeTelemetryQuery` need 8.0. An enum's `Valid`
  method describes the SDK domain across supported versions.
- A successful logout clears its session while a newer login is pending or
  has failed. A newly installed credential survives an older logout.
- `GraphGetParams.ExpandName` set to false now leaves the key out. A nonempty
  `EventGetParams.GroupBy` with `GetMap` and nonzero `UserGroupGetParams.LimitSelects`
  return a parameter error before sending a request.
- Discovery rule prototypes expose `Discover`. Pass `new(0)` or `new(1)` on writes.
  On 8.0, `Settings.ServerID` supplies the server UUID. `Event` and `Problem`
  expose `CEPRuleID` and `Flags`. Selected updates expose `Details` and
  `CEPRuleID`, and suppression records expose `CEPRuleID`.
- APM queries with `Output: []string{}` preserve the matching row count.
  Empty field lists on singletons return a non-nil zero value.
- `History().Push` returns one result per input. A rejected row may omit the
  item ID. An invalid or mismatched ID fails the batch. Check each `Error`
  even on an accepted batch. Keep server text and sample values out of logs.
- `Configuration().Import` still returns an error only. On 8.0 opt in to
  `ImportWithReport` or `ImportCompareWithReport` to collect missing references.
  A real import can change configuration. Choose the compare method for a preview.
- [Zabbix MCP](docs/mcp.md) runs separately. No MCP process starts when
  creating a Go client and no API credentials are shared automatically.

The remaining sections document older migrations. Version-specific details
above take precedence for the current checkout.

# v0.6.0

Migrate the public types and writes together. The module path, Go 1.26 minimum,
root package and Zabbix 7.4 target are unchanged. There are no compatibility
aliases. The [contract inventory](docs/sdk-review.md) identifies the read and
write surfaces and their regression tests.

## Calls and receipts

| Previous API | Current API | Caller action |
| --- | --- | --- |
| `*HostService`, `*ServiceService`, `*DServiceService` | `HostAPI`, `ServiceAPI`, `DServiceAPI` | Apply `*XxxService` → `XxxAPI` to all 58 RPC namespaces, including `APIInfoAPI` and `APITokenAPI`. Accessor names stay the same. |
| `*MetricsService` | `Metrics` | Store the value returned by `client.Metrics()`. Use a consumer-owned interface for optional dependencies. |
| `client.Host().Get(ctx, HostGetParams{...})` | Same call | Keep `Output`, `SelectXxx`, `Filter`, `Search`, `Count` and `GetMap`. See the enum changes below. |
| `ids, err := ...` returning `[]string` | `receipt, err := ...` returning `IDReceipt` | Use `receipt.Len()`, `receipt.SingleID()` or `receipt.IDs()`. Update function and interface signatures too. |
| `Authentication`, `Settings` and `Housekeeping` updates returning `[]string` | `FieldReceipt` | Check `err`, then use `Fields()` and `Len()`. |
| `ok, err := client.Configuration().Import(...)` | `err := client.Configuration().Import(...)` | False, null and malformed results fail. `Autoregistration().Update` also returns only an error. |
| `TokenGenerated` and other dedicated results | Unchanged | Keep handling each generated secret as sensitive data. |

A receipt owns its data and returns copies in server order. A valid empty
interface removal or replacement returns an allocated empty slice. The zero
receipt returns nil. `SingleID` succeeds only for exactly one entry. Use
`IDs()` or `Fields()` explicitly when forwarding a receipt as JSON.

```go
receipt, err := client.Host().Create(ctx, zabbix.HostCreateParams{
    Host: "core-switch-01",
    Groups: []zabbix.HostGroupRef{{GroupID: "12"}},
})
if err != nil {
    return err
}
hostID, ok := receipt.SingleID()
if !ok {
    return errors.New("expected one created host")
}
fmt.Println(hostID)
```

## Domain values and configuration

Read models keep their documented string fields. A pointer to a named integer
requires a typed value, for example `new(zabbix.SeverityNotClassified)` for
an explicit zero. Nil still omits an optional property.

| Field | Accepted value |
| --- | --- |
| `EventAcknowledgeParams.Action` | `AckAction` flags, for example `AckActionAcknowledge \| AckActionAddMessage` |
| Event severity, trigger and trigger prototype priority | `*Severity`, from `SeverityNotClassified` through `SeverityDisaster` |
| Event and problem `Severities` in Get and Count | `[]Severity`. Media severity remains a bit mask. |
| Host and prototype interface `Type` | `InterfaceTypeAgent`, `InterfaceTypeSNMP`, `InterfaceTypeIPMI` or `InterfaceTypeJMX` |
| SNMP `Version` | `SNMPVersion1`, `SNMPVersion2c` or `SNMPVersion3` |
| Host `MonitoredBy` | `MonitoredByServer`, `MonitoredByProxy` or `MonitoredByProxyGroup`. On create supply the matching positive decimal proxy or group ID. Updates may retain a stored ID. |
| Item and prototype `ValueType`, history query `History` | `ItemValueType` constants with suffixes `Float`, `Character`, `Log`, `Unsigned`, `Text` or `Binary`. Optional fields use pointers. |
| `Media.SendTo` and `UserMediaInput.SendTo` | Use `Recipient("on-call")` or `RecipientList([]string{"ops@example.invalid"})`. Inspect `IsList()` and `Values()`. An unset recipient is invalid on write. |
| `TaskCreateParams{Type: 6, Request: ...}` | `TaskCreateParams{Request: CheckNowRequest{ItemID: "42"}}`. Use `DiagnosticRequest` for type 1 or `RefreshProxyRequest` for type 2. Only diagnostics accept the optional outer `ProxyID`. |
| `ConfigurationExportParams.Options` and `ExportRaw` | `ConfigurationExportOptions{HostGroups: []string{"4"}}` and other category-specific ID lists |
| `ConfigurationImportParams.Rules` | `ConfigurationImportRules` with `ImportRule`, `ImportSyncRule` or `ImportLinkRule` per category. Set `DeleteMissing` explicitly only when intended. |
| `UserDirectory().Test` | `UserDirectoryTestParams` supplies a saved LDAP ID or connection fields plus test credentials |
| `Configuration().ImportCompare`, `UserDirectory().Test`, `ScriptExecuteResult.Debug`, `Task.Result`, module `Config` and dashboard widget `Value` | `json.RawMessage`. Marshal application data once. Read fields with concrete types or a decoder using `UseNumber`. Module writes require an object and widget writes accept a JSON string or number. |
| Action operation messages and commands | `SelectedObject[ActionOpMessage]` and `SelectedObject[ActionCommand]`. Inspect `Present` and `Value`. Routing lists and operation conditions use separate read types. |

Invalid local RPC inputs expose `ValidationError` through `errors.AsType`.
Use `RequestError.Kind` to distinguish server protocol or decoding failures.
Queries for scripts now reject duplicate targets and invalid IDs locally.
Missing or unexpected groups, unrequested scripts and duplicate script IDs
invalidate the response. A selected object with `Present == false` and a
non-nil `Value` cannot be marshaled.

## Replacing all interfaces

`HostInterface().ReplaceHostInterfaces` still performs one write RPC.
`ReplaceVerified(ctx, params, expectedIDs)` also reads the editable host before
and after the write. Supply the entire reviewed ID set, including IDs to remove.
A nil list is invalid. An explicit empty expectation requires zero existing
interfaces. An explicit empty `params.Interfaces` requests removal of all
interfaces. Supply both `Type` and `Main` when switching the primary interface.

| `InterfaceReplaceError.Stage` | Recovery |
| --- | --- |
| `InterfaceReplaceStagePreflight` | No write was attempted. Refresh the inventory and review any differences. |
| `InterfaceReplaceStageWrite` | No valid receipt was obtained. Inspect server state before deciding whether to retry. |
| `InterfaceReplaceStageReadback` | A write was acknowledged. Preserve the returned receipt and reconcile the live interfaces. |

Use `errors.Is(err, zabbix.InterfaceErrorMismatch)` for observed mismatches.
Another writer can change the host between RPCs. Serialize conflicting changes
in the application when required. The check covers membership, addresses,
type, primary status, address selection and port. It excludes SNMP details.

## Downstream migration examples

The [offline examples](example_migration_test.go) exercise the exported client
against local HTTP responses. They have no imports from either application.

| Consumer and previous dependency | Migration |
| --- | --- |
| motor circuit service, v0.5.0 | The consumer's `Hosts/Items/Item/Traffic` interface still accepts `client.Metrics()`. For a circuit view add `TrafficBatch` to the consumer interface and its test doubles. Apply permissions first, skip unbound directions, then map each ordered result back to A/Z and in/out. Preserve the 20-second budget and the application's window choice. |
| go-admin inventory provider, v0.3.0 | Change `Monitoring()` to `Metrics()`. Map `ErrMonitoringInput`, `ErrMonitoringBinding` and `ErrMonitoringData` to `MetricErrorInvalidQuery`, `MetricErrorUnavailable` and `MetricErrorInvalidData` with `errors.Is`. Keep the borrowed transport, 4 MiB cap and 20-second timeout. Keep `TrafficSource` and `ReadTraffic` for the provider and convert seconds to milliseconds at the HTTP boundary. |

Each SDK composite operation uses one installed credential generation. A
credential change can return `AuthenticationErrorStateChanged`. A custom
`TrafficSource` is responsible for identity consistency across its own calls.
Keyword item searches issue two filtered requests and merge by ID before the
200-item limit. See [traffic semantics](docs/monitoring.md).

```sh
go test -run '^Example(Metrics_TrafficBatch_motor|ReadTraffic_goAdmin)$' -v .
```

# v0.5.0

Install with `go get github.com/gatework/go-zabbix@v0.5.0`. Go 1.26 or later
is required.

## Typed errors

Error types use the `XxxError` form. Concrete authentication, metric and web
reasons are typed constants instead of mutable `ErrXxx` variables. Use
`errors.Is(err, MetricErrorUnavailable)` for one reason and
`errors.AsType[MetricError](err)` for the category. These are values, not pointers.
Local construction and field validation failures expose `ValidationError`.

| Previous name | Replacement |
| --- | --- |
| `HTTPError` | `HTTPStatusError` |
| `ErrAuthStateChanged` | `AuthenticationErrorStateChanged` |
| `ErrNotSession` | `AuthenticationErrorSessionRequired` |
| `ErrWebInput` | `WebErrorInvalidRequest` |
| `ErrWebAuthentication` | `WebErrorAuthenticationRequired` |
| `ErrWebInteractiveLogin` | `WebErrorInteractiveLoginRequired` |
| `ErrWebImage` | `WebErrorInvalidChartImage` |
| `AsAPIError(err)` | `errors.AsType[*APIError](err)` |

`ErrorKind` constants now carry their full type prefix: for example,
`ErrorInvalidParams` becomes `ErrorKindInvalidParams` and `ErrorAuth` becomes
`ErrorKindAuthentication`. The explicit zero value is `ErrorKindUnknown`.
`HTTPStatusError`, `APIError` and `RequestError` are still inspected as pointers.
No compatibility aliases are retained. SDK error text is lowercase; code should
match types or constants rather than messages. Response limits, request metadata,
error chains and redaction behavior are preserved.

## Metric query naming

The bounded metric query service now uses `Metrics` names. Update callers and
error checks together; no compatibility aliases are retained.

| Previous name | Replacement |
| --- | --- |
| `Client.Monitoring()` | `Client.Metrics()` |
| `MonitoringService` | `MetricsService` |
| `MonitoringLookup` | `MetricLookup` |
| `ErrMonitoringInput` | `MetricErrorInvalidQuery` |
| `ErrMonitoringBinding` | `MetricErrorUnavailable` |
| `ErrMonitoringData` | `MetricErrorInvalidData` |

Metric lookup and history sources use `metrics_` names. Traffic composition
lives in `traffic.go` beside `traffic_samples.go`. Query limits, validation,
sample handling and wire formats retain their behavior. `ReadTraffic`,
`TrafficSource` and the existing host, item, sample and series models retain
their names.

# v0.4.0 web client naming

The web chart client now uses explicit web-client names. No compatibility
aliases are retained; update callers and error checks together.

| Previous name | Replacement |
| --- | --- |
| `Frontend` | `WebClient` |
| `FrontendOptions` | `WebOptions` |
| `NewFrontend` | `NewWebClient` |
| `ErrFrontendInput` | `ErrWebInput` |
| `ErrFrontendAuthentication` | `ErrWebAuthentication` |
| `ErrFrontendInteractiveLogin` | `ErrWebInteractiveLogin` |
| `ErrFrontendImage` | `ErrWebImage` |

Source files use the `web_` prefix. Login, cookies, chart requests and transport
ownership retain their behavior. Request error method names now use `web.login`
and `web.chart`. See [the web contract](docs/web-7.4-contracts.md).

Install with `go get github.com/gatework/go-zabbix@v0.4.0`. Go 1.26 or later
is required.

# v0.3.0 monitoring extraction

`Client.Monitoring()` now owns the reusable operations previously implemented
in go-admin: host/item lookup, history/trend query limits and traffic processing.
No go-admin model, database or authorization dependency is introduced.

| Previous go-admin responsibility/type | SDK replacement |
| --- | --- |
| Provider host/item search and lookup | `Monitoring().Hosts`, `Items`, `Host`, `Item` |
| `ZabbixHost`, `ZabbixHostList` | `MonitoredHost`, `MonitoredHostList` |
| `ZabbixItem`, `ZabbixItemList` | `MonitoredItem`, `MonitoredItemList` |
| `ZabbixSample`, `ZabbixTrend` | `MetricSample`, `MetricTrend` |
| Provider history/trends | `Monitoring().History`, `Trends` |
| Service rate/peak/gap helpers | `Monitoring().Traffic` or `ReadTraffic` |

Use SDK types directly; retain application DTO conversion at the HTTP boundary.
SDK timestamps are seconds and rates are nullable bits/second. go-admin keeps
its existing millisecond tuples, A/Z endpoint model and permissions. Source
errors keep their error chains; the provider maps them to safe application
errors. `ErrMonitoringInput`, `ErrMonitoringBinding` and `ErrMonitoringData`
separate invalid requests, unavailable bindings and malformed observations.

The 1h/6h/24h/7d algorithms retain their frozen go-admin behavior. Longer trend
windows now remain bounded to 720 plot points; partial results never prove the
whole-period peak. Query limits and completeness are documented in
[monitoring.md](docs/monitoring.md).

`NewFrontend` is independent of `New`: supply a frontend directory URL and a
genuine web login/cookie session. `Chart` accepts item IDs or one graph ID and
an explicit period. See [the 7.4 web contract](docs/web-7.4-contracts.md).
Existing API authentication and namespace wire contracts are unchanged.
Requests made on a zero `Client` now return `ErrorInvalidParams` instead of
panicking. Construct clients with `New` as before.

Pin `github.com/gatework/go-zabbix@v0.3.0` to adopt these additions. Verify downstream
consumers with `GOWORK=off` and no local `replace`.

# v0.2.0 standard adoption

- Go 1.26 or later is required.
- Rename reads of `User.TsProvisioned` to `User.TSProvisioned`. The JSON field remains `ts_provisioned`; no compatibility alias is retained.
- Request/response shapes, mutation omission rules and transport ownership remain unchanged.

# Migrating to the 7.4 contract API

This is a grouped, source-breaking revision of the pre-v1 library. The module
remains `github.com/gatework/go-zabbix`; the package identifier is now `zabbix`.
Callers of `github.com/Deepreo/gozabbix` must change their import and dependency.
Pin `github.com/gatework/go-zabbix@v0.2.0` when adopting the current API.

## Authentication and connection ownership

| Previous call | Replacement |
| --- | --- |
| `WithToken(apiToken)` | `WithAPIToken(apiToken)` |
| `WithToken(sessionID)` | `WithSessionToken(sessionID)` |
| `SetToken(value)` | `SetAPIToken(value)` or `SetSessionToken(value)`; check the error |
| `SetToken("")` | `ClearCredentials()` |
| `Authenticated()` | `HasCredentials()` checks local presence, not server validity |
| `User().Login(ctx, user, password)` | `Client.Login(ctx, user, password)` returns an error |
| `User().LoginWithUserData(...)` | `Client.LoginWithUserData(...)` |
| `User().Logout(ctx)` | `Client.Logout(ctx)` |

The token getter is removed. Keep credentials at the point of configuration, or
use the `Session` returned by `LoginWithUserData` when session details are needed.
Logging out an API-token client is an error and leaves the token unchanged.
A superseded authentication operation cannot clear or overwrite newer credentials.
Call `Logout` before replacing a live session if that earlier session must be
revoked. Credential setters and `ClearCredentials` change local state only.

`Session.GUIAccess` and `Session.DebugMode` now use the embedded `User` fields,
both `json.Number`. Use `.String()` or `.Int64()` rather than comparing an `int`
or `string` directly. Keyed session literals must put these fields inside
`User: zabbix.User{...}`. This accepts the server's stored strings and computed
numeric defaults without shadowing either field. A valid session created by
`LoginWithUserData` is logged out if the remaining user data cannot be decoded;
that cleanup is bounded independently of caller cancellation and leaves existing
credentials unchanged.

Different construction options no longer depend on their order. A supplied
`http.Client` is copied. Its transport remains shared unless TLS customization
requires an owned clone. Incompatible TLS options return a constructor error
instead of replacing a custom transport. `CloseIdleConnections` only closes
connections owned by this SDK client.

## Query results and selectors

Move fields out of the removed `GetParams` embedding:

```go
params := zabbix.HostGetParams{
    Output: []string{"hostid", "name"},
    Limit: 10,
}
```

Use `Count(ctx, HostCountParams{...})` for a count and
`GetMap(ctx, HostGetParams{...})` for ID-keyed records. These methods exist only
where the namespace supports the corresponding wire result. `Get` always returns
a record slice. `CountOutput`, `Preservekeys` and other switches that change the
entity or result shape are removed.

Selectors accept `"extend"`, a `[]string` field list, and `"count"` only where
the 7.4 method permits it. Count-capable associations use `Relation[T]`:
`Items` holds records and `Count` is a `*uint64`. A non-nil count pointer can
represent zero; both fields nil means the association was not selected.
An empty selected array is distinct from an omitted association.

Single-object selectors that may return an empty array use `SelectedObject[T]`.
`Present` distinguishes an omitted field; when present, a nil `Value` represents
the server's empty-array result. Host inventory uses `HostInventory`, retaining
the difference between an omitted inventory and an empty selected inventory.

Read the [contract matrix](docs/api-7.4-contracts.md) for supported parameters
and results. In particular, `trend.get` has no sorting or search contract.
A truncated trend response cannot be described as the newest records. Keep range
limits and completeness decisions in the consuming business logic.

## Writes: omitted, empty and zero

Use dedicated `CreateParams` and `UpdateParams` instead of sending a read model
back to the server. Required identifiers remain strings. Optional scalar fields
are pointers; optional replacement collections use `omitzero`.

| Input | Update meaning |
| --- | --- |
| nil scalar pointer | Leave the field unchanged |
| Pointer to `""`, `0`, or `false` | Send that explicit value |
| nil collection | Leave the association unchanged |
| Non-nil empty collection | Clear the association, where the operation permits it |

For example, clearing a host description:

```go
description := ""
params := zabbix.HostUpdateParams{HostID: "10084", Description: &description}
```

Nested mutation inputs exclude read-only metadata. Use their dedicated
`Input`/`Ref` types rather than converting an entire response object. Standalone
host-macro creation includes `HostID`; nested host macros and global macros have
their own inputs. Event acknowledgement can explicitly send severity zero
and suppression deadlines.

Mutation helpers validate the operation-specific result key. In 7.4,
`itemprototype.delete` returns `prototypeids` and `discoveryrule.delete` returns
`ruleids`. The observed nested `hostinterface.massadd` response is normalized to
its ID list. Removing nonmatching interfaces or replacing them with an empty set
may legitimately return an empty ID list. Event acknowledgement, MFA deletion,
and interface mass removal normalize integer response IDs without passing
through floating point. Other ID results retain their string-only contract.
Create receipts must match the number of submitted objects; update/delete
receipts must match the submitted ID multiplicities, regardless of order or
leading zeros. Documented Task and bulk-interface exceptions are preserved.
These checks validate the receipt; use a read-back to verify persisted state. See the
[mutation matrix](docs/api-7.4-mutations.md) for method-specific inputs and results.

`Autoregistration.Update` now returns only `error`, matching the server's boolean
success result. Replace `_, err := client.Autoregistration().Update(...)` with
`err := client.Autoregistration().Update(...)`. Authentication, housekeeping and
settings still return field names, which must match the submitted properties
(including the server-derived tile properties for a named geomaps provider).

## Role service access and HTTP items

`RoleRules.ServicesReadTag` and `ServicesWriteTag` now use `ServiceAccessTag`;
their writable counterparts use `*ServiceAccessTagInput`. These permission
conditions differ from ordinary entity tags: `&ServiceAccessTagInput{Tag: ""}`
clears a condition. A nil pointer preserves it, and a nonempty tag with an empty
value matches any value. `TagInput` still requires a nonempty entity tag name.

Ordinary `Item` reads and `ItemCreateParams`/`ItemUpdateParams` now expose HTTP
agent configuration, ordered `QueryFields`/`Headers`, and `Preprocessing`.
Use `ItemHTTPFieldInput{Name: "X-Source", Value: "monitoring"}` for a header.
Lists preserve repeated names and empty values. A nil list omits it; an allocated
empty list clears it. HTTP item creation (type 19) requires URL and interval;
partial updates can rely on stored properties. Body syntax, macros and
state-dependent constraints remain server-validated.

Use `ItemGetParams{SelectPreprocessing: "extend"}` or a field list to read steps;
the selector does not accept `"count"`. Supplied `ItemPreprocessingInput` steps
replace the entire step configuration, so required parameters and error-handler
properties must be present. A fallback value can explicitly be empty; a custom
error message cannot. This shared validation also applies to item prototypes.

## Specialized operations

- `Script.GetScriptsByHosts` and `GetScriptsByEvents` now take per-host/event
  parameter arrays and return `map[string][]Script`. Use `ScriptHostParams` or
  `ScriptEventParams`; a `*string` manual input can explicitly send empty text.
  `ScriptExecuteParams.ManualInput` is also a `*string`.
- `SLA.GetSLI` returns `*SLIResult` instead of `any`. `Periods` and `ServiceIDs`
  index the two dimensions of `SLI`. IDs remain exact strings even when the
  server encodes integers larger than 2^53. `SLAGetSLIParams.PeriodFrom` and
  `PeriodTo` are pointers; nil and Unix timestamp zero are distinct. Nil
  `ServiceIDs` selects all matching services, while an allocated empty slice
  selects none.
- `Configuration.Export` returns a string for `json`, `xml`, or `yaml`.
  For the `raw` object format, use `ExportRaw(ctx, options)`, which returns
  `json.RawMessage` without losing dynamic numeric values.
- Token generation must return a secret for every requested token ID. Script
  execution must return a successful response with a value (empty text is
  valid). Incomplete results return errors instead of false success.

## Errors and raw calls

Use `errors.AsType` to inspect `*RequestError`, `*HTTPStatusError` or `*APIError`, and
`errors.Is` for cancellation and timeout causes. Default error text contains
request metadata; upstream API details remain available through `APIError`
for deliberate inspection. Application-facing errors still require appropriate
redaction of those upstream fields.

`Call(ctx, method, params, out)` remains the raw protocol escape hatch. Its
signature and atomic-output contract are unchanged; it does not supply typed
namespace validation or business-level completeness guarantees.
