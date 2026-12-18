.PHONY: help setup setup-verifier build test clean docker-up docker-down lint fmt proto run-gateway run-verifier run-policy

# Default target
help:
	@echo "Kawach - MCP-Native IAM Platform"
	@echo ""
	@echo "Available targets:"
	@echo "  setup              - Install all dependencies"
	@echo "  setup-verifier     - Setup Intent Verifier Python 3.11 venv"
	@echo "  build              - Build all services"
	@echo "  test               - Run all tests"
	@echo "  test-unit          - Run unit tests only"
	@echo "  test-integration   - Run integration tests"
	@echo "  coverage           - Generate coverage report"
	@echo "  docker-up          - Start all services with Docker Compose"
	@echo "  docker-down        - Stop all services"
	@echo "  docker-build       - Build Docker images"
	@echo "  clean              - Clean build artifacts"
	@echo "  lint               - Run linters"
	@echo "  fmt                - Format code"
	@echo "  proto              - Generate protobuf/gRPC code"
	@echo "  run-gateway        - Run MCP Gateway locally"
	@echo "  run-verifier       - Run Intent Verifier locally"
	@echo "  run-policy         - Run OPA Policy Engine locally"

# Setup development environment
setup:
	@echo "Installing dependencies..."
	cd services/mcp-gateway && go mod download
	cd services/intent-verifier && pip install -r requirements.txt
	@echo "Setup complete!"

# Setup Intent Verifier Python 3.11 virtual environment
setup-verifier:
	@echo "Setting up Intent Verifier Python 3.11 virtual environment..."
	cd services/intent-verifier && python3 scripts/setup_and_verify.py
	@echo "Intent Verifier setup complete!"

# Build all services
build:
	@echo "Building MCP Gateway..."
	cd services/mcp-gateway && go build -o ../../bin/gateway ./cmd/server
	@echo "Build complete!"

# Run all tests
test: test-unit test-integration

# Run unit tests
test-unit:
	@echo "Running unit tests..."
	cd services/mcp-gateway && go test -v -short ./...
	cd services/intent-verifier && pytest tests/unit -v
	@echo "Unit tests complete!"

# Run integration tests
test-integration:
	@echo "Running integration tests..."
	cd tests/integration && go test -v ./...
	cd services/intent-verifier && pytest tests/integration -v
	@echo "Integration tests complete!"

# Generate coverage report
coverage:
	@echo "Generating coverage report..."
	cd services/mcp-gateway && go test -coverprofile=coverage.out ./... && go tool cover -html=coverage.out -o coverage.html
	cd services/intent-verifier && pytest --cov=app --cov-report=html tests/
	@echo "Coverage reports generated!"

# Start Docker services
docker-up:
	docker-compose up -d
	@echo "Services started! Waiting for health checks..."
	@sleep 5
	@echo "Gateway:          http://localhost:8080/health"
	@echo "Intent Verifier:  http://localhost:8081/health"
	@echo "OPA:              http://localhost:8181/health"

# Stop Docker services
docker-down:
	docker-compose down

# Build Docker images
docker-build:
	docker-compose build

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -rf services/mcp-gateway/coverage.out services/mcp-gateway/coverage.html
	rm -rf services/intent-verifier/htmlcov services/intent-verifier/.coverage
	find . -type d -name __pycache__ -exec rm -rf {} +
	@echo "Clean complete!"

# Run linters
lint:
	@echo "Running linters..."
	cd services/mcp-gateway && golangci-lint run
	cd services/intent-verifier && black --check . && flake8 .
	@echo "Linting complete!"

# Format code
fmt:
	@echo "Formatting code..."
	cd services/mcp-gateway && gofmt -w .
	cd services/intent-verifier && black .
	@echo "Formatting complete!"

# Generate protobuf/gRPC code
proto:
	@echo "Generating protobuf code..."
	cd services/mcp-gateway && protoc --go_out=. --go-grpc_out=. proto/*.proto
	@echo "Protobuf generation complete!"

# Run MCP Gateway locally
run-gateway:
	cd services/mcp-gateway && go run cmd/server/main.go

# Run Intent Verifier locally
run-verifier:
	cd services/intent-verifier && python -m uvicorn app.main:app --reload --port 8081

# Run OPA Policy Engine locally
run-policy:
	cd services/policy-engine && opa run --server --addr :8181 policies/
