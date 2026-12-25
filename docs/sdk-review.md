# Zabbix 7.4 SDK review

> Historical v0.6.0 snapshot. See the [current versioned contracts](api-contracts.md) for both API lines.

The review started from the v0.5.0 checkout with the local engineering and
web logout changes in place. The module remains a single standard-library
package with Go 1.26 as its minimum. See the [migration table](../MIGRATION.md)
before upgrading.

## Scope and ownership

| Surface | Inventory and checks |
| --- | --- |
| RPC client | 58 value namespace handles share one `*Client`. A separate `*WebClient` owns the frontend session. `Metrics` composes typed calls. |
| [Reads](api-7.4-contracts.md) | 52 collection Get methods, four singletons, 51 Count and 50 GetMap methods, plus the global macro variants. Query literals keep the current output, selector, filter and search syntax. |
| [Writes](api-7.4-mutations.md) | 132 rows cover 128 ID results, three field results and one boolean success. [Signature tests](../receipt_test.go) cross-check the namespace, method, context, input and result of every row. Configuration import and other special operations have separate tests. |
| [Monitoring](monitoring.md) | The SDK validates item bindings and computes rates, gaps and peaks. Applications authorize devices, order circuit endpoints and handle notifications. |
| [Frontend](web-7.4-contracts.md) | A separate session supplies signed cookies for fixed-window PNG retrieval. An API token authorizes RPC calls only. |

## Findings and changes

Priorities describe the original operational impact. The entries below link
to regression coverage for the implemented changes.

| Priority | Failure mode | Resolution and evidence |
| --- | --- | --- |
| P0 | A credential change between metadata lookup and sampling could combine identities. A pending login could also be mistaken for an installed credential. | [Authentication](../auth.go) tracks installed state separately. [Binding tests](../auth_binding_test.go) and [traffic tests](../traffic_batch_test.go) cover replacement, cancellation and retained in-flight write receipts. |
| P0 | Ordinary JSON struct decoding accepted duplicate or case-folded envelope fields. An ambiguous session ID could direct cleanup at the wrong session. | [Protocol decoding](../client_envelope.go) checks tracked fields and one complete response. [Tests](../client_envelope_test.go) exercise malformed identities, extensions, read failures, response limits and atomic publication. |
| P0 | Typed nil HTTP components could panic. Path-specific cookies could disagree about the session to log out. | [Constructor tests](../options_test.go) and [web session tests](../web_session_test.go) cover private cookies, inconsistent identities, retry and superseded sessions. |
| P0 | A full replacement can silently remove an interface omitted from a stale inventory. | [ReplaceVerified](../hostinterface_verified.go) checks the reviewed set and host ownership, then writes once and verifies endpoint fields. [Failure tests](../hostinterface_verified_test.go) distinguish preflight, unknown write outcome and failed readback. |
| P1 | A malformed server ID could look like local invalid input. Script groups could be missing, unexpected or unrelated to the requested filter. | [Regression tests](../sdk_regression_test.go) distinguish protocol failures from validation and check group correspondence. [Disposable URL scripts](../integration_script_contract_test.go) exercise both scopes without executing a script. |
| P1 | One broad keyword search could let unrelated items consume the limit. Applying a limit before filtering could discard a valid probe. | [Queries](../metrics_query.go) search name and key separately and merge eligible identities. [Tests](../metrics_query_test.go) exercise ordering, duplicates, the 201st candidate and failed branches. |
| P1 | Unconstrained write fields and interchangeable string slices made it easy to confuse task variants, recipients, field names and IDs. | [Domain tests](../domain_test.go), [configuration tests](../configuration_test.go) and [receipt checks](../mutation_correspondence_test.go) cover type-specific inputs, zero values, precision and multiplicity. |
| P1 | SQL-only decoding missed other field spellings and numeric documents. A sample from a different item could distort a curve. | [Storage tests](../metrics_wire_test.go) cover large IDs, malformed rows and mismatched samples. See [storage evidence](api-7.4-contracts.md#history-and-trend-storage). |
| P2 | Four single-series reads repeated the same lookups. Temporary observations and redundant query encoding increased allocation pressure. | [Batch reads](../traffic_batch.go) share metadata and bound concurrency. [Sample processing](../traffic_samples.go) handles ordered inputs without mutating them and retains the prior algorithm for tied timestamps. |
| P2 | Two large write files separated related inputs and validation. | Domain-specific `write_*.go` files now keep related declarations and identity checks together. [Mutation helpers](../mutation.go) retain the shared wire rules. |

## Measured costs

The offline benchmarks ran on darwin/arm64 (Apple M5, Go 1.27.5), with one
logical CPU and ten samples per case. The comparison used the original working
tree and the revised implementation with equivalent workloads. The totals are
per operation. Wall time varied with host load, so the table reports allocation
and request counts. These figures do not predict production network latency.

| Workload | Before | Revised |
| --- | ---: | ---: |
| Four distinct series, individual vs batch | 12 RPCs | 6 RPCs |
| Host query with selectors and filters | 46 allocations | 38 allocations |
| 50 decoded hosts with associations | 661 allocations | 661 allocations |
| 256 mutation IDs checked for correspondence | 3 allocations | 3 allocations |
| 60 history observations to points | 195 allocations | 63 allocations |
| 12,001 history observations to points | 12,852 allocations / 771.8 KiB | 723 allocations / 113.6 KiB |
| 201 trends in a weighted window | 705 allocations / 43.89 KiB | 69 allocations / 8.53 KiB |
| Full history RPC replay, 12,001 rows | 6.582 MiB | 6.558 MiB |

The point conversion savings apply after response decoding. Full history reads
still allocate mostly for decoding. The batch keeps a separate observation
limit per series so a busy item cannot displace a quiet one. Four workers and
64 entries per call bound concurrency and in-memory results. Duplicate inputs
share one sample request and return independent series.

```sh
GOWORK=off go test -run '^$' -bench . -benchmem -cpu 1 -benchtime=300ms -count=10 .
```

## Verification and limitations

See [the local verification record](verification.md) for toolchains, fixture
versions and results.

- Run `make check` with Go 1.26 and 1.27, then `make integration` using Docker.
  The latter starts and removes its own Zabbix 7.4/PostgreSQL project.
  [Traffic tests](../integration_metrics_test.go) seed closed hours for new
  items only in that project because Zabbix aggregates trends asynchronously.
  The SDK reads them through real RPCs. History push and chart rendering,
  configuration export/import, interface replacement and event acknowledgement
  exercise their own disposable fixtures.
- The 16 historical go-admin comparisons use the unchanged
  [golden file](../testdata/traffic_go_admin.json). Unit statement coverage was
  53.8% before the review and 61.8% after it. Eight fuzz targets also have
  short smoke runs. Coverage of all signatures does not establish successful
  writes for every combination of permissions, inheritance and server state.
- Elasticsearch examples are source-based fixtures. LDAP and external SSO
  were not exercised against live providers. The [consumer examples](../example_migration_test.go)
  run against local responses, independently of the downstream repositories.
- Verified replacement has no transaction across its three calls. Coordinate
  competing writers in the application. It checks membership and non-secret
  endpoint fields, excluding SNMP details. Review the returned stage and any
  acknowledged receipt before deciding whether another write is appropriate.
