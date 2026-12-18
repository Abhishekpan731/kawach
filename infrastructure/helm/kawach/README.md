# Kawach Helm Chart

Production-ready Helm chart for deploying the **Kawach IAM Platform** (MCP-Native) on Kubernetes.

## Overview

This chart deploys a complete Kawach IAM stack including:
- **MCP Gateway** (Go): Protocol handler with HTTP/gRPC/Metrics endpoints
- **Intent Verifier** (Python): ML-based intent verification service
- **OPA**: FIDES policy engine for authorization decisions
- **PostgreSQL 16**: Identity registry and policy storage
- **Redis 7**: Session cache and rate limiting
- **LocalStack Bridge**: Hybrid connectivity to host-based AWS simulation

## Prerequisites

- Kubernetes 1.24+
- Helm 3.8+
- PersistentVolume provisioner support (for PostgreSQL and Redis data)
- LocalStack running on host machine (for AWS integration)

## Installation

### 1. Install the Chart

```bash
cd kawach/infrastructure/helm
helm install kawach ./kawach --namespace kawach-iam --create-namespace
```

### 2. Verify Deployment

```bash
# Check pods
kubectl get pods -n kawach-iam

# Check services
kubectl get svc -n kawach-iam

# Check PVCs
kubectl get pvc -n kawach-iam
```

### 3. Access Services (Port Forwarding)

```bash
# MCP Gateway
kubectl port-forward svc/mcp-gateway 8080:8080 9090:9090 2112:2112 -n kawach-iam

# Intent Verifier
kubectl port-forward svc/intent-verifier 8081:8081 -n kawach-iam

# OPA
kubectl port-forward svc/opa 8181:8181 -n kawach-iam
```

### 4. Health Checks

```bash
curl http://localhost:8080/health  # MCP Gateway
curl http://localhost:8081/health  # Intent Verifier
curl http://localhost:8181/health  # OPA
```

## Configuration

### Values Structure

See `values.yaml` for full configuration options. Key sections:

- `global.*`: Namespace, image pull policy, storage class
- `mcpGateway.*`: MCP Gateway configuration (replicas, resources, env)
- `intentVerifier.*`: Intent Verifier configuration (ML model, resources)
- `opa.*`: OPA configuration (policies, resources)
- `postgresql.*`: PostgreSQL configuration (auth, persistence, resources)
- `redis.*`: Redis configuration (auth, persistence, resources)
- `aws.*`: AWS/LocalStack configuration (endpoint, credentials, S3, Secrets Manager)

### Production Overrides

Create a `values-prod.yaml` file:

```yaml
# Production configuration
global:
  namespace: kawach-iam-prod

mcpGateway:
  replicaCount: 3
  resources:
    limits:
      memory: "1Gi"
      cpu: "1000m"

postgresql:
  auth:
    password: "<CHANGE_ME>"  # Use strong password
  persistence:
    size: 50Gi

redis:
  auth:
    password: "<CHANGE_ME>"  # Use strong password
  persistence:
    size: 10Gi

aws:
  useLocalStack: false
  endpoint: "https://aws.amazon.com"  # Real AWS
  accessKeyId: "<AWS_KEY>"
  secretAccessKey: "<AWS_SECRET>"
```

Install with production values:

```bash
helm install kawach ./kawach -f values-prod.yaml --namespace kawach-iam-prod --create-namespace
```

## LocalStack Hybrid Setup

The chart expects LocalStack running on the host machine:

```bash
# Start LocalStack on host
localstack start

# Verify LocalStack is running
curl http://localhost:4566/_localstack/health
```

**Important**: Update the LocalStack service endpoint IP in `localstack-service.yaml`:
- Replace `192.168.65.2` with your host machine IP
- Find your IP: `kubectl run -it --rm debug --image=busybox --restart=Never -- sh -c "route -n | grep ^0.0.0.0"`

## Uninstall

```bash
helm uninstall kawach --namespace kawach-iam
```

To delete persistent data:

```bash
kubectl delete pvc -n kawach-iam --all
```

## Troubleshooting

### Pods Not Starting

```bash
# Check pod logs
kubectl logs -n kawach-iam <pod-name>

# Describe pod for events
kubectl describe pod -n kawach-iam <pod-name>
```

### LocalStack Connection Issues

Verify the LocalStack service endpoint is correct:

```bash
# Get service details
kubectl describe svc localstack -n kawach-iam

# Test connectivity from a pod
kubectl run -it --rm debug --image=curlimages/curl --restart=Never -n kawach-iam -- sh
# Inside pod:
curl http://localstack:4566/_localstack/health
```

### Database Not Initialized

Check PostgreSQL logs for init script execution:

```bash
kubectl logs -n kawach-iam postgres-0
```

## Chart Structure

```
kawach/
├── Chart.yaml                          # Chart metadata
├── values.yaml                         # Default configuration
├── README.md                           # This file
└── templates/
    ├── _helpers.tpl                    # Helm helper functions
    ├── namespace.yaml                  # Kubernetes namespace
    ├── configmaps.yaml                 # OPA policies + DB init scripts
    ├── secrets.yaml                    # PostgreSQL, Redis, JWT secrets
    ├── mcp-gateway-deployment.yaml     # MCP Gateway deployment
    ├── mcp-gateway-service.yaml        # MCP Gateway service
    ├── intent-verifier-deployment.yaml # Intent Verifier deployment
    ├── intent-verifier-service.yaml    # Intent Verifier service
    ├── opa-deployment.yaml             # OPA deployment
    ├── opa-service.yaml                # OPA service
    ├── postgres-statefulset.yaml       # PostgreSQL StatefulSet
    ├── postgres-service.yaml           # PostgreSQL service
    ├── postgres-pvc.yaml               # PostgreSQL PVC
    ├── redis-deployment.yaml           # Redis deployment
    ├── redis-service.yaml              # Redis service
    ├── redis-pvc.yaml                  # Redis PVC
    ├── localstack-service.yaml         # LocalStack hybrid bridge
    └── NOTES.txt                       # Post-install instructions
```

## License

Copyright © 2026 Kawach Team
