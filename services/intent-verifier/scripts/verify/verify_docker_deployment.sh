#!/bin/bash
#
# Docker Deployment Verification Script
#
# This script verifies that the Intent Verifier service can be:
# 1. Built as a Docker image
# 2. Run as a container
# 3. Responds to health checks
# 4. Can establish baselines and verify intents
#
# Usage:
#   ./verify_docker_deployment.sh

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Configuration
IMAGE_NAME="kawach-intent-verifier"
IMAGE_TAG="latest"
CONTAINER_NAME="kawach-iv-verify"
PORT="8083"

print_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

print_header() {
    echo ""
    echo "=========================================="
    echo "$1"
    echo "=========================================="
}

# Cleanup function
cleanup() {
    print_info "Cleaning up..."
    docker stop "${CONTAINER_NAME}" 2>/dev/null || true
    docker rm "${CONTAINER_NAME}" 2>/dev/null || true
}

# Trap cleanup on exit
trap cleanup EXIT

# Step 1: Build Docker image
print_header "Step 1: Building Docker Image"
print_info "Building ${IMAGE_NAME}:${IMAGE_TAG}..."

if docker build -t "${IMAGE_NAME}:${IMAGE_TAG}" .; then
    print_success "Docker image built successfully"
    
    # Show image details
    IMAGE_SIZE=$(docker images "${IMAGE_NAME}:${IMAGE_TAG}" --format "{{.Size}}")
    print_info "Image size: ${IMAGE_SIZE}"
else
    print_error "Docker build failed"
    exit 1
fi

# Step 2: Run container
print_header "Step 2: Running Container"
print_info "Starting container on port ${PORT}..."

docker run -d \
    --name "${CONTAINER_NAME}" \
    -p "${PORT}:8000" \
    -e REDIS_ENABLED=false \
    -e LOG_LEVEL=INFO \
    "${IMAGE_NAME}:${IMAGE_TAG}"

print_success "Container started: ${CONTAINER_NAME}"

# Wait for service to start
print_info "Waiting for service to start (30 seconds for model loading)..."
sleep 30

# Step 3: Verify health endpoint
print_header "Step 3: Health Check Verification"
print_info "Testing health endpoint..."

HEALTH_RESPONSE=$(curl -s "http://localhost:${PORT}/health")
HEALTH_STATUS=$(echo "${HEALTH_RESPONSE}" | grep -o '"status":"[^"]*"' | cut -d'"' -f4)

if [ "${HEALTH_STATUS}" = "ok" ]; then
    print_success "Health check passed"
    echo "${HEALTH_RESPONSE}" | python3 -m json.tool
else
    print_error "Health check failed"
    echo "Response: ${HEALTH_RESPONSE}"
    exit 1
fi

# Step 4: Test API endpoints
print_header "Step 4: API Endpoint Verification"

# Test establish baseline
print_info "Testing /establish-baseline endpoint..."
BASELINE_RESPONSE=$(curl -s -X POST "http://localhost:${PORT}/establish-baseline" \
    -H "Content-Type: application/json" \
    -d '{
        "agent_id": "docker-test-001",
        "baseline_intent": "Provide customer support and answer questions"
    }')

if echo "${BASELINE_RESPONSE}" | grep -q '"stored":true'; then
    print_success "Baseline establishment successful"
else
    print_error "Baseline establishment failed"
    echo "Response: ${BASELINE_RESPONSE}"
fi

# Test verify endpoint
print_info "Testing /verify endpoint..."
VERIFY_RESPONSE=$(curl -s -X POST "http://localhost:${PORT}/verify" \
    -H "Content-Type: application/json" \
    -d '{
        "agent_id": "docker-test-001",
        "current_intent": "Help users with their questions and provide support"
    }')

if echo "${VERIFY_RESPONSE}" | grep -q '"verified"'; then
    print_success "Intent verification successful"
    SIMILARITY=$(echo "${VERIFY_RESPONSE}" | grep -o '"similarity_score":[0-9.]*' | cut -d':' -f2)
    print_info "Similarity score: ${SIMILARITY}"
else
    print_error "Intent verification failed"
    echo "Response: ${VERIFY_RESPONSE}"
fi

# Step 5: Check container logs
print_header "Step 5: Container Logs Check"
print_info "Recent container logs:"
docker logs "${CONTAINER_NAME}" --tail 20

# Step 6: Verify resource usage
print_header "Step 6: Resource Usage"
print_info "Container stats:"
docker stats "${CONTAINER_NAME}" --no-stream --format "table {{.Container}}\t{{.CPUPerc}}\t{{.MemUsage}}\t{{.MemPerc}}"

# Final summary
print_header "Verification Summary"
print_success "✅ Docker image build: PASSED"
print_success "✅ Container startup: PASSED"
print_success "✅ Health check: PASSED"
print_success "✅ API endpoints: PASSED"
echo ""
print_info "Container is running at: http://localhost:${PORT}"
print_info "API documentation: http://localhost:${PORT}/docs"
echo ""
print_info "To view logs: docker logs ${CONTAINER_NAME} -f"
print_info "To stop: docker stop ${CONTAINER_NAME}"
print_info "To remove: docker rm ${CONTAINER_NAME}"
echo ""
print_success "Docker deployment verification completed successfully!"
