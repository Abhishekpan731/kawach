# MCP Gateway Service

**Status**: 🔨 In Development (Phase 1 MVP)

## Overview

The MCP Gateway is a Go-based service that handles Model Context Protocol (MCP) communication, authentication, and routing to the FIDES policy engine and Intent Verifier.

## Architecture

```
Client Request (MCP Protocol)
    ↓
MCP Gateway (Go/Gin)
    ↓
├── Authentication Middleware (JWT)
├── Rate Limiting Middleware
├── FIDES Policy Check (OPA)
├── Intent Verification (Python Service)
└── Response + Audit Log
```

## Key Features

- **MCP Protocol Support**: Native implementation of Model Context Protocol
- **Authentication**: JWT-based auth with support for Okta/Entra/AWS IAM
- **Rate Limiting**: Redis-backed rate limiting per agent
- **Metrics**: Prometheus metrics on port 2112
- **Health Checks**: `/health` endpoint for orchestration

## Tech Stack

- **Language**: Go 1.22+
- **Web Framework**: Gin
- **gRPC**: For internal service communication
- **Database**: PostgreSQL (agent registry)
- **Cache**: Redis (sessions, rate limits)

## Development

```bash
# Install dependencies
go mod download

# Run locally
go run cmd/server/main.go

# Run tests
go test ./...

# Build
go build -o ../../bin/gateway ./cmd/server
```

## Configuration

See `.env.example` for all configuration options.

## API Endpoints

- `GET /health` - Health check
- `POST /mcp/v1/request` - MCP request handler
- `GET /metrics` - Prometheus metrics

## Implementation Status

- [ ] MCP protocol parser
- [ ] Authentication middleware
- [ ] FIDES policy integration
- [ ] Intent verifier client
- [ ] Rate limiting
- [ ] Metrics collection
- [ ] Health checks
- [ ] Integration tests
