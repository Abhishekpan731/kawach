-- Migration: 001_create_agents.sql
-- Description: Create agents table with indexes and constraints
-- Author: Database Design Specialist
-- Date: 2026-07-12

-- =====================================================
-- AGENTS TABLE
-- =====================================================
-- This table stores agent metadata and configuration
-- for the Identity and Access Management system.
-- =====================================================

-- Drop table if exists (for development/testing only)
-- DROP TABLE IF EXISTS agents CASCADE;

-- Create ENUM type for trust_level
-- Using ENUM for better type safety and query performance
DO $$ 
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'trust_level_enum') THEN
        CREATE TYPE trust_level_enum AS ENUM ('LOW', 'MEDIUM', 'HIGH', 'CRITICAL');
    END IF;
END $$;

-- Create agents table
CREATE TABLE IF NOT EXISTS agents (
    -- Primary key: UUID for distributed system compatibility
    -- Using gen_random_uuid() for automatic generation
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    
    -- Agent name: Human-readable identifier
    -- NOT NULL constraint ensures every agent has a name
    -- VARCHAR(255) provides reasonable length limit
    name VARCHAR(255) NOT NULL,
    
    -- Owner ID: References the user/service that owns this agent
    -- NOT NULL constraint ensures every agent has an owner
    -- Indexed for fast lookups by owner
    owner_id VARCHAR(255) NOT NULL,
    
    -- Trust level: Security classification of the agent
    -- Uses ENUM type for type safety and performance
    -- NOT NULL with default ensures every agent has a trust level
    trust_level trust_level_enum NOT NULL DEFAULT 'LOW',
    
    -- Metadata: Flexible JSON storage for agent-specific data
    -- JSONB provides efficient storage and querying
    -- Can store: capabilities, permissions, configuration, etc.
    -- Default empty object ensures valid JSON
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    
    -- Audit timestamps: Track creation and modification
    -- TIMESTAMP WITH TIME ZONE for timezone-aware storage
    -- created_at: Immutable creation timestamp
    -- updated_at: Updated on every modification (via trigger)
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    -- Constraints
    CONSTRAINT agents_name_check CHECK (LENGTH(name) > 0),
    CONSTRAINT agents_owner_id_check CHECK (LENGTH(owner_id) > 0)
);

-- =====================================================
-- INDEXES
-- =====================================================
-- Indexes optimize query performance for common access patterns

-- Index on owner_id: Fast lookups of all agents owned by a user/service
-- Use case: "Show me all agents for user X"
CREATE INDEX IF NOT EXISTS idx_agents_owner_id 
ON agents(owner_id);

-- Index on trust_level: Fast filtering by security classification
-- Use case: "Show me all HIGH trust level agents"
CREATE INDEX IF NOT EXISTS idx_agents_trust_level 
ON agents(trust_level);

-- Index on created_at: Fast sorting and filtering by creation time
-- Use case: "Show me agents created in the last 30 days"
-- BTREE index supports range queries
CREATE INDEX IF NOT EXISTS idx_agents_created_at 
ON agents(created_at DESC);

-- Composite index on owner_id + trust_level
-- Optimizes queries that filter by both owner and trust level
-- Use case: "Show me all HIGH trust agents for user X"
CREATE INDEX IF NOT EXISTS idx_agents_owner_trust 
ON agents(owner_id, trust_level);

-- GIN index on metadata JSONB column
-- Enables efficient queries on JSON fields
-- Use case: "Find agents with capability 'read:secrets'"
CREATE INDEX IF NOT EXISTS idx_agents_metadata 
ON agents USING GIN (metadata);

-- =====================================================
-- TRIGGER FOR updated_at
-- =====================================================
-- Automatically update updated_at timestamp on row modification

-- Create function to update timestamp
CREATE OR REPLACE FUNCTION update_agents_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger
DROP TRIGGER IF EXISTS trigger_agents_updated_at ON agents;
CREATE TRIGGER trigger_agents_updated_at
    BEFORE UPDATE ON agents
    FOR EACH ROW
    EXECUTE FUNCTION update_agents_updated_at();

-- =====================================================
-- TABLE COMMENTS
-- =====================================================
-- Documentation for schema introspection

COMMENT ON TABLE agents IS 'Stores agent metadata and configuration for IAM system';
COMMENT ON COLUMN agents.id IS 'Unique identifier (UUID) for the agent';
COMMENT ON COLUMN agents.name IS 'Human-readable name of the agent';
COMMENT ON COLUMN agents.owner_id IS 'Identifier of the user/service that owns this agent';
COMMENT ON COLUMN agents.trust_level IS 'Security classification: LOW, MEDIUM, HIGH, or CRITICAL';
COMMENT ON COLUMN agents.metadata IS 'JSON metadata containing capabilities, permissions, and configuration';
COMMENT ON COLUMN agents.created_at IS 'Timestamp when the agent was created (immutable)';
COMMENT ON COLUMN agents.updated_at IS 'Timestamp when the agent was last modified (auto-updated)';

-- =====================================================
-- MIGRATION COMPLETE
-- =====================================================
