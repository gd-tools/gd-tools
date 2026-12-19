# Copyright (c) 2025-2026 Volker Wiegand

GO      ?= go
VERSION ?= $(shell git describe --tags --always --dirty)
DATE    := $(shell date +%Y-%m-%d_%H-%M-%S)

LDFLAGS = -X github.com/gd-tools/gd-tools/foundation.Version=$(VERSION) \
          -X github.com/gd-tools/gd-tools/foundation.Date=$(DATE)

AGENT    = deploy/artifacts/gd-tools-linux-amd64
PROJECT  = github.com/gd-tools/gd-tools
LICENSES = MIT,BSD-2-Clause,BSD-3-Clause,Apache-2.0

.PHONY: all binaries embedded-agent embedded-gdt install clean \
        format format-check check vet test test-race cover \
        license completion pull push

all: binaries

binaries: format
	CGO_ENABLED=0 $(GO) build \
		-ldflags "$(LDFLAGS)" -o bin/gdt ./gdt
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 $(GO) build \
		-ldflags "$(LDFLAGS)" -o bin/gd-tools ./gd-tools
	ctags -R --languages=Go .

embedded-agent:
	mkdir -p $(dir $(AGENT))
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 $(GO) build \
		-trimpath -ldflags "$(LDFLAGS)" -o $(AGENT) ./gd-tools

embedded-gdt: embedded-agent
	CGO_ENABLED=0 $(GO) build -trimpath -tags embedagent \
		-ldflags "$(LDFLAGS)" -o bin/gdt ./gdt
	ctags -R --languages=Go .

install: embedded-gdt
	sudo install bin/gdt /usr/local/bin

clean:
	rm -f bin/gdt bin/gd-tools $(AGENT) tags
	rm -rf dist

format:
	goimports -w .
	$(GO) mod tidy

format-check:
	@output=$$(goimports -l .) && \
		test -z "$$output" || { echo "$$output"; exit 1; }

check: vet test

vet:
	$(GO) vet ./...

test:
	$(GO) test -vet=off ./...

test-race:
	CGO_ENABLED=1 $(GO) test -race -vet=off ./...

cover:
	$(GO) test -cover ./...

license:
	go-licenses check --ignore=$(PROJECT) \
		--allowed_licenses=$(LICENSES) ./gdt ./gd-tools
	rm -rf bin/licenses
	go-licenses save --ignore=$(PROJECT) \
		--save_path=bin/licenses ./gdt ./gd-tools
	echo "THIRD-PARTY NOTICES" > THIRD-PARTY-NOTICES.txt
	find bin/licenses -type f | sort | while read -r file; do \
		echo; \
		echo "================================================================"; \
		echo "$${file#bin/licenses/}"; \
		echo "================================================================"; \
		echo; \
		cat "$$file" || exit 1; \
		echo; \
	done >> THIRD-PARTY-NOTICES.txt
	rm -rf bin/licenses

completion:
	sudo gdt completion --save

pull:
	git pull --rebase

push:
	git add .
	git commit -a
	git push

