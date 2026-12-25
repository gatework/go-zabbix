"""Contract tests and read-only bootstrap for a fresh disposable Zabbix 8.0.1."""
import json
import os
import re
import secrets
import sys
import time
import urllib.error
import urllib.request
from pathlib import Path

from mcp_checks import READ, audit_actions, check, recorded, records, refused, single, tool_text, verify_reads

CHANGE = ("problem_annotate", "problem_acknowledge", "problem_unacknowledge",
          "problem_suppress", "problem_unsuppress", "maintenance_create", "maintenance_update")
PROTO = "2026-07-28"
API = READER = WRITER = None
NAME = "sdk-" + secrets.token_hex(4)
ADMIN = None


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        raise RuntimeError("unexpected redirect")


http = urllib.request.build_opener(urllib.request.ProxyHandler({}), NoRedirect())


def request(url, token, method, params, extra=None):
    headers = {"Content-Type": "application/json", "Accept": "application/json, text/event-stream"}
    if token:
        headers["Authorization"] = "Bearer " + token
    headers.update(extra or {})
    body = json.dumps(dict(jsonrpc="2.0", id=1, method=method, params=params)).encode()
    try:
        with http.open(urllib.request.Request(url, body, headers), timeout=12) as response:
            data = json.load(response)
    except urllib.error.HTTPError as err:
        if err.code not in (400, 403, 404):
            raise
        data = json.load(err)
    check(data.get("id") == 1 and data.get("jsonrpc") == "2.0", "unexpected envelope")
    return data


def api(method, params):
    data = request(API, ADMIN, method, params)
    check("result" in data, "fixture call failed: " + method)
    return data["result"]


def mcp(url, token, method, **params):
    params["_meta"] = {
        "io.modelcontextprotocol/protocolVersion": PROTO,
        "io.modelcontextprotocol/clientInfo": {"name": "fixture", "version": "1"},
        "io.modelcontextprotocol/clientCapabilities": {"elicitation": {"form": {}}},
    }
    headers = {"MCP-Protocol-Version": PROTO, "Mcp-Method": method}
    if "name" in params:
        headers["Mcp-Name"] = params["name"]
    return request(url, token, method, params, headers)


def read(token, name, **args):
    res = mcp(READER, token, "tools/call", name=name, arguments=args)
    return records(res["result"], name)


def identity(group, write):
    label = NAME + ("-change" if write else "-read")
    allowed = ["event.acknowledge", "maintenance.create", "maintenance.update"] if write else [
        name.replace("_", ".") for name in READ]
    rules = {"api.access": 1, "api.mode": 1, "api": allowed}
    role = api("role.create", dict(name=label, type=2 if write else 1, rules=rules))["roleids"][0]
    rights = [{"id": group, "permission": 3 if write else 2}]
    ug = api("usergroup.create", dict(name=label, hostgroup_rights=rights))["usrgrpids"][0]
    user = api("user.create", dict(username=label, passwd=secrets.token_urlsafe(32) + "a8!F",
                roleid=role, usrgrps=[dict(usrgrpid=ug)]))["userids"][0]
    key = api("token.create", dict(name=label, userid=user, expires_at=int(time.time())+3600))["tokenids"][0]
    return user, api("token.generate", [key])[0]["token"]


def fixture(label):
    group = api("hostgroup.create", dict(name=label))["groupids"][0]
    host = api("host.create", dict(host=label, groups=[dict(groupid=group)]))["hostids"][0]
    return group, host


def tools(url, token, expected):
    data = mcp(url, token, "tools/list")
    names = sorted(t["name"] for t in data["result"]["tools"])
    check(names == sorted(expected) and not data["result"].get("nextCursor"), "wrong tool set")


def receipt(res, name, key):
    body = json.loads(tool_text(res["result"], name))
    ids = body.get(key)
    check(isinstance(ids, list) and len(ids) == 1 and re.fullmatch("[1-9][0-9]*", str(ids[0])),
          name + " missing receipt")
    return str(ids[0])


def failure(res, name, prefix):
    reason = tool_text(res["result"], name, error=True)
    check(reason.casefold().startswith(prefix), "wrong failure for " + name)


def change(token, name, args, state=None, action="accept", confirm=True):
    params = dict(name=name, arguments=args)
    if state is not None:
        answer = {"action": action}
        if action == "accept":
            answer["content"] = {"confirm": confirm}
        params.update(requestState=state, inputResponses={"approval": answer})
    return mcp(WRITER, token, "tools/call", **params)


def proposal(token, name, args):
    result = change(token, name, args).get("result", {})
    form = result.get("inputRequests", {}).get("approval", {})
    check(form.get("method") == "elicitation/create" and form["params"].get("mode") == "form" and result.get("requestState"), "missing approval request")
    schema = form["params"]["requestedSchema"]
    check("confirm" in schema["required"] and schema["properties"]["confirm"]["type"] == "boolean",
          "missing confirmation field")
    return result["requestState"]


def maintenance():
    return api("maintenance.get", dict(filter=dict(name=NAME), output=["maintenanceid", "description"]))


def wait_for(readback, label):
    for _ in range(60):
        value = readback()
        if value:
            return value
        time.sleep(1)
    raise RuntimeError("fixture timeout: " + label)


def problem(host):
    sources = "127.0.0.1,::1,192.168.0.0/16,172.16.0.0/12,10.0.0.0/8"
    item = api("item.create", dict(hostid=host, name="sample", key_="sdk.test", type=2,
               value_type=3, trapper_hosts=sources))["itemids"][0]
    trigger = api("trigger.create", dict(description="fixture problem",
                  expression=f"last(/{NAME}/sdk.test)>0"))["triggerids"][0]

    def push():
        result = api("history.push", [dict(itemid=item, value=42)])["data"][0]
        return "error" not in result

    start = int(time.time()) - 5
    wait_for(push, "trapper cache")
    events = wait_for(lambda: api("problem.get", dict(objectids=[trigger], output=["eventid"])), "problem")
    event = events[0]["eventid"]
    return dict(item=item, trigger=trigger, event=event, start=start, end=int(time.time()))


def window(name, host):
    start = int(time.time() // 60) * 60 + 3600
    return dict(name=name, hostids=[host], active_since=start, active_till=start+3600,
                timeperiods=[dict(timeperiod_type=0, start_date=start, period=600)])


def problem_changes(writer, uid, event):
    # All five operations include the message flag (4).
    for tool, action, field, desired in [
        ("problem_annotate", 4, None, None),
        ("problem_acknowledge", 6, "acknowledged", "1"),
        ("problem_unacknowledge", 20, "acknowledged", "0"),
        ("problem_suppress", 36, "suppressed", "1"),
        ("problem_unsuppress", 68, "suppressed", "0"),
    ]:
        message = NAME + "-" + tool
        args = dict(eventids=[event], message=message)
        if tool == "problem_suppress":
            args["suppress_until"] = int(time.time()) + 600
        state = proposal(writer, tool, args)
        check(receipt(change(writer, tool, args, state), tool, "eventids") == event,
              tool + " affected wrong event")

        def persisted():
            rows = api("problem.get", dict(eventids=[event], output=["eventid", "acknowledged", "suppressed"],
                       selectAcknowledges=["message", "userid", "action"]))
            row = single(rows, tool, eventid=event)
            return recorded(row, uid, message, action) and (not field or row[field] == desired)

        wait_for(persisted, tool)
    print("Five problem changes verified in the disposable event history", flush=True)


def approvals(group, host, reader, event):
    uid, writer = identity(group, True)
    tools(WRITER, writer, CHANGE)
    args = window(NAME, host)
    tool = "maintenance_create"
    state = proposal(writer, tool, args)
    check(not maintenance(), "proposal executed")
    for action, confirm in (("decline", False), ("cancel", False), ("accept", False)):
        refused(change(writer, tool, args, state, action, confirm)["result"])
        check(not maintenance(), action + " executed")
    mismatch = change(writer, tool, dict(args, description="different"), state)
    failure(mismatch, tool, "the approval does not belong to this request")
    denied = change(reader, tool, args, state)
    error = json.loads(tool_text(denied["result"], tool, error=True))
    check(error.get("code") == -32500 and error.get("data") == 'No permissions to call "maintenance.create".', "wrong permission failure")
    check(not maintenance(), "unexpected write after invalid approval or denial")
    mid = receipt(change(writer, tool, args, state), tool, "maintenanceids")
    single(maintenance(), tool, maintenanceid=mid)
    update = dict(maintenanceid=mid, description="approved")
    tool = "maintenance_update"
    state = proposal(writer, tool, update)
    check(receipt(change(writer, tool, update, state), tool, "maintenanceids") == mid,
          "wrong maintenance update")
    single(maintenance(), tool, maintenanceid=mid, description="approved")
    single(read(reader, "maintenance_get", maintenanceids=[mid]), "maintenance_get",
           maintenanceid=mid, description="approved")
    problem_changes(writer, uid, event)
    audit = api("auditlog.get", dict(userids=[uid], output=["userid", "action", "resourceid", "resourcetype"],
                                     limit=50))
    check(audit_actions(audit, uid, mid) == ["0", "1"], "expected exactly one maintenance create and update")
    # Deliberately replay an idempotent fixture-only update. Zabbix 8.0.1
    # accepts an identical answer until expiry. Never retry a real write.
    replay = change(writer, "maintenance_update", update, state)
    check(receipt(replay, tool, "maintenanceids") == mid, "approval replay behaviour changed")
    print("MCP test identity: decline/cancel/changed input/approval/audit/readback passed; replay accepted", flush=True)
    if os.environ.get("MCP_CHECK_EXPIRY") == "1":
        time.sleep(302)
        failure(change(writer, tool, update, state), tool, "the approval has expired")
        print("Expired approval rejected")


def main():
    global ADMIN, API, READER, WRITER
    API, READER, WRITER = sys.argv[1:4]
    check(re.fullmatch(r"go-zabbix-it-[0-9]+-[0-9]+", os.environ.get("ZABBIX_FIXTURE_PROJECT", "")),
          "requires an isolated Compose project")
    for endpoint in (API, READER, WRITER):
        check(not endpoint or re.fullmatch(r"http://127\.0\.0\.1:[0-9]+/(api_jsonrpc\.php|mcp)", endpoint),
              "requires loopback endpoints")
    check(api("apiinfo.version", []) == "8.0.1", "wrong fixture release")
    ADMIN = api("user.login", dict(username="Admin", password="zabbix"))
    try:
        group, host = fixture(NAME)
        hidden_group, hidden = fixture(NAME + "-hidden")
        _, reader = identity(group, False)
        tools(READER, reader, READ)
        denied = mcp(READER, reader, "tools/call", name="maintenance_create", arguments={})
        check(denied.get("error", {}).get("code") in (-32601, -32602)
              and "maintenance_create" in denied["error"]["message"], "unexpected tool availability")
        params = window(NAME + "-window", host)
        params["hosts"] = [{"hostid": params.pop("hostids")[0]}]
        mid = api("maintenance.create", params)["maintenanceids"][0]
        expected = dict(name=NAME, group=group, host=host, hidden=hidden, hidden_group=hidden_group,
                        maintenance=mid, **problem(host))
        verify_reads(lambda name, **args: read(reader, name, **args), expected)
        print("MCP read identity: seven tool results and hidden group controls passed", flush=True)
        if WRITER:
            approvals(group, host, reader, expected["event"])
        if len(sys.argv) == 5:
            root = Path(sys.argv[4])
            with (root / "workspace" / "fixture.json").open("x") as out:
                json.dump(expected, out)
            with (root / "read-token").open("x") as out:
                out.write(reader)
    finally:
        api("user.logout", [])


if __name__ == "__main__":
    main()
