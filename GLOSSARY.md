# Zabbix API language

These terms distinguish Zabbix concepts with different ownership or protocol
behavior.

## Language

**Internal trigger coverage** means that a visible, enabled trigger with a normal expression state uses only selected items. A trigger can be in PROBLEM while providing coverage.

**Incident** links one original problem event to its independent reads and any explicitly referenced recovery. A visible OK without a matching reference stays unpaired.

**SNMP endpoint** is a host interface used to connect to the device.
The **ifIndex** identifies a monitored network interface on that device.
An **interface binding** ties one item on the host to the exact IF-MIB
index, role and counter width. IF-MIB status 4 is an observed unknown state.

**Discovery source** identifies a discovered item's rule and prototype.
Inheritance evidence covers their direct parents and linked template.

**LatestInvalid** identifies an unusable fresh item value. **Partial**
describes the coverage and integrity of the requested period.

**API line** means the major and minor version chosen for a client. The
patch release identifies the exact server used in a test.

**Resource ID** identifies a particular kind of object. A `HostID` and an
`ItemID` can have identical digits and refer to different objects. The SDK
preserves the received text. Keyed decimal results treat `"04"` and `"4"`
as the same identity when checking for ambiguity. Opaque audit and HA node
identifiers compare exactly.

**Projection** specifies the properties to return. An omitted selector leaves
the choice to the server. `Fields()` requests no properties, `Fields("name")`
requests a single property and `Extend()` requests all readable properties.
A count-capable association also accepts `Count()`. Its `Relation[T]` keeps
a zero count distinct from an empty record list and an omitted association.

**Collector assignment** tells Zabbix whether a server, proxy or proxy group
monitors a host. An update can leave it unchanged, select a mode or retarget
an existing assignment. A proxy chosen by the server for a group is readback
state.

**Interface replacement** is a full desired set. The mutation receipt identifies
the object acknowledged by the server. Observed interface IDs come from readback.
Unverified fields are the names of supplied SNMP secrets excluded from that check.

**Application performance monitoring (APM)** records telemetry such as logs,
spans and metrics. A trace aggregates spans by trace ID. OpenTelemetry trace and
span identifiers are hexadecimal, separate from decimal Zabbix object IDs.

**Complex event processing (CEP)** applies a correlation rule across a time window.

**Model Context Protocol (MCP)** connects a tool client such as Codex to the
official Zabbix MCP server. The server calls the frontend API under the caller's
identity. A tool allowlist and a Zabbix role enforce different restrictions.

**API token**: A credential issued for API access without a user login session.
It has its own permissions and expiration; session logout does not revoke it.

**Login session**: Authentication state created by a username/password login.
Its session ID authenticates requests until logout or expiration.
_Avoid_: API token when referring to session lifecycle.

**Network discovery rule**: A rule that discovers hosts and network services
within a network range.

**Low-level discovery rule**: A rule that discovers resources belonging to a
host and creates entities from prototypes.
_Avoid_: Network discovery rule for low-level discovery.

**Host macro**: A user macro belonging to a specific host or template.

**Global macro**: A user macro defined independently of a host or template.

**Entity tag**: A name/value pair attached to a monitored entity.

**Tag filter**: A tag name, value and comparison operator used to select entities.
_Avoid_: Entity tag for a filtering condition.

**Service access tag**: A role permission condition selecting services by tag.
An empty tag clears the condition; unlike an entity tag, it is not attached to
the service itself.

**HTTP agent item**: An item whose value is collected by an HTTP request. Its
ordered header and query-field lists retain repeated names and empty values.

**Preprocessing step**: A typed transformation or validation of a collected item
value, with optional failure handling. A replacement step supplies its complete
configuration.

A **credential generation** identifies one installed credential state on one
client. Replacing or clearing credentials advances it. A pending login by
itself leaves the current generation usable.

A **mutation receipt** acknowledges a request. `IDReceipt[I]` carries affected IDs
in server order. `FieldReceipt` carries updated property names. Boolean success
is exposed as a nil error. Persisted state requires a separate readback.

A **verified replacement** checks the full set of existing interface IDs on an
editable host, sends one replacement and reads the resulting interfaces. The
caller coordinates any concurrent writers.

**History**: Individual values collected for a monitored item.

**Trend**: An hourly aggregate of a numeric item's values, including the count,
average, minimum and maximum.

**Monitored host**: A validated host identity returned by the bounded monitoring queries.

**Metric window**: Inclusive Unix seconds. Both endpoints may be zero. The
history and trend readers retain a probe row to signal truncation.

**Interface item key**: A template key carrying an IF-MIB role and an ifIndex.
The index is local to a device and can change after rediscovery. A high-capacity
counter is a candidate alongside the ordinary counter for the same direction.

**Monitored item**: A validated item identity and latest observation. A network
interface is identified by its host and traffic item IDs, not `hostinterfaceid`,
which identifies an SNMP/agent connection endpoint.

**Traffic series**: Rate observations normalized to bits per second, preserving
missing samples, observed peaks and whether the requested window is incomplete.

A **rate binding** pairs a host with an enabled numeric item in `bps` or
`Bps`. Its ownership can remain valid while the item is unsupported.
`Sampleable` requires a normal item state and makes no guarantee of samples
in a particular period.

A **trigger event** identifies a trigger by its source, object type and
object ID. Its trigger may reference several items across different hosts.
The application chooses the relevant items for a chart or notification.

A **traffic batch** resolves host and item identities once for several traffic
queries. Each position has a `TrafficResult`. The application associates
positions with circuit endpoints and directions.

**Web session**: The signed cookie issued by the Zabbix web login. It is
separate from a JSON-RPC API token or login-session bearer credential.

**Chart image**: The PNG rendered by the Zabbix frontend for item IDs or a graph
ID and an explicit time range. A graph API object describes configuration only.

A **monitoring observation** ties explicitly selected items to one visible
host, their discovery rules, triggers, unresolved problems and trigger events
in a fixed time window. It preserves sample timestamps and alert scope.
The caller decides which port the items represent and whether the evidence
is fresh enough to proceed.

A **complete trend hour** is a UTC hour wholly contained in an inclusive
query window. History supplies the observations for any remaining seconds.
