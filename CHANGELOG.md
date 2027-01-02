# Changelog

## v0.14.0 - 2027-01-02

- Use `Observation.AssessCoverage` to inspect latest sample times and visible trigger dependencies. Pass a reference time and positive age limit. See disabled items, maintenance and shared dependencies separately.
- Use `Observation.Incidents` to distinguish open problems, visible recoveries, recovery references and unknown states. Preserve changes between reads, missing timestamp precision and unpaired OK events. Neither method calls Zabbix.
- Reject incomplete or unsupported problem overlap windows and self-referencing cause changes before sending a request. Ordinary event timestamps still accept a single bound.
- Check unsigned trend maxima for exact integrality and uint64 range before rate conversion. Fractional averages remain valid. See the [migration guide](MIGRATION.md).

## v0.13.0 - 2027-01-01

- Match one host's visible SNMP endpoints by IP, check an observed item against its IF-MIB binding and verify the direct discovery rule, prototype and template of an item.
- Set `TrafficQuery.ExpectedInterface` to reject a changed interface before reading samples. Check `TrafficSeries.LatestInvalid` independently of period coverage. Use keyed struct literals and review the [migration guide](MIGRATION.md).
- Keep the newest eligible history samples in stable order. Validate unsigned rates before counting them. Reject unexpected IDs in shared reads and conflicting trigger recovery evidence.
- Reject unusable generated API tokens atomically. Scope `ErrWriteUnconfirmed` to the current typed mutation while preserving diagnostic matches for other causes.

## v0.12.0 - 2027-01-01

- **Breaking.** Replace positional metric reads and boolean return values with query and result types. Migrate custom readers and typed metric values using the [migration guide](MIGRATION.md).
- Resolve inbound, outbound and operational status candidates by host and ifIndex in one request. Parse IF-MIB keys, sample times and rates independently of a client.
- Reject ambiguous search identities, oversized search responses, conflicting shared trigger dependencies and inconsistent event identities. Validate the timestamp range before window filtering.
- Correct the median cadence for even interval counts. A gap may now mark a series incomplete even when the observed peak is unchanged.

## v0.11.1 - 2026-12-27

- Adopt go-standards v1.4.0 to verify module isolation and architecture coverage. No changes to Zabbix requests, permissions or supported protocol versions.

## v0.11.0 - 2026-12-26

- Raise the minimum Go version to 1.27.0. Use the same baseline for CI, examples and go-standards v1.3.0 checks.
- Keep both Zabbix server lines and the v0.10.0 SDK API. See the [migration guide](MIGRATION.md).

## v0.10.0 - 2026-12-26

- Distinguish request stages and mark unconfirmed typed mutations while preserving error causes. Emit a bounded debug event on RPC completion.
- Reject conflicting monitoring identities and malformed sample timestamps. Preserve the newest sample across searches and distinguish future clocks from unsampled items.
- Filter direct metric reads to their inclusive windows after validating ownership. Retain the original truncation signal and expose individual observation coverage flags. Review [caller changes](MIGRATION.md) for the expanded public structs.
- Wait for PostgreSQL to accept TCP connections in the disposable integration stack so the temporary initialization process cannot signal readiness.

## v0.9.0 - 2026-12-26

- Add bounded `Metrics.Observe` for item ownership, latest samples, triggers, unresolved problems and window events.
- Require monitoring and maintenance flags in custom traffic sources. Use history at partial-hour boundaries and report missing, truncated and invalid data independently.
- Reject merged interface sets with a blank selected address or no unique default for a represented type before writing.

## v0.8.0 - 2026-12-25

- **Breaking**. Use resource-specific IDs, keyed maps and receipts. Build projections, exact filters and text searches with typed values. See the [migration guide](MIGRATION.md).
- Model host monitoring, SNMP, collection, history targets, event actions, schedules, access rights and map elements with dedicated write inputs.
- Reject conflicting keyed results, token identities and history push outcomes. Preserve explicit empty selections and replacement lists.
- Add scoped prototype lookup, rate binding checks and trigger item lookup. Traffic reads require a known normal item state.
- Preserve active credentials during failed login cleanup and isolate chart cookies. Reject ambiguous interface snapshots, script outcomes, import reports, SLA columns and metric ownership.
- Preserve observed zero rates, order equal-second history stably and combine repeated trend hours by count. Discard invalid rates and off-hour trend points.
- Check public signatures, resource key types and count-capable selectors across both API lines. Verify generated declarations and compile the documented examples in an independent module during `make check`.

## v0.7.0 - 2026-12-25

- **Breaking** — select Zabbix 7.4 or 8.0 at construction, or use `Dial`. See the [migration guide](MIGRATION.md) for verified replacements, SNMP values, permissions and severity filters.
- Cover 241 distinct public methods across the two API references. Add version checks, typed APM and CEP operations, device and server information, JSON history, import reports, web scenarios and batch changes.
- **Breaking** — remove ineffective item prototype group filters. API cookies require explicit `WithAPICookieJar`. Isolate anonymous calls and clear revoked sessions during overlapping logins.
- Verify readable SNMP settings and report unverified secret names. Correct discovery overrides, CEP provenance, heartbeat projections, history push receipts and empty APM selections.
- Reduce `Metrics.History` allocations by decoding the requested fields into compact rows. Preserve numeric Elasticsearch values and the 12,001st sample.
- Exercise 7.4.16 and 8.0.1 independently. Add an OTLP and ClickHouse fixture and an isolated integration with the official MCP server and a read-only Codex example.

## v0.6.0 - 2026-12-25

- **Breaking** — replace pointer service types with value namespace handles and `Metrics`. Return `IDReceipt` or `FieldReceipt` for acknowledged writes and only an error for boolean success. See the [migration table](MIGRATION.md).
- Introduce named domain values, typed task requests, media recipients, configuration rules and explicit raw JSON for dynamic fields. Keep the existing query syntax.
- Add `HostInterface().ReplaceVerified` with preflight and readback, and `Metrics().TrafficBatch` with ordered individual results and shared lookups.
- Reject ambiguous RPC envelopes and mismatched script results. Keep composite calls on one credential generation. Correct keyword item search and normalize SQL and Elasticsearch metric shapes.
- Reduce allocations in query encoding, history bucketing and weighted trend aggregation. Add offline benchmarks and disposable PostgreSQL round trips.
- Sync development checks with go-standards v1.2.0 while keeping the SDK standard-library-only.
- Web logout now isolates response cookies until revocation succeeds. A failed logout preserves the current session for a retry.

## v0.5.0 - 2026-11-16

- Unify error definitions around `XxxError` types, typed authentication/metric/web constants, `ValidationError`, `HTTPStatusError` and fully prefixed `ErrorKind*` values; replace `AsAPIError` with standard-library `errors.AsType` and normalize SDK error text.
- Rename `Client.Monitoring()` to `Client.Metrics()`, `MonitoringService` to `MetricsService`, `MonitoringLookup` to `MetricLookup`, and `ErrMonitoring*` errors to typed `MetricError*` constants; group metric queries under `metrics_*` and traffic composition under `traffic.go`, without compatibility aliases.

## v0.4.0 - 2026-11-16

- Rename the web chart API to `WebClient`, `WebOptions` and `NewWebClient`, with `ErrWeb*` errors and matching source/test names. Remove the former `Frontend*` names without compatibility aliases; see MIGRATION.md.

## v0.3.0 - 2026-11-12

- Move bounded host/item queries and traffic processing from go-admin into `Client.Monitoring` and `ReadTraffic`, preserving units, gaps, peaks and partial-data signals.
- Add a separate Zabbix 7.4 frontend client for real cookie login, fixed-period item/graph PNGs and session logout, with bounded image validation.
- Bound long trend plots, return errors for zero-client requests, and add migration fixtures, executable examples and frontend fuzz/lifecycle regressions.

## v0.2.0 - 2026-11-11

- Adopt the published go-standards v1.0.2 lint, formatting, architecture and make gates without adding runtime dependencies.
- Require Go 1.26 or later and verify both supported Go release lines in CI, including disposable Zabbix 7.4 round trips.
- Rename User.TsProvisioned to User.TSProvisioned; the ts_provisioned wire key and caller-owned transport behavior are unchanged.

## v0.1.0

- First tagged Zabbix 7.4 JSON-RPC SDK release with typed query and mutation contracts.
