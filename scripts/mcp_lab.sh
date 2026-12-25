#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
umask 077
state="${TMPDIR:-/tmp}/go-zabbix-mcp-$UID"
if [[ ! -d $state || -L $state || ! -O $state || ! -f $state/project ]]; then
  echo "No owned lab state. Run make mcp-up." >&2
  exit 1
fi
project=$(cat "$state/project")
[[ $project =~ ^go-zabbix-it-[0-9]+-[0-9]+$ ]] || exit 2
case "${1:-}" in
  codex)
    export CODEX_HOME="$state/codex"
    unset ZABBIX_MCP_CHANGE_TOKEN
    export ZABBIX_MCP_READ_TOKEN
    ZABBIX_MCP_READ_TOKEN=$(cat "$state/read-token")
    python3 -B scripts/codex_read.py ;;
  down)
    docker compose -p "$project" -f docker-compose.yaml -f compose.mcp.yaml \
      --profile approval-tests down --volumes --remove-orphans
    python3 - "$state" <<'PY'
import shutil
import sys
shutil.rmtree(sys.argv[1])
PY
    ;;
  *) exit 2 ;;
esac
