CONFIG ?= config.env
BINARY ?= main

.PHONY: build build-linux run test vet mocks proto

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

proto:
	cd internal/exchangepb && protoc --go_out=paths=source_relative:. --go-grpc_out=paths=source_relative:. exchange.proto

mocks:
	go generate ./internal/...

.PHONY: swagger

swagger:
	cd docs && go tool swag init -g annotations.go -d .,../models,../internal/errorcustom -o . --requiredByDefault --parseFuncBody
