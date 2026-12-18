#!/bin/bash
# Example script to set up secrets in LocalStack for local development

set -e

# Configuration
LOCALSTACK_ENDPOINT="http://localhost:4566"
AWS_REGION="us-east-1"
SECRET_NAME="kawach/gateway/secrets"

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${YELLOW}Setting up LocalStack Secrets Manager for Kawach Gateway${NC}"
echo ""

# Check if LocalStack is running
echo "Checking if LocalStack is running..."
if ! curl -s "${LOCALSTACK_ENDPOINT}/_localstack/health" > /dev/null 2>&1; then
    echo -e "${YELLOW}LocalStack is not running. Starting LocalStack...${NC}"
    docker run -d --name localstack \
        -p 4566:4566 \
        -e SERVICES=secretsmanager \
        localstack/localstack
    
    echo "Waiting for LocalStack to be ready..."
    sleep 5
fi

echo -e "${GREEN}✓ LocalStack is running${NC}"
echo ""

# Create secret in LocalStack
echo "Creating secret '${SECRET_NAME}' in LocalStack..."

SECRET_VALUE=$(cat <<EOF
{
  "JWT_SECRET": "localstack-dev-jwt-secret-do-not-use-in-production",
  "DATABASE_URL": "postgres://kawach:kawach_dev_password@localhost:5432/kawach?sslmode=disable",
  "REDIS_PASSWORD": "kawach_redis_dev",
  "API_KEY": "dev-api-key-12345"
}
EOF
)

# Check if secret already exists
if aws --endpoint-url="${LOCALSTACK_ENDPOINT}" \
       --region="${AWS_REGION}" \
       secretsmanager describe-secret \
       --secret-id "${SECRET_NAME}" > /dev/null 2>&1; then
    
    echo -e "${YELLOW}Secret already exists. Updating...${NC}"
    aws --endpoint-url="${LOCALSTACK_ENDPOINT}" \
        --region="${AWS_REGION}" \
        secretsmanager update-secret \
        --secret-id "${SECRET_NAME}" \
        --secret-string "${SECRET_VALUE}"
else
    echo "Creating new secret..."
    aws --endpoint-url="${LOCALSTACK_ENDPOINT}" \
        --region="${AWS_REGION}" \
        secretsmanager create-secret \
        --name "${SECRET_NAME}" \
        --secret-string "${SECRET_VALUE}"
fi

echo -e "${GREEN}✓ Secret created/updated successfully${NC}"
echo ""

# Verify secret
echo "Verifying secret..."
RETRIEVED_SECRET=$(aws --endpoint-url="${LOCALSTACK_ENDPOINT}" \
                      --region="${AWS_REGION}" \
                      secretsmanager get-secret-value \
                      --secret-id "${SECRET_NAME}" \
                      --query SecretString \
                      --output text)

echo -e "${GREEN}✓ Secret retrieved successfully${NC}"
echo ""
echo "Secret contents:"
echo "${RETRIEVED_SECRET}" | jq .
echo ""

# Print environment variables to use
echo -e "${YELLOW}Environment variables to run the gateway with LocalStack:${NC}"
echo ""
cat <<EOF
export USE_AWS=true
export AWS_ENDPOINT=${LOCALSTACK_ENDPOINT}
export AWS_REGION=${AWS_REGION}
export AWS_SECRET_NAME=${SECRET_NAME}

# Then run:
go run cmd/server/main.go
EOF
echo ""

echo -e "${GREEN}✓ Setup complete!${NC}"
echo ""
echo "To test the secrets loader:"
echo "  cd kawach/services/mcp-gateway"
echo "  USE_AWS=true AWS_ENDPOINT=${LOCALSTACK_ENDPOINT} AWS_REGION=${AWS_REGION} AWS_SECRET_NAME=${SECRET_NAME} go run cmd/server/main.go"
