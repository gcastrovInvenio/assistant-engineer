# Developer tasks. Everything here runs offline.
GO ?= go
PKG := ./...

.PHONY: all build test vet fmt fmt-check audit validate check sums release-check clean

all: check

build: ## compile the helper into dist/ (the plugin itself compiles it on first use)
	GOFLAGS=-mod=readonly GOPROXY=off CGO_ENABLED=0 $(GO) build -trimpath -o dist/assistantengineer ./cmd/assistantengineer

test: ## unit and integration tests
	$(GO) test -count=1 $(PKG)

vet:
	$(GO) vet $(PKG)

fmt:
	gofmt -w cmd internal assets.go

fmt-check:
	@out=$$(gofmt -l cmd internal assets.go); if [ -n "$$out" ]; then echo "Run 'make fmt'. Unformatted:"; echo "$$out"; exit 1; fi

audit: ## no outgoing network calls, no compiled programs (same checks users can run)
	$(GO) run ./cmd/assistantengineer --root . verify | tee /dev/null | grep -q '"network": \[\]' || (echo "audit failed"; exit 1)
	@echo "audit ok"

validate: ## validate the plugin package with the Claude Code CLI, when it is installed
	@if command -v claude >/dev/null 2>&1; then claude plugin validate .; else echo "claude CLI not found; skipped"; fi

check: fmt-check vet test audit validate ## everything that must pass before a commit

sums: ## write the SHA-256 fingerprints of every source file
	$(GO) run ./cmd/assistantengineer --root . checksums --write

release-check: check ## run on a release tag: fingerprints must match the files
	$(GO) run ./cmd/assistantengineer --root . verify | grep -q '"ok": true' || (echo "fingerprints do not match; run 'make sums'"; exit 1)

clean:
	rm -rf dist
