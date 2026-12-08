.PHONY: help build install test lint fmt fmt-check tools update-tools clean

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")

# Development tools (gofumpt) are pinned in the isolated dev/tools module and run
# with `go tool`, so they stay out of the service's go.mod. Never `go install` them.
TOOLS_MOD := dev/tools/go.mod
GO_TOOL   := go tool -modfile=$(TOOLS_MOD)

# golangci-lint is not a tool of any module (its maintainers advise against
# building it as a dependency): it is installed at this exact version into bin/.
GOLANGCI_LINT_VERSION := v2.15.0
GOLANGCI_LINT         := bin/golangci-lint-$(GOLANGCI_LINT_VERSION)

help: # Command list
	@grep -E '^[a-zA-Z0-9 -]+:.*#' Makefile | sort | while read -r l; do \
		printf "\033[1;32m$$(echo $$l | cut -f 1 -d':')\033[00m:$$(echo $$l | cut -f 2- -d'#')\n"; done

build: # Build bin/skills
	go build -ldflags "-X main.version=$(VERSION)" -o bin/skills ./cmd/skills

install: # Install the skills CLI
	go install -ldflags "-X main.version=$(VERSION)" ./cmd/skills

test: # Run tests with the race detector
	go test -race ./...

tools: # Download and build the pinned dev tools (dev/tools/go.mod)
	go -C dev/tools mod download
	go -C dev/tools build -o /dev/null tool

update-tools: # Update all dev tools to their latest releases
	go -C dev/tools get tool
	go -C dev/tools mod tidy
	@$(MAKE) tools

$(GOLANGCI_LINT):
	@mkdir -p bin
	GOBIN=$(CURDIR)/bin go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	mv bin/golangci-lint $@

lint: $(GOLANGCI_LINT) # Run golangci-lint (pinned version)
	$(GOLANGCI_LINT) run

fmt: tools # Format the code with gofumpt
	$(GO_TOOL) gofumpt -l -w .

fmt-check: tools # Fail if any file is not gofumpt-formatted
	@out=$$($(GO_TOOL) gofumpt -l .); \
	if [ -n "$$out" ]; then echo "not gofumpt-formatted:"; echo "$$out"; exit 1; fi

clean: # Remove build output
	rm -rf bin/
