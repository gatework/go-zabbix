# 7.4 contract verification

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
