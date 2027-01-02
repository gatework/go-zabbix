# Device, circuit and alert monitoring

`Client.Metrics()` owns device/item lookup, bounded history and trends, and
traffic normalization. `WebClient` owns signed web sessions and PNG retrieval.
Both live in go-zabbix and depend only on the standard library. Applications own
their database records, permissions, circuit endpoints and notification delivery.

## Bind the physical interface

For a known host and ifIndex, `Metrics().InterfaceItems(ctx, hostID, ifIndex)`
issues one `item.get` with five exact keys. This avoids scanning the first 200
matches on a large switch. `ParseInterfaceItemKey` recognizes the same keys.

| Role | Template keys for ifIndex 7 | Eligible storage |
| --- | --- | --- |
| Inbound | `net.if.in[ifInOctets.7]`, `net.if.in[ifHCInOctets.7]` | Numeric bps or Bps |
| Outbound | `net.if.out[ifOutOctets.7]`, `net.if.out[ifHCOutOctets.7]` | Numeric bps or Bps |
| OperStatus | `net.if.status[ifOperStatus.7]` | Unsigned, no units |

The three lists contain visible candidates, including disabled and unsupported
items. Both counter widths can coexist. A conflicting owner, repeated ID or
key, incompatible unit or value type fails the whole read. An empty list can
also mean a missing permission or a different template. Use `IsRateFor` and
`ResolveRateBindings` before sampling a selected rate. Both require positive
decimal host and item IDs without leading zeros. `RateUnit.ParseBPS`
preserves observed zero and rejects unknown units, overflow and invalid
decimals. `Item.LatestSampleTime` distinguishes an absent observation from an
invalid timestamp and retains nanoseconds in UTC.

For SNMP address matching, the discovery source and a readback of a
selected rate or operational status, see [Interface evidence](interface-evidence.md).
`Observation.InterfaceSample` checks an `InterfaceBinding` against the
observation without another RPC. A zero `OperStatus` means no status sample.
The IF-MIB value `OperStatusUnknown` is a reported observation.

For free-text discovery, search `Metrics().Hosts(ctx, keyword)`, then
`Metrics().Items(ctx, hostID, interfaceKeyword)`. Persist the selected host ID
and inbound/outbound item IDs along with the application's interface label.
`HostInterface` is an SNMP/agent access endpoint, not an Ethernet port. Item names
and SNMP ifIndex alone are not stable identities; revalidate ownership after
discovery or configuration changes. `Traffic` revalidates host and item identity
on each read, including enabled status, numeric type, units and unsupported state.
Keep the parsed `InterfaceItemKey` alongside the IDs to detect changes to
the selected counter when [fetching a period](#fetch-a-period).

For a saved set of endpoints, `Metrics().ResolveRateBindings(ctx, pairs)`
accepts up to 64 `RateBinding` pairs. It performs at most one host lookup
and one item lookup, with no sample requests. Handle the batch error first,
then each result's `Err`. Results retain the original order and repeated pairs.
An unsupported item can have a valid binding and `Sampleable == false`.
Keep the binding and decide how to report the temporary gap in the application.
An unrequested host or item ID invalidates the shared lookup with
`MetricErrorInvalidData`. The item lookup covers only bindings whose host
was found. A missing or duplicate requested identity affects only its bindings.

CPU, memory, availability and interface status use the existing typed `Host`,
`Item`, `History`, `Problem` and `Trigger` APIs. The higher-level `Metrics`
rate helpers deliberately accept only numeric `bps` and `Bps` items. Counters
must already be preprocessed by Zabbix into rates; the SDK does not derive a
rate from an unlabelled cumulative counter.

A keyword on `Items` triggers one search on `name` and another on `key_`.
Each request keeps the exact host, enabled status, numeric type and unit
constraints. In 7.4 [searchByAny also affects exact filters](https://github.com/zabbix/zabbix/blob/0de072729e7e8dffd72f4176ee019ef0efade637/ui/include/classes/api/CApiService.php#L958-L968).
The SDK keeps up to 201 candidates from each branch, verifies the bindings,
deduplicates by item ID and sorts by name then numeric ID before returning
up to 200. `HasMore` reports a further eligible item in the merged candidates.
A failed branch fails the search. A blank keyword uses one request.
Conflicting host IDs, keys, units or value types for the same ID invalidate
the search, even if filtering would remove the later row. Monitoring state
follows the later lookup. The newest sample by seconds and nanoseconds wins,
with ties resolved in favor of the later lookup.

## Inspect a port before and after a change

`Metrics().Observe(ctx, ObservationQuery{...})` accepts one positive host ID
and up to 64 distinct positive item IDs. Empty selection performs no I/O.
A missing or foreign item, conflicting identity, invalid trigger state,
missing or invalid alert severity or changed credential generation discards
the result. The operation makes up to five requests.

1. `host.get` and `item.get` read the monitoring and maintenance flags, item
   status and support state, key, tags, discovery metadata, master item,
   SNMP OID, last value and its seconds and nanoseconds. Returned items
   follow input order. Inspect the discovery rule's host, template and
   discovery status when correlating an interface after rediscovery.
2. `trigger.get` selects triggers containing a requested item. Inspect the
   other expression items for cross-host dependencies. An empty trigger
   set skips both alert calls.
3. `problem.get` requests unresolved problems, including older incidents.
   `event.get` uses the inclusive `From` and `Till` Unix seconds. An event
   can have recovered before the query. Each list of triggers, problems or
   events is capped at 200 with one extra row to detect `Partial`.

An open problem and an event with the same ID must identify the same
trigger, occurrence time and problem value. Severity can change between
requests. Acknowledgement and suppression flags accept `"0"` or `"1"` when
reported. An omitted flag stays unknown. A problem can recover between reads.
Its recovery ID must identify a separate event. When both events are present,
the recovery must be an OK event for the same trigger at or after the problem.
The check includes the probe and compares nanoseconds when both are available.
A recovery outside the window or beyond the returned rows needs no extra RPC.
Several problems on the same trigger can share one recovery ID. A single
`r_eventid` cannot belong to different triggers, even outside the window.
Global correlation records its initiating event separately as `c_eventid`.
See the [7.4 close operation](https://github.com/zabbix/zabbix/blob/7.4.16/src/zabbix_server/events/events.c#L1225-L1238)
and [8.0 recovery records](https://github.com/zabbix/zabbix/blob/8.0.1/src/zabbix_server/cep/cep_db.c#L419-L429).

Inspect `Observation.Truncation()` for trigger, problem and event limits
in that order. `Coverage.AlertScopeIncomplete` indicates that only the retained
triggers were queried for problems and events. The alert lists can each fit
within their own limits and still omit incidents for discarded triggers.
`Partial` remains the union of all three truncation flags.

Visible evidence depends on API permissions. Missing triggers or no open
problems alone cannot prove a link is healthy. Requests are sequential
and do not form a point-in-time snapshot. Compare each `LastClock` and
`LastNS` to the readback time and a freshness limit. Poll with an application
deadline when waiting for the next collection. Keep polling read-only.

## Find problems active during a past interval

A problem might open before a maintenance window and recover after it.
It can be absent from both the current open problems and the events created
during that window. Use the [compiled example](../example_event_window_test.go)
to query `Event().Get` with `Value: []int{1}`, the relevant trigger IDs and
both `ProblemTimeFrom` and `ProblemTimeTill`. This selects problems that
started by the end of the interval and either remain open or recovered at
or after its start. Both endpoints count. Keep `TimeFrom` and `TimeTill`
unset unless the event's own timestamp must also match.

Use inclusive Unix seconds from 0 through 2147483647 in chronological order.
The defaults select triggers (source 0, object 0). For services, set
`Source: new(zabbix.EventSourceService)` and `Object: new(6)`.
`Get`, `GetMap`, `Count`, `GroupByObject` and `CountByObject` reject a lone
problem time bound, an invalid range or an incompatible pair before sending
the request. Ordinary event timestamp filters still accept one bound.
See the [API contracts](api-contracts.md#protocol-details).

## Fetch a period

```go
series, err := client.Metrics().Traffic(ctx, zabbix.TrafficQuery{
    HostID: "10084", ItemID: "42001",
    From: from.Unix(), Till: till.Unix(), UseTrends: false,
    ExpectedInterface: zabbix.InterfaceItemKey{
        IfIndex: 7, Role: zabbix.InterfaceItemInbound, HighCapacity: true,
    },
})
```

This query requires the live key `net.if.in[ifHCInOctets.7]`. An invalid
expectation, including an operational status role, returns
`MetricErrorInvalidQuery` before any lookup. A different ifIndex, direction
or counter width returns `MetricErrorUnavailable` before reading samples.
The zero `ExpectedInterface` keeps the generic rate lookup. The same rules
apply to `TrafficBatch` and to `ReadTraffic` with a custom source.

Keep `from` and `till` fixed for the complete operation. Timestamps in the SDK
are Unix seconds; go-admin converts them to milliseconds at its HTTP DTO boundary.
`ReadTraffic(ctx, source, query)` accepts a small `TrafficSource` interface for
applications that need their own configuration or error mapping around the SDK.
Use `HostID` and `ItemID` in that interface. Supply `RateUnitBitsPerSecond`
or `RateUnitBytesPerSecond` and the actual Zabbix `State` on each
`MonitoredItem`. A missing state or a state other than `"0"` prevents sampling.
`MonitoredHost.Collecting()` requires an enabled host and either no maintenance
or maintenance with data collection. Custom sources must supply those flags.
Eligibility alone gives no information about sample age.

| Operation | Bound and meaning |
| --- | --- |
| Hosts | 50 records; a 51st detects `HasMore` |
| Items | 200 records; a 201st detects `HasMore` |
| History | 12,001 received samples; over 12,000 means `HistoryResult.Truncated` |
| Trends | 201 received hourly aggregates; over 200 means `TrendResult.Truncated` |
| Plot | At most 720 points; missing/invalid values remain nil |

`Bps` values are multiplied by eight. Accept decimal rates, including scientific
notation. Negative, non-finite or unrepresentable observations are missing
evidence. An observed zero remains zero. History buckets preserve the order
of samples from the same second. They average observations and insert gap
markers using the larger of five minutes and three times the median cadence.
Only positive intervals contribute. With an even count, the median is the
mean of the two middle intervals, including any fractional second.

A `UseTrends` query reads complete UTC hours from `trend.get` and each
partial hour from `history.get`. A window with no complete hour makes one
history request. For an inclusive range of 3500 through 7300 Unix seconds,
the single complete hour covers 3600 through 7199. History supplies 3500
through 3599 and 7200 through 7300. A peak outside the window cannot leak in.
An unavailable boundary history leaves a visible gap.

Trend points require whole UTC hours, positive counts and an average no
higher than the maximum. The plot uses
`value_avg` weighted by observation count, including repeated hours. The peak
uses `value_max` before downsampling and includes the truncation probe.
For unsigned items, a maximum must represent an exact integer in the
`uint64` range. Decimal and exponent forms such as `20.0` and `2e1` are
valid. A fractional or overflowing maximum invalidates that row, leaves
the period partial and cannot set the peak. Other valid hours still count.
Validation precedes conversion to `float64`, so very large displayed rates
can still be rounded. Averages may be fractional for either storage type.
Both readers check item ownership and timestamps across the entire response,
including rows outside the requested window and beyond the probe. Direct
`Metrics.History` and `Metrics.Trends` return only rows within the inclusive
window. The truncation flag uses the original response count.
`Metrics.History` returns the newest 12,001 eligible samples in descending
time order even if the response was unordered. Samples within the same
second retain their relative order, including at the probe boundary.

`Partial` means the received observations cannot prove the complete period's
peak. Its independent causes are `Truncated` (server limit exceeded),
`Invalid` (invalid rate or aggregate) and `Missing` (empty interval, missing
hour or history gap). `SampleCount` counts valid history rows and hourly
aggregates, with the underlying aggregate count used for weighting.
`trend.get` does not support sorting, so a truncated result cannot be
called the newest 201 hours. Use the lower-level typed queries to partition
longer windows when a complete export is required.

`CurrentBPS` uses the item's last observation only when it is at most five
minutes old relative to `Till`. If that observation has an invalid rate,
`CurrentBPS` stays nil and `LatestInvalid` is true. Its optional JSON field
`latest_invalid` is omitted when false. Only period observations contribute
to `Invalid` and `Partial`. An invalid history value or trend aggregate still
marks the period as incomplete.
`InterfaceSample`, `CurrentBPS` and traffic history require raw unsigned values to be
decimal integers within the `uint64` range. Float items accept decimal
fractions and scientific notation.
`LastSampleAt` is retained for older samples, and `Stale` reports known old data.
An absent or zero last clock means unsampled. Nonempty invalid clocks,
nanoseconds outside 0–999999999 and nanoseconds without a clock invalidate
the read. `MonitoredItem.LastNS` preserves subsecond ordering. A sample after
`Till` sets `Future` and supplies no current value. Historical queries can
legitimately have newer observations. Latest-sample age and period coverage
are independent. `SampleCount == 0`
means no valid received rate observations. On a sample-fetch failure, a series
may retain validated identity/latest-sample metadata; always handle the error.

## Read several series together

`Metrics().TrafficBatch(ctx, queries)` accepts up to 64 entries, including
duplicates. An empty input returns a non-nil empty slice without an RPC.
See the [four-series example](../example_migration_test.go).

1. Build the list from authorized bindings and remember the direction of each
   entry. For IF-MIB bindings, supply the saved key in `ExpectedInterface`.
2. One `host.get` and one `item.get` resolve the distinct eligible IDs. The SDK
   checks that each item belongs to its requested host. Each distinct valid
   query then uses one bounded history read or a trend read with up to two
   boundary history reads. Four independent history series need up to six
   RPCs. Four mixed series need up to fourteen. At most four sample requests run
   concurrently per batch. Different windows, modes or interface expectations
   identify distinct queries.
3. Check the returned error first. A shared lookup failure, cancellation or
   credential change discards the batch. The SDK pins a credential generation
   for the operation, including single-series `Traffic`. A custom `TrafficSource`
   must provide its own credential consistency.
4. In input order, inspect `results[i].Err` before using `results[i].Series`.
   Invalid input, missing items and sample failures affect the corresponding
   entries. Other curves remain available. Repeated queries share the network
   read and get independent copies of mutable data. A failed curve has no
   implied zero rate.

The [storage contracts](api-7.4-contracts.md#history-and-trend-storage) describe
the SQL and Elasticsearch response shapes and their different test coverage.

## Attach the Zabbix image to an alert

1. Resolve the event with `Event().TriggerItems(ctx, eventID)`. Handle
   `ErrTriggerUnavailable` if the caller cannot see the event or trigger, or
   the event has another source. Use the application's circuit bindings to
   choose the inbound and outbound pair from the returned items.
2. Enforce the application's device/circuit permissions and validate that each
   selected item belongs to the expected host. Fix the image window around the
   event timestamp, for example the preceding hour. A future post-event window
   requires the application to delay the attachment job until data exists.
3. Use `WebClient.Login` with a GUI-enabled account, or supply a genuine signed
   CookieJar obtained by an external SSO/MFA flow. API tokens cannot substitute
   for web-session cookies.
4. Call `WebClient.Chart` with both item IDs and the fixed `From`/`To` window,
   or use `GraphID` for an existing configured graph. Send the returned PNG bytes
   as an attachment through the application's notification adapter.
5. Keep event deduplication, retries, delivery records and failed-image policy
   in the application. Never report an image-fetch failure as an observed zero
   rate. The SDK neither sends messages nor marks alerts delivered.

Reuse a `WebClient` across a notification worker's requests. It does not store
passwords or retry login automatically. On authentication failure, the worker
can explicitly renew the session and retry the **same** fixed window. On
shutdown, call `Logout` with a fresh bounded context; `ClearSession` only forgets
local cookies. See [the frontend contract](web-7.4-contracts.md) for timezone,
SSO/MFA and image-validation limits.

## go-admin ownership

go-admin's provider keeps environment configuration, HTTPS policy, shared
transport ownership, request budgets and mapping SDK errors to application
errors. Circuit services retain DataScope, A/Z endpoints, period selection and
the existing UI JSON shape. Query construction, truncation, rate conversion,
gap detection and peak calculation belong exclusively to go-zabbix.

The frozen `testdata/traffic_go_admin.json` was produced by go-admin commit
`2d9198625edccc4fb8f2812f26c891c4654bf225` before its algorithms were removed.
It covers 16 combinations of history/trend, bps/Bps and 1h/6h/24h/7d periods.
Do not regenerate it from the replacement implementation. Longer-window
bounding is an intentional extension tested separately.
