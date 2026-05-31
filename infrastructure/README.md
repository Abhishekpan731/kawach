# Kawach Infrastructure

This directory contains deployment configurations, infrastructure-as-code, and operational tooling for the Kawach platform.

## 📁 Directory Structure

```
infrastructure/
├── docker/               # Dockerfiles for each service
├── kubernetes/           # Kubernetes manifests
├── terraform/            # IaC for cloud deployments
└── database/             # Database schemas and migrations
```

## 🐳 Docker (`docker/`)

**Purpose**: Container definitions for local development and production deployments

**Files** (to be created):
```
docker/
├── gateway.Dockerfile           # MCP Gateway container
├── intent-verifier.Dockerfile   # Intent Verifier container
└── .dockerignore                # Files to exclude from builds
```

**Build Commands**:
```bash
# Build all images
docker-compose build

# Build specific service
docker build -f infrastructure/docker/gateway.Dockerfile -t kawach-gateway .
```

## ☸️ Kubernetes (`kubernetes/`)

**Purpose**: Production-grade orchestration manifests

**Structure** (to be created):
```
kubernetes/
├── base/                        # Base configurations
│   ├── namespace.yaml
│   ├── configmap.yaml
│   └── secrets.yaml.example
├── deployments/                 # Service deployments
│   ├── gateway-deployment.yaml
│   ├── intent-verifier-deployment.yaml
│   └── policy-engine-deployment.yaml
├── services/                    # Service definitions
│   ├── gateway-service.yaml
│   └── intent-verifier-service.yaml
└── ingress/                     # Ingress configurations
    └── gateway-ingress.yaml
```

**Deploy Commands**:
```bash
# Deploy all resources
kubectl apply -f infrastructure/kubernetes/

# Deploy specific namespace
kubectl apply -f infrastructure/kubernetes/base/

# View status
kubectl get pods -n kawach
```

## 🏗️ Terraform (`terraform/`)

**Purpose**: Infrastructure-as-Code for cloud providers

**Planned Providers**:
- AWS (EKS, RDS, ElastiCache)
- Google Cloud (GKE, Cloud SQL)
- Azure (AKS, PostgreSQL)

**Structure** (to be created):
```
terraform/
├── modules/
│   ├── eks/                     # AWS EKS cluster
│   ├── rds/                     # PostgreSQL database
│   └── redis/                   # Redis cache
├── environments/
│   ├── dev/
│   ├── staging/
│   └── production/
└── README.md
```

**Usage**:
```bash
cd infrastructure/terraform/environments/dev
terraform init
terraform plan
terraform apply
```

## 🗄️ Database (`database/`)

**Purpose**: Database schemas, migrations, and seed data

**Structure** (to be created):
```
database/
├── init.sql                     # Initial schema
├── migrations/                  # Database migrations
│   ├── 001_create_agents.sql
│   ├── 002_create_policies.sql
│   └── 003_create_audit_log.sql
└── seeds/                       # Test data
    └── dev_data.sql
```

**Schema Overview**:
- `agents` - AI agent registry
- `policies` - FIDES policy definitions
- `audit_log` - Policy enforcement audit trail
- `sessions` - Agent session cache
- `trust_mesh` - Trust scores and relationships (future)

## 🔧 Configuration Management

### Environment Variables

See [`.env.example`](../.env.example) for all configuration options.

### Secrets Management

**Development**:
- Use `.env` files (never commit)
- Docker Compose secrets

**Production**:
- Kubernetes Secrets
- AWS Secrets Manager / Azure Key Vault / GCP Secret Manager
- HashiCorp Vault (enterprise)

## 📊 Monitoring & Observability

**Planned Integrations**:
- **Metrics**: Prometheus + Grafana
- **Logs**: ELK Stack (Elasticsearch, Logstash, Kibana)
- **Traces**: Jaeger / OpenTelemetry
- **Alerts**: PagerDuty / Opsgenie

**Endpoints**:
- Gateway Metrics: `:2112/metrics` (Prometheus)
- Health Checks: `:8080/health`, `:8081/health`, `:8181/health`

## 🚀 Deployment Workflows

### Local Development
```bash
docker-compose up -d
```

### CI/CD Pipeline (Planned)
1. **Build**: Compile services, run linters
2. **Test**: Unit, integration, E2E tests
3. **Package**: Build Docker images
4. **Deploy**: Push to registry, update K8s
5. **Verify**: Health checks, smoke tests

### Production Deployment
```bash
# Build and push images
docker build -t kawach-gateway:v1.0.0 .
docker push kawach-gateway:v1.0.0

# Update Kubernetes
kubectl set image deployment/kawach-gateway kawach-gateway=kawach-gateway:v1.0.0 -n kawach
kubectl rollout status deployment/kawach-gateway -n kawach
```

## 🔒 Security Considerations

- All secrets stored in external secret managers
- TLS/SSL for all external communications
- Network policies for pod-to-pod communication
- Regular security scanning of container images
- Least-privilege IAM roles

---

**Status**: 🚧 Structure defined, implementation pending  
**Next Steps**: Create Dockerfiles, K8s manifests, and Terraform modules
