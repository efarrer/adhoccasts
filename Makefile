.PHONY: build vet test check deploy logs logs-follow clean

GO ?= $(shell command -v go 2>/dev/null || echo /usr/local/go/bin/go)
SERVICE ?= adhoccasts.service
PKG ?= ./...
RUN ?=
VERBOSE ?= 0
LINES ?= 50

SYSTEMCTL_USER := XDG_RUNTIME_DIR="/run/user/$$(id -u)" systemctl --user
JOURNALCTL_USER := XDG_RUNTIME_DIR="/run/user/$$(id -u)" journalctl --user

build:
	$(GO) build -o adhoccasts.tmp ./cmd/adhoccasts
	mv -f adhoccasts.tmp adhoccasts

vet:
	$(GO) vet ./cmd/... ./server/... ./filesystem/... ./filetypes/...

test:
	$(GO) test $(if $(filter 1,$(VERBOSE)),-v) $(if $(RUN),-run $(RUN)) $(PKG)

check: vet test build

deploy: build
	$(SYSTEMCTL_USER) restart $(SERVICE)
	$(SYSTEMCTL_USER) is-active $(SERVICE)
	$(JOURNALCTL_USER) -u $(SERVICE) -n 10 --no-pager

logs:
	$(JOURNALCTL_USER) -u $(SERVICE) -n $(LINES) --no-pager

logs-follow:
	$(JOURNALCTL_USER) -u $(SERVICE) -f

clean:
	rm -f adhoccasts.tmp
