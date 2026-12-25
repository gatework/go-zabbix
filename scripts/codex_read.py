"""Exercise a real Codex app-server without a model turn or a login."""
import json
import os
from pathlib import Path
import signal
import subprocess

from mcp_checks import READ, records, verify_reads

root = Path(os.environ["CODEX_HOME"])
workspace = root.parent / "workspace"
fixture = json.loads((workspace / "fixture.json").read_text())


def timeout(*_):
    raise TimeoutError("Codex read verification timed out")


signal.signal(signal.SIGALRM, timeout)
signal.alarm(75)
with subprocess.Popen(["codex", "--strict-config", "-a", "on-request", "-s", "read-only", "app-server"],
                      cwd=workspace, text=True, stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                      stderr=subprocess.DEVNULL) as client:
    def call(num, method, **params):
        msg = {"method": method, "params": params}
        if num:
            msg["id"] = num
        client.stdin.write(json.dumps(msg) + "\n")
        client.stdin.flush()
        if not num:
            return
        for line in client.stdout:
            reply = json.loads(line)
            if reply.get("id") == num and "method" not in reply:
                if "error" in reply:
                    raise RuntimeError("Codex rejected " + method)
                return reply["result"]
        raise RuntimeError("Codex closed before " + method)

    try:
        call(1, "initialize", clientInfo={"name": "zabbix_fixture", "version": "1.0.0"},
             capabilities={"experimentalApi": True})
        call(0, "initialized")
        session = call(2, "thread/start", ephemeral=True, sandbox="read-only", approvalPolicy="on-request",
                       cwd=str(workspace))["thread"]["id"]
        servers = call(3, "mcpServerStatus/list", threadId=session)["data"]
        changes = [s for s in servers if s["name"] == "zabbix_change"]
        tools = next((s["tools"] for s in servers if s["name"] == "zabbix_read"), {})
        if len(changes) != 1 or changes[0]["runtimeStatus"] != "disabled" or changes[0]["tools"] or set(tools) != set(READ):
            raise RuntimeError("unexpected Codex tool scope")
        def read(tool, **arguments):
            result = call(next(ids), "mcpServer/tool/call", threadId=session, server="zabbix_read",
                          tool=tool, arguments=arguments)
            return records(result, tool)

        ids = iter(range(4, 100))
        verify_reads(read, fixture)
        print("Codex app-server: all seven scoped reads verified, change profile disabled")
    finally:
        client.terminate()
        try:
            client.wait(timeout=4)
        except subprocess.TimeoutExpired:
            client.kill()
