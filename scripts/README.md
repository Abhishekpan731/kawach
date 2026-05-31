# Kawach Scripts

Utility scripts for development, testing, deployment, and operations.

## 📁 Directory Structure

```
scripts/
├── setup/               # Environment setup scripts
├── build/               # Build automation
├── test/                # Testing utilities
├── deploy/              # Deployment helpers
└── README.md            # This file
```

## 🔧 Setup Scripts (`setup/`)

**Purpose**: Initialize development environment

**Planned Scripts**:
- `install-deps.sh` - Install all dependencies (Go, Python, OPA)
- `init-db.sh` - Initialize PostgreSQL database with schema
- `seed-data.sh` - Load test data for development
- `check-prereqs.sh` - Verify system prerequisites

**Usage**:
```bash
# First-time setup
./scripts/setup/install-deps.sh
./scripts/setup/init-db.sh
./scripts/setup/seed-data.sh
```

## 🏗️ Build Scripts (`build/`)

**Purpose**: Automate build and packaging

**Planned Scripts**:
- `build-gateway.sh` - Build MCP Gateway binary
- `build-images.sh` - Build all Docker images
- `tag-release.sh` - Tag and version a release
- `generate-proto.sh` - Generate protobuf/gRPC code

**Usage**:
```bash
# Build all services
./scripts/build/build-images.sh

# Generate protobuf code
./scripts/build/generate-proto.sh
```

## 🧪 Test Scripts (`test/`)

**Purpose**: Testing automation and utilities

**Planned Scripts**:
- `run-tests.sh` - Run full test suite
- `run-integration.sh` - Integration tests only
- `run-e2e.sh` - End-to-end tests
- `benchmark.sh` - Performance benchmarks
- `coverage.sh` - Generate coverage reports

**Usage**:
```bash
# Run all tests
./scripts/test/run-tests.sh

# Run E2E tests
./scripts/test/run-e2e.sh

# Generate coverage
./scripts/test/coverage.sh
```

## 🚀 Deploy Scripts (`deploy/`)

**Purpose**: Deployment automation

**Planned Scripts**:
- `deploy-local.sh` - Deploy to local Docker Compose
- `deploy-k8s.sh` - Deploy to Kubernetes cluster
- `rollback.sh` - Rollback to previous version
- `health-check.sh` - Verify deployment health
- `migrate-db.sh` - Run database migrations

**Usage**:
```bash
# Deploy to local environment
./scripts/deploy/deploy-local.sh

# Deploy to Kubernetes
./scripts/deploy/deploy-k8s.sh --env production

# Health check
./scripts/deploy/health-check.sh
```

## 📝 Script Development Guidelines

### Shell Script Template

```bash
#!/usr/bin/env bash
set -euo pipefail  # Exit on error, undefined vars, pipe failures

# Script metadata
SCRIPT_NAME="$(basename "$0")"
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Helper functions
log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1" >&2
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

# Main script logic
main() {
    log_info "Starting $SCRIPT_NAME..."
    # Implementation here
    log_info "Completed successfully!"
}

main "$@"
```

### Best Practices

1. **Always set error handling**: `set -euo pipefail`
2. **Use descriptive names**: `deploy-to-production.sh` not `deploy.sh`
3. **Add help text**: Support `--help` flag
4. **Log clearly**: Use colored output for readability
5. **Make idempotent**: Scripts should be safe to run multiple times
6. **Add comments**: Explain complex logic
7. **Check prerequisites**: Verify dependencies before execution

### Example Script Structure

```bash
#!/usr/bin/env bash
set -euo pipefail

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo "Error: Docker is not installed"
    exit 1
fi

# Help text
if [[ "${1:-}" == "--help" ]]; then
    echo "Usage: $0 [--env ENV]"
    echo "Deploy Kawach services to specified environment"
    exit 0
fi

# Parse arguments
ENV="${1:-development}"

# Main logic
echo "Deploying to $ENV environment..."
docker-compose -f docker-compose.$ENV.yml up -d

echo "Deployment complete!"
```

## 🔄 Automation & CI/CD

These scripts are designed to be used both **manually** and in **CI/CD pipelines**.

### GitHub Actions Integration (Example)

```yaml
name: Deploy
on:
  push:
    branches: [main]

jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - name: Run tests
        run: ./scripts/test/run-tests.sh
      - name: Build images
        run: ./scripts/build/build-images.sh
      - name: Deploy to staging
        run: ./scripts/deploy/deploy-k8s.sh --env staging
```

## 📚 Documentation

Each script should include:
- Purpose and description
- Usage examples
- Required environment variables
- Exit codes and error handling

---

**Status**: 🚧 Structure defined, scripts to be implemented  
**Next Steps**: Create individual utility scripts for each category
