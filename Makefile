.PHONY: all fmt fix lint gitleaks install install-codex install-dprint install-gitleaks install-golangci-lint install-dev-tools

GOCACHE ?= /tmp/gomut-gocache
GOLANGCI_LINT_CACHE ?= $(CURDIR)/.cache/golangci-lint
GOLANGCI_LINT_VERSION := v2.16.0
GOLANGCI_LINT := $(CURDIR)/.cache/bin/$(GOLANGCI_LINT_VERSION)/golangci-lint
LOCAL_BIN ?= $(HOME)/.local/bin
DPRINT_INSTALL ?= $(HOME)/.dprint
DPRINT_CACHE_DIR ?= $(CURDIR)/.cache/dprint
export PATH := $(DPRINT_INSTALL)/bin:$(LOCAL_BIN):$(PATH)

fmt: fix
	GOCACHE=$(GOCACHE) GOLANGCI_LINT_CACHE=$(GOLANGCI_LINT_CACHE) "$(GOLANGCI_LINT)" fmt
	DPRINT_CACHE_DIR="$(DPRINT_CACHE_DIR)" dprint fmt

fix: $(GOLANGCI_LINT)
	GOCACHE=$(GOCACHE) GOLANGCI_LINT_CACHE=$(GOLANGCI_LINT_CACHE) "$(GOLANGCI_LINT)" run --fix ./...

lint: gitleaks fmt
	GOCACHE=$(GOCACHE) GOLANGCI_LINT_CACHE=$(GOLANGCI_LINT_CACHE) "$(GOLANGCI_LINT)" run ./...

gitleaks:
	gitleaks detect --no-banner --redact --source .

install:
	go install ./cmd/gomut

install-codex:
	@set -eu; \
	if ! command -v codex >/dev/null 2>&1; then \
		curl -fsSL https://chatgpt.com/codex/install.sh | sh; \
	fi; \
	codex --version

install-dprint:
	@set -eu; \
	mkdir -p '$(DPRINT_INSTALL)/bin'; \
	if ! command -v dprint >/dev/null 2>&1; then \
		curl -fsSL https://dprint.dev/install.sh | sh; \
	fi
	dprint --version

install-gitleaks:
	@set -eu; \
	mkdir -p '$(LOCAL_BIN)'; \
	if ! command -v gitleaks >/dev/null 2>&1; then \
		tmpdir="$$(mktemp -d)"; \
		url="$$(curl -fsSL https://api.github.com/repos/gitleaks/gitleaks/releases/latest | grep -Eo '"browser_download_url": *"[^"]+"' | cut -d'"' -f4 | grep -E 'linux.*(x64|amd64).*\.tar\.gz$$' | head -n1)"; \
		[ -n "$$url" ]; \
		curl -fsSL "$$url" -o "$$tmpdir/gitleaks.tar.gz"; \
		tar -xzf "$$tmpdir/gitleaks.tar.gz" -C "$$tmpdir"; \
		binary="$$(find "$$tmpdir" -type f -name gitleaks -perm -u+x | head -n1)"; \
		install -m 755 "$$binary" '$(LOCAL_BIN)/gitleaks'; \
		rm -rf "$$tmpdir"; \
	fi

install-golangci-lint: $(GOLANGCI_LINT)

$(GOLANGCI_LINT): go.mod
	GOBIN="$(@D)" GOCACHE=$(GOCACHE) GOTOOLCHAIN="$$(go env GOVERSION)" \
		go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

install-dev-tools: install-codex install-dprint install-gitleaks install-golangci-lint
