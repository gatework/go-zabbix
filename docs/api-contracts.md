# Zabbix API contracts

The public inventory uses the [7.4 reference](https://www.zabbix.com/documentation/7.4/en/manual/api/reference)
and [8.0 reference](https://www.zabbix.com/documentation/8.0/en/manual/api/reference).
Check the [8.0 API changes](https://www.zabbix.com/documentation/8.0/en/manual/api/changes)
and the corresponding frontend service in [7.4.16](https://github.com/zabbix/zabbix/tree/7.4.16/ui/include/classes/api/services)
or [8.0.1](https://github.com/zabbix/zabbix/tree/8.0.1/ui/include/classes/api/services)
when revising a contract. Internal frontend methods such as `device.init`
and `device.onboard` are outside the public inventory.

| API line | Fixture | Namespaces | Public methods | Get methods |
| --- | --- | ---: | ---: | ---: |
| `Version74` | 7.4.16 | 61 | 229 | 59 |
| `Version80` | 8.0.1 | 68 | 231 | 66 |

219 methods are shared. The union contains 241 methods. SDK helpers such as
`Count`, `GetMap` and `ReplaceVerified` do not count as separate server methods.

On both lines, `Metrics.InterfaceItems` uses `item.get` with a single host ID
and an array of exact `filter.key_` values. It adds no upstream operation.
[Integration coverage](../integration_interface_items_test.go) checks that
keys and hosts stay scoped even when another host has the same item key.

On 7.4 and 8.0, [interface evidence](interface-evidence.md) uses these
existing operations. [Fixture tests](../integration_interface_evidence_test.go)
cover the scoped reads.

| Helper | Contract |
| --- | --- |
| `HostInterface.MatchSNMP` | `hostinterface.get` filters by one host and SNMP type, requests five endpoint fields and probes for a 65th row. |
| `Metrics.DiscoverySource` | `item.get` selects the discovery data and rule. `itemprototype.get` checks the host owner and rule. Inherited objects also require the parent `discoveryrule.get`, parent `itemprototype.get` and a scoped `template.get`. |
| `Observation.InterfaceSample` | Local validation of a projected item from `Metrics.Observe`. No additional requests. |
| `Metrics.Traffic` and `TrafficBatch` | Optional key verification uses the existing item projection before `history.get` or `trend.get`. |

## Reading and maintaining the matrices

- [Methods](../testdata/contracts/methods.tsv) lists each method, API line,
  Go binding and named parameters in the primary method table. `@8` marks
  additions to shared methods. A dash denotes an empty cell. Array-of-ID
  arguments and properties inherited from an object page need no separate
  entry in the method table. `discoveryruleprototype.get` accepts
  `discoveryids` in the 7.4.16 implementation as well. Both pinned services
  implement `triggerprototype.get itemids` and `valuemap.get hostids` outside
  the corresponding manual tables. `itemprototype.get` lists
  `groupids` as a default option but never applies it. Use
  [GetByHostGroups](../MIGRATION.md#item-prototypes-by-host-group) for scoped reads.
- [Signatures](../testdata/contracts/signatures.tsv) records the Go method
  type for each server binding, including the receiver and variadic inputs.
  [Queries](../testdata/contracts/queries.tsv) records each Get method's key
  field, key type and count-capable selectors. These are independent test
  expectations. Review their changes alongside the API and migration guide.
- [Fields](../testdata/contracts/fields.tsv) groups explicit JSON tags of
  exported Go structs into shared and version-specific columns. Read objects,
  write inputs, filters and nested types have separate rows. A tag records the
  SDK representation. The server controls which fields are visible, required,
  writable or mutually exclusive. Embedded structs, custom encoding and
  free-form maps require checking the corresponding Go code as well.
- Update [IDs](../testdata/contracts/ids.tsv) when adding a new resource.
  `make generate` derives ID declarations and method availability from the
  tables. It uses the handwritten Get fields for selector capabilities and
  copies the names, types and JSON tags of the filters listed for each Count
  model. It writes only `ids_gen.go`, `methods.go`, `selectors_gen.go` and
  `counts_gen.go`. Conditional inputs, validation, decoders and workflows
  stay handwritten. `make check-generated` compares the files without writing.
- When adding a method, compare the manual against the service's public
  access rules, update the affected tables and record version differences
  in `parameters.go`. Run `make generate`. Add a request and response regression
  including a negative version check for new fields. `TestMethodMatrix`
  verifies availability, exported bindings, query arguments and selector
  registration in both directions, including the filters exposed by `Count`.
  `TestQueryWireMatrix` invokes the exported `Get`, `Count` and `GetMap`
  bindings for each supported line and checks the method, request count,
  switches and result shape. It also rejects duplicate keys and conflicts
  with a returned row ID for every GetMap binding.
  `TestWireFieldMatrix` compares the checked-in tags with the
  Go declarations. `TestVersionedParameterMatrix` exercises the 7.4 guards for
  8.0-only parameters of shared methods. These tests run offline. They cannot detect upstream changes.
- For original 7.4 examples see the [read](api-7.4-contracts.md) and
  [mutation](api-7.4-mutations.md) snapshots. Use the current matrices for
  availability. See the [migration guide](../MIGRATION.md) for caller changes.

## Version boundaries

`New` and `NewWebClient` require a known line, including when targeting 7.4.
`Dial` calls `apiinfo.version` exactly once without a bearer token or cookies. It
accepts a numeric patch component in either supported line. Client construction
never tries another version after a rejected request. `Version.Supports` has
no network or authorization side effects. Unknown versions, removed methods
and known incompatible parameters have distinct sentinel errors.

| Scope | Methods or behavior |
| --- | --- |
| 7.4 only | `host.massupdate`, `hostgroup.massupdate`, `template.massupdate`, `templategroup.massupdate` |
| 7.4 only | `hostinterface.create`, `update`, `delete`, `massadd`, `massremove`, `replacehostinterfaces` in the same namespace |
| Both | `hostinterface.get`, host interface inputs on `host.create` and `host.update`, verified replacement, association add/remove and group propagation |
| 8.0 only | `apmlog.get`, `apmmetric.get`, `apmspan.get` and `apmtrace.get` |
| 8.0 only | `ceprule.get`, `create`, `update`, `delete` and `resettimewindows` in the same namespace |
| 8.0 only | `device.get`, `device.offboard` and the anonymous `serverinfo.get` |

No typed operation silently downgrades a write or emulates a removed method.
`ReplaceVerified` explicitly selects the appropriate operation before writing.
`Call` passes arbitrary methods and parameters through the shared transport.
It provides an escape hatch for extensions and unmodeled parameters. Dynamic
filter keys, nested data, permission checks and combinations of options still
need server validation.

## Protocol details

- Use `Fields` and `Extend` for projections. Only a `RelationSelection`
  also accepts `Count()`. Exact filters use `Scalar` or `Values`. Searches
  use `Text` or `Texts`. Nil slices omit optional lists and allocated empty
  slices send `[]`. Lists,
  keyed results and counts have distinct methods. Use `UserMacro().GetGlobal`
  for global macros, `Event().CountByObject` for grouped counts and `GetFields`
  for selected properties of singletons. `Relation[T]` distinguishes an omitted
  relation, an empty list and a count.
- A keyed row can omit its ID when the projection excludes it. If present,
  it must agree with the key. A duplicate or conflicting identity invalidates
  the whole map. Ambiguous token and history push outcomes are protocol
  errors. Check the server state before retrying a write. A typed mutation
  missing reliable acknowledgement or rejection after HTTP dispatch matches
  `ErrWriteUnconfirmed`. The method inventory and [stage tests](../request_stage_test.go)
  cover mutation classification. Raw extensions retain caller-defined semantics.
- In both [7.4.16](https://github.com/zabbix/zabbix/blob/7.4.16/ui/include/classes/api/services/CCorrelation.php#L470-L509)
  and [8.0.1](https://github.com/zabbix/zabbix/blob/8.0.1/ui/include/classes/api/services/CCorrelation.php#L470-L509)
  a new-event host group condition carries `groupid`. Correlation operations
  replace a nonempty set of distinct actions. The server evaluates custom
  expressions. The SDK checks the condition identities and operand shapes.
- The [7.4.16](https://github.com/zabbix/zabbix/blob/7.4.16/ui/include/classes/api/services/CEvent.php#L272-L303)
  and [8.0.1](https://github.com/zabbix/zabbix/blob/8.0.1/ui/include/classes/api/services/CEvent.php#L291-L322)
  implementations of `event.get` apply overlap filtering only with both
  `problem_time_from` and `problem_time_till` and a trigger or service
  source/object pair. To avoid a silently wider query, all five typed reads
  require both bounds in ascending order, allowing equality. The
  [7.4 timestamp validator](https://github.com/zabbix/zabbix/blob/7.4.16/ui/include/classes/validators/CApiInputValidator.php#L3396-L3413)
  and [8.0 timestamp validator](https://github.com/zabbix/zabbix/blob/8.0.1/ui/include/classes/validators/CApiInputValidator.php#L3456-L3473)
  limit them to 0 through 2147483647 Unix seconds. The
  [integration test](../integration_event_window_test.go) covers both endpoints.
- The rank checks in [7.4.16](https://github.com/zabbix/zabbix/blob/7.4.16/ui/include/events.inc.php#L829-L844)
  and [8.0.1](https://github.com/zabbix/zabbix/blob/8.0.1/ui/include/events.inc.php#L639-L654)
  can skip a self-reference while `event.acknowledge` returns the submitted
  IDs ([7.4 receipt](https://github.com/zabbix/zabbix/blob/7.4.16/ui/include/classes/api/services/CEvent.php#L1417),
  [8.0 receipt](https://github.com/zabbix/zabbix/blob/8.0.1/ui/include/classes/api/services/CEvent.php#L1390)).
  The SDK rejects the entire update before dispatch if any target is its
  own cause. Decimal IDs with different leading zeros compare equal.
- Composite reads pin the credential generation for the whole operation.
  `ItemPrototype().GetByHostGroups` resolves visible hosts before querying
  their prototypes. `Event().TriggerItems` checks the source before reading
  the trigger. `Metrics().ResolveRateBindings` checks host and item ownership
  without fetching samples. `Metrics().Observe` scopes each selected item to
  one host, validates trigger membership and bounds alert reads by trigger
  ID. Open problems include pre-existing incidents. Only events are time
  bounded. A duplicate identity or conflicting ownership
  field stops the sequence. The monitoring projection requests `lastclock`
  and `lastns` together on both lines. `Observation.Coverage` records each
  independent list limit and the scope of alert reads. Verified interface replacement checks each
  snapshot, including readable SNMP details. The caller retains
  application-level access checks and coordinates concurrent writers.
- On both lines, `user.login` with user data requires an unambiguous session
  and positive user ID. The SDK rejects duplicate script identities in
  grouped lookups and ambiguous execution outcomes. On 8.0 the import
  report preserves extension fields and rejects repeated report keys.
- [7.4 SLA reports](https://www.zabbix.com/documentation/7.4/en/manual/api/reference/sla/getsli)
  and [8.0 SLA reports](https://www.zabbix.com/documentation/8.0/en/manual/api/reference/sla/getsli)
  use service columns and period rows. Validate the visible subset in server
  order, non-overlapping periods, nonnegative durations and an SLI of
  `-1` or 0 through 100. Negative error budgets are valid. See the
  [response tests](../outcome_test.go).
- `selectOverrides` returns `overrides` on discovery rules and rule prototypes.
  The prototype `discover` flag supports explicit zero. `graph.get` tests for
  presence of `expandName`, so the SDK omits a false value. Grouped events
  lack event ID keys. `usergroup.get` does not apply `limitSelects`.
- On 8.0, `settings.get` can return `serverid` for `serverinfo.get`.
  `event.get` and `problem.get` expose `flags` and `cep_ruleid`. The latter
  also appears in selected suppression data and updates. Event updates
  include `details`. The 7.4 guards cover these projections, new theme names
  and the JSON bit in connector value-type masks.
- An explicit empty field list permits a singleton to return `[]` and the
  APM services to return one `[]` per matching record. The SDK preserves the
  number of matches and keeps the ordinary object checks for other queries.
- `ReplaceVerified` requires a nonblank selected address and exactly one
  default per represented interface type after merging retained settings.
  It compares all applicable non-secret SNMP fields, with
  retries on 8.0. It retains acknowledged IDs on readback failure and lists
  submitted secret names in `UnverifiedFields()`. Only readable settings
  participate in matching new interfaces when the server returns host IDs.
- The 8.0 additions include inherited tags, maintenance triggers and event
  names, proxy and APM permissions, telemetry query items, device access rules,
  certificate properties and configuration import reports. Sensitive values
  such as bind passwords and private keys belong to mutation inputs. Even
  read results may contain operational secrets. Log only selected metadata.
- Ordinary Zabbix IDs remain decimal strings. APM uses hexadecimal trace and
  span IDs. Pass Unix **seconds** for query bounds. Returned timestamps may be
  nanoseconds. `json.Number` preserves their precision. Empty attribute arrays
  decode to empty attribute sets. The APM methods require a configured backend
  and suitable permissions even when the API line supports them.
- `History().Get` keeps the original value text. 8.0 `maxValueSize` supports
  binary and JSON values. A nil pointer omits the limit (64 KiB server
  default), `new(HistoryValueSize(n))` requests 1–134217728 bytes and
  `new(FullHistoryValue)` explicitly sends null. The client response cap still
  applies. Truncated JSON may be incomplete. Check each `History().Push` result.
- Both [7.4.16](https://github.com/zabbix/zabbix/blob/7.4.16/ui/include/classes/api/services/CTrend.php#L147)
  and [8.0.1](https://github.com/zabbix/zabbix/blob/8.0.1/ui/include/classes/api/services/CTrend.php#L154)
  select trend storage by item type. The
  [8.0 Elasticsearch projection](https://github.com/zabbix/zabbix/blob/8.0.1/ui/include/classes/api/services/CTrend.php#L303-L317)
  also distinguishes unsigned extrema from floating-point averages. Traffic
  reads validate an unsigned maximum as an exact `uint64` before converting
  to a floating-point rate. Trend averages may contain fractions.
  [Traffic](monitoring.md) and [chart PNGs](web-7.4-contracts.md) remain
  separate from the [MCP tool profile](mcp.md).

## Verification

Use an isolated Go module (`GOWORK=off`) with Go 1.27.x, Bash, Docker
Compose v2 with `!reset` support, curl and the standard development tools.
Docker targets create their own databases. They perform destructive tests.
Never substitute a development or production database.

| Command | Evidence |
| --- | --- |
| `make check` | Generated file drift, formatting, module, vet, lint, architecture, shuffled race, vulnerability, build and integration compilation checks |
| `make integration` | Both `integration-74` and `integration-80` against PostgreSQL, including version discovery, selected relationships, persisted configuration, traffic, alert-related operations and PNGs |
| `make integration-apm` | Requires `shasum`, Python 3 and outbound HTTPS for pinned 8.0.1 schema scripts. Checks each SHA-256 before executing. Sends OTLP/HTTP through an OpenTelemetry Collector, then OTLP/gRPC to a Zabbix proxy and ClickHouse 26.8.76.5. Reads logs, metrics, spans and traces back through the frontend API. |
| `make integration-mcp` | Requires Python 3. Runs the official server in separate read and change profiles and checks actual data, permissions, approval responses, audit and persisted changes. |
| `make mcp-up`, `make mcp-codex`, `make mcp-down` | Optional [real Codex app-server test](mcp.md) for all seven read tools with isolated state |

See the [local verification record](verification.md) for results and image digests.
Linux amd64 CI runs the Docker suites with Go 1.27.x. The Codex smoke test is local.
The matrices describe API coverage. Live tests exercise selected scenarios.
External LDAP, SAML, MFA, enrolled devices and Elasticsearch are not provisioned
by these stacks. Their fixture coverage is separate from live verification.
For backend constraints see the [Zabbix 8.0 requirements](https://www.zabbix.com/documentation/8.0/en/manual/installation/requirements).
