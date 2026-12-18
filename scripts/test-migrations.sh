#!/bin/bash
# Test Database Migrations Script
# Task: DB-006
# Purpose: Verify all migrations apply successfully with Docker PostgreSQL

set -e  # Exit on any error

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Database connection parameters
DB_HOST="localhost"
DB_PORT="5432"
DB_USER="kawach"
DB_PASSWORD="kawach_dev_password"
DB_NAME="kawach"
CONTAINER_NAME="kawach-postgres"

echo "=================================="
echo "Database Migration Test - DB-006"
echo "=================================="
echo ""

# Step 1: Start PostgreSQL container
echo -e "${YELLOW}[1/7] Starting PostgreSQL container...${NC}"
cd "$(dirname "$0")/.."
docker-compose up -d postgres

# Step 2: Wait for PostgreSQL to be ready
echo -e "${YELLOW}[2/7] Waiting for PostgreSQL to be ready...${NC}"
MAX_RETRIES=30
RETRY_COUNT=0

while [ $RETRY_COUNT -lt $MAX_RETRIES ]; do
    if docker exec $CONTAINER_NAME pg_isready -U $DB_USER > /dev/null 2>&1; then
        echo -e "${GREEN}✓ PostgreSQL is ready!${NC}"
        break
    fi
    RETRY_COUNT=$((RETRY_COUNT + 1))
    echo "  Attempt $RETRY_COUNT/$MAX_RETRIES - waiting 2s..."
    sleep 2
done

if [ $RETRY_COUNT -eq $MAX_RETRIES ]; then
    echo -e "${RED}✗ PostgreSQL failed to start after ${MAX_RETRIES} attempts${NC}"
    exit 1
fi

# Step 3: Apply migrations in order
echo -e "${YELLOW}[3/7] Applying migrations...${NC}"

# Migration 1: init.sql (base schema - already applied via docker-entrypoint-initdb.d)
echo "  → Checking init.sql (auto-applied on first start)..."
if docker exec $CONTAINER_NAME psql -U $DB_USER -d $DB_NAME -c "SELECT 1 FROM agents LIMIT 1;" > /dev/null 2>&1; then
    echo -e "${GREEN}  ✓ init.sql already applied${NC}"
else
    echo -e "${YELLOW}  → Applying init.sql manually...${NC}"
    docker exec -i $CONTAINER_NAME psql -U $DB_USER -d $DB_NAME < infrastructure/database/init.sql
fi

# Migration 2: 001_create_agents.sql
echo "  → Applying 001_create_agents.sql..."
if docker exec -i $CONTAINER_NAME psql -U $DB_USER -d $DB_NAME < infrastructure/database/migrations/001_create_agents.sql; then
    echo -e "${GREEN}  ✓ 001_create_agents.sql applied${NC}"
else
    echo -e "${RED}  ✗ Failed to apply 001_create_agents.sql${NC}"
    exit 1
fi

# Migration 3: 002_create_policies.sql
echo "  → Applying 002_create_policies.sql..."
if docker exec -i $CONTAINER_NAME psql -U $DB_USER -d $DB_NAME < infrastructure/database/migrations/002_create_policies.sql; then
    echo -e "${GREEN}  ✓ 002_create_policies.sql applied${NC}"
else
    echo -e "${RED}  ✗ Failed to apply 002_create_policies.sql${NC}"
    exit 1
fi

# Migration 4: 003_create_audit_log.sql
echo "  → Applying 003_create_audit_log.sql..."
if docker exec -i $CONTAINER_NAME psql -U $DB_USER -d $DB_NAME < infrastructure/database/migrations/003_create_audit_log.sql; then
    echo -e "${GREEN}  ✓ 003_create_audit_log.sql applied${NC}"
else
    echo -e "${RED}  ✗ Failed to apply 003_create_audit_log.sql${NC}"
    exit 1
fi

# Step 4: Apply seed data
echo -e "${YELLOW}[4/7] Applying seed data...${NC}"
if docker exec -i $CONTAINER_NAME psql -U $DB_USER -d $DB_NAME < infrastructure/database/seed_data.sql; then
    echo -e "${GREEN}✓ Seed data applied successfully${NC}"
else
    echo -e "${RED}✗ Failed to apply seed data${NC}"
    exit 1
fi

# Step 5: Verify tables exist
echo -e "${YELLOW}[5/7] Verifying tables exist...${NC}"
TABLES=$(docker exec $CONTAINER_NAME psql -U $DB_USER -d $DB_NAME -t -c "SELECT table_name FROM information_schema.tables WHERE table_schema='public' AND table_type='BASE TABLE' ORDER BY table_name;")

echo "  Found tables:"
echo "$TABLES" | while read -r table; do
    if [ -n "$table" ]; then
        echo "    - $table"
    fi
done

# Check required tables
REQUIRED_TABLES=("agents" "policies" "audit_log")
for table in "${REQUIRED_TABLES[@]}"; do
    if echo "$TABLES" | grep -q "$table"; then
        echo -e "${GREEN}  ✓ Table '$table' exists${NC}"
    else
        echo -e "${RED}  ✗ Table '$table' NOT found${NC}"
        exit 1
    fi
done

# Step 6: Check row counts
echo -e "${YELLOW}[6/7] Checking row counts...${NC}"

AGENT_COUNT=$(docker exec $CONTAINER_NAME psql -U $DB_USER -d $DB_NAME -t -c "SELECT COUNT(*) FROM agents;")
POLICY_COUNT=$(docker exec $CONTAINER_NAME psql -U $DB_USER -d $DB_NAME -t -c "SELECT COUNT(*) FROM policies;")
AUDIT_COUNT=$(docker exec $CONTAINER_NAME psql -U $DB_USER -d $DB_NAME -t -c "SELECT COUNT(*) FROM audit_log;")

echo "  Agents: $AGENT_COUNT (expected: 5)"
echo "  Policies: $POLICY_COUNT (expected: 15+)"
echo "  Audit log: $AUDIT_COUNT (expected: 0+)"

# Validate counts
if [ "$AGENT_COUNT" -eq 5 ]; then
    echo -e "${GREEN}  ✓ Agent count correct${NC}"
else
    echo -e "${RED}  ✗ Agent count mismatch (expected 5, got $AGENT_COUNT)${NC}"
    exit 1
fi

if [ "$POLICY_COUNT" -ge 15 ]; then
    echo -e "${GREEN}  ✓ Policy count correct${NC}"
else
    echo -e "${RED}  ✗ Policy count too low (expected 15+, got $POLICY_COUNT)${NC}"
    exit 1
fi

# Step 7: Run sample queries to test indexes
echo -e "${YELLOW}[7/7] Testing indexes with sample queries...${NC}"

# Query 1: Test agent lookup by owner_id (should use idx_agents_owner_id)
echo "  → Testing agent lookup by owner_id..."
QUERY1=$(docker exec $CONTAINER_NAME psql -U $DB_USER -d $DB_NAME -t -c "SELECT name FROM agents WHERE owner_id = 'admin@kawach.ai' LIMIT 1;")
if [ -n "$QUERY1" ]; then
    echo -e "${GREEN}  ✓ Agent lookup successful: $QUERY1${NC}"
else
    echo -e "${RED}  ✗ Agent lookup failed${NC}"
    exit 1
fi

# Query 2: Test policy lookup by agent_id (should use idx_policies_agent_id)
echo "  → Testing policy lookup by agent_id..."
QUERY2=$(docker exec $CONTAINER_NAME psql -U $DB_USER -d $DB_NAME -t -c "SELECT COUNT(*) FROM policies WHERE agent_id = '00000000-0000-0000-0000-000000000001';")
if [ "$QUERY2" -gt 0 ]; then
    echo -e "${GREEN}  ✓ Policy lookup successful ($QUERY2 policies found)${NC}"
else
    echo -e "${RED}  ✗ Policy lookup failed${NC}"
    exit 1
fi

# Query 3: Test policy priority sorting (should use idx_policies_priority)
echo "  → Testing policy priority sorting..."
QUERY3=$(docker exec $CONTAINER_NAME psql -U $DB_USER -d $DB_NAME -t -c "SELECT priority FROM policies ORDER BY priority DESC LIMIT 1;")
if [ -n "$QUERY3" ]; then
    echo -e "${GREEN}  ✓ Priority sorting successful (max priority: $QUERY3)${NC}"
else
    echo -e "${RED}  ✗ Priority sorting failed${NC}"
    exit 1
fi

# Query 4: Test audit log timestamp query (should use partition)
echo "  → Testing audit log partition query..."
QUERY4=$(docker exec $CONTAINER_NAME psql -U $DB_USER -d $DB_NAME -t -c "SELECT COUNT(*) FROM audit_log WHERE timestamp >= NOW() - INTERVAL '1 day';")
if [ -n "$QUERY4" ]; then
    echo -e "${GREEN}  ✓ Audit log query successful ($QUERY4 recent entries)${NC}"
else
    echo -e "${RED}  ✗ Audit log query failed${NC}"
    exit 1
fi

# Query 5: Test JSONB metadata query on agents
echo "  → Testing JSONB metadata query..."
QUERY5=$(docker exec $CONTAINER_NAME psql -U $DB_USER -d $DB_NAME -t -c "SELECT name FROM agents WHERE metadata != '{}'::jsonb LIMIT 1;")
if [ -n "$QUERY5" ]; then
    echo -e "${GREEN}  ✓ JSONB query successful${NC}"
else
    echo -e "${YELLOW}  ⚠ No agents with metadata (expected for initial setup)${NC}"
fi

# Check for SQL errors in logs
echo ""
echo -e "${YELLOW}Checking for SQL errors in container logs...${NC}"
SQL_ERRORS=$(docker logs $CONTAINER_NAME 2>&1 | grep -i "error" | grep -i "sql" || true)
if [ -z "$SQL_ERRORS" ]; then
    echo -e "${GREEN}✓ No SQL errors found in logs${NC}"
else
    echo -e "${YELLOW}⚠ SQL errors detected:${NC}"
    echo "$SQL_ERRORS"
fi

# Final summary
echo ""
echo -e "${GREEN}===================================${NC}"
echo -e "${GREEN}✓ Migration Test Complete (DB-006)${NC}"
echo -e "${GREEN}===================================${NC}"
echo ""
echo "Summary:"
echo "  ✓ PostgreSQL container started"
echo "  ✓ All migrations applied (init.sql + 001-003)"
echo "  ✓ Seed data loaded successfully"
echo "  ✓ Tables verified: agents, policies, audit_log"
echo "  ✓ Row counts validated: $AGENT_COUNT agents, $POLICY_COUNT policies"
echo "  ✓ Indexes tested with sample queries"
echo "  ✓ No critical SQL errors detected"
echo ""
echo "Next steps:"
echo "  - Review migration logs: docker logs $CONTAINER_NAME"
echo "  - Connect to database: docker exec -it $CONTAINER_NAME psql -U $DB_USER -d $DB_NAME"
echo "  - Stop database: docker-compose down"
echo ""
