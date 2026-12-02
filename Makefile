GO ?= go
PREFIX ?= /usr/local
DESTDIR ?=

BINDIR  = $(DESTDIR)$(PREFIX)/bin
MANDIR  = $(DESTDIR)$(PREFIX)/share/man/man1
BASHDIR = $(DESTDIR)$(PREFIX)/share/bash-completion/completions
ZSHDIR  = $(DESTDIR)$(PREFIX)/share/zsh/site-functions
FISHDIR = $(DESTDIR)$(PREFIX)/share/fish/vendor_completions.d

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
DATE    ?= $(shell date +%Y-%m-%d)

LDFLAGS = -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)

.PHONY: all build test vet install uninstall completions cross release clean docs test-plugins test-scripts check-i18n source

all: build

build:
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags '$(LDFLAGS)' -o dbm ./cmd/dbm

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

completions: build
	@mkdir -p dist/completions
	./dbm completion bash > dist/completions/dbm.bash
	./dbm completion zsh  > dist/completions/_dbm
	./dbm completion fish > dist/completions/dbm.fish

install: build completions
	install -d $(BINDIR) $(MANDIR) $(BASHDIR) $(ZSHDIR) $(FISHDIR)
	install -m 0755 dbm $(BINDIR)/dbm
	install -m 0644 man/dbm.1 $(MANDIR)/dbm.1
	install -m 0644 dist/completions/dbm.bash $(BASHDIR)/dbm
	install -m 0644 dist/completions/_dbm    $(ZSHDIR)/_dbm
	install -m 0644 dist/completions/dbm.fish $(FISHDIR)/dbm.fish
	@echo "dbm installsdo en $(BINDIR)/dbm (version $(VERSION))"

uninstall:
	rm -f $(BINDIR)/dbm
	rm -f $(MANDIR)/dbm.1
	rm -f $(BASHDIR)/dbm
	rm -f $(ZSHDIR)/_dbm
	rm -f $(FISHDIR)/dbm.fish

# Offline source tarball for downstream packagers (Debian, Fedora, AUR).
source:
	@rm -rf dist/source-staging
	@mkdir -p dist/source-staging/dbm-$(VERSION)
	$(GO) mod vendor
	@cp -R go.mod go.sum cmd internal pkg vendor LICENSE README.md AGENTS.md \
		docs man locales Makefile .goreleaser.yaml connections.example.yml \
		dist/source-staging/dbm-$(VERSION)/
	tar -czf dist/dbm-$(VERSION)-source.tar.gz -C dist/source-staging dbm-$(VERSION)
	@rm -rf dist/source-staging
	@echo "Source tarball: dist/dbm-$(VERSION)-source.tar.gz"

cross:
	@mkdir -p dist
	CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 $(GO) build -trimpath -ldflags '$(LDFLAGS)' -o dist/dbm-linux-amd64 ./cmd/dbm
	CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 $(GO) build -trimpath -ldflags '$(LDFLAGS)' -o dist/dbm-linux-arm64 ./cmd/dbm
	CGO_ENABLED=0 GOOS=darwin  GOARCH=amd64 $(GO) build -trimpath -ldflags '$(LDFLAGS)' -o dist/dbm-darwin-amd64 ./cmd/dbm
	CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 $(GO) build -trimpath -ldflags '$(LDFLAGS)' -o dist/dbm-darwin-arm64 ./cmd/dbm
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GO) build -trimpath -ldflags '$(LDFLAGS)' -o dist/dbm-windows-amd64.exe ./cmd/dbm

test-plugins:
	python3 -m py_compile extensions/jsonrpc-python/dbm_example.py
	$(GO) test ./internal/plugin/... ./internal/wasm/... ./pkg/adaptertest/...

test-scripts:
	$(GO) test ./internal/script/...

check-i18n:
	@if grep -rnP '[\x{00E1}\x{00E9}\x{00ED}\x{00F3}\x{00FA}\x{00F1}\x{00BF}\x{00A1}]' \
		--include='*.go' --include='*.md' --include='*.yml' --include='*.1' \
		--include='Makefile' --include='*.py' --include='*.star' --include='*.wat' \
		. --exclude-dir=.git --exclude-dir=dist --exclude-dir=vendor; then \
		echo "Non-English characters found in source or docs"; exit 1; \
	fi
	@echo "All source and documentation text is English"

docs:
	@echo "Documentation: AGENTS.md and docs/*.md"

release:
	goreleaser release --clean

clean:
	rm -rf dist dbm
