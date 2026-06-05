.PHONY: dev build clean run test

dev:
	go run ./cmd/server

build:
	go build -o bin/gateway-hub ./cmd/server

clean:
	rm -rf bin/ data/

run: build
	./bin/gateway-hub

test:
	go test ./...

tidy:
	go mod tidy

lint:
	go vet ./...
