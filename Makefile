.PHONY: build test run-agent run-collector run-mockapp clean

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
