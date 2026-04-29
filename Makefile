BINARY   := gert-tui
VERSION  := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS  := -ldflags "-X main.Version=$(VERSION) -s -w"
OUTDIR   := dist

.PHONY: all build clean dist darwin-arm64 darwin-amd64 linux-amd64 linux-arm64 test vet test-e2e

all: build

build:
	go build $(LDFLAGS) -o $(BINARY) ./cmd/gert-tui/

dist: darwin-arm64 darwin-amd64 linux-amd64 linux-arm64

darwin-arm64:
	mkdir -p $(OUTDIR)
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) \
		-o $(OUTDIR)/$(BINARY)-darwin-arm64 ./cmd/gert-tui/

darwin-amd64:
	mkdir -p $(OUTDIR)
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) \
		-o $(OUTDIR)/$(BINARY)-darwin-amd64 ./cmd/gert-tui/

linux-amd64:
	mkdir -p $(OUTDIR)
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) \
		-o $(OUTDIR)/$(BINARY)-linux-amd64 ./cmd/gert-tui/

linux-arm64:
	mkdir -p $(OUTDIR)
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) \
		-o $(OUTDIR)/$(BINARY)-linux-arm64 ./cmd/gert-tui/

clean:
	rm -f $(BINARY)
	rm -rf $(OUTDIR)/

test:
	go test ./... -count=1

vet:
	go vet ./...

test-e2e: build
	cd tui-tests && npm test
