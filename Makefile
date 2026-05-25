.PHONY: build test test-int lint load-test seed

# Build the binary
build:
	go build -o bin/api ./cmd/api

# Run unit tests
test:
	go test ./... -count=1 -v

# Run integration tests (requires Docker)
test-int:
	go test -tags=integration -count=1 -v ./tests/integration/...

# Run all tests (unit + integration)
test-all: test test-int

# Run linter
lint:
	golangci-lint run ./...

# Seed database with test data (requires running DB)
seed:
	go run ./cmd/seed

# Load test with vegeta (install: go install github.com/tsenart/vegeta/v12@latest)
load-test:
	@echo "Checking server at http://127.0.0.1:8080..."
	@curl -sf http://127.0.0.1:8080/_info > /dev/null 2>&1 || (echo "Server is not running! Start with: docker-compose up -d"; exit 1)
	vegeta attack -targets=tests/load/targets.txt -rate=50 -duration=10s | vegeta report

.DEFAULT_GOAL := build
