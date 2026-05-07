BIN := ragit
PKG := ./cmd/ragit

.PHONY: build install uninstall test lint tidy clean

build:
	go build -o bin/$(BIN) $(PKG)

install:
	go install $(PKG)
	@echo "✔ Instalado en $$(go env GOPATH)/bin/$(BIN)"
	@command -v $(BIN) >/dev/null 2>&1 && echo "✔ '$(BIN)' está en tu PATH" \
		|| echo "⚠ Añade a tu shell rc: export PATH=\"$$(go env GOPATH)/bin:\$$PATH\""

uninstall:
	rm -f $$(go env GOPATH)/bin/$(BIN)
	@echo "✔ Eliminado $$(go env GOPATH)/bin/$(BIN)"

test:
	go test ./...

lint:
	go vet ./...

tidy:
	go mod tidy

clean:
	rm -rf bin
