.PHONY: test test-integration build web vet clean

BINARY_CLI=issue2md
BINARY_WEB=issue2mdweb

test:
	go test ./internal/...

test-integration:
	go test -tags=integration ./internal/...

build:
	go build -o $(BINARY_CLI) ./cmd/issue2md/

web:
	go build -o $(BINARY_WEB) ./cmd/issue2mdweb/

vet:
	go vet ./...

clean:
	rm -f $(BINARY_CLI) $(BINARY_WEB)
