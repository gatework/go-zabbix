# Connecting Codex to Zabbix 8.0

Use the [official Zabbix MCP server](https://www.zabbix.com/documentation/8.0/en/manual/concepts/mcp_server).
The Go SDK and the MCP service can share a Zabbix frontend. Each has an
independent identity, connection and permission scope.

```text
Go application  ── JSON-RPC ───────────────────────────► Zabbix frontend
Codex           ── Streamable HTTP ──► Zabbix MCP ────► /api_jsonrpc.php
                                          /mcp
```

The Go SDK remains standard-library-only. It has no MCP listener or embedded
agent. Use the SDK for typed automation, configuration, CEP, APM, bulk
traffic and charts. Use the read profile for interactive investigation.

## Try a disposable lab

Requirements include Docker Compose v2 with `!reset` support, Bash, curl,
Python 3 and the Codex CLI. The smoke test uses the app-server API, tested
with Codex CLI 0.180.0. Run from this checkout, using the same user and
temporary directory throughout.

```sh
make mcp-up
make mcp-codex
make mcp-down
```

1. `mcp-up` starts a fresh Zabbix 8.0.1 database and the official
   `zabbix/zabbix-mcp-server:alpine-8.0.1` image. It creates a reader, a
   visible group, a hidden group, a sample, a problem and a future maintenance
   window. It checks scope and removes published frontend and server ports
   before returning. Only the read MCP endpoint remains available on a random
   IPv4 loopback port.
2. `mcp-codex` uses an ephemeral thread in a private `CODEX_HOME`. It checks
   the exact seven-tool allowlist, then calls every tool through the real
   app-server. It links the visible group, host, unsigned item, value 42 in
   the fixture interval, trigger, problem and maintenance window. Hidden host
   and group lookups must return zero rows. Unexpected tools, truncated data,
   incorrect counts or an active change profile fail the check. The workspace
   holds synthetic fixture IDs and time bounds. The read token and private
   client configuration reside outside that workspace. No model turn, write
   token or change to the user's Codex configuration is needed.
3. `mcp-down` removes that Compose project, database volumes and private state
   under `${TMPDIR:-/tmp}/go-zabbix-mcp-$UID`. Run it even if the client fails.
   The token expires in one hour. Expiry does not stop containers.

The loopback lab uses synthetic credentials and plain HTTP inside its
disposable network. Do not reuse that transport or its administrator account
for deployment. `make integration-mcp` is a separate destructive automated
suite. It creates a second service and a separate identity for approval tests
and removes both at exit.

## Configure a deployed reader

1. Deploy the MCP server near the frontend. Point `FrontendURL` at the full
   HTTPS JSON-RPC endpoint. Restrict `AllowedIP` to the actual client or trusted
   proxy address. Validate the frontend certificate and require TLS on the
   client path. With an upstream proxy, allow only that proxy to reach the
   private listener and preserve authorization and MCP headers.
2. Create a dedicated ordinary Zabbix user. Give its group read access only
   to the reviewed host groups. Set its role to an API allowlist containing
   `host.get`, `hostgroup.get`, `trigger.get`, `problem.get`, `maintenance.get`,
   `item.get` and `history.get`. Issue a short-lived token and arrange rotation.
   Test a known visible and a known hidden group by ID.
3. Apply a server-side allowlist. Rules use first match and unmatched tools
   are allowed by default. Replace conflicting sample rules as a unit.
   Explicitly review the sensitivity of item keys, names, history values and
   problem messages before enabling those reads.

```ini
FrontendURL=https://monitor.example.invalid/zabbix/api_jsonrpc.php
AllowedIP=192.0.2.10
TLSAccept=cert
TLSCertFile=/etc/zabbix/tls/server.crt
TLSKeyFile=/etc/zabbix/tls/server.key
AllowToolRegexp=^(host|hostgroup|trigger|problem|maintenance|item|history)_get$
DenyTool=*
```

4. Validate the configuration with `zabbix_mcp_server -c /path/to/config -T`.
   In a trusted, separate Codex profile use the `zabbix_read` block from
   [codex.toml](../examples/mcp/codex.toml). Replace its example URL with
   `https://<mcp-host>:8443/mcp` or the TLS proxy URL. Inject
   `ZABBIX_MCP_READ_TOKEN` at launch using a secret manager. Exclude it from
   spawned shells and logs. Keep credentials out of TOML, chat, URLs and the
   project. The [Codex MCP configuration reference](https://developers.openai.com/codex/mcp/)
   describes `bearer_token_env_var` and client-side tool restrictions.
5. Check the seven tools below and perform a scoped data lookup. Discovery
   alone does not verify authorization. The `zabbix://about` resource can
   disclose caller details and frontend addresses even with a tool deny rule.
   Review resources as well as tools. Treat returned text as untrusted input.

| Operational question | Allowed tools |
| --- | --- |
| Which hosts are affected? | `hostgroup_get`, `host_get` |
| What fired and is it under maintenance? | `trigger_get`, `problem_get`, `maintenance_get` |
| Does the recent counter history agree? | `item_get`, `history_get` |

For a smoke test, ask for the visible host's open problems, matching trigger,
maintenance and five minutes of recent unsigned history. Use the type returned
by `item_get`. A wrong value type can produce an empty result. The 8.0.1
history tool only handles the most recent seven days and excludes binary
values. Read tools default to 100 records and allow up to 1,000. The default
response cap is 64 KiB. Narrow the query when results are truncated. Use the
Go SDK for longer ranges, trends and complete collections.

## Change access stays disabled

The optional profile lists `problem_annotate`, `problem_acknowledge`,
`problem_unacknowledge`, `problem_suppress`, `problem_unsuppress`,
`maintenance_create` and `maintenance_update`. It excludes maintenance
deletion. Never give the reader a change token. A write service would need
its own network allowlist, narrowly scoped write permissions and a separate
Zabbix role limited to `event.acknowledge`, `maintenance.create` and
`maintenance.update`. Keep the change profile disabled until the exact
interactive client, identity and policy have passed the checks below.

**Approval is client-dependent.** The [8.0.1 approval implementation](https://git.zabbix.com/projects/ZT/repos/mcp-server/browse/mcpserver/approval.go?at=refs%2Ftags%2F8.0.1)
can execute a change immediately for a client without form elicitation,
including URL-only clients. A valid answer is bound to the proposal for five
minutes but may be replayed within that period. A client-side prompt setting
alone cannot establish that a human approved the exact server request.
Use a separate enforcement point if a single-use approval is required.
Never automatically retry a mutation after a timeout or lost response.

### Automated evidence

`make integration-mcp` first runs offline negative controls. It then uses
the official MCP service and a disposable test client advertising form
elicitation. Refusal, cancellation and false confirmation must produce an
explicit declined outcome with no write. Changed arguments and an unauthorized
identity must return the expected distinct errors. The suite checks the exact
maintenance ID and actor, one create and one update audit record before replay,
and an independent readback. Each of the five problem operations requires its
own message, actor, action flags and applicable state change. An identical
approved maintenance update is replayed only in this fixture. Run
`MCP_CHECK_EXPIRY=1 make integration-mcp` for the additional five-minute
expiry check. These simulated responses provide no
evidence of human review in an interactive client.

### Human acceptance checklist

Use a disposable, approved test instance and a supervised test identity.
Keep live credentials out of this exercise.

- Inspect the form for the operation, exact targets, times, message and
  intended effect. Verify that no write occurs before the decision.
- Decline, cancel and close the client in separate trials. Check object state
  and audit history for zero changes after each trial.
- Approve one reviewed action. Verify exactly one change by the expected
  user using an independent readback and audit history.
- Change the target or parameters, wait past expiry, and test a duplicate
  submission. Require a fresh human decision for every new execution.
- If forms are missing, decisions can be automated or reused, or state cannot
  be reconciled, keep the write service inaccessible. Repeat after client,
  server or policy upgrades.
