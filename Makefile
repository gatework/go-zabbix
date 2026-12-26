# Development tools use the published standard without runtime dependencies.
include standard.mk

CHECK_EXTRA := build integration-compile

.PHONY: build integration-compile integration
build:
	$(GO) build ./...

integration-compile:
	$(GO) test -tags=integration -run '^$$' ./...

# The script owns an isolated disposable Zabbix/PostgreSQL stack.
integration: integration-74 integration-80

.PHONY: integration-74 integration-80 integration-apm integration-mcp
integration-74:
	bash scripts/integration.sh 7.4 -v

integration-80:
	bash scripts/integration.sh 8.0 -v

integration-apm:
	bash scripts/integration.sh apm -v

integration-mcp:
	python3 -B -m unittest discover -s scripts -p 'test_mcp*.py'
	bash scripts/integration.sh mcp

.PHONY: mcp-up mcp-codex mcp-down
mcp-up:
	bash scripts/integration.sh lab
mcp-codex:
	bash scripts/mcp_lab.sh codex
mcp-down:
	bash scripts/mcp_lab.sh down

# CI overrides CHECK_EXTRA for the live fixture. Keep drift detection on check.
.PHONY: generate check-generated check-examples
generate:
	$(GO) run scripts/contractgen.go

check-generated:
	$(GO) run scripts/contractgen.go -check

check-examples:
	GO="$(GO)" bash scripts/check-examples.sh

check: check-generated check-examples
