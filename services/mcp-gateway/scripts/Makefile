# Makefile for MCP Gateway

# Variables
BINARY_NAME=gateway
IMAGE_NAME=mcp-gateway
VERSION?=$(shell git describe --tags --always --dirty 2>/dev/null || echo 'dev')
DOCKER_REGISTRY?=
GOOS?=linux
GOARCH?=amd64

# Go build variables
LDFLAGS=-ldflags "-w -s -X main.version=$(VERSION)"
BUILD_DIR=bin

.PHONY: help
help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.PHONY: build
build: ## Build the Go binary locally
	@echo "Building $(BINARY_NAME) version $(VERSION)..."
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/server/main.go
	@echo "Binary built: $(BUILD_DIR)/$(BINARY_NAME)"

.PHONY: docker-build
docker-build: ## Build Docker image
	@echo "Building Docker image $(IMAGE_NAME):$(VERSION)..."
	docker build --build-arg VERSION=$(VERSION) -t $(IMAGE_NAME):$(VERSION) -t $(IMAGE_NAME):latest -f Dockerfile .
	@echo "Image built: $(IMAGE_NAME):$(VERSION)"

.PHONY: docker-verify
docker-verify: docker-build ## Build and verify Docker image
	@./scripts/docker-build.sh

.PHONY: docker-run
docker-run: ## Run Docker container locally
	docker run --rm -p 8080:8080 --name $(IMAGE_NAME) $(IMAGE_NAME):$(VERSION)

.PHONY: docker-run-detached
docker-run-detached: ## Run Docker container in background
	docker run -d -p 8080:8080 --name $(IMAGE_NAME) $(IMAGE_NAME):$(VERSION)

.PHONY: docker-stop
docker-stop: ## Stop running Docker container
	docker stop $(IMAGE_NAME) || true
	docker rm $(IMAGE_NAME) || true

.PHONY: docker-logs
docker-logs: ## Show Docker container logs
	docker logs -f $(IMAGE_NAME)

.PHONY: docker-shell
docker-shell: ## Open shell in Docker container
	docker run --rm -it --entrypoint /bin/sh $(IMAGE_NAME):$(VERSION)

.PHONY: docker-inspect
docker-inspect: ## Inspect Docker image
	@echo "Image: $(IMAGE_NAME):$(VERSION)"
	@echo "Size: $(shell docker images $(IMAGE_NAME):$(VERSION) --format '{{.Size}}')"
	@echo ""
	@echo "Layers:"
	@docker history $(IMAGE_NAME):$(VERSION) --human=true

.PHONY: docker-push
docker-push: docker-build ## Push Docker image to registry
ifdef DOCKER_REGISTRY
	docker tag $(IMAGE_NAME):$(VERSION) $(DOCKER_REGISTRY)/$(IMAGE_NAME):$(VERSION)
	docker tag $(IMAGE_NAME):$(VERSION) $(DOCKER_REGISTRY)/$(IMAGE_NAME):latest
	docker push $(DOCKER_REGISTRY)/$(IMAGE_NAME):$(VERSION)
	docker push $(DOCKER_REGISTRY)/$(IMAGE_NAME):latest
else
	@echo "Error: DOCKER_REGISTRY not set"
	@echo "Usage: make docker-push DOCKER_REGISTRY=your-registry.com"
	@exit 1
endif

.PHONY: test
test: ## Run tests
	go test -v -race -coverprofile=coverage.out ./...

.PHONY: clean
clean: ## Clean build artifacts
	rm -rf $(BUILD_DIR)
	docker rmi $(IMAGE_NAME):$(VERSION) $(IMAGE_NAME):latest 2>/dev/null || true

.PHONY: all
all: clean build docker-build docker-verify ## Clean, build, and verify everything
