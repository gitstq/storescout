VERSION ?= 1.0.0
BINARY  := storescout
PKG     := ./...

.PHONY: all build test race cover fmt vet clean release tidy

all: fmt vet test build

build:
	go build -trimpath -ldflags "-s -w -X github.com/gitstq/storescout/internal/cli.Version=$(VERSION)" -o $(BINARY) .

test:
	go test $(PKG) -count=1

race:
	go test $(PKG) -race -count=1

cover:
	go test $(PKG) -count=1 -cover

fmt:
	gofmt -s -w .

vet:
	go vet $(PKG)

tidy:
	go mod tidy

release:
	bash scripts/build.sh

clean:
	rm -rf dist $(BINARY)
