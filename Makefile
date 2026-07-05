.PHONY: proto build test run-agent run-collector run-mockapp clean

PROTO_DIR := proto
PROTO_OUT := internal/proto

proto:
	protoc --go_out=. --go_opt=module=github.com/irfan-iiitr/log-tailer \
		--go-grpc_out=. --go-grpc_opt=module=github.com/irfan-iiitr/log-tailer \
		$(PROTO_DIR)/logtail.proto

build:
	go build -o bin/agent ./cmd/agent
	go build -o bin/collector ./cmd/collector
	go build -o bin/mockapp ./cmd/mockapp

test:
	go test ./...

run-agent:
	go run ./cmd/agent

run-collector:
	go run ./cmd/collector

run-mockapp:
	go run ./cmd/mockapp

clean:
	rm -rf bin/
