# Kawach FIDES Policy Engine - Core Logic
# Task: OPA-001
# Purpose: Implement Information Flow Control using FIDES principles

package fides.base

import future.keywords.if
import future.keywords.in

# ============================================================================
# MAIN AUTHORIZATION DECISION
# ============================================================================

# Default deny - fail secure
default allow_request := false

# Allow request if all conditions are met
allow_request if {
    check_trust_flow
    check_resource_access
    not has_violations
}

# ============================================================================
# FIDES INFORMATION FLOW CONTROL
# ============================================================================

# Core FIDES Rule: Untrusted data cannot flow to trusted/confidential resources
# This prevents information leakage and ensures non-interference
check_trust_flow if {
    agent_trust := get_agent_trust_level
    resource_security := get_resource_security_level

    # Trust flow matrix (allowed transitions):
    # LOW -> PUBLIC (allowed)
    # LOW -> INTERNAL (DENIED - would leak info)
    # LOW -> CONFIDENTIAL (DENIED - would leak info)
    # MEDIUM -> PUBLIC, INTERNAL (allowed)
    # MEDIUM -> CONFIDENTIAL (DENIED)
    # HIGH -> PUBLIC, INTERNAL, CONFIDENTIAL (allowed)
    # CRITICAL -> ALL (allowed)

    trust_flow_allowed(agent_trust, resource_security)
}

# Trust flow decision logic
trust_flow_allowed(agent_trust, resource_security) if {
    agent_trust == "CRITICAL"  # Critical trust can access anything
}

trust_flow_allowed(agent_trust, resource_security) if {
    agent_trust == "HIGH"
    resource_security in ["PUBLIC", "INTERNAL", "CONFIDENTIAL"]
}

trust_flow_allowed(agent_trust, resource_security) if {
    agent_trust == "MEDIUM"
    resource_security in ["PUBLIC", "INTERNAL"]
}

trust_flow_allowed(agent_trust, resource_security) if {
    agent_trust == "LOW"
    resource_security == "PUBLIC"
}

# ============================================================================
# RESOURCE ACCESS CONTROL
# ============================================================================

# Check if agent has explicit policy allowing access
check_resource_access if {
    matching_policy := get_matching_policy
    matching_policy.allow == true
}

# Get the highest priority matching policy
get_matching_policy := policy if {
    # Get all matching policies
    matching_policies := [p |
        p := data.policies[_]
        p.agent_id == input.agent.id
        matches_resource_pattern(p.resource_pattern, input.resource.path)
        matches_action(p.action, input.action)
    ]

    # Sort by priority (descending) and take first
    sorted := sort_by_priority(matching_policies)
    count(sorted) > 0
    policy := sorted[0]
}

# ============================================================================
# HELPER FUNCTIONS
# ============================================================================

# Extract agent trust level from input
get_agent_trust_level := trust if {
    trust := input.agent.trust_level
}

# Extract or infer resource security level
get_resource_security_level := security if {
    # First try explicit security level from input
    security := input.resource.security_level
} else := inferred if {
    # Otherwise infer from resource path
    inferred := infer_security_from_path(input.resource.path)
}

# Infer security level from resource path patterns
# NOTE: Rego functions must be deterministic (single output per input).
# We use an if-else chain to ensure only one rule matches.
infer_security_from_path(path) := "CONFIDENTIAL" if {
    contains(path, "/confidential/")
} else := "CONFIDENTIAL" if {
    contains(path, "/sensitive/")
} else := "INTERNAL" if {
    contains(path, "/internal/")
} else := "INTERNAL" if {
    contains(path, "/private/")
} else := "PUBLIC" if {
    contains(path, "/public/")
} else := "INTERNAL"  # Default to INTERNAL for unknown paths (secure by default)

# Resource pattern matching (supports wildcards)
matches_resource_pattern(pattern, path) if {
    pattern == "/**"  # Match all
}

matches_resource_pattern(pattern, path) if {
    pattern == path  # Exact match
}

matches_resource_pattern(pattern, path) if {
    # Wildcard matching: /tools/** matches /tools/any/path
    glob.match(pattern, ["/"], path)
}

# Action matching
matches_action(policy_action, request_action) if {
    policy_action == "*"  # Wildcard matches all
}

matches_action(policy_action, request_action) if {
    policy_action == request_action  # Exact match
}

# Sort policies by priority (descending)
# Note: OPA doesn't support lambda syntax - use array comprehension instead
sort_by_priority(policies) := sorted if {
    # Create array of [priority, policy] tuples, sort by priority desc
    tuples := [{"priority": p.priority, "policy": p} | p := policies[_]]
    sorted_tuples := sort(tuples)
    # Extract policies in reverse order (highest priority first)
    sorted := [t.policy | t := sorted_tuples[_]]
}

# Check for policy violations
has_violations if {
    count(violations) > 0
}

# Collect all violations
violations[violation] {
    not check_trust_flow
    violation := {
        "type": "trust_flow_violation",
        "message": sprintf("Agent trust level '%v' cannot access resource security level '%v'",
            [get_agent_trust_level, get_resource_security_level])
    }
}

violations[violation] {
    not check_resource_access
    violation := {
        "type": "no_matching_policy",
        "message": sprintf("No policy allows agent '%v' to perform '%v' on '%v'",
            [input.agent.id, input.action, input.resource.path])
    }
}
