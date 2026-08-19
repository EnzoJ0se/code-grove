BINARY := codegrove
ALIAS := cg
GO ?= go
GOFMT ?= gofmt
GO_TOOL_BIN := $(shell gobin="$$($(GO) env GOBIN)"; if [ -n "$$gobin" ]; then printf "%s" "$$gobin"; else printf "%s/bin" "$$($(GO) env GOPATH)"; fi)
GOIMPORTS ?= $(GO_TOOL_BIN)/goimports
GOLANGCI_LINT ?= $(GO_TOOL_BIN)/golangci-lint
GOVULNCHECK ?= $(GO_TOOL_BIN)/govulncheck
CMD := ./cmd/codegrove
DIST_DIR := dist
INSTALL_DIR := $(HOME)/.local/bin
INSTALL_PATH := $(INSTALL_DIR)/$(BINARY)
ALIAS_PATH := $(INSTALL_DIR)/$(ALIAS)

.PHONY: tools fmt fmt-check test vet lint lint-fix vuln check build build-all install uninstall clean

tools:
	$(GO) install golang.org/x/tools/cmd/goimports@latest
	$(GO) install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	$(GO) install golang.org/x/vuln/cmd/govulncheck@latest

fmt:
	$(GOFMT) -w ./cmd ./internal
	"$(GOIMPORTS)" -w ./cmd ./internal

fmt-check:
	@files="$$($(GOFMT) -l ./cmd ./internal)"; \
	if [ -n "$$files" ]; then \
		printf 'Files need gofmt:\n%s\n' "$$files"; \
		exit 1; \
	fi
	@files="$$($(GOIMPORTS) -l ./cmd ./internal)"; \
	if [ -n "$$files" ]; then \
		printf 'Files need goimports:\n%s\n' "$$files"; \
		exit 1; \
	fi

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

lint:
	"$(GOLANGCI_LINT)" run ./...

lint-fix:
	"$(GOLANGCI_LINT)" run --fix ./...

vuln:
	"$(GOVULNCHECK)" ./...

check: fmt-check test vet lint

build:
	mkdir -p "$(DIST_DIR)"
	CGO_ENABLED=0 $(GO) build -o "$(DIST_DIR)/$(BINARY)" $(CMD)

build-all:
	mkdir -p "$(DIST_DIR)"
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 $(GO) build -o "$(DIST_DIR)/$(BINARY)-darwin-arm64" $(CMD)
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 $(GO) build -o "$(DIST_DIR)/$(BINARY)-darwin-amd64" $(CMD)
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GO) build -o "$(DIST_DIR)/$(BINARY)-linux-arm64" $(CMD)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build -o "$(DIST_DIR)/$(BINARY)-linux-amd64" $(CMD)

install: build
	mkdir -p "$(INSTALL_DIR)"
	@if [ -e "$(ALIAS_PATH)" ] || [ -L "$(ALIAS_PATH)" ]; then \
		if [ ! -L "$(ALIAS_PATH)" ] || [ "$$(readlink "$(ALIAS_PATH)")" != "$(INSTALL_PATH)" ]; then \
			printf 'Alias path exists and is not managed by CodeGrove: %s\n' '$(ALIAS_PATH)' >&2; \
			printf 'Remove it manually or install with a different ALIAS value.\n' >&2; \
			exit 1; \
		fi; \
	fi
	cp "$(DIST_DIR)/$(BINARY)" "$(INSTALL_PATH)"
	chmod 0755 "$(INSTALL_PATH)"
	ln -sf "$(INSTALL_PATH)" "$(ALIAS_PATH)"
	@printf 'Installed %s\n' '$(INSTALL_PATH)'
	@printf 'Installed alias %s -> %s\n' '$(ALIAS_PATH)' '$(INSTALL_PATH)'
	@printf 'Ensure %s is in your PATH.\n' '$(INSTALL_DIR)'

uninstall:
	@if [ -L "$(ALIAS_PATH)" ] && [ "$$(readlink "$(ALIAS_PATH)")" = "$(INSTALL_PATH)" ]; then \
		rm -f "$(ALIAS_PATH)"; \
		printf 'Removed %s\n' '$(ALIAS_PATH)'; \
	elif [ -e "$(ALIAS_PATH)" ] || [ -L "$(ALIAS_PATH)" ]; then \
		printf 'Preserved unmanaged alias path %s\n' '$(ALIAS_PATH)'; \
	fi
	rm -f "$(INSTALL_PATH)"
	@printf 'Removed %s\n' '$(INSTALL_PATH)'

clean:
	rm -rf "$(DIST_DIR)"
