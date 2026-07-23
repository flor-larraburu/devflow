BIN := devflow
PKG := ./cmd/devflow

.PHONY: build install install-quick uninstall test lint tidy clean build-all

build:
	go build -o bin/$(BIN) $(PKG)

install:
	@./scripts/install.sh

install-quick:
	go install $(PKG)
	@echo "✔ Instalado en $$(go env GOPATH)/bin/$(BIN)"
	@command -v $(BIN) >/dev/null 2>&1 && echo "✔ '$(BIN)' está en tu PATH" \
		|| echo "⚠ Añade a tu shell rc: export PATH=\"$$(go env GOPATH)/bin:\$$PATH\""
	@echo "Ejecuta 'devflow init' para configurar"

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
	rm -rf bin dist

build-all:
	@mkdir -p dist
	GOOS=darwin GOARCH=amd64 go build -o dist/devflow-darwin-amd64 $(PKG)
	GOOS=darwin GOARCH=arm64 go build -o dist/devflow-darwin-arm64 $(PKG)
	GOOS=linux GOARCH=amd64 go build -o dist/devflow-linux-amd64 $(PKG)
	GOOS=windows GOARCH=amd64 go build -o dist/devflow-windows-amd64.exe $(PKG)
	@echo "✔ Binarios generados en dist/"
