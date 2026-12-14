APP      ?= arch-ops-services
PREFIX   ?= /usr/local
BINDIR   ?= $(PREFIX)/bin
GO       ?= go
LDFLAGS  ?= -s -w

.PHONY: build install run uninstall clean

build:
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(APP) ./cmd/$(APP)

install: build
	install -Dm755 bin/$(APP) $(BINDIR)/$(APP)

run:
	$(GO) run ./cmd/$(APP)

uninstall:
	rm -f $(BINDIR)/$(APP)

clean:
	rm -rf bin
