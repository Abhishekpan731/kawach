#!/bin/bash
#
# Integration Test Runner for Intent Verifier Service
#
# This script:
# 1. Starts Redis container
# 2. Runs integration tests against real Redis and ML model
# 3. Optionally starts the full service stack for manual testing
# 4. Cleans up resources
#
# Usage:
#   ./run_integration_tests.sh              # Run tests only
#   ./run_integration_tests.sh --with-app   # Run tests + start full stack
#   ./run_integration_tests.sh --cleanup    # Cleanup only

set -e  # Exit on error

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REDIS_CONTAINER="kawach-redis-test"
APP_CONTAINER="kawach-intent-verifier-test"
TEST_DB="1"  # Use separate Redis DB for tests

# Function to print colored messages
print_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

# Function to check if Docker is running
check_docker() {
    if ! docker info > /dev/null 2>&1; then
        print_error "Docker is not running. Please start Docker and try again."
        exit 1
    fi
    print_success "Docker is running"
}

# Function to start Redis container
start_redis() {
    print_info "Starting Redis container for tests..."
    
    # Check if container already exists
    if docker ps -a --format '{{.Names}}' | grep -q "^${REDIS_CONTAINER}$"; then
        print_warning "Redis container already exists. Stopping and removing..."
        docker stop "${REDIS_CONTAINER}" > /dev/null 2>&1 || true
        docker rm "${REDIS_CONTAINER}" > /dev/null 2>&1 || true
    fi
    
    # Start Redis container
    docker run -d \
        --name "${REDIS_CONTAINER}" \
        -p 6379:6379 \
        -e REDIS_PASSWORD=kawach_redis_dev \
        redis:7-alpine \
        redis-server --requirepass kawach_redis_dev
    
    # Wait for Redis to be ready
    print_info "Waiting for Redis to be ready..."
    sleep 3
    
    # Verify Redis is accessible
    if docker exec "${REDIS_CONTAINER}" redis-cli -a kawach_redis_dev ping > /dev/null 2>&1; then
        print_success "Redis is ready"
    else
        print_error "Redis failed to start"
        exit 1
    fi
}

# Function to run integration tests
run_tests() {
    print_info "Running integration tests..."
    
    # Set environment variables for tests
    export REDIS_HOST=localhost
    export REDIS_PORT=6379
    export REDIS_PASSWORD=kawach_redis_dev
    export REDIS_DB="${TEST_DB}"
    
    # Run pytest with integration tests
    if pytest tests/integration/ -v --tb=short --color=yes; then
        print_success "All integration tests passed!"
        return 0
    else
        print_error "Integration tests failed"
        return 1
    fi
}

# Function to start full application stack
start_app_stack() {
    print_info "Starting full application stack with docker-compose..."
    docker-compose -f docker-compose.test.yml up -d
    
    print_info "Waiting for services to be healthy..."
    sleep 10
    
    # Check service health
    if curl -s http://localhost:8082/health > /dev/null; then
        print_success "Intent Verifier service is healthy"
        print_info "Service available at: http://localhost:8082"
        print_info "API docs at: http://localhost:8082/docs"
        print_info "Redis at: localhost:6380"
    else
        print_warning "Service may not be fully ready yet. Check with: docker-compose -f docker-compose.test.yml logs"
    fi
}

# Function to cleanup resources
cleanup() {
    print_info "Cleaning up test resources..."
    
    # Stop and remove containers
    if docker ps -a --format '{{.Names}}' | grep -q "^${REDIS_CONTAINER}$"; then
        docker stop "${REDIS_CONTAINER}" > /dev/null 2>&1 || true
        docker rm "${REDIS_CONTAINER}" > /dev/null 2>&1 || true
        print_success "Removed Redis test container"
    fi
    
    # Cleanup docker-compose stack if running
    if docker-compose -f docker-compose.test.yml ps | grep -q "Up"; then
        docker-compose -f docker-compose.test.yml down -v
        print_success "Stopped docker-compose test stack"
    fi
}

# Main execution
main() {
    cd "${SCRIPT_DIR}"
    
    case "${1:-}" in
        --cleanup)
            print_info "Cleanup mode"
            cleanup
            ;;
        --with-app)
            print_info "Running tests with full application stack"
            check_docker
            cleanup  # Cleanup first
            start_app_stack
            echo ""
            print_success "Stack is running. Press Ctrl+C to stop and cleanup."
            echo ""
            print_info "To run tests manually:"
            echo "  pytest tests/integration/ -v"
            echo ""
            print_info "To stop the stack:"
            echo "  docker-compose -f docker-compose.test.yml down"
            ;;
        *)
            print_info "Running integration tests"
            check_docker
            cleanup  # Cleanup first
            start_redis
            echo ""
            
            # Run tests
            TEST_RESULT=0
            run_tests || TEST_RESULT=$?
            
            echo ""
            cleanup
            
            if [ $TEST_RESULT -eq 0 ]; then
                print_success "Integration test run completed successfully!"
                exit 0
            else
                print_error "Integration test run failed"
                exit 1
            fi
            ;;
    esac
}

# Run main function
main "$@"
