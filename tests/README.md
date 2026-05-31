# Kawach Testing

Comprehensive testing strategy for the Kawach platform covering unit, integration, and end-to-end tests.

## 📁 Directory Structure

```
tests/
├── integration/          # Cross-service integration tests
├── e2e/                  # End-to-end scenarios
└── README.md             # This file
```

## 🧪 Testing Strategy

### Test Pyramid

```
        /\
       /  \      E2E Tests (10%)
      /____\     - Full user workflows
     /      \    - Production-like environment
    /        \   
   /  INTEG   \  Integration Tests (30%)
  /____________\ - Service interactions
 /              \
/   UNIT TESTS   \ Unit Tests (60%)
\________________/ - Individual functions
                   - Fast, isolated
```

## 📝 Test Categories

### 1. Unit Tests

**Location**: Within each service directory  
**Framework**: 
- Go: `testing` package
- Python: `pytest`
- OPA: `opa test`

**Coverage Target**: 80% minimum

**Examples**:
```bash
# Go unit tests
cd services/mcp-gateway
go test -v -cover ./...

# Python unit tests
cd services/intent-verifier
pytest tests/unit/ -v --cov=app

# OPA policy tests
cd services/policy-engine
opa test policies/ -v
```

### 2. Integration Tests (`integration/`)

**Purpose**: Test interactions between services

**Scenarios**:
- Gateway → Policy Engine communication
- Gateway → Intent Verifier communication
- Policy Engine → Database queries
- Redis caching behavior

**Structure** (to be created):
```
integration/
├── gateway_policy_test.go
├── gateway_intent_test.go
├── auth_flow_test.go
└── cache_test.go
```

**Running**:
```bash
# Start dependencies first
docker-compose up -d postgres redis opa

# Run integration tests
make test-integration
```

### 3. E2E Tests (`e2e/`)

**Purpose**: Test complete user workflows end-to-end

**Scenarios**:
- Agent registration and authentication
- FIDES policy enforcement workflow
- Intent verification workflow
- Audit log generation
- Rate limiting behavior

**Structure** (to be created):
```
e2e/
├── scenarios/
│   ├── agent_registration_test.go
│   ├── fides_enforcement_test.go
│   └── intent_verification_test.go
└── fixtures/
    └── test_data.json
```

**Running**:
```bash
# Start all services
docker-compose up -d

# Run E2E tests
make test-e2e
```

## 🎯 Test Coverage Requirements

| Component | Unit Coverage | Integration | E2E |
|-----------|--------------|-------------|-----|
| **MCP Gateway** | ≥80% | ✅ Required | ✅ Required |
| **Intent Verifier** | ≥80% | ✅ Required | ✅ Required |
| **Policy Engine** | ≥90% | ✅ Required | ✅ Required |

## 🔧 Testing Tools

### Go Services
- `testing` - Standard library
- `testify/assert` - Assertions
- `testify/mock` - Mocking
- `httptest` - HTTP testing

### Python Services
- `pytest` - Test framework
- `pytest-cov` - Coverage
- `pytest-asyncio` - Async testing
- `httpx` - HTTP client testing

### OPA Policies
- `opa test` - Built-in testing

### Integration/E2E
- Docker Compose - Service orchestration
- `testcontainers-go` - Container-based testing

## 📊 Test Execution

### Run All Tests
```bash
make test
```

### Run Specific Test Suite
```bash
make test-unit          # Unit tests only
make test-integration   # Integration tests
make test-e2e          # E2E tests
```

### Generate Coverage Report
```bash
make coverage
```

### Watch Mode (Development)
```bash
# Go
cd services/mcp-gateway
go test -v ./... -count=1 -run TestName

# Python
cd services/intent-verifier
pytest tests/ -v --watch
```

## 🐛 Test Data & Fixtures

### Test Databases
- Use separate test database instances
- Reset state between tests
- Use transactions for isolation

### Fixtures
```
tests/
└── fixtures/
    ├── agents.json          # Test agent data
    ├── policies.rego        # Test FIDES policies
    └── intents.json         # Test intent baselines
```

## ✅ CI/CD Integration

### GitHub Actions Workflow (Planned)
```yaml
name: Test Suite
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout
      - name: Setup Go
      - name: Setup Python
      - name: Install Dependencies
      - name: Run Unit Tests
      - name: Run Integration Tests
      - name: Run E2E Tests
      - name: Upload Coverage
```

## 📝 Writing Good Tests

### Best Practices

1. **Arrange-Act-Assert (AAA) Pattern**
```go
func TestFIDESPolicy(t *testing.T) {
    // Arrange
    policy := NewPolicy(...)
    request := PolicyRequest{...}
    
    // Act
    result := policy.Evaluate(request)
    
    // Assert
    assert.Equal(t, expected, result)
}
```

2. **Descriptive Test Names**
```go
func TestFIDES_ShouldDenyAccess_WhenDataIsConfidential(t *testing.T)
func TestIntentVerifier_ShouldDetectDrift_WhenSimilarityIsBelowThreshold(t *testing.T)
```

3. **Table-Driven Tests**
```go
tests := []struct {
    name    string
    input   Input
    want    Output
    wantErr bool
}{
    {"valid input", validInput, expectedOutput, false},
    {"invalid input", invalidInput, nil, true},
}
```

---

**Status**: 🚧 Framework defined, tests to be implemented  
**Coverage Goal**: 80% across all services
