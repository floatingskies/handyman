APP      ?= handyman
VERSION  ?= 1.0.0
PREFIX   ?= /usr/local
BINDIR   ?= $(PREFIX)/bin
GO       ?= go
LDFLAGS  ?= -s -w -X main.version=$(VERSION)

.PHONY: build install run uninstall clean test vet fmt doctor

build:
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(APP) ./cmd/$(APP)

install: build
	mkdir -p $(BINDIR)
	install -m 755 bin/$(APP) $(BINDIR)/$(APP)

run:
	$(GO) run ./cmd/$(APP)

uninstall:
	rm -f $(BINDIR)/$(APP)

clean:
	rm -rf bin

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt:
	$(GO) fmt ./...

doctor: build
	./bin/$(APP) --doctor
