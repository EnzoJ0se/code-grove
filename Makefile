BINARY := codegrove
CMD := ./cmd/codegrove
DIST_DIR := dist
INSTALL_DIR := $(HOME)/.local/bin
INSTALL_PATH := $(INSTALL_DIR)/$(BINARY)

.PHONY: test build build-all install uninstall clean

test:
	go test ./...

build:
	mkdir -p "$(DIST_DIR)"
	CGO_ENABLED=0 go build -o "$(DIST_DIR)/$(BINARY)" $(CMD)

build-all:
	mkdir -p "$(DIST_DIR)"
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -o "$(DIST_DIR)/$(BINARY)-darwin-arm64" $(CMD)
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -o "$(DIST_DIR)/$(BINARY)-darwin-amd64" $(CMD)
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o "$(DIST_DIR)/$(BINARY)-linux-arm64" $(CMD)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o "$(DIST_DIR)/$(BINARY)-linux-amd64" $(CMD)

install: build
	mkdir -p "$(INSTALL_DIR)"
	cp "$(DIST_DIR)/$(BINARY)" "$(INSTALL_PATH)"
	chmod 0755 "$(INSTALL_PATH)"
	@printf 'Installed %s\n' '$(INSTALL_PATH)'
	@printf 'Ensure %s is in your PATH.\n' '$(INSTALL_DIR)'

uninstall:
	rm -f "$(INSTALL_PATH)"
	@printf 'Removed %s\n' '$(INSTALL_PATH)'

clean:
	rm -rf "$(DIST_DIR)"
