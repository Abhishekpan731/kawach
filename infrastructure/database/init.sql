-- ============================================================================
-- Kawach Phase 1 MVP - PostgreSQL Database Schema
-- ============================================================================
-- Database: kawach
-- Purpose: FIDES Policy Engine - Information Flow Control for AI Agent Security
-- Architecture: FIDES-First (Trusted/Untrusted tagging + OPA policy evaluation)
-- ============================================================================

-- Create database (run separately if needed)
-- CREATE DATABASE kawach;
-- \c kawach;

-- Enable required extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ============================================================================
-- Table: agents
-- Purpose: Store AI agent metadata and trust levels
-- ============================================================================
CREATE TABLE agents (
    -- Primary key
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    
    -- Agent identification
    name VARCHAR(255) NOT NULL,
    owner_id VARCHAR(255) NOT NULL,
    
    -- FIDES trust level (Information Flow Control)
    trust_level VARCHAR(50) NOT NULL DEFAULT 'UNTRUSTED',
    
    -- Metadata
    description TEXT,
    api_key_hash VARCHAR(512) UNIQUE,  -- Hashed API key for authentication
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT chk_trust_level CHECK (trust_level IN ('TRUSTED', 'UNTRUSTED')),
    CONSTRAINT chk_name_not_empty CHECK (LENGTH(TRIM(name)) > 0),
    CONSTRAINT chk_owner_id_not_empty CHECK (LENGTH(TRIM(owner_id)) > 0)
);

-- Indexes for agents table
CREATE INDEX idx_agents_owner_id ON agents(owner_id);
CREATE INDEX idx_agents_trust_level ON agents(trust_level);
CREATE INDEX idx_agents_created_at ON agents(created_at DESC);

-- Comments for agents table
COMMENT ON TABLE agents IS 'AI agents registered in Kawach with FIDES trust levels';
COMMENT ON COLUMN agents.id IS 'Unique agent identifier (UUID)';
COMMENT ON COLUMN agents.name IS 'Human-readable agent name';
COMMENT ON COLUMN agents.owner_id IS 'User or organization owning this agent';
COMMENT ON COLUMN agents.trust_level IS 'FIDES trust level: TRUSTED or UNTRUSTED';
COMMENT ON COLUMN agents.api_key_hash IS 'SHA-256 hash of agent API key for authentication';
COMMENT ON COLUMN agents.created_at IS 'Agent registration timestamp';
COMMENT ON COLUMN agents.updated_at IS 'Last modification timestamp';

-- ============================================================================
-- Table: policies
-- Purpose: Store FIDES policy rules for access control
-- ============================================================================
CREATE TABLE policies (
    -- Primary key
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    
    -- Foreign key to agent
    agent_id UUID NOT NULL,
    
    -- Policy definition
    resource_pattern VARCHAR(500) NOT NULL,  -- e.g., "database:*", "api:payments/*"
    action VARCHAR(100) NOT NULL,            -- e.g., "read", "write", "execute", "delete"
    allow BOOLEAN NOT NULL DEFAULT false,    -- true = ALLOW, false = DENY
    
    -- Policy metadata
    priority INTEGER NOT NULL DEFAULT 1000,  -- Lower number = higher priority
    description TEXT,
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    -- Foreign key constraint
    CONSTRAINT fk_policies_agent FOREIGN KEY (agent_id) 
        REFERENCES agents(id) ON DELETE CASCADE,
    
    -- Constraints
    CONSTRAINT chk_resource_pattern_not_empty CHECK (LENGTH(TRIM(resource_pattern)) > 0),
    CONSTRAINT chk_action_not_empty CHECK (LENGTH(TRIM(action)) > 0),
    CONSTRAINT chk_priority_positive CHECK (priority > 0)
);

-- Indexes for policies table
CREATE INDEX idx_policies_agent_id ON policies(agent_id);
CREATE INDEX idx_policies_resource_pattern ON policies(resource_pattern);
CREATE INDEX idx_policies_action ON policies(action);
CREATE INDEX idx_policies_allow ON policies(allow);
CREATE INDEX idx_policies_priority ON policies(priority ASC);

-- Composite index for common query pattern
CREATE INDEX idx_policies_agent_resource_action ON policies(agent_id, resource_pattern, action);

-- Comments for policies table
COMMENT ON TABLE policies IS 'FIDES policy rules defining agent access control';
COMMENT ON COLUMN policies.id IS 'Unique policy identifier (UUID)';
COMMENT ON COLUMN policies.agent_id IS 'Agent this policy applies to';
COMMENT ON COLUMN policies.resource_pattern IS 'Resource pattern (supports wildcards: *, ?)';
COMMENT ON COLUMN policies.action IS 'Action type: read, write, execute, delete, etc.';
COMMENT ON COLUMN policies.allow IS 'Policy decision: true=ALLOW, false=DENY';
COMMENT ON COLUMN policies.priority IS 'Policy priority (lower number = higher priority)';
COMMENT ON COLUMN policies.created_at IS 'Policy creation timestamp';

-- ============================================================================
-- Table: audit_log
-- Purpose: Immutable audit trail for all policy decisions
-- ============================================================================
CREATE TABLE audit_log (
    -- Primary key
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    
    -- Foreign key to agent (nullable for system events)
    agent_id UUID,
    
    -- Event details
    action VARCHAR(100) NOT NULL,
    resource VARCHAR(500) NOT NULL,
    decision VARCHAR(50) NOT NULL,  -- ALLOW, DENY, ERROR
    
    -- Timestamp
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    -- Metadata (JSONB for flexible schema)
    metadata JSONB,

    -- Foreign key constraint (nullable - system events have no agent)
    CONSTRAINT fk_audit_log_agent FOREIGN KEY (agent_id)
        REFERENCES agents(id) ON DELETE SET NULL,

    -- Constraints
    CONSTRAINT chk_decision CHECK (decision IN ('ALLOW', 'DENY', 'ERROR')),
    CONSTRAINT chk_action_not_empty CHECK (LENGTH(TRIM(action)) > 0),
    CONSTRAINT chk_resource_not_empty CHECK (LENGTH(TRIM(resource)) > 0)
);

-- Indexes for audit_log table
CREATE INDEX idx_audit_log_agent_id ON audit_log(agent_id);
CREATE INDEX idx_audit_log_timestamp ON audit_log(timestamp DESC);
CREATE INDEX idx_audit_log_decision ON audit_log(decision);
CREATE INDEX idx_audit_log_action ON audit_log(action);
CREATE INDEX idx_audit_log_resource ON audit_log(resource);

-- GIN index for JSONB metadata queries
CREATE INDEX idx_audit_log_metadata ON audit_log USING GIN (metadata);

-- Composite index for common query patterns
CREATE INDEX idx_audit_log_agent_timestamp ON audit_log(agent_id, timestamp DESC);

-- Comments for audit_log table
COMMENT ON TABLE audit_log IS 'Immutable audit trail for all FIDES policy decisions';
COMMENT ON COLUMN audit_log.id IS 'Unique audit event identifier (UUID)';
COMMENT ON COLUMN audit_log.agent_id IS 'Agent that triggered the event (NULL for system events)';
COMMENT ON COLUMN audit_log.action IS 'Action attempted: read, write, execute, delete, etc.';
COMMENT ON COLUMN audit_log.resource IS 'Resource accessed or attempted';
COMMENT ON COLUMN audit_log.decision IS 'Policy decision: ALLOW, DENY, ERROR';
COMMENT ON COLUMN audit_log.timestamp IS 'Event timestamp (immutable)';
COMMENT ON COLUMN audit_log.metadata IS 'Additional event metadata in JSON format (e.g., risk_score, policy_id, reason)';

-- ============================================================================
-- Triggers: Auto-update timestamps
-- ============================================================================

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger for agents table
CREATE TRIGGER trigger_agents_updated_at
    BEFORE UPDATE ON agents
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- ============================================================================
-- Sample Data (for development/testing)
-- ============================================================================

-- Insert sample trusted agent
INSERT INTO agents (id, name, owner_id, trust_level, description, api_key_hash)
VALUES (
    '550e8400-e29b-41d4-a716-446655440001',
    'admin-agent',
    'admin@kawach.dev',
    'TRUSTED',
    'System administrator agent with full privileges',
    encode(digest('admin-secret-key-12345', 'sha256'), 'hex')
);

-- Insert sample untrusted agent
INSERT INTO agents (id, name, owner_id, trust_level, description, api_key_hash)
VALUES (
    '550e8400-e29b-41d4-a716-446655440002',
    'data-bot',
    'user@example.com',
    'UNTRUSTED',
    'User-created agent with restricted access',
    encode(digest('user-bot-key-67890', 'sha256'), 'hex')
);

-- Insert sample policies for admin agent (ALLOW all)
INSERT INTO policies (agent_id, resource_pattern, action, allow, priority, description)
VALUES
    ('550e8400-e29b-41d4-a716-446655440001', 'database:*', 'read', true, 100, 'Admin can read all databases'),
    ('550e8400-e29b-41d4-a716-446655440001', 'database:*', 'write', true, 100, 'Admin can write to all databases'),
    ('550e8400-e29b-41d4-a716-446655440001', 'api:*', 'execute', true, 100, 'Admin can execute all APIs');

-- Insert sample policies for untrusted agent (DENY sensitive operations)
INSERT INTO policies (agent_id, resource_pattern, action, allow, priority, description)
VALUES
    ('550e8400-e29b-41d4-a716-446655440002', 'database:public/*', 'read', true, 500, 'Allow read from public database'),
    ('550e8400-e29b-41d4-a716-446655440002', 'database:sensitive/*', 'read', false, 100, 'DENY read from sensitive database'),
    ('550e8400-e29b-41d4-a716-446655440002', 'database:*', 'write', false, 100, 'DENY all write operations'),
    ('550e8400-e29b-41d4-a716-446655440002', 'api:payments/*', 'execute', false, 50, 'DENY payment API execution');

-- Insert sample audit log entries
INSERT INTO audit_log (agent_id, action, resource, decision, metadata)
VALUES
    ('550e8400-e29b-41d4-a716-446655440001', 'read', 'database:users', 'ALLOW',
     '{"policy_id": "admin-read-all", "execution_time_ms": 1.2, "trust_level": "TRUSTED"}'::jsonb),

    ('550e8400-e29b-41d4-a716-446655440002', 'write', 'database:sensitive/credentials', 'DENY',
     '{"policy_id": "deny-untrusted-write", "reason": "UNTRUSTED agent cannot write to sensitive resources", "risk_score": 0.95}'::jsonb),

    ('550e8400-e29b-41d4-a716-446655440002', 'execute', 'api:payments/transfer', 'DENY',
     '{"policy_id": "deny-payments", "reason": "UNTRUSTED agent blocked from payment operations", "requested_amount": 5000}'::jsonb);

-- ============================================================================
-- Utility Views
-- ============================================================================

-- View: Recent audit events (last 1000)
CREATE VIEW recent_audit_events AS
SELECT
    al.id,
    al.timestamp,
    a.name AS agent_name,
    a.trust_level,
    al.action,
    al.resource,
    al.decision,
    al.metadata
FROM audit_log al
LEFT JOIN agents a ON al.agent_id = a.id
ORDER BY al.timestamp DESC
LIMIT 1000;

COMMENT ON VIEW recent_audit_events IS 'Recent audit events with agent details (last 1000)';

-- View: Agent policy summary
CREATE VIEW agent_policy_summary AS
SELECT
    a.id AS agent_id,
    a.name AS agent_name,
    a.trust_level,
    COUNT(p.id) AS total_policies,
    COUNT(CASE WHEN p.allow = true THEN 1 END) AS allow_policies,
    COUNT(CASE WHEN p.allow = false THEN 1 END) AS deny_policies
FROM agents a
LEFT JOIN policies p ON a.id = p.agent_id
GROUP BY a.id, a.name, a.trust_level;

COMMENT ON VIEW agent_policy_summary IS 'Summary of policies per agent';

-- ============================================================================
-- Performance Optimization
-- ============================================================================

-- Partition audit_log by timestamp (monthly) for large-scale deployments
-- Uncomment when audit_log grows beyond 10M rows
-- CREATE TABLE audit_log_2026_05 PARTITION OF audit_log
--     FOR VALUES FROM ('2026-05-01') TO ('2026-06-01');

-- ============================================================================
-- Database Initialization Complete
-- ============================================================================

-- Grant permissions (adjust based on application user)
-- GRANT SELECT, INSERT, UPDATE ON agents TO kawach_app;
-- GRANT SELECT, INSERT, UPDATE ON policies TO kawach_app;
-- GRANT SELECT, INSERT ON audit_log TO kawach_app;
-- GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO kawach_app;
