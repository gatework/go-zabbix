# Migrating from v0.13.x to v0.14.0

Keep the module path, Go 1.27 and the existing reader interfaces. Review these behavior changes even if the application builds unchanged.

1. Use `TimeFrom` and/or `TimeTill` for the event's own creation time. For a problem overlapping an interval, send **both** `ProblemTimeFrom` and `ProblemTimeTill`, ordered and within 0 through 2147483647 Unix seconds. Use the default trigger selectors or explicitly select service source 4 and object 6. The list, map, count and both grouping forms fail locally with `ValidationError` for invalid overlap filters. See the [compiled example](example_event_window_test.go).
2. Exclude the proposed cause from `EventAcknowledgeParams.EventIDs`. Matching decimal IDs including leading-zero variants invalidate the whole request before I/O.
3. Check `TrafficSeries.Invalid` and `Partial` before reporting a peak. Unsigned trend maxima must represent an exact uint64 even when supplied in decimal or exponent notation. Floating-point maxima and fractional averages remain valid.
4. Use `o.AssessCoverage(asOf, maxAge)` on a successful observation with a nonzero reference time and a positive limit. Use `o.Incidents()` to join by original event ID. Keep the individual reads and the coverage flags. Store the original query alongside any saved observation. Both methods recheck the retained evidence and return no partial report on validation failure.
5. Two reads of a problem can have different timestamp precision. Only compare nanoseconds when both supplied them. For recovery ordering the SDK checks the most precise available problem time. A missing recovery row can indicate a window or visibility limit. See [coverage and incident states](docs/assessment.md).

# Migrating from v0.12.x to v0.13.0

Keep the same module path and Go 1.27. Switch unkeyed `TrafficQuery` and
`TrafficSeries` literals to named fields before upgrading. The exported
reader interfaces and method signatures are unchanged.

1. To bind traffic to a physical interface, set `ExpectedInterface` to the
   previously verified `InterfaceItemKey`. A zero key keeps generic rate
   queries working. Partial keys or a status role fail before lookup.
   A different ifIndex, counter width or direction returns
   `MetricErrorUnavailable` before sampling. Custom traffic sources must
   populate `MonitoredItem.Key` when the caller requests this check.
2. For dashboards, check `LatestInvalid` separately from `Invalid`.
   A malformed fresh item value leaves `CurrentBPS` nil. A complete history
   can still provide a valid peak. JSON consumers should accept optional
   `latest_invalid` and treat absence as false. For a combined warning, use
   `series.Partial || series.LatestInvalid`. Raw unsigned rates require decimal
   uint64 values. Floating-point items and trend averages allow fractions.
3. Expect `Metrics.History` in stable newest-first order. The 12,001st row is
   retained as a truncation probe. Keep checking `Truncated`. Shared host or
   item responses containing unrequested IDs invalidate all bindings. A
   missing requested row still concerns only its own slots.
4. Preserve the original event ID for a problem and a separate recovery
   ID for its OK event. A recovery outside the window is valid. Contradictory
   recovery identities or invalid acknowledgement and suppression flags
   invalidate the observation. A problem can recover between reads.
5. Check `errors.Is(err, zabbix.ErrWriteUnconfirmed)` for the current typed
   mutation. Only inspect `RequestError.Err` directly when diagnosing an
   underlying exchange. A generated token rejected by `SetAPIToken` now
   invalidates the entire generation receipt. Reconcile the server state
   before attempting another rotation.

See [interface evidence](docs/interface-evidence.md) for the new SNMP, sample
and discovery reads and [a compiled traffic example](README.md#device-traffic-and-alert-images).
Run `go get github.com/gatework/go-zabbix@v0.13.0` and test the consumer.
Rollback restores the previous code, go.mod and go.sum together. No database
or server migration is needed.

# Migrating from v0.11.1 to v0.12.0

This is a source-breaking release. Keep the module path and Go 1.27. Update
custom readers, mocks and callers together. The low-level `client.History()`
and `client.Trend()` APIs are unchanged.

| Before | After |
| --- | --- |
| `m.History(ctx, id, kind, from, till)` | `m.History(ctx, zabbix.HistoryQuery{ItemID: id, ValueType: zabbix.MetricValueType(kind), Window: window})` |
| `m.Trends(ctx, id, from, till)` | `m.Trends(ctx, zabbix.TrendQuery{ItemID: id, Window: window})` |
| `rows, partial, err` | Check `err` first, then use `result.Samples` or `result.Trends` and `result.Truncated` |
| `MonitoredItem.ValueType` as string | Use `MetricValueFloat` or `MetricValueUnsigned`. Convert external codes with `MetricValueType(code)` and check `Numeric()` before reading. An empty code is unknown. |

Implement `History(context.Context, HistoryQuery) (HistoryResult, error)`
and `Trends(context.Context, TrendQuery) (TrendResult, error)` on custom
`MetricReader` and `TrafficSource` implementations. The [compiled example](README.md#read-numeric-history)
shows the window and result fields. Keep UTC hour starts for trends and
inclusive Unix seconds for both bounds. Preserve the extra row and truncation
flag even when a window removes observations. A failed read publishes no rows.

For port monitoring, use `Metrics.InterfaceItems` when the index is known.
Retain the stored host and item IDs and recheck each binding after discovery.
A custom template can still use `Item().Get`. See [monitoring](docs/monitoring.md).
Tests and proxies must return distinct IDs within one search response and
honor the requested row limit, including the probe. Shared trigger items need
one owner. A problem and its corresponding event must agree on trigger and
timestamp. Recovery has its own event ID. A changed severity or acknowledgement is allowed.

Deploy with `go get github.com/gatework/go-zabbix@v0.12.0`, run `go mod tidy`
and test the consuming module. To roll back, restore the previous caller
code, go.mod and go.sum together, then rerun the tests. No stored-data or
server migration is required.

# Migrating from v0.10.0 to v0.11.0

Upgrade the build toolchain to Go 1.27.x before updating this module. Run
`go get github.com/gatework/go-zabbix@v0.11.0` and `go mod tidy` in the consuming
module. Check its Go directive and rerun tests. The exported API and support for
Zabbix 7.4 and 8.0 are unchanged. Applications that still build with Go 1.26
can stay on v0.10.0.

# Migrating from v0.9.0 to v0.10.0

Use keyed literals when constructing `RequestError`, `MonitoredItem`,
`Observation` or `TrafficSeries`. New exported fields change their shapes.
Go 1.26 and both server lines remain supported.

- Read `RequestError.Stage` separately from `Kind`. A cancellation before
  HTTP dispatch is a preflight failure. After dispatch, transport failures,
  non-200 responses, unreadable envelopes and invalid receipts on typed
  mutations match `errors.Is(err, zabbix.ErrWriteUnconfirmed)`. Never replay
  these writes automatically. A valid JSON-RPC rejection has its own
  `ErrorKindAPI`. A missing marker alone never proves a retry safe.
- Classify raw `Call` outcomes yourself, even for familiar method names.
  The SDK also leaves session lifecycle and diagnostics outside business
  mutation classification. `ReplaceVerified` keeps the acknowledged receipt
  on readback failure. Check `InterfaceReplaceError.Stage` separately.
- Replace start-only log matching with the debug event `zabbix rpc completed`.
  Extension method names are masked in default text. Keep the original
  `RequestError.Method` and `Err` inside trusted diagnostic boundaries.
- `Metrics.Items` now rejects a changed owner, key, unit or value type
  for one ID. Fixtures expecting exact field lists must include `lastns`.
  Invalid item timestamps return `MetricErrorInvalidData`. `TrafficSeries.Future`
  distinguishes observations newer than `Till` from an unsampled item.
- Direct `Metrics.History` and `Metrics.Trends` results are filtered to
  the inclusive window. Truncation still reflects the raw row count.
  Check `Observation.Coverage` for the specific truncated lists and
  incomplete trigger scope. `Partial` remains their aggregate.
- Before emitting machine-readable results, map each `TrafficResult.Err`
  or `RateBindingResult.Err` to an explicit application status. Direct JSON
  skips those errors. Extract receipt IDs and field names via their methods.
  See [monitoring](docs/monitoring.md) for the full read semantics.

# Migrating from v0.8.0 to v0.9.0

- Populate `MonitoredHost.Status`, `MaintenanceStatus` and `MaintenanceType`
  in custom traffic sources and fixtures. Normal operation requires status
  `"0"` and maintenance status `"0"`. Active maintenance must explicitly
  allow collection with type `"0"`. A visible binding can remain valid even
  when `Sampleable` is false. Check timestamps separately.
- `TrafficQuery` uses inclusive Unix seconds. Pass the last second of the
  last complete hour for a pure trend range. A partial hour needs history
  access. Budget up to three sample reads per unique trend query. Surface
  `Missing`, `Invalid` and `Truncated` separately. Each sets `Partial`.
  Keep stale current values separate from historical coverage.
- `ReplaceVerified` checks the merged interface settings before writing.
  Set a replacement primary if removing the current one. Supply the
  selected IP or DNS address if the retained interface has no such value.
- Use `Observe` with one host and distinct item IDs for read-only checks
  before and after changes. The event bounds do not constrain unresolved
  problems or latest item values. Verify `LastClock` and `LastNS` against
  the application readback time and inspect the resulting ownership chain.

# Migrating from v0.7.0

Version v0.8.0 breaks Go source compatibility. Keep the import path, Go 1.26
minimum and existing `New` or `Dial` setup. Start with resource IDs in your
interfaces and test doubles, then migrate reads and finally rebuild mutation
inputs. See the [method signatures](testdata/contracts/signatures.tsv) and
[version matrix](docs/api-contracts.md) for the affected APIs.

The Go blocks in this section form one file. The [earlier migrations](#earlier-migrations)
describe the APIs of past releases.

## IDs, maps and receipts

Keep decimal IDs as strings at the storage boundary. Convert each incoming
value to the ID type of its resource, including elements of slices. A type
conversion preserves digits and performs no validation. Convert back with
`string(host.HostID)` where your application needs plain text.

```go
package migration

import (
	"context"
	"encoding/json"

	"github.com/gatework/go-zabbix"
)

func hosts(ctx context.Context, client *zabbix.Client, raw []string) (map[zabbix.HostID]zabbix.Host, error) {
	if len(raw) == 0 {
		return map[zabbix.HostID]zabbix.Host{}, nil
	}
	ids := make([]zabbix.HostID, len(raw))
	for i, id := range raw {
		ids[i] = zabbix.HostID(id)
	}
	return client.Host().GetMap(ctx, zabbix.HostGetParams{
		HostIDs:          ids,
		Output:           zabbix.Fields("hostid", "host", "name"),
		SelectInterfaces: zabbix.Count(),
		Filter:           zabbix.Filter{"status": zabbix.Scalar(0)},
		Search:           zabbix.Search{"name": zabbix.Text("edge")},
	})
}
```

- Use `HostGroupID` and `TemplateGroupID` for the respective groups. Separate
  `ItemID` from `ItemPrototypeID` and `HostMacroID` from `GlobalMacroID`.
  For optional fields take the address of the typed value, e.g. `new(zabbix.EventID("42"))`.
  Keep `TraceID`, `SpanID` and `DeviceUUID` in their original formats.
- Update map keys too. Script lookups by host or event return `map[HostID][]Script`
  or `map[EventID][]Script`. `UserMacro().GetGlobalMap` uses `GlobalMacroID`.
- Replace a bare `IDReceipt` with the method's result type, e.g. `IDReceipt[HostID]`.
  `SingleID()` returns `(HostID, bool)` in this case. `IDs()` copies the IDs in
  server order. Settings updates that return `FieldReceipt` keep that type.

## Projections, filters and grouped results

| v0.7.0 input | v0.8.0 input |
| --- | --- |
| `Output: []string{"name"}` or a field list in `GetFields` | `zabbix.Fields("name")` |
| `"extend"` | `zabbix.Extend()` |
| Omitted or explicitly empty field list | Omit the selector field to use the server default. Use `zabbix.Fields()` for an empty list. Guard `Fields(names...)` with `names != nil` when converting optional slices. |
| `SelectInterfaces: "count"` | `zabbix.Count()` works only on `RelationSelection` fields. `Selection` accepts `Fields` and `Extend`. |
| Exact filter values in `map[string]any` | `zabbix.Filter{"host": zabbix.Values("r1", "r2")}` or `Scalar` for a single value. Use one element type per list. |
| Search patterns | `zabbix.Search{"name": zabbix.Texts("edge", "core")}` or `Text` for one pattern. |
| `UserGetParams.GetAccess` | Use `new(false)` for explicit false or nil to omit. Remove `UserGroupGetParams.LimitSelects`. |
| `EventGetParams.GroupBy` | Pass `EventCountParams` to `Event().GroupByObject` for object IDs or `CountByObject` for per-object counts. Grouped rows have no event ID. |

A zero count has a non-nil `Relation.Count`. An empty selection of records has
a non-nil, empty `Items` slice. An omitted relation has both fields nil.
`Event.RelatedObject` is now a `SelectedObject[map[string]json.RawMessage]`.
Check `Present` and then `Value != nil` before dereferencing. Decode each
requested field into its expected type to preserve large numbers.

## Hosts and SNMP

Replace `MonitoredBy`, `ProxyID` and `ProxyGroupID` on host writes with one
`Monitoring` value. The zero value omits the assignment. Use `MonitorByServer()`
for the explicit server mode, `MonitorByProxy(id)` or `MonitorByProxyGroup(id)`.
On updates `KeepCollector(zabbix.MonitoredByProxy)` relies on the stored ID.
`RetargetProxy(id)` and `RetargetProxyGroup(id)` send only the corresponding
ID, with `"0"` as an explicit clear.

```go
func assign(ctx context.Context, client *zabbix.Client, host zabbix.HostID, proxy zabbix.ProxyID) (zabbix.IDReceipt[zabbix.HostID], error) {
	return client.Host().Update(ctx, zabbix.HostUpdateParams{
		HostID: host, Monitoring: zabbix.MonitorByProxy(proxy),
	})
}

func snmp(name, auth, privacy string) *zabbix.SNMPInterfaceInput {
	return zabbix.SNMPv3(name, zabbix.SNMPAuthPriv(
		zabbix.SNMPAuthProtocolSHA256, auth, zabbix.SNMPPrivProtocolAES128, privacy,
	))
}
```

Other profiles use `SNMPv1(community)`, `SNMPv2c(community)` or `SNMPv3`
with `SNMPNoAuth()` or `SNMPAuth(protocol, passphrase)`. Use `details.Update()`
to copy complete settings into an update. A partial `SNMPInterfaceUpdateInput`
can omit unchanged fields.

## Interface replacement on 8.0

Pass the **complete reviewed set** of `[]zabbix.HostInterfaceID` to
`client.HostInterface().ReplaceVerified(ctx, replacement, expectedIDs)`.
Include IDs you intend to remove. A nil expectation is invalid. An empty
expectation requires zero existing interfaces. An empty replacement asks
to remove every interface. Another writer can intervene between RPCs.

| `InterfaceReplaceError.Stage` | Recovery |
| --- | --- |
| `InterfaceReplaceStagePreflight` | Refresh and review the inventory. The SDK has sent no write. |
| `InterfaceReplaceStageWrite` | Check live state before retrying. The outcome may be unknown. |
| `InterfaceReplaceStageReadback` | Preserve the acknowledgement and reconcile the live interfaces before any retry. |

The result holds `HostReceipt` on 8.0 and `InterfaceReceipt` on 7.4. Use
`ObservedIDs()` after verification. Its order does not pair IDs with inputs.
`UnverifiedFields()` names supplied SNMP secrets that the SDK cannot compare.

## Item prototypes by host group

The 7.4.16 and 8.0.1 services ignore `groupids` on `itemprototype.get`.
Replace the manual two-step lookup with
`client.ItemPrototype().GetByHostGroups(ctx, []zabbix.HostGroupID{"31", "32"})`.
The helper stops on empty input or no visible hosts. For custom projections
or counts, resolve hosts first, intersect with any existing host filter and
stop if the result is empty. Pass `[]zabbix.HostID` to `Get`, `GetMap` or `Count`.

## Role service access and HTTP items

Keep using `&zabbix.ServiceAccessTagInput{Tag: ""}` to clear a role's service
tag condition. A nil pointer preserves it. HTTP headers and query fields
preserve order, repeated names and empty values. Supply nonempty names.
Use `SelectPreprocessing: zabbix.Extend()` to inspect the existing steps.

```go
var extract = zabbix.ItemPreprocessingInput{
	Type: zabbix.PreprocessingTypeJSONPath, Params: new("$.value"),
	OnFailure: zabbix.PreprocessingDiscard(),
}

func sample(id zabbix.ItemID) zabbix.HistoryPushParams {
	return zabbix.HistoryPushParams{Target: zabbix.ByItemID(id), Value: json.RawMessage("42")}
}
```

- Replace `ErrorHandler` and `ErrorHandlerParams` with `OnFailure` where the step
  supports it. Other choices are `PreprocessingServerError()`, `PreprocessingFallback("")`
  and `PreprocessingError("invalid input")`. A supplied list replaces every step.
  Discovery rules use `DiscoveryPreprocessingInput` with a narrower set of types.
- For `History().Push` choose `ByItemID` or `ByHostKey(technicalHost, key)`
  as the target. Supply `Clock` in Unix seconds when using `NS`. Check the
  batch error and every returned row's `Error`. Keep rejection text out of logs.

## Events, actions and service levels

```go
func acknowledge(id zabbix.EventID) zabbix.EventAcknowledgeParams {
	return zabbix.EventAcknowledgeParams{
		EventIDs: []zabbix.EventID{id}, Acknowledged: new(true), Message: new("Investigating"),
	}
}

func notify(id zabbix.UserID) zabbix.ActionOperationInput {
	return zabbix.ActionOperationInput{
		Operation: zabbix.SendMessage{Users: []zabbix.UserRef{{UserID: id}}},
	}
}

var maintenance = zabbix.MaintenancePeriodInput{
	Schedule: zabbix.WeeklyMaintenance{
		Days: zabbix.WeekdaysMonday | zabbix.WeekdaysWednesday, StartTime: new(0),
	},
	Period: new(3600),
}
```

- Remove the `Action` bit mask. `Action()` derives it from the requested effects.
  `Acknowledged: new(false)` revokes acknowledgement. `SuppressUntil: new(int64(0))`
  suppresses indefinitely. Use `Unsuppress` to lift suppression. `CauseEventID`
  makes the event a symptom and `MakeCause` promotes it.
- Choose one `Operation` per action step. Alternatives include `RunScript`,
  `ChangeHostGroups`, `ChangeTemplates`, `ChangeHostTags` and `HostOperationAdd`.
  Use `ActionRecoveryOperationInput` or `ActionUpdateOperationInput` for those
  phases, including `Operation: zabbix.NotifyParticipants{}`.
- Choose `OneTimeMaintenance`, `DailyMaintenance`, `WeeklyMaintenance`,
  `MonthlyMaintenanceByDay` or `MonthlyMaintenanceByWeekday` as the schedule.
  `StartDate` is Unix seconds. `StartTime` counts seconds from server midnight.
- In correlation writes use `CorrelationConditionType` and
  `CorrelationOperationType`. For `CorrelationNewEventHostGroup` supply
  `GroupID`. Custom formulas require a distinct uppercase `FormulaID` on
  every condition. Omit `Operations` on an update to keep the stored list.
  A replacement must contain at least one operation and can close each side
  of the pair once. Read group references from `CorrelationCondition.GroupID`.
- Use `ServiceAlgorithm` for service status calculation and `Severity` for a
  rule's `NewStatus`. Provide `SLAPeriod` and an explicit `EffectiveDate` on SLA
  creation. Schedule offsets are seconds within a week. Excluded downtimes
  use Unix timestamps.
- On 8.0 give a CEP rule a name and sort order. Match the `CEPWindowType` to
  its operations. Give each operation a distinct sort order, a `CEPWhen` in
  `ExecuteWhen` and a `CEPEffectType` in `Type` with the corresponding payload.

## Access, delivery and visualization

| Area | How to migrate |
| --- | --- |
| User groups | Use `UserGroupRightInput[HostGroupID]` or `UserGroupRightInput[TemplateGroupID]`. `PermissionDeny` applies to group rights. Map and dashboard sharing accept `PermissionRead` or `PermissionReadWrite`. |
| Media and reports | Set `MediaTypeCreateParams.Type` to a channel such as `MediaChannelEmail`. Set `MediaMessageTemplateInput.EventSource` to a source such as `EventSourceTrigger`. Set `Cycle: new(zabbix.ReportCycleWeekly)` together with a nonzero weekday mask. |
| Maps | Replace `ElementType` and `Elements` with `Target: zabbix.HostRef{HostID: id}`, `HostGroupRef`, `MapRef`, `MapTriggers` or `MapImage{}`. Supply `IconIDOff`. Use the same `MapElementID` for a new element and its link endpoints. |
| Widgets and graphs | Match a `WidgetFieldType` to its JSON value. For a new graph item supply `ItemID` and color. Identify an existing row by `GItemID` of type `*GraphItemID`. |
| Configuration and charts | Use resource-specific slices in export options. A `ChartRequest` takes `[]ItemID` or a `GraphID`. Continue to authenticate the web session separately. |

Keep read models separate from mutation inputs. For example, to grant access
to one group and place a host on a map, build the following inputs. A supplied
rights list replaces the existing list, so include every right to retain.

```go
func readGroup(id zabbix.HostGroupID) zabbix.UserGroupRightInput[zabbix.HostGroupID] {
	return zabbix.UserGroupRightInput[zabbix.HostGroupID]{ID: id, Permission: zabbix.PermissionRead}
}

func node(id zabbix.HostID, icon zabbix.ImageID) zabbix.MapElementInput {
	return zabbix.MapElementInput{
		Target: zabbix.HostRef{HostID: id}, IconIDOff: icon, SelementID: new(zabbix.MapElementID("left")),
	}
}
```

## Trigger items and traffic bindings

`client.Event().TriggerItems(ctx, id)` returns the event ID, trigger ID and
all selected items. Handle `ErrTriggerUnavailable` for inaccessible resources
or other event sources. Your application chooses the relevant items and
authorizes the endpoints. Change metric interfaces and fakes to take `HostID`
for `Items` and `ItemID` for `Item`. Use those types in `TrafficQuery` too.
Custom `TrafficSource` implementations should set `MonitoredItem.Units` to
`RateUnitBitsPerSecond` or `RateUnitBytesPerSecond` and return the observed
`State`. `ReadTraffic` requires the normal state `"0"`. A missing state now
returns `MetricErrorUnavailable` before fetching samples.

```go
func sampleable(ctx context.Context, client *zabbix.Client, host zabbix.HostID, item zabbix.ItemID) (bool, error) {
	rows, err := client.Metrics().ResolveRateBindings(ctx, []zabbix.RateBinding{
		{HostID: host, ItemID: item},
	})
	if err != nil {
		return false, err
	}
	return rows[0].Sampleable, rows[0].Err
}
```

`ResolveRateBindings` checks up to 64 pairs without fetching samples. Results
preserve input order and duplicates. A shared failure discards the results.
Check each `Err` before using `Host` and `Item`. A valid binding can have
`Sampleable == false`. Use `TrafficBatch` for the actual series. See the
[consumer examples](example_migration_test.go).

## Read monitoring evidence

```go
func evidence(ctx context.Context, client *zabbix.Client, from, till int64) (zabbix.Observation, error) {
	return client.Metrics().Observe(ctx, zabbix.ObservationQuery{
		HostID: "10084", ItemIDs: []zabbix.ItemID{"42001", "42002", "42003"},
		From: from, Till: till,
	})
}
```

## Changes in failure handling

- In login fixtures, return a positive decimal `userid` with `sessionid` when
  requesting user data. Invalid user data leaves the current credentials in
  place. Chart responses no longer update the web session. Renew it explicitly.
- Check the result of each scoped read before using any row. Duplicate fields
  can invalidate the scope of an entire lookup. For SLA reports, match columns
  to the returned `ServiceIDs`. A result can contain fewer visible services
  or list them in a different order.
- Return decimal rates and Unix seconds from custom traffic sources. A
  nonzero rate too small to represent becomes missing data. Trends use
  UTC hour boundaries and weight repeated hours by observation count.

## Verify the upgrade

Run `go test ./...` and `go test -race ./...` in the consumer. Exercise nil
and allocated empty slices separately, especially on replacement writes.
Check fixtures for duplicate keys or conflicting IDs in keyed responses.
Treat protocol errors after writes as potentially ambiguous and reconcile
before retrying. Reserve `Client.Call` for explicit raw protocol extensions.

# Earlier migrations

The following sections document previous releases. Their code examples use
the API of each indicated release. Use the [current guide](#migrating-from-v070)
when updating an application to the current SDK.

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
| `ItemPrototypeGetParams.GroupIDs` and `ItemPrototypeCountParams.GroupIDs` | Removed. Resolve host IDs with `Host().Get` first. See the [migration below](#item-prototypes-by-host-group-in-v070). |
| `DiscoveryRule.LLDRuleOverrides` and `DiscoveryRulePrototype.LLDRuleOverrides` | The Go names stay the same. The JSON key is `overrides`. Update stored JSON and fixtures that used `lld_rule_overrides`. |
| `HostInterface().Create/Update/Delete/MassAdd/MassRemove/ReplaceHostInterfaces` | 7.4 only. On 8.0 supply interfaces during host creation or replace the complete set on the host. |
| `TriggerGetParams.MinSeverity` and `TriggerCountParams.MinSeverity` as `int` | Use `*Severity`. Omit with `nil`, or use `new(SeverityNotClassified)` to include zero. |
| `MaxRepetitions` as `*int` in SNMP create/update details | Use `new("10")`. 8.0 also supports macros and `Retries`. |
| `Session.MFAID` as `int` | Use its decimal string. A returned `"0"` means no MFA. |
| `MapUser.Permission` and `MapUserGroup.Permission` as `string` | Use `json.Number.String()` for the decimal text. The frontend can send numbers or strings. |
| Positional literals of SDK structs | Use named fields. New selectors and read properties change struct layouts. |
| Raw calls to 7.4 `massupdate` | Typed `MassUpdate` exists only on 7.4 for hosts, host groups, templates and template groups. On 8.0 select an explicit update or link operation. |

## Item prototypes by host group in v0.7.0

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

## Interface replacement on 8.0 in v0.7.0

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

## Role service access and HTTP items in the 7.4 contract API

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
