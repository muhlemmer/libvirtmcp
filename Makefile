export CGO_ENABLED=0

GOLANGCI_LINT_VERSION := v2.16.0
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

.PHONY: build vet test lint check-static check clean

build:
	go build -trimpath -ldflags '-s -w -X main.version=$(VERSION)' -o bin/libvirt-mcp ./cmd/libvirt-mcp

vet:
	go vet ./...

test:
	go test ./...

lint:
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION) run

check-static: build
	go version -m bin/libvirt-mcp | grep -q 'CGO_ENABLED=0'
	file bin/libvirt-mcp | grep -q 'statically linked'

check: vet test lint check-static

clean:
	rm -rf bin
