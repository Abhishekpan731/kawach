#!/bin/bash
# Integration Test Runner
# Task: INT-001 to INT-008

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Configuration
TEST_TIMEOUT="5m"
COMPOSE_FILE="docker-compose.test.yml"
STARTUP_WAIT=30

echo "=========================================="
echo "MCP Gateway Integration Test Runner"
echo "=========================================="
echo ""

# Check if Docker is running
if ! docker info > /dev/null 2>&1; then
    echo -e "${RED}ERROR: Docker is not running!${NC}"
    echo ""
    echo "Please start Docker Desktop and try again."
    echo ""
    echo "macOS: Open Docker Desktop from Applications"
    echo "Linux: sudo systemctl start docker"
    exit 1
fi

echo -e "${GREEN}✓ Docker is running${NC}"

# Function to cleanup on exit
cleanup() {
    echo ""
    echo "Cleaning up test infrastructure..."
    docker-compose -f $COMPOSE_FILE down -v > /dev/null 2>&1 || true
}

# Register cleanup on script exit
trap cleanup EXIT

# Start test infrastructure
echo ""
echo "Starting test infrastructure..."
echo "- PostgreSQL (port 5433)"
echo "- Redis (port 6380)"
echo "- OPA (port 8182)"
echo ""

docker-compose -f $COMPOSE_FILE up -d

# Wait for services to be healthy
echo "Waiting for services to be ready (${STARTUP_WAIT}s)..."
sleep 5

# Check service health
for i in {1..6}; do
    echo -n "."
    sleep 5
done
echo ""

# Verify services are up
echo ""
echo "Checking service health..."

POSTGRES_HEALTHY=0
REDIS_HEALTHY=0
OPA_HEALTHY=0

# Check PostgreSQL
if docker exec kawach-postgres-test pg_isready -U kawach > /dev/null 2>&1; then
    echo -e "${GREEN}✓ PostgreSQL is healthy${NC}"
    POSTGRES_HEALTHY=1
else
    echo -e "${RED}✗ PostgreSQL is not healthy${NC}"
fi

# Check Redis
if docker exec kawach-redis-test redis-cli ping > /dev/null 2>&1; then
    echo -e "${GREEN}✓ Redis is healthy${NC}"
    REDIS_HEALTHY=1
else
    echo -e "${RED}✗ Redis is not healthy${NC}"
fi

# Check OPA
if curl -s http://localhost:8182/health > /dev/null 2>&1; then
    echo -e "${GREEN}✓ OPA is healthy${NC}"
    OPA_HEALTHY=1
else
    echo -e "${YELLOW}⚠ OPA may not be ready yet (continuing anyway)${NC}"
    OPA_HEALTHY=1  # Don't fail on OPA
fi

# Exit if critical services are not healthy
if [ $POSTGRES_HEALTHY -eq 0 ] || [ $REDIS_HEALTHY -eq 0 ]; then
    echo ""
    echo -e "${RED}ERROR: Required services are not healthy${NC}"
    echo "Check logs with: docker-compose -f $COMPOSE_FILE logs"
    exit 1
fi

# Set environment variables for tests
export JWT_SECRET="test-jwt-secret-key-for-integration-tests-only"
export POSTGRES_HOST="localhost"
export POSTGRES_PORT="5433"
export POSTGRES_USER="kawach"
export POSTGRES_PASSWORD="kawach_dev_password"
export POSTGRES_DB="kawach"
export REDIS_HOST="localhost"
export REDIS_PORT="6380"
export REDIS_PASSWORD=""
export OPA_URL="http://localhost:8182"

# Run integration tests
echo ""
echo "=========================================="
echo "Running Integration Tests"
echo "=========================================="
echo ""

cd ../..

# Run tests with verbose output if -v flag is passed
if [ "$1" == "-v" ] || [ "$1" == "--verbose" ]; then
    go test -tags=integration ./test/integration/... -v -timeout $TEST_TIMEOUT
else
    go test -tags=integration ./test/integration/... -timeout $TEST_TIMEOUT
fi

TEST_EXIT_CODE=$?

# Print summary
echo ""
echo "=========================================="
if [ $TEST_EXIT_CODE -eq 0 ]; then
    echo -e "${GREEN}✓ All integration tests PASSED${NC}"
else
    echo -e "${RED}✗ Some integration tests FAILED${NC}"
fi
echo "=========================================="
echo ""

exit $TEST_EXIT_CODE
