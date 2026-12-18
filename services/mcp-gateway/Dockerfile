# Multi-stage Dockerfile for MCP Gateway
# Target: Production-ready image < 50MB

# ============================================================================
# Stage 1: Builder - Compile static Go binary
# ============================================================================
FROM golang:1.23-alpine AS builder

WORKDIR /build

# Copy dependency files first for optimal layer caching
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build arguments
ARG VERSION=dev

# Build static binary with aggressive optimizations
# CGO_ENABLED=0: Create fully static binary (no C dependencies)
# -ldflags="-w -s": Strip debug symbols and DWARF table
# GOOS=linux: Target Linux OS
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-w -s -X main.version=${VERSION}" \
    -o mcp-gateway \
    ./cmd/server/main.go

# ============================================================================
# Stage 2: Runtime - Minimal Alpine with security hardening
# ============================================================================
FROM alpine:3.19

# Install CA certificates for HTTPS and wget for health checks
RUN apk add --no-cache ca-certificates wget && \
    rm -rf /var/cache/apk/*

# Create non-root user (UID 1001)
RUN addgroup -g 1001 -S gateway && \
    adduser -u 1001 -S gateway -G gateway

WORKDIR /app

# Copy binary from builder with correct ownership
COPY --from=builder --chown=gateway:gateway /build/mcp-gateway .

# Switch to non-root user for security
USER 1001

# Expose application port
EXPOSE 8080

# Health check using liveness probe endpoint
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Environment variables for production
ENV PORT=8080 \
    LOG_LEVEL=info \
    GIN_MODE=release

# Run the gateway
CMD ["/app/mcp-gateway"]
