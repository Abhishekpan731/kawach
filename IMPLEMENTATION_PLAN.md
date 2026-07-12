# Kawach Phase 1 MVP - Implementation Plan

**Branch**: `feature/phase1-mvp-implementation`
**Target Completion**: Q2 2026
**Status**: 🚀 Ready to Start

---

## 🎯 Phase 1 MVP Objectives

Build a **minimal viable product** demonstrating FIDES information flow control for prompt injection defense:

### Core Deliverables

1. ✅ **MCP Gateway** - Basic protocol handling and routing (Go)
2. ✅ **FIDES Policy Engine** - Tag-based access control (OPA)
3. ✅ **Database Layer** - Agent registry and policy storage (PostgreSQL)
4. ✅ **Authentication** - JWT-based auth middleware
5. ✅ **Health Checks** - Service monitoring endpoints
6. ✅ **Integration Tests** - E2E validation

**Intentionally EXCLUDED from Phase 1:**

- ❌ Intent Verifier (ML service) → Phase 2
- ❌ Trust Mesh → Phase 3
- ❌ Enterprise integrations (Okta, Entra, AWS) → Phase 4

---

## 📋 Implementation Checklist

### Week 1-2: Foundation & Database

#### Database Schema & Migrations

**Tasks:**

- [ ] Create `infrastructure/database/init.sql` - Initial schema
- [ ] Create `infrastructure/database/migrations/001_create_agents.sql`
- [ ] Create `infrastructure/database/migrations/002_create_policies.sql`
- [ ] Create `infrastructure/database/migrations/003_create_audit_log.sql`
- [ ] Test migrations with Docker PostgreSQL

**Schema Design:**

```sql
-- agents table
CREATE TABLE agents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    api_key VARCHAR(512) UNIQUE NOT NULL,
    security_label VARCHAR(50) NOT NULL, -- TRUSTED, UNTRUSTED
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- policies table
CREATE TABLE policies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    version VARCHAR(50) NOT NULL,
    rego_policy TEXT NOT NULL,
    active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW()
);

-- audit_log table
CREATE TABLE audit_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    agent_id UUID REFERENCES agents(id),
    action VARCHAR(255) NOT NULL,
    tool_name VARCHAR(255),
    content_label VARCHAR(50),
    tool_label VARCHAR(50),
    decision VARCHAR(20), -- ALLOW, DENY
    reason TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);
```

**Files to Create:**

- `infrastructure/database/init.sql`
- `infrastructure/database/migrations/001_create_agents.sql`
- `infrastructure/database/migrations/002_create_policies.sql`
- `infrastructure/database/migrations/003_create_audit_log.sql`

---

### Week 2-3: FIDES Policy Engine (OPA)

#### FIDES Rego Policies

**Tasks:**

- [ ] Create `services/policy-engine/policies/fides/base.rego`
- [ ] Create `services/policy-engine/policies/fides/security_labels.rego`
- [ ] Create `services/policy-engine/policies/fides/flow_control.rego`
- [ ] Write OPA policy tests
- [ ] Test policy evaluation via OPA HTTP API

**Core Policy Logic:**

```rego
# services/policy-engine/policies/fides/base.rego
package kawach.fides

# Default deny
default allow = false

# Allow if content is TRUSTED
allow {
    input.content_label == "TRUSTED"
}

# Allow if tool is PUBLIC
allow {
    input.tool_label == "PUBLIC"
}

# Deny if UNTRUSTED content tries to access CONFIDENTIAL/SECRET tools
deny {
    input.content_label == "UNTRUSTED"
    input.tool_label in ["CONFIDENTIAL", "SECRET"]
}

# Decision with reason
decision = {
    "allow": allow,
    "reason": reason,
    "policy": "fides.base"
}

reason = "TRUSTED content allowed" {
    input.content_label == "TRUSTED"
}

reason = "PUBLIC tool allowed for all" {
    input.tool_label == "PUBLIC"
}

reason = "UNTRUSTED content cannot access CONFIDENTIAL/SECRET tools" {
    input.content_label == "UNTRUSTED"
    input.tool_label in ["CONFIDENTIAL", "SECRET"]
}
```

**Files to Create:**

- `services/policy-engine/policies/fides/base.rego`
- `services/policy-engine/policies/fides/security_labels.rego`
- `services/policy-engine/policies/fides/flow_control.rego`
- `services/policy-engine/policies/fides/base_test.rego`

---

### Week 3-5: MCP Gateway (Go)

#### Go Service Implementation

**Tasks:**

- [ ] Initialize Go module: `go mod init github.com/Abhishekpan731/kawach/services/mcp-gateway`
- [ ] Create project structure (cmd/server, internal/, pkg/)
- [ ] Implement HTTP server with Gin framework
- [ ] Add database connection (PostgreSQL)
- [ ] Add Redis connection (session cache)
- [ ] Implement authentication middleware (JWT)
- [ ] Implement OPA client for policy checks
- [ ] Add health check endpoint
- [ ] Add metrics endpoint (Prometheus)
- [ ] Write unit tests

**Key Components:**

1. **Main Server** (`cmd/server/main.go`):
   - Initialize Gin router
   - Setup database connections
   - Register routes
   - Start HTTP server

2. **Auth Middleware** (`internal/middleware/auth.go`):
   - JWT token validation
   - Agent identification
   - Security label tagging

3. **Policy Client** (`internal/client/opa_client.go`):
   - HTTP client for OPA
   - Policy evaluation requests
   - Result parsing

4. **Handlers** (`internal/handlers/`):
   - `/health` - Health check
   - `/mcp/v1/request` - MCP request handler
   - `/metrics` - Prometheus metrics

**Files to Create:**

- `services/mcp-gateway/cmd/server/main.go`
- `services/mcp-gateway/internal/config/config.go`
- `services/mcp-gateway/internal/database/db.go`
- `services/mcp-gateway/internal/middleware/auth.go`
- `services/mcp-gateway/internal/middleware/logging.go`
- `services/mcp-gateway/internal/client/opa_client.go`
- `services/mcp-gateway/internal/handlers/health.go`
- `services/mcp-gateway/internal/handlers/mcp_handler.go`
- `services/mcp-gateway/pkg/models/agent.go`
- `services/mcp-gateway/pkg/models/policy.go`

---

### Week 5-6: Integration & Testing

#### Docker Integration

**Tasks:**

- [ ] Create `infrastructure/docker/gateway.Dockerfile`
- [ ] Create `infrastructure/docker/.dockerignore`
- [ ] Test local Docker Compose environment
- [ ] Verify all services communicate correctly

**Dockerfile Example:**

```dockerfile
# infrastructure/docker/gateway.Dockerfile
FROM golang:1.22-alpine AS builder

WORKDIR /app
COPY services/mcp-gateway/go.mod services/mcp-gateway/go.sum ./
RUN go mod download

COPY services/mcp-gateway/ ./
RUN go build -o /gateway ./cmd/server

FROM alpine:latest
RUN apk --no-cache add ca-certificates
COPY --from=builder /gateway /gateway
EXPOSE 8080 9090 2112
CMD ["/gateway"]
```

#### Integration Tests

**Tasks:**

- [ ] Create `tests/integration/gateway_policy_test.go`
- [ ] Create `tests/integration/auth_flow_test.go`
- [ ] Create `tests/integration/database_test.go`
- [ ] Test FIDES policy enforcement end-to-end
- [ ] Test audit log creation

**Test Scenarios:**

1. **Happy Path**: TRUSTED content → CONFIDENTIAL tool → ALLOW
2. **Block Path**: UNTRUSTED content → CONFIDENTIAL tool → DENY
3. **Public Access**: UNTRUSTED content → PUBLIC tool → ALLOW
4. **Auth Failure**: Invalid JWT → 401 Unauthorized
5. **Audit Log**: All decisions logged correctly

**Files to Create:**

- `infrastructure/docker/gateway.Dockerfile`
- `infrastructure/docker/.dockerignore`
- `tests/integration/gateway_policy_test.go`
- `tests/integration/auth_flow_test.go`
- `tests/integration/fides_enforcement_test.go`

---

### Week 6-7: Documentation & Deployment Prep

**Tasks:**

- [ ] Update README.md with Phase 1 status
- [ ] Create API documentation
- [ ] Write deployment guide
- [ ] Create demo/example scripts
- [ ] Prepare demo video/screenshots

**Files to Create:**

- `docs/api/GATEWAY_API.md` - API endpoint documentation
- `docs/deployment/DOCKER_DEPLOY.md` - Docker deployment guide
- `examples/demo_requests.sh` - Example API calls
- `examples/sample_policies.rego` - Example FIDES policies

---

## 🛠️ Development Workflow

### Daily Development Cycle

1. **Pick a task** from the checklist above
2. **Create a feature branch**: `git checkout -b feat/task-name`
3. **Implement** the feature
4. **Write tests** (unit + integration)
5. **Run tests**: `make test`
6. **Commit**: `git commit -m "feat: description"`
7. **Merge back** to `feature/phase1-mvp-implementation`

### Testing Before Merge

```bash
# Run all tests
make test

# Run linters
make lint

# Build Docker images
docker-compose build

# Start all services
docker-compose up -d

# Run integration tests
make test-integration

# Check health
curl http://localhost:8080/health
curl http://localhost:8181/health
```

---

## 📦 Deliverables Checklist

### Code Deliverables

- [ ] **MCP Gateway Service** (Go)
  - [ ] HTTP server with Gin
  - [ ] Database integration (PostgreSQL)
  - [ ] Redis caching
  - [ ] JWT authentication
  - [ ] OPA policy client
  - [ ] Health checks
  - [ ] Metrics endpoint

- [ ] **FIDES Policy Engine** (OPA)
  - [ ] Base FIDES policies (Rego)
  - [ ] Security label definitions
  - [ ] Flow control rules
  - [ ] Policy tests

- [ ] **Database Layer**
  - [ ] Schema definitions
  - [ ] Migration scripts
  - [ ] Seed data for testing

- [ ] **Docker Configuration**
  - [ ] Gateway Dockerfile
  - [ ] Updated docker-compose.yml
  - [ ] .dockerignore files

- [ ] **Tests**
  - [ ] Unit tests (80% coverage)
  - [ ] Integration tests
  - [ ] E2E FIDES enforcement tests

### Documentation Deliverables

- [ ] Updated README.md (Phase 1 status)
- [ ] API documentation
- [ ] Deployment guide
- [ ] Example scripts
- [ ] Demo materials

---

## 🎯 Success Criteria

### Functional Requirements

✅ **FIDES Enforcement**:

- UNTRUSTED content → CONFIDENTIAL tool = **DENY**
- UNTRUSTED content → PUBLIC tool = **ALLOW**
- TRUSTED content → CONFIDENTIAL tool = **ALLOW**

✅ **Performance**:

- Policy evaluation: < 10ms p99
- Gateway latency: < 50ms p99
- Health checks respond in < 100ms

✅ **Reliability**:

- All services start successfully with `docker-compose up`
- No crashes under normal load
- Graceful error handling

✅ **Testing**:

- 80%+ code coverage
- All integration tests pass
- E2E FIDES scenarios validated

---

## 📊 Progress Tracking

| Week | Focus Area        | Status         | Completion |
| ---- | ----------------- | -------------- | ---------- |
| 1-2  | Database Schema   | 🔵 Not Started | 0%         |
| 2-3  | FIDES Policies    | 🔵 Not Started | 0%         |
| 3-5  | MCP Gateway       | 🔵 Not Started | 0%         |
| 5-6  | Integration Tests | 🔵 Not Started | 0%         |
| 6-7  | Documentation     | 🔵 Not Started | 0%         |

**Legend**: 🔵 Not Started | 🟡 In Progress | 🟢 Complete

---

## 🚀 Getting Started

### First Steps (Right Now!)

```bash
# 1. Verify you're on the implementation branch
git branch
# Should show: * feature/phase1-mvp-implementation

# 2. Create first database migration
touch infrastructure/database/migrations/001_create_agents.sql

# 3. Start with database schema
code infrastructure/database/init.sql

# 4. Or start with FIDES policies
code services/policy-engine/policies/fides/base.rego
```

### Recommended Order

1. **Start with Database** (Week 1-2)
2. **Then FIDES Policies** (Week 2-3)
3. **Then MCP Gateway** (Week 3-5)
4. **Finally Integration** (Week 5-7)

---

**Current Branch**: `feature/phase1-mvp-implementation`
**Ready to Code**: ✅ YES
**Next Action**: Create database schema or FIDES policies

Let's build! 🚀
