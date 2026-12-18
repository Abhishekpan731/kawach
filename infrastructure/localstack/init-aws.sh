#!/bin/bash

# LocalStack AWS Resource Initialization Script
# Auto-configures S3 buckets, Secrets Manager, and CloudWatch on startup

set -e

echo "Starting LocalStack AWS resource initialization..."

# Wait for LocalStack to be ready
echo "Waiting for LocalStack to be ready..."
until awslocal s3 ls 2>/dev/null; do
  echo "Waiting for S3 service..."
  sleep 2
done

# Create S3 bucket for audit logs
echo "Creating S3 bucket: kawach-audit-logs"
awslocal s3 mb s3://kawach-audit-logs 2>/dev/null || echo "Bucket already exists"

# Enable versioning on the bucket
echo "Enabling versioning on kawach-audit-logs bucket"
awslocal s3api put-bucket-versioning \
  --bucket kawach-audit-logs \
  --versioning-configuration Status=Enabled

# Generate random JWT secret (64 characters)
JWT_SECRET=$(openssl rand -hex 32)

# Create secret in Secrets Manager
echo "Creating secret in Secrets Manager: kawach/secrets"
awslocal secretsmanager create-secret \
  --name kawach/secrets \
  --secret-string "{
    \"JWT_SECRET\": \"${JWT_SECRET}\",
    \"DATABASE_URL\": \"postgresql://kawach:kawach@localhost:5432/kawach\",
    \"REDIS_URL\": \"redis://localhost:6379\"
  }" 2>/dev/null || echo "Secret already exists"

# Create CloudWatch log group for gateway
echo "Creating CloudWatch log group: /kawach/gateway"
awslocal logs create-log-group \
  --log-group-name /kawach/gateway 2>/dev/null || echo "Log group already exists"

# Create CloudWatch log group for intent verifier
echo "Creating CloudWatch log group: /kawach/intent-verifier"
awslocal logs create-log-group \
  --log-group-name /kawach/intent-verifier 2>/dev/null || echo "Log group already exists"

echo ""
echo "✓ LocalStack initialization complete!"
echo "✓ S3 bucket: kawach-audit-logs (versioning enabled)"
echo "✓ Secret: kawach/secrets (JWT_SECRET, DATABASE_URL, REDIS_URL)"
echo "✓ CloudWatch log groups: /kawach/gateway, /kawach/intent-verifier"
echo ""

exit 0
