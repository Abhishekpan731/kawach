-- Kawach Phase 1 MVP - Seed Data for Development
-- Task: DB-005
-- Purpose: Populate database with realistic test data for FIDES policy testing

-- Clean existing data (development only)
TRUNCATE TABLE audit_log CASCADE;
TRUNCATE TABLE policies CASCADE;
TRUNCATE TABLE agents CASCADE;

-- ============================================================================
-- SAMPLE AGENTS (with varying trust levels)
-- ============================================================================

-- Agent 1: Highly trusted admin agent
INSERT INTO agents (id, name, owner_id, trust_level, metadata, created_at, updated_at)
VALUES (
    '00000000-0000-0000-0000-000000000001',
    'admin-agent',
    'admin@kawach.ai',
    'CRITICAL',
    '{"description": "Administrative agent with full system access", "capabilities": ["admin", "read", "write", "delete"]}'::jsonb,
    NOW() - INTERVAL '30 days',
    NOW() - INTERVAL '30 days'
);

-- Agent 2: Trusted application agent
INSERT INTO agents (id, name, owner_id, trust_level, metadata, created_at, updated_at)
VALUES (
    '00000000-0000-0000-0000-000000000002',
    'data-processor-app',
    'ops-team@kawach.ai',
    'HIGH',
    '{"description": "Trusted data processing application", "capabilities": ["read", "write", "process"]}'::jsonb,
    NOW() - INTERVAL '15 days',
    NOW() - INTERVAL '15 days'
);

-- Agent 3: Medium trust user bot
INSERT INTO agents (id, name, owner_id, trust_level, metadata, created_at, updated_at)
VALUES (
    '00000000-0000-0000-0000-000000000003',
    'user-assistant-bot',
    'user@example.com',
    'MEDIUM',
    '{"description": "User-facing assistant with limited permissions", "capabilities": ["read"]}'::jsonb,
    NOW() - INTERVAL '7 days',
    NOW() - INTERVAL '7 days'
);

-- Agent 4: Untrusted external agent
INSERT INTO agents (id, name, owner_id, trust_level, metadata, created_at, updated_at)
VALUES (
    '00000000-0000-0000-0000-000000000004',
    'external-webhook',
    'external@partner.com',
    'LOW',
    '{"description": "External webhook integration with restricted access", "capabilities": ["webhook"]}'::jsonb,
    NOW() - INTERVAL '3 days',
    NOW() - INTERVAL '3 days'
);

-- Agent 5: Testing agent (untrusted)
INSERT INTO agents (id, name, owner_id, trust_level, metadata, created_at, updated_at)
VALUES (
    '00000000-0000-0000-0000-000000000005',
    'test-agent',
    'tester@kawach.ai',
    'LOW',
    '{"description": "Test agent for validation scenarios", "capabilities": ["test"]}'::jsonb,
    NOW() - INTERVAL '1 day',
    NOW() - INTERVAL '1 day'
);

-- ============================================================================
-- SAMPLE POLICIES (FIDES information flow rules)
-- ============================================================================

-- Scenario 1: Admin can access everything
INSERT INTO policies (id, agent_id, resource_pattern, action, allow, priority, created_at)
VALUES (
    gen_random_uuid(),
    '00000000-0000-0000-0000-000000000001',
    '/tools/**',
    '*',
    TRUE,
    1000,
    NOW() - INTERVAL '30 days'
);

-- Scenario 2: Trusted app can access internal and public resources
INSERT INTO policies (id, agent_id, resource_pattern, action, allow, priority, created_at)
VALUES
(gen_random_uuid(), '00000000-0000-0000-0000-000000000002', '/tools/internal/**', 'READ', TRUE, 800, NOW() - INTERVAL '15 days'),
(gen_random_uuid(), '00000000-0000-0000-0000-000000000002', '/tools/public/**', '*', TRUE, 800, NOW() - INTERVAL '15 days'),
(gen_random_uuid(), '00000000-0000-0000-0000-000000000002', '/data/sensitive/**', 'READ', TRUE, 800, NOW() - INTERVAL '15 days');

-- Scenario 3: Medium trust bot - limited access
INSERT INTO policies (id, agent_id, resource_pattern, action, allow, priority, created_at)
VALUES
(gen_random_uuid(), '00000000-0000-0000-0000-000000000003', '/tools/public/**', 'READ', TRUE, 500, NOW() - INTERVAL '7 days'),
(gen_random_uuid(), '00000000-0000-0000-0000-000000000003', '/tools/confidential/**', '*', FALSE, 900, NOW() - INTERVAL '7 days');

-- Scenario 4: Untrusted external agent - very restricted
INSERT INTO policies (id, agent_id, resource_pattern, action, allow, priority, created_at)
VALUES
(gen_random_uuid(), '00000000-0000-0000-0000-000000000004', '/tools/public/health', 'READ', TRUE, 300, NOW() - INTERVAL '3 days'),
(gen_random_uuid(), '00000000-0000-0000-0000-000000000004', '/tools/confidential/**', '*', FALSE, 999, NOW() - INTERVAL '3 days'),
(gen_random_uuid(), '00000000-0000-0000-0000-000000000004', '/data/sensitive/**', '*', FALSE, 999, NOW() - INTERVAL '3 days');

-- Scenario 5: Test agent policies
INSERT INTO policies (id, agent_id, resource_pattern, action, allow, priority, created_at)
VALUES
(gen_random_uuid(), '00000000-0000-0000-0000-000000000005', '/tools/public/**', 'READ', TRUE, 100, NOW() - INTERVAL '1 day'),
(gen_random_uuid(), '00000000-0000-0000-0000-000000000005', '/tools/test/**', '*', TRUE, 200, NOW() - INTERVAL '1 day');

-- Default deny-all policy (lowest priority)
INSERT INTO policies (id, agent_id, resource_pattern, action, allow, priority, created_at)
VALUES
(gen_random_uuid(), '00000000-0000-0000-0000-000000000004', '/**', '*', FALSE, 1, NOW() - INTERVAL '3 days');
