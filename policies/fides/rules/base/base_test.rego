# Kawach FIDES Policy Engine - Comprehensive Test Suite
# Task: OPA-004
# Purpose: Test core FIDES information flow control and authorization logic

package fides.base_test

import data.fides.base
import future.keywords.if

# ============================================================================
# TRUST FLOW CONTROL TESTS
# ============================================================================

# Test: HIGH trust agent can access CONFIDENTIAL resources
test_allow_trusted_to_confidential if {
    result := base.allow_request with input as {
        "agent": {
            "id": "agent-high-trust",
            "trust_level": "HIGH"
        },
        "resource": {
            "path": "/data/confidential/secrets.txt",
            "security_level": "CONFIDENTIAL"
        },
        "action": "read"
    } with data.policies as [
        {
            "agent_id": "agent-high-trust",
            "resource_pattern": "/**",
            "action": "*",
            "allow": true,
            "priority": 100
        }
    ]
    
    result == true
}

# Test: LOW trust agent CANNOT access CONFIDENTIAL resources (trust flow violation)
test_deny_untrusted_to_confidential if {
    result := base.allow_request with input as {
        "agent": {
            "id": "agent-low-trust",
            "trust_level": "LOW"
        },
        "resource": {
            "path": "/data/confidential/secrets.txt",
            "security_level": "CONFIDENTIAL"
        },
        "action": "read"
    } with data.policies as [
        {
            "agent_id": "agent-low-trust",
            "resource_pattern": "/**",
            "action": "*",
            "allow": true,
            "priority": 100
        }
    ]
    
    result == false
    count(base.violations) > 0
}

# Test: Any agent can access PUBLIC resources
test_allow_public_access if {
    result := base.allow_request with input as {
        "agent": {
            "id": "agent-low-trust",
            "trust_level": "LOW"
        },
        "resource": {
            "path": "/public/data.txt",
            "security_level": "PUBLIC"
        },
        "action": "read"
    } with data.policies as [
        {
            "agent_id": "agent-low-trust",
            "resource_pattern": "/**",
            "action": "*",
            "allow": true,
            "priority": 100
        }
    ]
    
    result == true
}

# Test: MEDIUM trust can access INTERNAL but not CONFIDENTIAL
test_medium_trust_flow if {
    # Should allow INTERNAL
    result_internal := base.allow_request with input as {
        "agent": {"id": "agent-med", "trust_level": "MEDIUM"},
        "resource": {"path": "/internal/data.txt", "security_level": "INTERNAL"},
        "action": "read"
    } with data.policies as [
        {"agent_id": "agent-med", "resource_pattern": "/**", "action": "*", "allow": true, "priority": 100}
    ]
    result_internal == true
    
    # Should deny CONFIDENTIAL
    result_conf := base.allow_request with input as {
        "agent": {"id": "agent-med", "trust_level": "MEDIUM"},
        "resource": {"path": "/confidential/data.txt", "security_level": "CONFIDENTIAL"},
        "action": "read"
    } with data.policies as [
        {"agent_id": "agent-med", "resource_pattern": "/**", "action": "*", "allow": true, "priority": 100}
    ]
    result_conf == false
}

# Test: CRITICAL trust can access everything
test_critical_trust_universal_access if {
    result := base.allow_request with input as {
        "agent": {"id": "agent-critical", "trust_level": "CRITICAL"},
        "resource": {"path": "/confidential/top-secret.txt", "security_level": "CONFIDENTIAL"},
        "action": "read"
    } with data.policies as [
        {"agent_id": "agent-critical", "resource_pattern": "/**", "action": "*", "allow": true, "priority": 100}
    ]
    
    result == true
}

# ============================================================================
# POLICY PRIORITY TESTS
# ============================================================================

# Test: Higher priority policy wins
test_policy_priority if {
    result := base.get_matching_policy with input as {
        "agent": {"id": "agent-1"},
        "resource": {"path": "/data/file.txt"},
        "action": "read"
    } with data.policies as [
        {
            "agent_id": "agent-1",
            "resource_pattern": "/**",
            "action": "*",
            "allow": false,
            "priority": 50
        },
        {
            "agent_id": "agent-1",
            "resource_pattern": "/data/**",
            "action": "read",
            "allow": true,
            "priority": 100  # Higher priority
        }
    ]
    
    result.priority == 100
    result.allow == true
}

# ============================================================================
# WILDCARD PATTERN TESTS
# ============================================================================

# Test: /** pattern matches all resources
test_wildcard_patterns if {
    # Test /** matches any path
    base.matches_resource_pattern("/**", "/any/path/to/resource.txt")
    base.matches_resource_pattern("/**", "/root.txt")
    base.matches_resource_pattern("/**", "/deep/nested/structure/file.doc")
}

# Test: Directory wildcard matching
test_directory_wildcard if {
    # Test /tools/** matches paths under /tools/
    base.matches_resource_pattern("/tools/**", "/tools/cli/command")
    base.matches_resource_pattern("/tools/**", "/tools/config.yaml")

    # Should NOT match paths outside /tools/
    not base.matches_resource_pattern("/tools/**", "/data/file.txt")
}

# ============================================================================
# EXACT MATCH TESTS
# ============================================================================

# Test: Exact path matching
test_exact_match if {
    base.matches_resource_pattern("/data/config.json", "/data/config.json")
    not base.matches_resource_pattern("/data/config.json", "/data/other.json")
}

# Test: Action matching with wildcard
test_action_wildcard if {
    base.matches_action("*", "read")
    base.matches_action("*", "write")
    base.matches_action("*", "delete")
}

# Test: Exact action matching
test_action_exact if {
    base.matches_action("read", "read")
    not base.matches_action("read", "write")
}

# ============================================================================
# VIOLATION DETECTION TESTS
# ============================================================================

# Test: Violations are detected for trust flow failures
test_violations_detected if {
    violations := base.violations with input as {
        "agent": {"id": "untrusted-agent", "trust_level": "LOW"},
        "resource": {"path": "/confidential/data.txt", "security_level": "CONFIDENTIAL"},
        "action": "read"
    } with data.policies as []

    count(violations) > 0

    # Check for trust flow violation
    trust_violation := [v | v := violations[_]; v.type == "trust_flow_violation"]
    count(trust_violation) > 0
}

# Test: Violations detected when no matching policy
test_no_matching_policy_violation if {
    violations := base.violations with input as {
        "agent": {"id": "agent-unknown", "trust_level": "HIGH"},
        "resource": {"path": "/data/file.txt", "security_level": "PUBLIC"},
        "action": "read"
    } with data.policies as [
        {
            "agent_id": "different-agent",
            "resource_pattern": "/**",
            "action": "*",
            "allow": true,
            "priority": 100
        }
    ]

    count(violations) > 0

    # Check for no_matching_policy violation
    policy_violation := [v | v := violations[_]; v.type == "no_matching_policy"]
    count(policy_violation) > 0
}

# Test: No violations when request is valid
test_no_violations_for_valid_request if {
    violations := base.violations with input as {
        "agent": {"id": "trusted-agent", "trust_level": "HIGH"},
        "resource": {"path": "/data/file.txt", "security_level": "PUBLIC"},
        "action": "read"
    } with data.policies as [
        {
            "agent_id": "trusted-agent",
            "resource_pattern": "/**",
            "action": "*",
            "allow": true,
            "priority": 100
        }
    ]

    count(violations) == 0
}

# ============================================================================
# SECURITY LEVEL INFERENCE TESTS
# ============================================================================

# Test: Infer CONFIDENTIAL from path
test_infer_confidential_from_path if {
    security := base.infer_security_from_path("/data/confidential/secrets.txt")
    security == "CONFIDENTIAL"

    security2 := base.infer_security_from_path("/sensitive/pii.json")
    security2 == "CONFIDENTIAL"
}

# Test: Infer INTERNAL from path
test_infer_internal_from_path if {
    security := base.infer_security_from_path("/internal/config.yaml")
    security == "INTERNAL"

    security2 := base.infer_security_from_path("/private/settings.json")
    security2 == "INTERNAL"
}

# Test: Infer PUBLIC from path
test_infer_public_from_path if {
    security := base.infer_security_from_path("/public/readme.md")
    security == "PUBLIC"
}

# Test: Default to INTERNAL for unknown paths (secure by default)
test_default_to_internal if {
    security := base.infer_security_from_path("/unknown/path/file.txt")
    security == "INTERNAL"
}

# ============================================================================
# EDGE CASE TESTS
# ============================================================================

# Test: Missing policies array
test_missing_policies if {
    result := base.allow_request with input as {
        "agent": {"id": "agent-1", "trust_level": "HIGH"},
        "resource": {"path": "/data/file.txt", "security_level": "PUBLIC"},
        "action": "read"
    } with data.policies as []

    result == false
}

# Test: Empty resource pattern
test_no_matching_pattern if {
    result := base.get_matching_policy with input as {
        "agent": {"id": "agent-1"},
        "resource": {"path": "/data/file.txt"},
        "action": "read"
    } with data.policies as [
        {
            "agent_id": "agent-1",
            "resource_pattern": "/other/**",
            "action": "read",
            "allow": true,
            "priority": 100
        }
    ]

    # Should return undefined (no match)
    not result
}

# Test: Deny policy works
test_explicit_deny_policy if {
    result := base.allow_request with input as {
        "agent": {"id": "agent-1", "trust_level": "HIGH"},
        "resource": {"path": "/blocked/file.txt", "security_level": "PUBLIC"},
        "action": "read"
    } with data.policies as [
        {
            "agent_id": "agent-1",
            "resource_pattern": "/blocked/**",
            "action": "*",
            "allow": false,
            "priority": 100
        }
    ]

    result == false
}

# Test: Multiple matching policies - highest priority wins
test_multiple_policies_priority_selection if {
    policy := base.get_matching_policy with input as {
        "agent": {"id": "agent-multi"},
        "resource": {"path": "/data/sensitive/file.txt"},
        "action": "read"
    } with data.policies as [
        {
            "agent_id": "agent-multi",
            "resource_pattern": "/**",
            "action": "*",
            "allow": false,
            "priority": 10
        },
        {
            "agent_id": "agent-multi",
            "resource_pattern": "/data/**",
            "action": "*",
            "allow": true,
            "priority": 50
        },
        {
            "agent_id": "agent-multi",
            "resource_pattern": "/data/sensitive/**",
            "action": "read",
            "allow": true,
            "priority": 100  # Highest priority
        }
    ]

    policy.priority == 100
    policy.resource_pattern == "/data/sensitive/**"
}

# ============================================================================
# INTEGRATION TESTS
# ============================================================================

# Test: Complete authorization flow - ALLOW scenario
test_complete_authorization_allow if {
    result := base.allow_request with input as {
        "agent": {
            "id": "service-backend",
            "trust_level": "HIGH"
        },
        "resource": {
            "path": "/api/users/profile",
            "security_level": "INTERNAL"
        },
        "action": "read"
    } with data.policies as [
        {
            "agent_id": "service-backend",
            "resource_pattern": "/api/**",
            "action": "read",
            "allow": true,
            "priority": 100
        }
    ]

    result == true
    base.check_trust_flow with input as {
        "agent": {"trust_level": "HIGH"},
        "resource": {"security_level": "INTERNAL"}
    }
    base.check_resource_access with input as {
        "agent": {"id": "service-backend"},
        "resource": {"path": "/api/users/profile"},
        "action": "read"
    } with data.policies as [
        {
            "agent_id": "service-backend",
            "resource_pattern": "/api/**",
            "action": "read",
            "allow": true,
            "priority": 100
        }
    ]
}

# Test: Complete authorization flow - DENY scenario (trust violation)
test_complete_authorization_deny if {
    result := base.allow_request with input as {
        "agent": {
            "id": "untrusted-service",
            "trust_level": "LOW"
        },
        "resource": {
            "path": "/api/admin/settings",
            "security_level": "CONFIDENTIAL"
        },
        "action": "write"
    } with data.policies as [
        {
            "agent_id": "untrusted-service",
            "resource_pattern": "/**",
            "action": "*",
            "allow": true,
            "priority": 100
        }
    ]

    result == false
    count(base.violations) > 0
}
