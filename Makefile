BIN := ragit
PKG := ./cmd/ragit

.PHONY: build install test lint tidy clean

build:
	go build -o bin/$(BIN) $(PKG)

install:
	go install $(PKG)

test:
	go test ./...

lint:
	go vet ./...

tidy:
	go mod tidy

clean:
	rm -rf bin
