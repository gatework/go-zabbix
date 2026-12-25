#!/usr/bin/env bash
# Run against a disposable stack; never reuse a development database.
set -euo pipefail

cd "$(dirname "$0")/.."
case "${1:-}" in
  7.4) export ZABBIX_TAG=7.4.16 ;;
  8.0|apm|mcp|lab) export ZABBIX_TAG=8.0.1 ;;
  *) echo 'choose 7.4, 8.0, apm or mcp' >&2; exit 2 ;;
esac
suite=$1
shift
if [[ $suite == lab ]]; then
  state="${TMPDIR:-/tmp}/go-zabbix-mcp-$UID"
  if [[ -e $state || -L $state ]]; then
    echo "Lab state exists. Use make mcp-down first." >&2
    exit 1
  fi
fi
project="go-zabbix-it-$(date +%s)-$$"
export ZABBIX_API_PORT=0 ZABBIX_SERVER_PORT=0
wait_http() {
  local endpoint=$1
  for ((i=0; i<60; i++)); do
    if curl -s -o /dev/null --max-time 2 "$endpoint"; then return 0; fi
    sleep 1
  done
  echo "Fixture endpoint unavailable" >&2
  return 1
}
compose=(docker compose -p "$project" -f docker-compose.yaml)
case "$suite" in
  apm) compose+=(-f compose.apm.yaml) ;;
  mcp|lab) compose+=(-f compose.mcp.yaml) ;;
esac

cleanup() {
  status=$?
  trap - EXIT
  if (( status != 0 )); then
    "${compose[@]}" ps --all || true
  fi
  "${compose[@]}" --profile approval-tests down --volumes --remove-orphans || status=1
  if [[ -n ${owned_state:-} ]]; then
    python3 -c 'import shutil,sys; shutil.rmtree(sys.argv[1])' "$owned_state"
  fi
  exit "$status"
}
owned_state=""
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

"${compose[@]}" up -d --pull missing postgresql-server zabbix-server zabbix-web-nginx-pgsql
address=$("${compose[@]}" port zabbix-web-nginx-pgsql 8080)
api="http://${address}/api_jsonrpc.php"
ready=false
for ((attempt=0; attempt<120; attempt++)); do
  response=$(curl --silent --show-error --fail --max-time 3 \
    -H 'Content-Type: application/json-rpc' \
    --data '{"jsonrpc":"2.0","method":"apiinfo.version","params":[],"id":1}' \
    "$api" 2>/dev/null) || response=''
  if [[ $response == *'"result":"'"$ZABBIX_TAG"'"'* ]]; then
    printf 'Zabbix API: %s\n' "$response"
    ready=true
    break
  fi
  sleep 1
done
if [[ "$ready" != true ]]; then
  printf 'Zabbix API did not become ready\n' >&2
  exit 1
fi

for service in postgresql-server zabbix-server zabbix-web-nginx-pgsql; do
  container=$("${compose[@]}" ps -q "$service")
  image=$(docker inspect --format '{{.Image}}' "$container")
  docker image inspect --format '{{json .RepoDigests}} {{.Architecture}}' "$image"
done

export ZABBIX_FIXTURE_PROJECT="$project"
case "$suite" in
  apm) source scripts/apm.sh; set -- "$@" -run '^TestIntegrationAPM$' ;;
  mcp|lab)
    export MCP_GATEWAY
    MCP_GATEWAY=$(docker network inspect "${project}_zabnet" -f '{{(index .IPAM.Config 0).Gateway}}')
    if [[ $suite == lab ]]; then
      umask 077
      mkdir -m 700 "$state" || { echo "Lab state exists. Use make mcp-down first." >&2; exit 1; }
      owned_state="$state"
      mkdir -m 700 "$state/codex" "$state/workspace"
      echo "$project" > "$state/project"
      "${compose[@]}" up -d mcp-read
      read_url="http://$("${compose[@]}" port mcp-read 8443)/mcp"
      wait_http "$read_url"
      python3 -B scripts/mcp_fixture.py "$api" "$read_url" "" "$state"
      sed "s|https://read.example.invalid/mcp|$read_url|" examples/mcp/codex.toml > "$state/codex/config.toml"
      # Drop the published frontend and server ports before starting Codex.
      "${compose[@]}" -f compose.private.yaml up -d zabbix-web-nginx-pgsql
      for ((i=0; i<60; i++)); do
        cid=$("${compose[@]}" ps -q zabbix-web-nginx-pgsql)
        if [[ $(docker inspect -f '{{.State.Health.Status}}' "$cid") == healthy ]]; then break; fi
        sleep 1
      done
      ((i<60)) || exit 1
      trap - EXIT
      echo "Read-only MCP lab ready at $read_url for one hour. Use make mcp-codex and make mcp-down."
      exit 0
    fi
    "${compose[@]}" --profile approval-tests up -d mcp-read mcp-change
    read_url="http://$("${compose[@]}" port mcp-read 8443)/mcp"
    write_url="http://$("${compose[@]}" --profile approval-tests port mcp-change 8443)/mcp"
    wait_http "$read_url"
    wait_http "$write_url"
    python3 -B scripts/mcp_fixture.py "$api" "$read_url" "$write_url"
    exit 0 ;;
esac
GOWORK=off go test -tags=integration -race -count=1 -timeout=10m "$@" ./... \
  -args -zbx.version="${ZABBIX_TAG%.*}" -zbx.url="$api" -zbx.user=Admin -zbx.pass=zabbix
