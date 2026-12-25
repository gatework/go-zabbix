"""Assertions shared by the direct MCP fixture and the Codex app-server."""

import json

READ = ("host_get", "hostgroup_get", "trigger_get", "problem_get",
        "maintenance_get", "item_get", "history_get")


def check(condition, label):
    if not condition:
        raise RuntimeError(label)


def tool_text(result, name, error=False):
    content = result.get("content", [])
    check(result.get("isError", False) is error and not result.get("inputRequests")
          and len(content) == 1 and content[0].get("type") == "text"
          and isinstance(content[0].get("text"), str), "unexpected tool response for " + name)
    return content[0]["text"]


def records(result, name):
    data = json.loads(tool_text(result, name))
    rows = data["results"]
    check(isinstance(rows, list) and all(isinstance(row, dict) for row in rows)
          and type(data.get("count")) is int and len(rows) == data["count"]
          and data.get("truncated") is False and not data.get("truncated_by"),
          "invalid or incomplete " + name)
    return rows


def single(rows, tool, **expected):
    check(len(rows) == 1 and all(rows[0].get(k) == v for k, v in expected.items()),
          "unexpected record for " + tool)
    return rows[0]


def verify_reads(read, f):
    """Check the entire incident against known IDs, including an invisible group."""
    single(read("hostgroup_get", groupids=[f["group"]]), "hostgroup_get",
           groupid=f["group"], name=f["name"])
    check(not read("hostgroup_get", groupids=[f["hidden_group"]]), "hidden group exposed")
    host = single(read("host_get", groupids=[f["group"]]), "host_get",
                  hostid=f["host"], host=f["name"])
    check(not read("host_get", hostids=[f["hidden"]]), "hidden host exposed")
    item = single(read("item_get", hostids=[host["hostid"]], itemids=[f["item"]]),
                  "item_get", itemid=f["item"], hostid=f["host"], key_="sdk.test", value_type="3")
    samples = read("history_get", itemids=[item["itemid"]], type="unsigned",
                   time_from=f["start"], time_till=f["end"])
    check(samples and all(row.get("itemid") == f["item"] and row.get("value") == "42"
                          and f["start"] <= int(row["clock"]) <= f["end"] for row in samples),
          "wrong item, time or history value")
    trigger = single(read("trigger_get", triggerids=[f["trigger"]]), "trigger_get",
                     triggerid=f["trigger"], description="fixture problem")
    single(read("problem_get", eventids=[f["event"]]), "problem_get",
           eventid=f["event"], objectid=trigger["triggerid"])
    window = single(read("maintenance_get", maintenanceids=[f["maintenance"]]),
                    "maintenance_get", maintenanceid=f["maintenance"], name=f["name"] + "-window")
    single(window["hosts"], "maintenance hosts", hostid=f["host"])


def refused(result):
    body = json.loads(tool_text(result, "maintenance_create"))
    check(body.get("applied") is False and body.get("outcome") == "declined", "expected refusal")


def audit_actions(rows, uid, mid):
    return sorted(str(row["action"]) for row in rows
                  if str(row["userid"]) == uid and str(row["resourcetype"]) == "27"
                  and str(row["resourceid"]) == mid)


def recorded(row, uid, message, action):
    matches = [a for a in row["acknowledges"] if str(a["userid"]) == uid
               and a["message"] == message and int(a["action"]) == action]
    check(len(matches) <= 1, "duplicate event update")
    return bool(matches)
