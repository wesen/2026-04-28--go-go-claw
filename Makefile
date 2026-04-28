PI_AGENT_IMAGE ?= claw-pi-agent:latest

.PHONY: test build docker-build run-help

test:
	go test ./...

build:
	go build ./cmd/claw-agent

docker-build:
	docker build -f Dockerfile.pi-agent -t $(PI_AGENT_IMAGE) .

run-help:
	go run ./cmd/claw-agent --help
