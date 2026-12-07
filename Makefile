# Copyright (c) 2025-2026 Volker Wiegand

GO        ?= go
RELEASE_DATE    := $(or $(DATE),$(shell date -u +%Y-%m-%dT%H:%M:%SZ))
RELEASE_VERSION := $(or $(VERSION),0.0.0-dev.t$(shell date -u +%Y%m%d%H%M%S))

LDFLAGS   = -X 'github.com/gd-tools/gd-tools/foundation.Version=$(RELEASE_VERSION)' \
             -X 'github.com/gd-tools/gd-tools/foundation.Date=$(RELEASE_DATE)'

EMBEDDED_AGENT := deploy/artifacts/gd-tools-linux-amd64
GO_LICENSES ?= go-licenses
GO_LICENSES_VERSION := v2.0.1
RELEASE_MATERIALS := deploy/artifacts/release
SNAPSHOT_BUILD_INFO := $(RELEASE_MATERIALS)/licenses/BUILD-INFO

# Include untracked source files and the assets compiled into both binaries.
SRC := $(sort $(shell find . -type d \
	\( -name .git -o -name bin -o -name dist -o -path './deploy/artifacts' \) -prune \
	-o -type f -name '*.go' ! -name '*_test.go' -print))
ASSETS := $(sort $(shell find render/templates webrender/templates -type f))
BUILD_INFO := bin/.build-info
LOCAL_LDFLAGS = -X github.com/gd-tools/gd-tools/foundation.Version=$$(sed -n '1p' $(BUILD_INFO)) \
                -X github.com/gd-tools/gd-tools/foundation.Date=$$(sed -n '2p' $(BUILD_INFO))

.PHONY: all help binaries install format format-check check vet test test-race check-snapshot cover clean completion tags pull push embedded-agent embedded-gdt release-materials validate-release-version publish-release release homebrew-tap FORCE

all: binaries

help:
	@printf '%s\n' \
		'Local development' \
		'  make           Build the local binaries incrementally' \
		'  make check     Run go vet and go test' \
		'  make format    Run goimports and go mod tidy' \
		'  make format-check     Check Go formatting without editing files' \
		'  make test-race        Run Go tests with the race detector' \
		'  make check-snapshot   Verify snapshot checksums and the embedded agent' \
		'  make install   Install gdt with the embedded agent in /usr/local/bin' \
		'  make tags      Regenerate ctags' \
		'' \
		'Local commit and build' \
		'  git add <files>' \
		'  git commit -m "Describe the change"' \
		'  make embedded-gdt' \
		'  dist/local/gdt --version' \
		'' \
		'Automated release from main (example vX.Y.Z)' \
		'  git tag -a vX.Y.Z -m "Release vX.Y.Z"' \
		'  git push origin vX.Y.Z' \
		'  Watch the Release workflow. Rerun a failed Homebrew job on its own.' \
		'' \
		'Local release fallback (see docs/releases.md)' \
		'  Use one publisher per tag. Set GITHUB_TOKEN and HOMEBREW_TAP_TOKEN.' \
		'  make release VERSION=vX.Y.Z' \
		'  make homebrew-tap VERSION=vX.Y.Z  # retry only the tap update' \
		'' \
		'GoReleaser --clean replaces the contents of dist/.'

binaries: bin/gdt bin/gd-tools

# Refresh the shared linker metadata only when the build inputs change.
# The content signature also detects deleted files and inputs with older mtimes.
$(BUILD_INFO): FORCE
	@mkdir -p $(@D)
	@set -e; \
		inputs=$$(cksum Makefile go.mod go.sum $(SRC) $(ASSETS)); \
		signature=$$(printf '%s\n' "$$inputs" "$(GO)" "$(GOOS)" "$(GOARCH)" "$(GOAMD64)" "$(GOFLAGS)" "$(GOTOOLCHAIN)" "$(VERSION)" "$(DATE)" | cksum); \
		if test -f "$@" && test "$$signature" = "$$(sed -n '3p' "$@")"; then exit 0; fi; \
		timestamp=$$(date -u +%Y-%m-%dT%H:%M:%SZ); \
		version="$(VERSION)"; build_date="$(DATE)"; \
		if test -z "$$version"; then \
			version="0.0.0-dev.t$$(printf '%s' "$$timestamp" | tr -d 'T:Z-').s$${signature%% *}"; \
		fi; \
		tmp=$$(mktemp "$@.XXXXXX"); \
		trap 'rm -f "$$tmp"' EXIT; \
		printf '%s\n' "$$version" "$${build_date:-$$timestamp}" "$$signature" > "$$tmp"; \
		mv "$$tmp" "$@"

bin/gdt: $(BUILD_INFO)
	CGO_ENABLED=0 $(GO) build -o $@ -ldflags "$(LOCAL_LDFLAGS)" ./gdt

bin/gd-tools: $(BUILD_INFO)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 $(GO) build \
		-o $@ -ldflags "$(LOCAL_LDFLAGS)" ./gd-tools

install: embedded-gdt
	sudo install dist/local/gdt /usr/local/bin

# Build once before compiling any client with the embedagent tag.
embedded-agent:
	mkdir -p $(dir $(EMBEDDED_AGENT))
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 $(GO) build \
		-trimpath -ldflags "$(LDFLAGS)" -o $(EMBEDDED_AGENT) ./gd-tools

# Build a deployable native client without installing it on the workstation.
embedded-gdt: embedded-agent
	mkdir -p dist/local
	CGO_ENABLED=0 $(GO) build -trimpath -tags embedagent \
		-ldflags "$(LDFLAGS)" -o dist/local/gdt ./gdt

release-materials: embedded-agent
	GO="$(GO)" GO_LICENSES="$(GO_LICENSES)" bash scripts/release-materials.sh \
		$(RELEASE_MATERIALS) "$(RELEASE_VERSION)" "$(RELEASE_DATE)" "$(GO_LICENSES_VERSION)"

validate-release-version publish-release homebrew-tap: private export RELEASE_TAG := $(value VERSION)

validate-release-version:
	@bash -c '[[ $$RELEASE_TAG =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$$ ]]' || \
		{ echo "Set VERSION to a stable release tag, such as v1.2.3" >&2; exit 1; }

publish-release: validate-release-version
	@test -n "$$GITHUB_TOKEN" || { echo "Set GITHUB_TOKEN before publishing" >&2; exit 1; }
	GORELEASER_CURRENT_TAG="$$RELEASE_TAG" goreleaser release --clean

release: validate-release-version
	@test -n "$$GITHUB_TOKEN" && test -n "$$HOMEBREW_TAP_TOKEN" || { echo "Set GITHUB_TOKEN and HOMEBREW_TAP_TOKEN before publishing" >&2; exit 1; }
	$(MAKE) publish-release
	$(MAKE) homebrew-tap

homebrew-tap: validate-release-version
	$(GO) run ./scripts/homebrew -publish "$$RELEASE_TAG"

format:
	goimports -w .
	$(GO) mod tidy

format-check:
	@output=$$(bash -o pipefail -c 'git ls-files -z --cached --others --exclude-standard -- "*.go" | \
		while IFS= read -r -d "" file; do \
			if [ -f "$$file" ]; then printf "%s\0" "./$$file"; fi; \
		done | xargs -0 goimports -l') || exit $$?; \
		if [ -n "$$output" ]; then \
			printf '%s\n' 'Go files requiring goimports:' "$$output" >&2; \
			exit 1; \
		fi

check: vet test

vet:
	$(GO) vet ./...

test:
	$(GO) test -vet=off ./...

test-race:
	CGO_ENABLED=1 $(GO) test -race -vet=off ./...

# Reuse the agent that GoReleaser already built for the snapshot.
check-snapshot: RELEASE_VERSION = $(shell sed -n 's/^Version: //p' $(SNAPSHOT_BUILD_INFO))
check-snapshot: RELEASE_DATE = $(shell sed -n 's/^Build date: //p' $(SNAPSHOT_BUILD_INFO))
check-snapshot:
	@test -s "$(SNAPSHOT_BUILD_INFO)" && test -n "$(RELEASE_VERSION)" && test -n "$(RELEASE_DATE)" || \
		{ echo "Missing snapshot build metadata. Run goreleaser release --snapshot first." >&2; exit 1; }
	cd dist && sha256sum --strict -c checksums.txt
	@test "$$(wc -l < dist/checksums.txt)" -eq 5 || \
		{ echo "Expected checksums for four client archives and one source archive." >&2; exit 1; }
	$(GO) test -tags embedagent -ldflags "$(LDFLAGS)" ./deploy -run '^TestEmbeddedAgentTargetAndVersion$$'

cover:
	$(GO) test -cover ./...

clean:
	rm -f bin/gdt bin/gd-tools $(BUILD_INFO) $(EMBEDDED_AGENT) dist/local/gdt tags

completion: bin/gdt
	sudo gdt completion --save

tags:
	ctags -R --languages=Go \
		--exclude=.git \
		--exclude=bin \
		--exclude=vendor .

pull:
	git pull --rebase

push:
	git add .
	git commit -a
	git push
