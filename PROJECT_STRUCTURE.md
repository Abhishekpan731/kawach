# Kawach Project Structure

Complete directory layout and organization for the Kawach MCP-native IAM platform.

## 📁 Full Directory Tree

```
kawach/
├── README.md                    # Main project landing page
├── CONTRIBUTING.md              # Contribution guidelines
├── LICENSE                      # MIT License
├── PROJECT_STRUCTURE.md         # This file
├── Makefile                     # Build automation
├── docker-compose.yml           # Local development environment
├── .env.example                 # Environment variable template
├── .gitignore                   # Git ignore rules
│
├── services/                    # Microservices
│   ├── mcp-gateway/            # Go-based MCP protocol handler
│   │   ├── README.md           # Gateway service documentation
│   │   ├── cmd/                # Entry points
│   │   │   └── server/         # Main server application
│   │   ├── internal/           # Private application code
│   │   │   ├── handlers/       # HTTP/gRPC handlers
│   │   │   ├── middleware/     # Auth, rate limiting, logging
│   │   │   ├── auth/           # Authentication logic
│   │   │   └── client/         # Clients for OPA, Intent Verifier
│   │   ├── pkg/                # Public libraries
│   │   │   ├── mcp/            # MCP protocol implementation
│   │   │   └── models/         # Data models
│   │   ├── go.mod              # Go dependencies (to be created)
│   │   └── go.sum              # Go dependency lockfile
│   │
│   ├── intent-verifier/        # Python ML-based intent verification
│   │   ├── README.md           # Intent verifier documentation
│   │   ├── app/                # Application code
│   │   │   ├── main.py         # FastAPI entry point
│   │   │   ├── models/         # Pydantic models
│   │   │   ├── services/       # Business logic
│   │   │   └── utils/          # Helper functions
│   │   ├── tests/              # Python tests
│   │   │   ├── unit/           # Unit tests
│   │   │   └── integration/    # Integration tests
│   │   ├── requirements.txt    # Python dependencies (to be created)
│   │   └── pyproject.toml      # Python project config (to be created)
│   │
│   └── policy-engine/          # OPA FIDES policy enforcement
│       ├── README.md           # Policy engine documentation
│       └── policies/           # Rego policy files
│           ├── fides/          # FIDES policies
│           │   ├── base.rego
│           │   ├── security_labels.rego
│           │   └── flow_control.rego
│           ├── intent/         # Intent verification policies
│           ├── auth/           # Authentication policies
│           └── audit/          # Audit log policies
│
├── infrastructure/             # Deployment & infrastructure
│   ├── README.md              # Infrastructure documentation
│   ├── docker/                # Dockerfiles
│   │   ├── gateway.Dockerfile
│   │   ├── intent-verifier.Dockerfile
│   │   └── .dockerignore
│   ├── kubernetes/            # K8s manifests
│   │   ├── base/
│   │   ├── deployments/
│   │   ├── services/
│   │   └── ingress/
│   ├── terraform/             # Infrastructure-as-Code
│   │   ├── modules/
│   │   └── environments/
│   └── database/              # Database schemas
│       ├── init.sql
│       ├── migrations/
│       └── seeds/
│
├── policies/                  # Standalone FIDES policy definitions
│   ├── examples/              # Example policies
│   └── templates/             # Policy templates
│
├── scripts/                   # Utility scripts
│   ├── README.md             # Scripts documentation
│   ├── setup/                # Environment setup
│   ├── build/                # Build automation
│   ├── test/                 # Testing utilities
│   └── deploy/               # Deployment helpers
│
├── tests/                    # Cross-service tests
│   ├── README.md            # Testing documentation
│   ├── integration/         # Integration tests
│   ├── e2e/                 # End-to-end tests
│   └── fixtures/            # Test data
│
├── docs/                     # Documentation (existing)
│   ├── getting-started/
│   ├── product/
│   ├── architecture/
│   ├── features/
│   ├── integration/
│   ├── planning/
│   ├── assessment/
│   └── quality/
│
└── .github/                  # GitHub configuration (to be created)
    ├── workflows/            # GitHub Actions CI/CD
    │   ├── test.yml
    │   ├── build.yml
    │   └── deploy.yml
    ├── ISSUE_TEMPLATE/       # Issue templates
    └── PULL_REQUEST_TEMPLATE.md
```

## 📊 File Count Summary

| Category | Files | Status |
|----------|-------|--------|
| **Core Documentation** | 5 | ✅ Created |
| **Service READMEs** | 3 | ✅ Created |
| **Infrastructure Docs** | 4 | ✅ Created |
| **Build Configuration** | 3 | ✅ Created |
| **Existing Docs** | 21 | ✅ Preserved |
| **Code Implementation** | TBD | 🚧 Pending |

## 🎯 Implementation Phases

### Phase 1: Foundation (Current - COMPLETE ✅)
- [x] Project structure definition
- [x] Documentation framework
- [x] Build tooling (Makefile, docker-compose)
- [x] Contribution guidelines
- [x] Service architecture documentation

### Phase 2: Core Services (Q2 2026)
- [ ] MCP Gateway implementation (Go)
- [ ] FIDES Policy Engine (OPA/Rego)
- [ ] Database schema and migrations
- [ ] Authentication middleware
- [ ] Basic health checks

### Phase 3: ML Integration (Q3 2026)
- [ ] Intent Verifier service (Python)
- [ ] SentenceTransformers integration
- [ ] Drift detection logic
- [ ] Baseline management

### Phase 4: Enterprise Features (Q4 2026)
- [ ] Okta Workflows integration
- [ ] Microsoft Entra integration
- [ ] AWS IAM Identity Center
- [ ] Trust Mesh (Neo4j)

## 🔄 Next Steps for Development

1. **Initialize Go Module** (MCP Gateway):
   ```bash
   cd services/mcp-gateway
   go mod init github.com/yourusername/kawach/services/mcp-gateway
   ```

2. **Create Python Package** (Intent Verifier):
   ```bash
   cd services/intent-verifier
   touch requirements.txt pyproject.toml
   ```

3. **Define FIDES Policies** (Policy Engine):
   ```bash
   cd services/policy-engine/policies/fides
   touch base.rego security_labels.rego flow_control.rego
   ```

4. **Setup CI/CD**:
   ```bash
   mkdir -p .github/workflows
   touch .github/workflows/test.yml
   ```

---

**Status**: 🎉 Repository structure complete and ready for implementation  
**Created**: May 31, 2026  
**Next Milestone**: Phase 2 MVP (Q2 2026)
