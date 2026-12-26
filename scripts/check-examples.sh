#!/usr/bin/env bash
# Compile the published instructions as an offline consumer of this checkout.
set -euo pipefail

root=$(pwd -P)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

extract_examples() {
    awk '
        /^# Earlier migrations[[:space:]]*$/ { exit }
        /^```go[[:space:]]*$/ { active = 1; next }
        active && /^```[[:space:]]*$/ { active = 0; blocks++; print ""; next }
        active { print }
        END { if (active || !blocks) exit 1 }
    ' "$1"
}

mkdir "$work/readme" "$work/migration"
extract_examples README.md > "$work/readme/main.go"
extract_examples MIGRATION.md > "$work/migration/examples.go"

# Resolve the same toolchain as make before disabling workspace and proxy use.
go_bin=$("${GO:-go}" env GOROOT)/bin/go
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off
cd "$work"
printf 'module example.invalid/sdk-consumer\n' > go.mod
"$go_bin" mod edit -go=1.26.0 -require=github.com/gatework/go-zabbix@v0.0.0 \
    -replace="github.com/gatework/go-zabbix=$root"
"$go_bin" build -mod=readonly ./...
