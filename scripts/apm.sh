#!/usr/bin/env bash
# Source only from integration.sh after creating an isolated project.
[[ $project =~ ^go-zabbix-it-[0-9]+-[0-9]+$ && $ZABBIX_TAG == 8.0.1 ]] || exit 2
"${compose[@]}" up -d clickhouse
address=$("${compose[@]}" port clickhouse 8123)
for ((attempt=0; attempt<60; attempt++)); do
  if curl -fs --max-time 3 "http://$address/ping" | grep -q 'Ok'; then break; fi
  sleep 1
done
((attempt<60)) || exit 1
# Import the upstream schema without storing a second copy in this SDK.
(
  work=$(mktemp -d)
  trap 'cd / && python3 -c "import shutil,sys; shutil.rmtree(sys.argv[1])" "$work"' EXIT
  cp scripts/clickhouse.sha256 "$work/"
  cd "$work"
  while read -r hash file; do
    curl -fsSL --retry 3 --max-time 40 \
      "https://raw.githubusercontent.com/zabbix/zabbix/8.0.1/database/clickhouse/$file" -o "$file"
  done < clickhouse.sha256
  shasum -a 256 -c clickhouse.sha256
  chmod +x otel*.sh
  bash otel_all.sh -s "http://$address" -u zabbix -p fixture
)
"${compose[@]}" up -d telemetry-proxy collector
export ZABBIX_OTLP="http://$("${compose[@]}" port collector 4318)"
wait_http "$ZABBIX_OTLP"
