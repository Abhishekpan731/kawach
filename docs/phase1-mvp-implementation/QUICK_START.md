# Kawach Quick Start Guide

Get started with Kawach development in 5 minutes.

## 🚀 Prerequisites

- **Go 1.22+** - [Download](https://golang.org/dl/)
- **Python 3.11+** - [Download](https://www.python.org/downloads/)
- **Docker Desktop** - [Download](https://www.docker.com/products/docker-desktop/)
- **Git** - [Download](https://git-scm.com/)

Optional:
- **OPA CLI** - `brew install opa` (macOS) or [download](https://www.openpolicyagent.org/docs/latest/#running-opa)

---

## ⚡ 5-Minute Setup

### 1. Clone Repository

```bash
git clone https://github.com/yourusername/kawach.git
cd kawach
```

### 2. Environment Configuration

```bash
# Copy environment template
cp .env.example .env

# Edit .env with your settings (optional for local dev)
nano .env
```

### 3. Start Services

```bash
# Start all services with Docker Compose
docker-compose up -d

# Wait for services to be healthy (30 seconds)
sleep 30
```

### 4. Verify Installation

```bash
# Check all services are running
curl http://localhost:8080/health  # MCP Gateway (expected: HTTP 200)
curl http://localhost:8081/health  # Intent Verifier (expected: HTTP 200)
curl http://localhost:8181/health  # OPA Policy Engine (expected: HTTP 200)

# Check database connection
docker exec kawach-postgres pg_isready -U kawach

# Check Redis
docker exec kawach-redis redis-cli ping
```

### 5. View Logs

```bash
# All services
docker-compose logs -f

# Specific service
docker-compose logs -f gateway
docker-compose logs -f intent-verifier
docker-compose logs -f opa
```

---

## 🛠️ Development Workflow

### Running Services Locally (Without Docker)

**Terminal 1 - MCP Gateway**:
```bash
cd services/mcp-gateway
go mod download
go run cmd/server/main.go
```

**Terminal 2 - Intent Verifier**:
```bash
cd services/intent-verifier
python -m venv venv
source venv/bin/activate  # Windows: venv\Scripts\activate
pip install -r requirements.txt
python -m uvicorn app.main:app --reload --port 8081
```

**Terminal 3 - OPA Policy Engine**:
```bash
cd services/policy-engine
opa run --server --addr :8181 policies/
```

**Terminal 4 - PostgreSQL & Redis**:
```bash
# Keep databases in Docker
docker-compose up -d postgres redis
```

---

## 🧪 Running Tests

```bash
# All tests
make test

# Unit tests only
make test-unit

# Integration tests
make test-integration

# E2E tests
make test-e2e

# Coverage report
make coverage
```

---

## 🏗️ Building

```bash
# Build all services
make build

# Build Docker images
docker-compose build

# Build specific service
cd services/mcp-gateway
go build -o ../../bin/gateway ./cmd/server
```

---

## 📚 Key Documentation

- **[README.md](README.md)** - Project overview and architecture
- **[PROJECT_STRUCTURE.md](PROJECT_STRUCTURE.md)** - Directory organization
- **[CONTRIBUTING.md](CONTRIBUTING.md)** - Development guidelines
- **[REPOSITORY_SETUP.md](REPOSITORY_SETUP.md)** - GitHub repository setup

### Service Documentation

- **[MCP Gateway](services/mcp-gateway/README.md)** - Go-based protocol handler
- **[Intent Verifier](services/intent-verifier/README.md)** - Python ML service
- **[Policy Engine](services/policy-engine/README.md)** - OPA FIDES policies

### Deep Dive Documentation

- **[FIDES Deep Dive](docs/features/11-fides-deep-dive.html)** - Information flow control
- **[Architecture Overview](docs/architecture/08-architecture-overview.html)** - System design
- **[Integration Guide](docs/integration/14-mcp-integration.html)** - External integrations

---

## 🐛 Troubleshooting

### Services Won't Start

**Check Docker is running**:
```bash
docker ps
```

**Check ports are available**:
```bash
lsof -i :8080  # Gateway
lsof -i :8081  # Intent Verifier
lsof -i :8181  # OPA
lsof -i :5432  # PostgreSQL
lsof -i :6379  # Redis
```

**Reset environment**:
```bash
docker-compose down -v  # Remove volumes
docker-compose up -d
```

### Database Connection Errors

```bash
# Check PostgreSQL logs
docker-compose logs postgres

# Verify credentials in .env
cat .env | grep POSTGRES

# Test connection
docker exec -it kawach-postgres psql -U kawach -d kawach -c "SELECT 1;"
```

### OPA Policy Errors

```bash
# Check policy syntax
cd services/policy-engine
opa check policies/

# Test policy evaluation
opa test policies/ -v
```

---

## 🔧 Common Commands

```bash
# Restart all services
docker-compose restart

# Stop all services
docker-compose down

# View running containers
docker-compose ps

# Clean everything
docker-compose down -v && docker system prune -f

# Update dependencies
cd services/mcp-gateway && go mod tidy
cd services/intent-verifier && pip install -r requirements.txt --upgrade
```

---

## 📞 Getting Help

- **GitHub Issues**: [Report bugs](https://github.com/yourusername/kawach/issues)
- **GitHub Discussions**: [Ask questions](https://github.com/yourusername/kawach/discussions)
- **Documentation**: Full docs in `docs/` directory

---

**Next Steps**: Read [CONTRIBUTING.md](CONTRIBUTING.md) to start developing!
