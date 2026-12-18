# Integration Test Makefile
# Task: INT-001 to INT-008

.PHONY: help setup start stop test test-verbose test-short clean logs status all

# Default target
help:
	@echo "MCP Gateway Integration Tests"
	@echo ""
	@echo "Usage:"
	@echo "  make setup       - Start test infrastructure (Postgres, Redis, OPA)"
	@echo "  make start       - Alias for setup"
	@echo "  make test        - Run all integration tests"
	@echo "  make test-verbose - Run tests with verbose output"
	@echo "  make test-short  - Run tests in short mode (skip integration)"
	@echo "  make stop        - Stop test infrastructure"
	@echo "  make clean       - Stop and remove all containers and volumes"
	@echo "  make logs        - Show logs from all services"
	@echo "  make status      - Check status of all services"
	@echo "  make all         - Setup, run tests, and cleanup"
	@echo ""

# Environment variables for tests
export JWT_SECRET=test-jwt-secret-key-for-integration-tests-only
export POSTGRES_HOST=localhost
export POSTGRES_PORT=5433
export POSTGRES_USER=kawach
export POSTGRES_PASSWORD=kawach_dev_password
export POSTGRES_DB=kawach
export REDIS_HOST=localhost
export REDIS_PORT=6380
export REDIS_PASSWORD=
export OPA_URL=http://localhost:8182

# Start test infrastructure
setup:
	@echo "Starting test infrastructure..."
	docker-compose -f docker-compose.test.yml up -d
	@echo "Waiting for services to be ready..."
	@sleep 5
	@docker-compose -f docker-compose.test.yml ps
	@echo ""
	@echo "Checking health..."
	@sleep 10
	@docker-compose -f docker-compose.test.yml ps
	@echo ""
	@echo "Test infrastructure is ready!"
	@echo "PostgreSQL: localhost:5433"
	@echo "Redis: localhost:6380"
	@echo "OPA: http://localhost:8182"

start: setup

# Stop test infrastructure
stop:
	@echo "Stopping test infrastructure..."
	docker-compose -f docker-compose.test.yml down
	@echo "Stopped."

# Clean up everything
clean:
	@echo "Cleaning up test infrastructure..."
	docker-compose -f docker-compose.test.yml down -v
	@echo "Cleaned up."

# Run all integration tests
test:
	@echo "Running integration tests..."
	cd ../.. && go test -tags=integration ./test/integration/... -timeout 5m

# Run tests with verbose output
test-verbose:
	@echo "Running integration tests (verbose)..."
	cd ../.. && go test -tags=integration ./test/integration/... -v -timeout 5m

# Run tests in short mode (skips integration tests)
test-short:
	@echo "Running tests in short mode..."
	cd ../.. && go test -short ./test/integration/... -v

# Show logs from all services
logs:
	docker-compose -f docker-compose.test.yml logs -f

# Show status of all services
status:
	@echo "Service status:"
	@docker-compose -f docker-compose.test.yml ps
	@echo ""
	@echo "Health checks:"
	@echo -n "PostgreSQL: "
	@docker exec kawach-postgres-test pg_isready -U kawach && echo "✓ Healthy" || echo "✗ Unhealthy"
	@echo -n "Redis: "
	@docker exec kawach-redis-test redis-cli ping && echo "✓ Healthy" || echo "✗ Unhealthy"
	@echo -n "OPA: "
	@curl -s http://localhost:8182/health > /dev/null && echo "✓ Healthy" || echo "✗ Unhealthy"

# Run complete test cycle
all: setup test clean
	@echo "Test cycle complete!"

# Individual test targets
.PHONY: test-gateway test-db test-redis

test-gateway:
	@echo "Running gateway integration tests..."
	cd ../.. && go test -tags=integration ./test/integration/ -run TestFull -v

test-db:
	@echo "Running database integration tests..."
	cd ../.. && go test -tags=integration ./test/integration/ -run TestPostgreSQL -v
	cd ../.. && go test -tags=integration ./test/integration/ -run TestGetAgent -v
	cd ../.. && go test -tags=integration ./test/integration/ -run TestInsertAuditLog -v

test-redis:
	@echo "Running Redis integration tests..."
	cd ../.. && go test -tags=integration ./test/integration/ -run TestRedis -v
	cd ../.. && go test -tags=integration ./test/integration/ -run TestRateLimit -v
	cd ../.. && go test -tags=integration ./test/integration/ -run TestPolicyCache -v

# Debug targets
.PHONY: shell-postgres shell-redis shell-opa

shell-postgres:
	docker exec -it kawach-postgres-test psql -U kawach -d kawach

shell-redis:
	docker exec -it kawach-redis-test redis-cli

shell-opa:
	@echo "OPA is accessible at http://localhost:8182"
	@echo "Try: curl http://localhost:8182/v1/data/fides/base"

# Coverage target
.PHONY: coverage

coverage:
	@echo "Running tests with coverage..."
	cd ../.. && go test -tags=integration ./test/integration/... -coverprofile=coverage-integration.out -timeout 5m
	cd ../.. && go tool cover -html=coverage-integration.out -o coverage-integration.html
	@echo "Coverage report: ../../coverage-integration.html"
