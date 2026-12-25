# SDK verification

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
