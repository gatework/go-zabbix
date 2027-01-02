# SDK verification

## v0.14.0 candidate

- Go 1.27.5 on macOS arm64 passed `make check`, including generated contracts, compiled examples and shuffled race tests. Integration-tagged vet and lint, unit tests on Go 1.27.0 and short fuzz runs for eight targets used `GOWORK=off`. `apidiff` reported additions only against v0.13.0.
- The disposable 7.4.16 and 8.0.1 fixtures exercised coverage of an unsampled LLD item, a selected trigger with an open problem, explicit closure and recovery correlation, and the inclusive problem overlap window. The APM and [MCP fixtures](mcp.md) passed. The upstream MCP fixture still accepted replay. Applications must enforce their own approval lifecycle.
- Temporary net-mcp v0.32.0 and Motor v0.7.0 copies exercised the two SDKs together. A separate consumer used synthetic monitoring reports and checked for extra requests. No production configuration or device data was used.

## v0.13.0 candidate

- Local macOS arm64 checks passed with `GOWORK=off`, Go 1.27.5, `make check`, integration-tagged vet and lint, Go 1.27.0 unit tests and short fuzz runs for all eight targets. The generated contracts and compiled README and migration examples are included in the checks.
- The 7.4.16 and 8.0.1 disposable stacks exercised SNMP address matching, local and inherited LLD source verification and IF-MIB observation. `make integration-apm` also passed. The [MCP tests](mcp.md) passed the read, approval and audit cases and observed that the upstream server accepted replay. Treat approvals as application-managed.
- Compared to v0.12.0, `apidiff` listed additions only. Convert positional traffic literals and review application warning logic as described in the [migration guide](../MIGRATION.md).
- Checked temporary net-mcp v0.32.0 and Motor v0.7.0 modules, including a PostgreSQL and Redis run of Motor's netops packages. Production hosts and databases were outside this verification.

## v0.9.0

The isolated 7.4.16 and 8.0.1 stacks exercised a trapper discovery rule
inherited from a disposable template. Both returned the discovered item's
prototype, tags, owning host and parent rule. A separate trigger test checked
the latest sample clock and nanoseconds, open problem and window event.
`TestIntegrationTrafficBatch` uses complete trend hours and
`TestIntegrationWebCharts` checks partial history. These fixtures exercise
API relationships without polling a switch.

The offline tests include incorrect ownership, credential rotation,
truncation, invalid rates, stale values, edge history and merged interface
defaults. `FuzzTrafficPoints` passed an eight-second run on Go 1.27.5 with
two workers. The [monitoring guide](monitoring.md) defines the new semantics.

## v0.8.0

Local checks on 2026-12-25 used macOS arm64 and `GOWORK=off`. See the
[module review](domain-review.md) for the changes and the
[migration guide](../MIGRATION.md) for source compatibility.

| Check | Observed result |
| --- | --- |
| `make check` with Go 1.26.12 and 1.27.5 | Both passed, including generated file checks, lint, architecture, shuffled race tests, build, vulnerability scanning and integration compilation. Go 1.27.5 also passed `go vet -tags=integration ./...`, `go vet scripts/contractgen.go` and `go test -race -shuffle=on -count=3 ./...`. |
| Public API | Checked 241 method signatures and 66 query contracts. Nine deliberately invalid uses failed to compile. [The offline build](../scripts/check-examples.sh) compiled six Go blocks from the README and six from the current migration section on both Go versions. An invalid API reference in a temporary copy failed the build at the expected line. |
| Consumer module | Built both examples with isolated module caches from a local file proxy on both toolchains. The test archive contained the root runtime sources, go.mod, license and README. No workspace or replace directive was used. Both `go mod verify` runs passed. Go 1.27.5 also cross-compiled the consumers for Linux amd64, arm64 and 386 with cgo disabled. |
| Generated declarations | The drift check rejected a modified Count file in a temporary copy and left the bad file untouched. Regenerating restored all four outputs byte for byte. |
| Offline queries | 345 successful request cases across both API lines. Each of the 106 GetMap cases also rejected duplicate keys and a disagreement between the key and row ID. Global macros have a separate identity test. |
| Offline coverage | Go 1.27.5 reported 79.5% statement coverage with `go test -shuffle=on -count=1 -covermode=count -coverprofile="$(mktemp)" ./...`. The recorded v0.7.0 result was 68.5%. |
| Go 1.27.5 fuzzing | RPC envelopes, ID receipts, relationships, history values, trends, traffic points, web session IDs and PNG validation passed short runs with `-fuzztime=8s -parallel=1`. |
| Shared client under the race detector | `go test -race -shuffle=on -run '^TestConcurrentClientResponses$' -count=100 .` passed. Eight goroutines issued 9,600 total loopback requests across 100 runs. Successful calls, duplicate results, decode failures, API errors, oversized responses and HTTP failures shared a client. Each RPC ID was unique within its client and failed calls preserved the caller's output. |
| Disposable Zabbix fixtures | Passed 35 top-level integration tests on 7.4.16 and 37 on 8.0.1. Read back a disabled discovery action, a disabled correlation with a custom expression and a changed operation, and a weekly maintenance period replaced by a daily period. Exercised the three new scoped reads, SLA selection, script lookup, verified interface replacement and both PNG variants. |
| APM and MCP | The 8.0.1 APM round trip passed against ClickHouse. The MCP tests passed for seven read tools, hidden groups, simulated approvals and audit readback. With `MCP_CHECK_EXPIRY=1 make integration-mcp`, replaying the approved update succeeded before expiry. The same request was rejected after a 302-second wait. |

The fixtures exercise selected scenarios. Each version skips tests exclusive
to the other line. APM uses its own stack. This review did not run the
interactive Codex session. External LDAP, SAML, MFA, enrolled devices,
Elasticsearch and sustained production traffic were outside the live fixtures.
Consumer examples use local doubles. Downstream applications require
their own source migration and rollout checks.

### Release toolchain

`go.mod` declares the language minimum. Use a patched compiler to build the
application. With the default Go 1.27.4 installation, `make vuln` reported
[GO-2026-7052](https://pkg.go.dev/vuln/GO-2026-7052),
[GO-2026-7051](https://pkg.go.dev/vuln/GO-2026-7051),
[GO-2026-7049](https://pkg.go.dev/vuln/GO-2026-7049) and
[GO-2026-7038](https://pkg.go.dev/vuln/GO-2026-7038) in the standard library.
The shared Makefile defaults to the locally installed compiler. Reproduce
the release checks with `make GOTOOLCHAIN=go1.26.12 check` and
`make GOTOOLCHAIN=go1.27.5 check`. Rebuild downstream binaries with the
patched toolchain as well.

### Cost of typed requests

Go 1.27.5 test binaries for `b391ee3` and this change alternated for six
pairs on an Apple M5 with `-cpu=1 -benchtime=250ms -benchmem`. The table
shows medians, rounded to whole units. Concurrent builds caused large
timing variation, so the runs do not establish a latency change.

| Request or decode | Previous bytes/op | Current bytes/op | Previous allocations/op | Current allocations/op |
| --- | ---: | ---: | ---: | ---: |
| Host query with filters and projections | 3,243 | 3,557 | 38 | 40 |
| 50 hosts with interfaces and item counts | 125,101 | 125,126 | 661 | 662 |
| 12,001 history values | 3,841,084 | 4,005,006 | 24,305 | 24,176 |
| Four separate traffic reads | 158,042 | 159,818 | 2,195 | 2,340 |
| Four traffic reads in a batch | 89,532 | 93,744 | 1,188 | 1,340 |

Compared to v0.7.0, checking field presence across 12,001 samples costs
about 160 KiB more per read with 129 fewer allocations. A batch with
ownership checks uses about 4.1 KiB more and adds 152 allocations. Both
revisions made six RPCs per batch and twelve for four individual reads.
The transport replayed the same responses in memory.

A second history comparison used six alternating pairs of processes,
each with `-test.cpu=1 -test.benchtime=60x`. Median process CPU time
per iteration, including startup, rose from 9.51 to 10.25 ms. This
measures local decoding and request handling with the in-memory transport.

## v0.7.0

Local runs on 2026-12-25 used macOS arm64, Docker Compose 5.5.0 and
`GOWORK=off`. The [contract inventory](api-contracts.md) counts public API
methods. The following checks exercise selected operations on fresh fixtures.
See the [CI runs](https://github.com/gatework/go-zabbix/actions/workflows/ci.yml) for hosted results.

| Check | Observed result |
| --- | --- |
| `make check` with Go 1.26.12 and 1.27.5 | Both passed, including shuffled race tests, vet, build and integration compilation. Lint and vulnerability scans reported no findings. |
| Offline tests on Go 1.27.5 | Passed `go vet -tags=integration ./...` and three shuffled race runs. Statement coverage was 68.5% without integration tests. |
| Fuzz tests on Go 1.27.5 | Six seconds per target with two workers for history, trends, RPC envelopes and ID receipts. The history test compared compact readings with the corresponding fields of each valid full decode. |
| `TestQueryWireMatrix` | 345 offline request checks. On 7.4, 59 Get, 54 Count and 52 GetMap. On 8.0, 66 Get, 60 Count and 54 GetMap. Each invokes the public binding and checks its RPC method, switches, call count and result shape. |
| `make integration` | Passed on 7.4.16 and 8.0.1. Verified agent and mixed SNMP v1/v2c/v3 replacement, nonempty discovery overrides and prototype changes, prototype isolation across two host groups, empty singleton fields, membership changes, web scenarios and both PNG variants. |
| 8.0.1-specific checks | Read the server UUID via `settings.get` and checked the anonymous heartbeat. Verified the CEP rule lifecycle, JSON push, full and bounded history, history clearing, import preview and import reports. |
| `make integration-apm` | Passed. Checked OTLP telemetry against ClickHouse through the frontend, including the matching trace, span and log IDs, timestamps, trace count and gauge value. All four APM queries preserved the number of matches with empty projections. |
| `MCP_CHECK_EXPIRY=1 make integration-mcp` | Passed. Verified the restricted reader, declined and invalid requests, actor and action on five event operations, two maintenance operations and their audit entries. Repeating an approved update succeeded before expiry. The same request was rejected after expiry. |
| `make mcp-up`, `make mcp-codex` and `make mcp-down` | Passed with Codex CLI 0.180.0. All seven tools ran through the real app-server. Verified the incident, history, maintenance window and negative controls for a hidden group and host. The change profile remained disabled. |

Only simulated decisions were used for MCP write tests. The [interactive
checklist](mcp.md#human-acceptance-checklist) remains a prerequisite for
enabling changes. No live LDAP, SAML, MFA, device enrollment or Elasticsearch
environment was used.

### History and traffic benchmarks

The baseline was the v0.7.0 development tree immediately before this review.
On an Apple M5, each pair of Go test binaries alternated ten runs of
`BenchmarkMetricsHistory` with `-cpu 1 -benchmem -benchtime=350ms`.
The in-memory transport replays 12,001 SQL-shaped samples, including the
truncation probe. `benchstat` reported these medians with p < 0.001 for
the changes. Network and server time are outside this measurement.

| Go | Time per call | Allocated per call | Allocations per call |
| --- | --- | --- | --- |
| 1.26.12 | 12.518 → 7.509 ms (−40.0%) | 9.122 → 3.743 MiB (−59.0%) | 96.22k → 36.19k (−62.4%) |
| 1.27.5 | 6.397 → 4.115 ms (−35.7%) | 6.560 → 3.661 MiB (−44.2%) | 36.30k → 24.28k (−33.1%) |

On both toolchains `BenchmarkTrafficBatch` measured six RPCs for four distinct
curves, down from twelve for four independent calls. The benchmark exercises
a shared host lookup and a shared item lookup plus four series reads.

### Fixture images

These digests identify the images inspected during this run. The Compose
files select tags. Future pulls may resolve differently.

| Image | Repository digest (SHA-256) |
| --- | --- |
| `postgres:17-alpine` | `3540c0362c809df084ffac0ae69fe794515f9de92692f02178bcdce0ef0302ac` |
| `zabbix/zabbix-server-pgsql:alpine-7.4.16` | `546f7cae8f04b287ab4ffd3cc81193f2ea99f2da1d0564217b65d93438f44454` |
| `zabbix/zabbix-web-nginx-pgsql:alpine-7.4.16` | `62ffffb395b9ecd63e9260263dcd9bb4038668fd691e0be1e396bc0182bf77ba` |
| `zabbix/zabbix-server-pgsql:alpine-8.0.1` | `4994e01107ed42986a709a892a2496dbef097147973580a3427a405d092730f4` |
| `zabbix/zabbix-web-nginx-pgsql:alpine-8.0.1` | `61391f36deca741369c4e204821821e6617415578072a45dd1774ef117a3b109` |
| `zabbix/zabbix-mcp-server:alpine-8.0.1` | `3b5a2110b080948409fa5686ce05710db17adaa149b2aed1ffc598fc4acf34c6` |
| `zabbix/zabbix-proxy-sqlite3:alpine-8.0.1` | `9cf87850130435ec01d892f6e0e32dc41ef128409a101e8ff2849e95585445b9` |
| `otel/opentelemetry-collector:0.144.0` | `a43e68866ce4cfa701fb6711de3111b72660e40ebb05a79d1759b002938b608f` |
| `clickhouse/clickhouse-server:26.8.76.5` | `3aaf0caa693307e5ca94343823afd24d0f3f518eddf1b3ecf887c6283e396ea2` |

## v0.6.0

Local checks on 2026-12-25 used macOS arm64 and `GOWORK=off`. This supersedes
the earlier local verification with Go 1.24. The current module requires
Go 1.26 or later and has no third-party Go dependencies. Results below are
local. Published commit CI results must be checked separately.

| Check | Local result |
| --- | --- |
| `make check` on Go 1.26.12 and Go 1.27.5 | Passed, including shuffled race tests, vet, build, integration compilation and govulncheck |
| golangci-lint v2.15.0 | Zero issues. The local runner used `--allow-serial-runners` to wait for other lint processes. |
| `go vet -tags=integration ./...` | Passed |
| `go test -count=1 -shuffle=on -cover ./...` | Passed with 61.8% statement coverage |
| Examples | 14 compiled, five with checked output, including the motor and go-admin migrations |
| Fuzz smoke tests | Eight targets, three seconds each with two workers on Go 1.27.5 |
| `make integration` on Go 1.27.5 | Passed with the race detector and 26 top-level integration tests |
| Temporary stack cleanup | Containers, network and volumes removed by the driver |

The default local Go 1.27.4 toolchain produced four standard-library findings
in the same govulncheck run on this tree (`GO-2026-7052`, `GO-2026-7051`,
`GO-2026-7049` and `GO-2026-7038`). Both patch versions in the table returned
zero findings. To reproduce with per-command toolchain selection, run

```sh
make GOTOOLCHAIN=go1.26.12 check
make GOTOOLCHAIN=go1.27.5 check
make GOTOOLCHAIN=go1.27.5 integration
```

The [SDK review](sdk-review.md) records the measurement method, allocation
changes and remaining limitations. No downstream application was modified.

## Live fixture

The disposable stack reported Zabbix API **7.4.16** and these image digests:

- PostgreSQL: `sha256:3540c0362c809df084ffac0ae69fe794515f9de92692f02178bcdce0ef0302ac`
- Zabbix server: `sha256:1839765578f8db2569518c53237ea3d03c6e0f23ab7597a3763e9683f99b89f1`
- Zabbix web: `sha256:4e2ee7da48a3fcec5524bda190889d4d0c928cf1f0b78822fded5cdff4b1e87c`

Compose targets the 7.4 image series. The driver prints the actual version and
digests on each run; later image updates must not be mistaken for this fixture.
Ports bind to loopback and are selected independently for each stack.

## New operational checks

The [traffic fixture](../integration_metrics_test.go) created two hosts with
two rate items and an unrelated packet item each. Name and key searches
returned only the eligible items. Closed-hour trend rows were seeded directly
into the isolated PostgreSQL project. The first batch read all four series in
six RPCs, including unit conversion and peaks. After a real deletion, five RPCs
returned three valid series in the original positions and an unavailable
error in the second position. [Elasticsearch coverage](api-7.4-contracts.md#history-and-trend-storage)
uses offline samples.

The [verified replacement fixture](../integration_verified_test.go) exercised
the editable-host checks and readback. The [configuration fixture](../integration_special_contract_test.go)
exported a disposable host group, imported an updated name and read the group
again. Script lookups exercised local ID validation and raw API failures.
The existing frontend round trip verified sample push, chart rendering and logout.

## Evidence covered

The live suite exercises the exposed collection/singleton reads, all 51 Count
and 50 GetMap capabilities and both global macro variants. HTTP fixtures cover
all 120 exposed selector mappings, including populated relation objects, counts,
empty selections, malformed shapes and atomic decoding. Separate live probes
also queried every exposed selector against the server. Empty live reads alone
do not prove every populated field or every server state.

Live mutation regressions verify host zero/empty/omitted updates; standalone
host-macro ownership; template groups and both user-group permission collections;
interface mass-add, no-match removal and empty replacement; discovery-rule and
item-prototype deletion keys; event severity zero and indefinite suppression;
service/host partial updates; API-token generation and use; SLI empty selection
and epoch zero; raw configuration export; and populated host/event URL-script
lookups with macro expansion. The script lookup tests do not execute scripts.
Additional CRUD smoke checks cover a representative set of writable namespaces.
All fixture-created objects are registered for bounded cleanup.

The second-round regressions additionally verify user-data login with default
GUI access and debug-enabled groups; role service-access tag clearing while
preserving lists, modes and API rules; all HTTP item fields and preprocessing,
partial updates and empty-list clearing; the autoregistration boolean receipt;
and populated numeric-ID MFA deletion and interface mass removal. The HTTP item
is disabled: this proves configuration persistence, not an external HTTP poll.
Autoregistration submits its existing TLS mode to exercise the receipt without
creating or erasing a write-only PSK.

HTTP tests separately cover malformed token-generation/script-execution results,
large numeric IDs, bounded bodies, TLS/client ownership, cancellation and
concurrent credential replacement. The integration suite does not claim live
coverage of every mutation, enum combination, inherited/provisioned restriction,
or external Zabbix deployment.

Mutation HTTP fixtures also reject count, identity, multiplicity and
singleton-field mismatches while preserving the server's Task, acknowledgement
and bulk-interface semantics. Login cleanup regressions prove bounded
compensation after user-data decode failure. CI compiles integration-tag tests
under both minimum and stable Go versions as well as running the live fixture
on stable Go.

See [query contracts](api-7.4-contracts.md),
[mutation contracts](api-7.4-mutations.md) and [migration](../MIGRATION.md).
