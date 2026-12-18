-- Migration: 003_create_audit_log.sql
-- Description: Create audit_log table with monthly partitioning for compliance
-- Dependencies: 001_create_agents.sql

-- ============================================================================
-- AUDIT LOG TABLE - Immutable Compliance Trail
-- ============================================================================
-- Purpose: Record all authorization decisions for audit and compliance
-- Features: Monthly partitioning for scalability, immutable records

CREATE TABLE IF NOT EXISTS audit_log (
    -- Primary identifier
    id UUID NOT NULL DEFAULT gen_random_uuid(),
    
    -- Agent reference (nullable - may be deleted agent)
    agent_id UUID,
    
    -- Action attempted
    action VARCHAR(100) NOT NULL,
    
    -- Resource accessed
    resource VARCHAR(500) NOT NULL,
    
    -- Authorization decision
    decision VARCHAR(10) NOT NULL,
    
    -- Event timestamp
    timestamp TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    -- Additional context (JSONB for flexibility)
    metadata JSONB NOT NULL DEFAULT '{}',
    
    -- Composite primary key (required for partitioning)
    PRIMARY KEY (id, timestamp),
    
    -- Constraints
    CONSTRAINT check_decision_values 
        CHECK (decision IN ('ALLOW', 'DENY', 'ERROR')),
    
    -- Foreign key (SET NULL on delete - preserve audit even if agent deleted)
    CONSTRAINT fk_audit_log_agent 
        FOREIGN KEY (agent_id) 
        REFERENCES agents(id) 
        ON DELETE SET NULL
        ON UPDATE CASCADE
) PARTITION BY RANGE (timestamp);

-- ============================================================================
-- MONTHLY PARTITIONS (Pre-create for 2026)
-- ============================================================================

-- July 2026
CREATE TABLE IF NOT EXISTS audit_log_2026_07
    PARTITION OF audit_log
    FOR VALUES FROM ('2026-07-01 00:00:00+00') TO ('2026-08-01 00:00:00+00');

-- August 2026
CREATE TABLE IF NOT EXISTS audit_log_2026_08
    PARTITION OF audit_log
    FOR VALUES FROM ('2026-08-01 00:00:00+00') TO ('2026-09-01 00:00:00+00');

-- September 2026
CREATE TABLE IF NOT EXISTS audit_log_2026_09
    PARTITION OF audit_log
    FOR VALUES FROM ('2026-09-01 00:00:00+00') TO ('2026-10-01 00:00:00+00');

-- October 2026
CREATE TABLE IF NOT EXISTS audit_log_2026_10
    PARTITION OF audit_log
    FOR VALUES FROM ('2026-10-01 00:00:00+00') TO ('2026-11-01 00:00:00+00');

-- ============================================================================
-- INDEXES (Applied to partitioned table)
-- ============================================================================

-- Index for agent lookup
CREATE INDEX IF NOT EXISTS idx_audit_log_agent_id 
    ON audit_log(agent_id);

-- Index for time-range queries (most common)
CREATE INDEX IF NOT EXISTS idx_audit_log_timestamp 
    ON audit_log(timestamp DESC);

-- Index for decision filtering (security monitoring)
CREATE INDEX IF NOT EXISTS idx_audit_log_decision 
    ON audit_log(decision);

-- Composite index for agent + time queries
CREATE INDEX IF NOT EXISTS idx_audit_log_agent_timestamp 
    ON audit_log(agent_id, timestamp DESC);

-- Partial index for DENY events (security focus)
CREATE INDEX IF NOT EXISTS idx_audit_log_decision_timestamp 
    ON audit_log(decision, timestamp DESC)
    WHERE decision = 'DENY';

-- GIN index for JSONB metadata queries
CREATE INDEX IF NOT EXISTS idx_audit_log_metadata 
    ON audit_log USING GIN(metadata);

-- ============================================================================
-- COMMENTS (Schema Documentation)
-- ============================================================================

COMMENT ON TABLE audit_log IS 
'Immutable audit trail for all authorization decisions. Partitioned by month for scalability. Records preserved even if agents are deleted (SET NULL FK).';

COMMENT ON COLUMN audit_log.id IS 'Unique audit event identifier';
COMMENT ON COLUMN audit_log.agent_id IS 'Foreign key to agents (nullable - agent may be deleted)';
COMMENT ON COLUMN audit_log.action IS 'Action attempted by agent';
COMMENT ON COLUMN audit_log.resource IS 'Resource path that was accessed';
COMMENT ON COLUMN audit_log.decision IS 'Authorization decision: ALLOW, DENY, or ERROR';
COMMENT ON COLUMN audit_log.timestamp IS 'Event timestamp (used for partitioning)';
COMMENT ON COLUMN audit_log.metadata IS 'Additional context as JSONB (e.g., IP address, user agent, policy ID)';

-- ============================================================================
-- PARTITION MAINTENANCE NOTES
-- ============================================================================

-- PARTITION MANAGEMENT:
-- 1. Create new monthly partitions BEFORE month starts (automated via cron/scheduler):
--    CREATE TABLE audit_log_YYYY_MM PARTITION OF audit_log
--    FOR VALUES FROM ('YYYY-MM-01 00:00:00+00') TO ('YYYY-(MM+1)-01 00:00:00+00');
--
-- 2. Archive old partitions after retention period (e.g., 2 years):
--    ALTER TABLE audit_log DETACH PARTITION audit_log_YYYY_MM;
--    -- Export to cold storage (S3/Glacier), then DROP TABLE audit_log_YYYY_MM;
--
-- 3. Monitor partition count:
--    SELECT tablename FROM pg_tables WHERE tablename LIKE 'audit_log_%' ORDER BY tablename;

-- DATA RETENTION:
-- - Compliance requirement: Retain audit logs for minimum 2 years (24 partitions)
-- - After 2 years: Detach partition → Export to S3/Glacier → Drop table
-- - NEVER DELETE individual rows (immutable audit log for compliance)

-- QUERY OPTIMIZATION:
-- - Always include timestamp in WHERE clause for partition pruning
-- - Example: WHERE timestamp >= '2026-07-01' AND timestamp < '2026-08-01'
-- - Use EXPLAIN ANALYZE to verify only target partition(s) scanned

-- PERFORMANCE TUNING:
-- - Expected insert rate: ~1000 events/second (pre-allocate partitions)
-- - Index maintenance: REINDEX monthly partitions during low-traffic windows
-- - Statistics: ANALYZE audit_log after bulk imports

-- SECURITY:
-- - Grant INSERT only to application role (no UPDATE/DELETE)
-- - Grant SELECT to audit/compliance team
-- - Row-level security (RLS) if multi-tenant isolation required

-- AUTOMATION:
-- - Recommended: Use pg_partman extension for automated partition management
-- - Alternative: Cron job to create partitions 1 month in advance
-- - Monitor disk space and archive old partitions proactively
