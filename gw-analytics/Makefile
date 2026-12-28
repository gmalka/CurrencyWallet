CONFIG ?= config.env
BINARY ?= main

.PHONY: build build-linux run test vet mocks

build:
	go build -o "$(BINARY)" ./cmd

build-linux:
	GOOS=linux GOARCH=amd64 go build -o "$(BINARY)" ./cmd

run:
	go run ./cmd -c "$(CONFIG)"

test:
	go test ./...

vet:
	go vet ./...

mocks:
	go generate ./internal/...
