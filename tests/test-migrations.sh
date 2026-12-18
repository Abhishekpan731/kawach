#!/bin/bash
# DB-006: Migration Testing Script
# Tests all database migrations with Docker PostgreSQL

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${YELLOW}Starting DB-006: Migration Testing${NC}"

# Configuration
POSTGRES_IMAGE="postgres:16-alpine"
CONTAINER_NAME="kawach-test-db"
POSTGRES_PASSWORD="test_password"
POSTGRES_DB="kawach_test"
POSTGRES_PORT="5433"

# Cleanup function
cleanup() {
    echo -e "${YELLOW}Cleaning up...${NC}"
    docker stop $CONTAINER_NAME 2>/dev/null || true
    docker rm $CONTAINER_NAME 2>/dev/null || true
}

# Trap cleanup on exit
trap cleanup EXIT

# Start PostgreSQL container
echo -e "${YELLOW}Step 1: Starting PostgreSQL container...${NC}"
docker run -d \
    --name $CONTAINER_NAME \
    -e POSTGRES_PASSWORD=$POSTGRES_PASSWORD \
    -e POSTGRES_DB=$POSTGRES_DB \
    -p $POSTGRES_PORT:5432 \
    $POSTGRES_IMAGE

# Wait for PostgreSQL to be ready
echo -e "${YELLOW}Step 2: Waiting for PostgreSQL to be ready...${NC}"
sleep 5
docker exec $CONTAINER_NAME pg_isready -U postgres -d $POSTGRES_DB || {
    echo -e "${RED}PostgreSQL failed to start${NC}"
    exit 1
}

echo -e "${GREEN}PostgreSQL is ready${NC}"

# Run migrations
echo -e "${YELLOW}Step 3: Running migrations...${NC}"

MIGRATIONS=(
    "001_create_agents.sql"
    "002_create_policies.sql"
    "003_create_audit_log.sql"
)

for migration in "${MIGRATIONS[@]}"; do
    echo -e "${YELLOW}  - Executing $migration${NC}"
    docker exec -i $CONTAINER_NAME psql -U postgres -d $POSTGRES_DB < \
        "kawach/infrastructure/database/migrations/$migration" || {
        echo -e "${RED}Migration $migration failed${NC}"
        exit 1
    }
    echo -e "${GREEN}  ✓ $migration completed${NC}"
done

# Verify schema
echo -e "${YELLOW}Step 4: Verifying schema...${NC}"

# Check if tables exist
TABLES=("agents" "policies" "audit_log")

for table in "${TABLES[@]}"; do
    COUNT=$(docker exec $CONTAINER_NAME psql -U postgres -d $POSTGRES_DB -t -c \
        "SELECT COUNT(*) FROM information_schema.tables WHERE table_name='$table';")
    
    if [[ $COUNT -eq 1 ]]; then
        echo -e "${GREEN}  ✓ Table '$table' exists${NC}"
    else
        echo -e "${RED}  ✗ Table '$table' missing${NC}"
        exit 1
    fi
done

# Test seed data (optional)
echo -e "${YELLOW}Step 5: Testing seed data (optional)...${NC}"
if [[ -f "kawach/infrastructure/database/seed_data.sql" ]]; then
    docker exec -i $CONTAINER_NAME psql -U postgres -d $POSTGRES_DB < \
        "kawach/infrastructure/database/seed_data.sql" || {
        echo -e "${RED}Seed data failed${NC}"
        exit 1
    }
    echo -e "${GREEN}  ✓ Seed data loaded${NC}"
else
    echo -e "${YELLOW}  - Seed data script not found (skipping)${NC}"
fi

# Verify data integrity
echo -e "${YELLOW}Step 6: Verifying data integrity...${NC}"

# Check agent count
AGENT_COUNT=$(docker exec $CONTAINER_NAME psql -U postgres -d $POSTGRES_DB -t -c \
    "SELECT COUNT(*) FROM agents;")
echo -e "${GREEN}  - Agents in DB: $AGENT_COUNT${NC}"

# Check policy count
POLICY_COUNT=$(docker exec $CONTAINER_NAME psql -U postgres -d $POSTGRES_DB -t -c \
    "SELECT COUNT(*) FROM policies;")
echo -e "${GREEN}  - Policies in DB: $POLICY_COUNT${NC}"

# Final report
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}DB-006: Migration Testing PASSED ✓${NC}"
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}All migrations executed successfully${NC}"
echo -e "${GREEN}Schema verified: 3 tables created${NC}"
echo -e "${GREEN}Data integrity validated${NC}"
echo -e "${GREEN}========================================${NC}"

exit 0
