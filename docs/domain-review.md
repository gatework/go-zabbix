# Domain design review for v0.14.0

We traced one authorized selection from host maintenance and item sampling through trigger dependencies to problem events and their recoveries. The new reports reuse the observation and perform no additional reads or writes. See the [assessment guide](assessment.md).

| Risk | Decision and checks |
| --- | --- |
| A stale value can coexist with a normal trigger. A shared expression can involve another host. | `observation_assessment_test.go` checks maintenance, item status, sample age, trigger scope and truncation independently. |
| A problem can predate the event window or recover between reads. | `observation_incidents_test.go` covers orphan OK rows, shared recoveries, distinct read flags and missing timestamp precision. Checks reuse the original ownership and chronology rules, including the truncation probe. |
| A single overlap bound can silently return unrelated events. | `event_window_test.go` checks five entry points. `integration_event_window_test.go` observes a real fixture problem from its first second through the recovery boundary. |
| A cause update can name the same event twice with different decimal spellings. | Preflight compares canonical IDs across the batch, preserving valid wire spellings. |
| Conversion to floating point could hide an out-of-range or fractional unsigned maximum. | `traffic_trend_test.go` exercises the range boundary, exponent scaling, mixed valid and invalid rows and fractional averages. |

A complete set of returned rows still reflects the API account's visibility. Applications retain ownership of item selection, service policy and the interpretation of stale or missing evidence.

# Domain design review for v0.13.0

We checked the [versioned operation inventory](api-contracts.md), parameter,
projection and result matrices, then traced host and item selection through
the reads used by port and circuit monitoring. The shared request layer
remains responsible for RPC outcome and credential ownership.

| Area | Failure addressed | Regression evidence |
| --- | --- | --- |
| Device identity | A DNS endpoint can carry an unused IP. Picking the first match hid multiple SNMP endpoints. | `snmp_match_test.go` checks mode, address, ownership, duplicates and truncation. |
| Interface identity | A reused item ID could supply data for a different port or counter. An absent status could be mistaken for IF-MIB unknown. | `interface_sample_test.go` and `traffic_interface_test.go` verify complete bindings before projection or sampling. |
| Low-level discovery | A rule's parent ID alone cannot name a template. | `discovery_source_test.go` and `integration_interface_evidence_test.go` check the prototype, rule, parent objects and template link on both lines. |
| History and rates | A server ignoring sort order could discard newer samples. Bad latest values could taint valid period statistics. | `metrics_history_order_test.go` and `traffic_scope_test.go` exercise probes, tied seconds, invalid storage values, edge hours and shared query scope. |
| Alert lifecycle | A recovery could identify a problem on a different trigger, including outside the visible window. | `observation_recovery_test.go` checks ownership, chronology and concurrent changes. |
| Session and mutation | A delegated RPC could mark an unrelated read as an uncertain write. A generated credential could fail validation on reuse. | `request_stage_test.go` and `special_operations_test.go` verify operation scope, redaction and whole-receipt rejection. |

These helpers add no server methods. The [interface guide](interface-evidence.md)
defines the limits of the evidence. Endpoint selection, acceptable sample age,
access decisions and recursive template traversal remain application concerns.
The matrix checks cover the exported inventory. Live fixture tests exercise
selected workflows.

# Domain design review for v0.8.0

The SDK already had useful boundaries. The client owns HTTP, credentials
and atomic output decoding. Namespaces own the Zabbix operations. The review
found three places where callers still had to reconstruct the rules themselves.

1. **Identity and outcome.** A host and an item could be passed to the same
   string parameter. Ordinary JSON decoding could also silently replace a
   duplicate result key or an earlier per-sample failure. Distinct ID types
   now protect Go calls. The protocol decoder checks ambiguous responses
   before publishing results.
2. **Business choices.** Several writes exposed independent fields that
   described a single choice. For example, a caller could select one collector
   mode and supply another collector's ID. Host monitoring, history targets,
   event effects, schedules and map references now encode those choices.
3. **Operations spanning several reads.** A caller could accidentally look up
   all prototypes after a host search returned no results, or sample a rate
   from another host. The SDK now handles scope, identity and credential
   continuity for the three common read sequences.

## Work by module

The rows below cover the [68 namespaces](../testdata/contracts/methods.tsv)
and the shared SDK code. Each links a rule to a regression or a contract
check. The [verification record](verification.md) separates offline coverage
from round trips against disposable servers.

| Task | Scope | Rule and evidence |
| --- | --- | --- |
| T00 | All namespaces | [Method checks](../contract_matrix_test.go) verify both API lines, Go signatures, result keys and count selectors. [The generator](../scripts/contractgen.go) derives repetitive declarations. The test expectations for signatures and query capabilities are kept separately. |
| T01 | Client, credentials, keyed results and receipts | [Identity tests](../protocol_identity_test.go) reject duplicate keys, conflicting row IDs, token identities and ambiguous push results. A projected row may omit its ID. The whole result is discarded on ambiguity. |
| T02 | All list, count and write methods | [Compile checks](../testdata/compilefail/contract.go) reject interchanged resources, unsupported counts and invalid filter values. [Wire checks](../public_types_test.go) exercise explicit empty lists, zero, precision and ownership. |
| T03 | apiinfo, authentication, autoregistration, configuration, housekeeping, module, serverinfo, settings | [Local checks](../public_types_test.go) guard settings, switches and partial updates. Global settings and object writes keep distinct receipts. [Version checks](../version_operations_test.go) exercise anonymous server information and extensions. |
| T04 | host, hostgroup, hostinterface, hostprototype, proxy, proxygroup, template, templategroup, usermacro | [Collector and SNMP tests](../collection_variants_test.go) exercise assignment changes and credential combinations. [Verified replacement](../hostinterface_verified_test.go) checks readable fields and records unverified secret names. Host and global macros have different keys. |
| T05 | dcheck, dhost, discoveryrule, discoveryruleprototype, drule, dservice, httptest, item, itemprototype, regexp, valuemap | [Collection tests](../host_collection_test.go) check nested inputs before I/O. HTTP fields retain order and repetitions. Discovery preprocessing has its own supported steps. Item and prototype identities stay distinct. |
| T06 | history, trend, apmlog, apmmetric, apmspan, apmtrace, Metrics | [Push tests](../public_types_test.go) exercise the two destination forms. [Metric tests](../metrics_wire_test.go) preserve timestamps and observations. A supported unit and correct owner establish eligibility. Sampling additionally requires normal item state and host collection eligibility. [Window tests](../traffic_window_test.go) prevent out-of-period peaks. |
| T07 | action, alert, ceprule, correlation, event, maintenance, problem, service, sla, task, trigger, triggerprototype | [Event tests](../event_validation_test.go) cover effects, calendars, actions, service status, SLA periods and CEP stages. [Correlation tests](../correlation_contract_test.go) cover host group readback, custom formula IDs and replacement operations. |
| T08 | auditlog, connector, device, hanode, mediatype, mfa, report, role, script, token, user, userdirectory, usergroup | [Access tests](../write_access_test.go) separate host and template group rights, sharing and login settings. [Delivery tests](../write_notifications_test.go) check media-specific fields and scheduling. Audit and HA identifiers keep opaque keys. |
| T09 | dashboard, graph, graphitem, graphprototype, hostdashboard, iconmap, image, map, templatedashboard | [Map tests](../map_target_test.go) cover targets and link endpoints. [Presentation tests](../write_dashboards_test.go) check widget data, graph identities and bounds. |
| T10 | ItemPrototype.GetByHostGroups, Metrics.ResolveRateBindings, Metrics.Observe, Event.TriggerItems | [Workflow tests](../workflows_test.go) check visible resources, original order, repeated pairs, wrong owners, cancellation and credential changes. [Observation tests](../observation_test.go) check trigger ownership, nanoseconds, truncation and open incident scope. [Scope tests](../example_versions_test.go) guard empty group and empty host results. |
| T11 | WebClient, examples, migration and development checks | [Frontend checks](../web_chart_test.go) retain chart bounds and cancellation. Charts take item IDs or a graph ID and use the web session. [Migration examples](../example_migration_test.go) exercise the typed application interfaces. |

## Release review

| Failure reproduced | Invariant after the fix | Regression |
| --- | --- | --- |
| A late or malformed login returned a session ID that the application already held. Cleanup logged it out. | Only clean up a session that the login can identify as new. Check user identity before installing credentials. | [API sessions](../auth_binding_test.go), [web sessions](../web_session_test.go) |
| A chart response expired a working session or a graph used a different path's cookie. | Send the verified cookies for the actual chart path. Isolate response cookies from the installed session. | [Chart reads](../web_chart_test.go) |
| Conflicting fields let a scoped lookup continue with the wrong owner or let a stale interface snapshot authorize replacement. | Stop at the ambiguous response. Check the full snapshot again after a write. | [Scoped reads](../workflows_test.go), [interface replacement](../hostinterface_verified_test.go) |
| A later key hid an earlier script or import result. An SLA column referred to a different service. | Reject ambiguous outcomes, match grouped scripts to filters and preserve the server's validated SLA column order. | [Special outcomes](../outcome_test.go), [script groups](../sdk_regression_test.go) |
| A sample past the truncation probe belonged to another item. Duplicate fields or invalid rates distorted the series. | Check ownership before publishing any sample. Preserve observed zero and weight repeated trend hours by count. | [Wire values](../metrics_wire_test.go), [observations](../traffic_samples_test.go) |

Two checks cover the shared boundaries. [Concurrent requests](../client_envelope_test.go)
mix successful and failed calls on a single client, checking request IDs,
atomic output and error redaction. [The consumer build](../scripts/check-examples.sh)
compiles the current documentation outside the SDK module during `make check`.

## What the caller still decides

- Resolve application permissions before choosing circuit endpoints or
  delivering an alert. A trigger may reference many items. The SDK returns
  the set and cannot infer the intended direction.
- Use a fixed time range for related reads. Credential continuity cannot
  guarantee that the server's data remains unchanged between requests.
- Reconcile an ambiguous write before retrying. A transport failure can
  happen after the server applied a change. A successful receipt alone
  does not prove that the stored configuration matches the intended one.
- Keep explicit version selection, raw extension calls and application policy
  separate. The server still evaluates expressions, permissions and rules
  that depend on stored configuration. See the [migration guide](../MIGRATION.md)
  and the [API contract maintenance steps](api-contracts.md#reading-and-maintaining-the-matrices).
