-- Migration: 002_create_policies.sql
-- Description: Create policies table for FIDES access control
-- Dependencies: 001_create_agents.sql

-- ============================================================================
-- POLICIES TABLE - FIDES Access Control Rules
-- ============================================================================
-- Purpose: Store fine-grained access policies for agent-resource authorization
-- FIDES Integration: Implements policy-based information flow control

CREATE TABLE IF NOT EXISTS policies (
    -- Primary identifier
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    
    -- Agent reference (which agent does this policy apply to)
    agent_id UUID NOT NULL,
    
    -- Resource pattern (supports wildcards: /tools/**, /data/sensitive/*)
    resource_pattern VARCHAR(500) NOT NULL,
    
    -- Action (READ, WRITE, EXECUTE, DELETE, or * for all)
    action VARCHAR(100) NOT NULL,
    
    -- Access decision (TRUE = allow, FALSE = deny)
    allow BOOLEAN NOT NULL DEFAULT FALSE,
    
    -- Priority for conflict resolution (higher = evaluated first)
    priority INTEGER NOT NULL DEFAULT 100,
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT fk_policies_agent 
        FOREIGN KEY (agent_id) 
        REFERENCES agents(id) 
        ON DELETE CASCADE 
        ON UPDATE CASCADE,
    
    CONSTRAINT check_priority_range 
        CHECK (priority >= 0 AND priority <= 1000)
);

-- ============================================================================
-- INDEXES
-- ============================================================================

-- Index for agent lookup (most common query)
CREATE INDEX IF NOT EXISTS idx_policies_agent_id 
    ON policies(agent_id);

-- Index for resource pattern matching
CREATE INDEX IF NOT EXISTS idx_policies_resource_pattern 
    ON policies(resource_pattern);

-- Index for action filtering
CREATE INDEX IF NOT EXISTS idx_policies_action 
    ON policies(action);

-- Composite index for policy evaluation (optimized query path)
CREATE INDEX IF NOT EXISTS idx_policies_agent_priority 
    ON policies(agent_id, priority DESC);

-- Composite index for fast policy lookup
CREATE INDEX IF NOT EXISTS idx_policies_lookup 
    ON policies(agent_id, resource_pattern, action);

-- ============================================================================
-- TRIGGERS
-- ============================================================================

-- Auto-update updated_at timestamp
CREATE OR REPLACE FUNCTION update_policies_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_policies_updated_at
    BEFORE UPDATE ON policies
    FOR EACH ROW
    EXECUTE FUNCTION update_policies_updated_at();

-- ============================================================================
-- COMMENTS (Schema Documentation)
-- ============================================================================

COMMENT ON TABLE policies IS 
'FIDES access control policies. Defines which agents can perform which actions on which resources. Policies are evaluated by priority (highest first) and support wildcard patterns for flexible authorization.';

COMMENT ON COLUMN policies.id IS 'Unique policy identifier';
COMMENT ON COLUMN policies.agent_id IS 'Foreign key to agents table - which agent this policy applies to';
COMMENT ON COLUMN policies.resource_pattern IS 'Resource pattern with wildcard support (e.g., /tools/**, /data/confidential/*)';
COMMENT ON COLUMN policies.action IS 'Action type: READ, WRITE, EXECUTE, DELETE, or * for all actions';
COMMENT ON COLUMN policies.allow IS 'Access decision: TRUE = allow access, FALSE = deny access';
COMMENT ON COLUMN policies.priority IS 'Policy priority for conflict resolution (0-1000, higher evaluated first)';
COMMENT ON COLUMN policies.created_at IS 'Policy creation timestamp';
COMMENT ON COLUMN policies.updated_at IS 'Last modification timestamp (auto-updated)';
