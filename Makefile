SHELL := /bin/bash

APP     ?= api
BIN     := ./bin
VERSION ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo dev)

# Keep in sync with .github/workflows/ci.yml.
GOLANGCI_LINT_VERSION ?= v2.16.0
GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

.PHONY: all
all: fmt lint test build

# Run once after creating a repository from this template:
#   make init MODULE=github.com/acme/billing
.PHONY: init
init:
	@test -n "$(MODULE)" || { echo "usage: make init MODULE=github.com/acme/billing" >&2; exit 1; }
	@old="$$(GOWORK=off go list -m)" && go mod edit -module "$(MODULE)" && \
	grep -rlF --include='*.go' --include=.golangci.yml "$$old" . | \
		OLD="$$old" NEW="$(MODULE)" xargs perl -pi -e 's{\Q$$ENV{OLD}\E}{$$ENV{NEW}}g'
	@go build ./... && echo "Module renamed to $(MODULE)"

.PHONY: fmt
fmt:
	go fmt ./...
	go vet ./...

.PHONY: tidy
tidy:
	go mod tidy

# The import rules name the module path. If it is stale they match nothing and
# lint would pass regardless, so fail loudly instead.
.PHONY: check-lint-config
check-lint-config:
	@module="$$(GOWORK=off go list -m)"; grep -qF "$$module/" .golangci.yml || { \
		echo ".golangci.yml has import rules for another module; change them to $$module" >&2; exit 1; }

.PHONY: lint
lint: check-lint-config
	$(GOLANGCI_LINT) run ./...

.PHONY: test
test:
	go test -race -shuffle=on ./...

# CGO_ENABLED=0 yields a static binary that also runs in Alpine, distroless
# and scratch images.
.PHONY: build
build:
	mkdir -p $(BIN)
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=$(VERSION)" \
		-o $(BIN)/$(APP) ./cmd/$(APP)

.PHONY: run
run: build
	$(BIN)/$(APP)

.PHONY: clean
clean:
	rm -rf $(BIN) cover.out

.PHONY: ci
ci: all
