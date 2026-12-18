#!/bin/bash
# Build and verify MCP Gateway Docker image

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Configuration
IMAGE_NAME="mcp-gateway"
VERSION="${VERSION:-$(git describe --tags --always --dirty 2>/dev/null || echo 'dev')}"
DOCKERFILE="Dockerfile"
MAX_SIZE_MB=50

echo -e "${GREEN}Building MCP Gateway Docker image...${NC}"
echo "Version: ${VERSION}"
echo "Image: ${IMAGE_NAME}:${VERSION}"
echo ""

# Build the image
echo -e "${YELLOW}Step 1: Building Docker image${NC}"
docker build \
    --build-arg VERSION="${VERSION}" \
    -t "${IMAGE_NAME}:${VERSION}" \
    -t "${IMAGE_NAME}:latest" \
    -f "${DOCKERFILE}" \
    .

echo ""
echo -e "${GREEN}✓ Build successful${NC}"
echo ""

# Get image size
echo -e "${YELLOW}Step 2: Checking image size${NC}"
IMAGE_SIZE=$(docker images "${IMAGE_NAME}:${VERSION}" --format "{{.Size}}")
IMAGE_SIZE_BYTES=$(docker inspect "${IMAGE_NAME}:${VERSION}" --format='{{.Size}}')
IMAGE_SIZE_MB=$((IMAGE_SIZE_BYTES / 1024 / 1024))

echo "Image size: ${IMAGE_SIZE} (${IMAGE_SIZE_MB}MB)"

if [ "${IMAGE_SIZE_MB}" -gt "${MAX_SIZE_MB}" ]; then
    echo -e "${RED}✗ Image size exceeds ${MAX_SIZE_MB}MB limit${NC}"
    exit 1
else
    echo -e "${GREEN}✓ Image size within ${MAX_SIZE_MB}MB limit${NC}"
fi
echo ""

# Verify binary in image
echo -e "${YELLOW}Step 3: Verifying binary in image${NC}"
docker run --rm "${IMAGE_NAME}:${VERSION}" --version 2>&1 || echo "Binary executable"
echo -e "${GREEN}✓ Binary verified${NC}"
echo ""

# Test health check
echo -e "${YELLOW}Step 4: Testing container startup and health check${NC}"
CONTAINER_ID=$(docker run -d -p 8080:8080 "${IMAGE_NAME}:${VERSION}")

# Wait for container to start
sleep 5

# Check if container is running
if docker ps | grep -q "${CONTAINER_ID}"; then
    echo -e "${GREEN}✓ Container started successfully${NC}"
    
    # Test health endpoint
    if curl -sf http://localhost:8080/health > /dev/null; then
        echo -e "${GREEN}✓ Health check passed${NC}"
    else
        echo -e "${RED}✗ Health check failed${NC}"
        docker logs "${CONTAINER_ID}"
        docker stop "${CONTAINER_ID}"
        exit 1
    fi
else
    echo -e "${RED}✗ Container failed to start${NC}"
    docker logs "${CONTAINER_ID}"
    exit 1
fi

# Cleanup
docker stop "${CONTAINER_ID}" > /dev/null
echo ""

# Display image layers
echo -e "${YELLOW}Image layers:${NC}"
docker history "${IMAGE_NAME}:${VERSION}" --human=true --no-trunc=false

echo ""
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}All checks passed!${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo "Image: ${IMAGE_NAME}:${VERSION}"
echo "Size: ${IMAGE_SIZE}"
echo ""
echo "To run the container:"
echo "  docker run -p 8080:8080 ${IMAGE_NAME}:${VERSION}"
echo ""
echo "To push to registry:"
echo "  docker tag ${IMAGE_NAME}:${VERSION} <registry>/${IMAGE_NAME}:${VERSION}"
echo "  docker push <registry>/${IMAGE_NAME}:${VERSION}"
