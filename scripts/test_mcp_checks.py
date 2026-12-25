"""Negative controls for the disposable MCP acceptance checks."""
import json
import unittest

from mcp_checks import READ, audit_actions, recorded, records, refused, verify_reads


def result(body, error=False):
    return dict(content=[dict(type="text", text=json.dumps(body))], isError=error)


class MCPChecks(unittest.TestCase):
    def test_records(self):
        payload = dict(results=[dict(hostid="7")], count=1, truncated=False)
        self.assertEqual(records(result(payload), "host_get"), payload["results"])
        for change in (dict(count=0), dict(count=True), dict(results=["7"]),
                       dict(truncated=True), dict(truncated_by="size")):
            with self.subTest(change=change), self.assertRaises(RuntimeError):
                records(result({**payload, **change}), "host_get")
        for invalid in (result(payload, True), dict(result(payload), inputRequests={"approval": {}})):
            with self.assertRaises(RuntimeError):
                records(invalid, "host_get")

    def test_correlated_reads(self):
        fixture = dict(name="demo", group="1", hidden_group="2", host="3", hidden="4",
                       item="5", trigger="6", event="7", maintenance="8", start=10, end=20)
        rows = dict(hostgroup_get=dict(groupid="1", name="demo"), host_get=dict(hostid="3", host="demo"),
                    item_get=dict(itemid="5", hostid="3", key_="sdk.test", value_type="3"),
                    history_get=dict(itemid="5", clock="10", value="42"),
                    trigger_get=dict(triggerid="6", description="fixture problem"),
                    problem_get=dict(eventid="7", objectid="6"),
                    maintenance_get=dict(maintenanceid="8", name="demo-window", hosts=[dict(hostid="3")]))
        seen = set()

        def read(name, **args):
            seen.add(name)
            if args.get("groupids") == ["2"] or args.get("hostids") == ["4"]:
                return []
            return [rows[name]]

        verify_reads(read, fixture)
        self.assertEqual(set(READ), seen)
        with self.assertRaises(RuntimeError):
            verify_reads(lambda name, **args: [rows[name]], fixture)
        for name, changes in (
                ("host_get", dict(hostid="4")), ("item_get", dict(hostid="4")),
                ("history_get", dict(itemid="9")), ("history_get", dict(value="142")),
                ("history_get", dict(clock="21")), ("problem_get", dict(objectid="9")),
                ("maintenance_get", dict(hosts=[dict(hostid="4")]))):
            with self.subTest(name=name, changes=changes), self.assertRaises(RuntimeError):
                original = rows[name]
                rows[name] = dict(original, **changes)
                try:
                    verify_reads(read, fixture)
                finally:
                    rows[name] = original

    def test_decline_requires_a_decision(self):
        refusal = dict(applied=False, outcome="declined")
        refused(result(refusal))
        for invalid in (result(refusal, True), result(dict(applied=False)),
                        result(dict(refusal, applied=True)), result(dict(refusal, outcome="failed"))):
            with self.assertRaises(RuntimeError):
                refused(invalid)

    def test_exact_change_evidence(self):
        event = dict(userid="1", action="6", message="ack")
        for change in (dict(userid="2"), dict(action="4"), dict(message="annotate")):
            self.assertFalse(recorded(dict(acknowledges=[dict(event, **change)]), "1", "ack", 6))
        self.assertTrue(recorded(dict(acknowledges=[event]), "1", "ack", 6))
        with self.assertRaises(RuntimeError):
            recorded(dict(acknowledges=[event, event]), "1", "ack", 6)
        create = dict(userid="1", action="0", resourcetype="27", resourceid="3")
        update = dict(create, action="1")
        unrelated = [dict(create, userid="2"), dict(update, resourcetype="2"), dict(update, resourceid="4")]
        self.assertEqual(audit_actions([update, create, *unrelated], "1", "3"), ["0", "1"])
        self.assertNotEqual(audit_actions([update, create, update], "1", "3"), ["0", "1"])


if __name__ == "__main__":
    unittest.main()
