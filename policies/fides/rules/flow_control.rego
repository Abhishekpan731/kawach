# Kawach FIDES - Information Flow Control
# Task: OPA-003
# Purpose: Implement comprehensive information flow control rules for FIDES non-interference
#
# FIDES THEORY OVERVIEW:
# ======================
# FIDES (Flow-based Information Disclosure Enforcement System) is a security framework
# that prevents unauthorized information disclosure through information flow control.
#
# Core Principles:
# 1. NON-INTERFERENCE: Low-security agents cannot observe high-security data
# 2. INFORMATION FLOW LATTICE: Security levels form a partial order (LOW ≤ MEDIUM ≤ HIGH ≤ CRITICAL)
# 3. NO WRITE-DOWN: Untrusted sources cannot write to trusted destinations
# 4. NO READ-UP: Low-trust agents cannot read high-security resources
# 5. TAINT TRACKING: Track data provenance to detect unauthorized flows
#
# Flow Types:
# - EXPLICIT FLOWS: Direct data assignment (x = y)
# - IMPLICIT FLOWS: Control flow dependencies (if secret then x = 1)
# - COVERT CHANNELS: Timing attacks, resource exhaustion

package fides.flow_control

import data.fides.base
import data.fides.labels
import future.keywords.if
import future.keywords.in

# ============================================================================
# CORE INFORMATION FLOW CONTROL
# ============================================================================

# Main entry point: Check if information flow is allowed
# Prevents UNTRUSTED → CONFIDENTIAL flows (core FIDES requirement)
check_information_flow if {
    source_trust := input.source.trust_level
    dest_security := input.destination.security_level

    # Flow allowed if source trust >= destination security requirement
    labels.sufficient_trust(source_trust, dest_security)

    # No taint violations
    not has_taint_violation

    # No implicit flow violations
    not has_implicit_flow_violation
}

# ============================================================================
# EXPLICIT FLOW VALIDATION
# ============================================================================

# Validate explicit data flow (direct assignment: dest = source)
validate_data_flow(source_label, dest_label) if {
    # Get numeric values for comparison
    source_val := labels.security_level_value(source_label)
    dest_val := labels.security_level_value(dest_label)

    # Allow flow only if source security <= destination security
    # This prevents write-down: CONFIDENTIAL → PUBLIC (DENIED)
    # But allows write-up: PUBLIC → CONFIDENTIAL (ALLOWED)
    source_val <= dest_val
}

# Check for explicit flow violations
has_explicit_flow_violation if {
    source_label := input.source.security_level
    dest_label := input.destination.security_level
    not validate_data_flow(source_label, dest_label)
}

# ============================================================================
# TAINT PROPAGATION TRACKING
# ============================================================================

# Track taint propagation through data operations
track_taint_propagation(operation) := result if {
    # For binary operations, taint propagates if any input is tainted
    operation.type == "binary_op"

    left_tainted := is_data_tainted(operation.left)
    right_tainted := is_data_tainted(operation.right)

    # Compute OR using count trick (any truthy value makes count > 0)
    tainted_count := count([t | t := [left_tainted, right_tainted][_]; t])

    result := {
        "tainted": tainted_count > 0,
        "taint_sources": collect_taint_sources(operation),
        "propagation_path": operation.path
    }
}

track_taint_propagation(operation) := result if {
    # For unary operations, taint propagates from input
    operation.type == "unary_op"

    input_tainted := is_data_tainted(operation.input)

    result := {
        "tainted": input_tainted,
        "taint_sources": [operation.input.source],
        "propagation_path": operation.path
    }
}

# Check if data is tainted based on source trust level
is_data_tainted(item) if {
    item.trust_level
    labels.is_tainted(item.trust_level)
}

# Collect all taint sources from operation
collect_taint_sources(operation) := sources if {
    sources := [s |
        input_data := operation.inputs[_]
        is_data_tainted(input_data)
        s := input_data.source
    ]
}

# Check for taint violations
has_taint_violation if {
    # Tainted data cannot flow to CONFIDENTIAL destinations
    input.source.trust_level
    labels.is_tainted(input.source.trust_level)
    input.destination.security_level == "CONFIDENTIAL"
}

# ============================================================================
# IMPLICIT FLOW DETECTION
# ============================================================================

# Detect implicit flows through control flow dependencies
# Example: if (secret) then public_var = 1  # VIOLATION: secret leaks to public_var
detect_flow_violations := violations if {
    violations := [v |
        flow := input.flows[_]
        violation := check_single_flow(flow)
        v := violation
    ]
}

# Check a single flow for violations
check_single_flow(flow) := violation if {
    flow.type == "explicit"
    not validate_data_flow(flow.source_label, flow.dest_label)

    violation := {
        "type": "explicit_flow_violation",
        "flow_id": flow.id,
        "source": flow.source,
        "destination": flow.destination,
        "message": sprintf("Illegal explicit flow: %v (%v) → %v (%v)",
            [flow.source, flow.source_label, flow.destination, flow.dest_label])
    }
}

check_single_flow(flow) := violation if {
    flow.type == "implicit"
    has_implicit_flow(flow)

    violation := {
        "type": "implicit_flow_violation",
        "flow_id": flow.id,
        "condition": flow.condition,
        "affected_variable": flow.variable,
        "message": sprintf("Implicit flow detected via control dependency: %v influences %v",
            [flow.condition, flow.variable])
    }
}

# Check for implicit flow through control dependencies
has_implicit_flow(flow) if {
    # High-security condition influences low-security variable
    condition_security := flow.condition_security
    variable_security := flow.variable_security

    condition_val := labels.security_level_value(condition_security)
    variable_val := labels.security_level_value(variable_security)

    # Violation if high-security condition affects lower-security variable
    condition_val > variable_val
}

# Check for implicit flow violations in current request
has_implicit_flow_violation if {
    input.control_flow
    flow := input.control_flow[_]
    has_implicit_flow(flow)
}

# ============================================================================
# SECURITY LATTICE MODEL
# ============================================================================

# Security lattice: LOW ≤ MEDIUM ≤ HIGH ≤ CRITICAL
# Information can flow UP the lattice but not DOWN

# Check if flow is allowed in the lattice
lattice_allows_flow(source_level, dest_level) if {
    source_val := get_lattice_value(source_level)
    dest_val := get_lattice_value(dest_level)

    # Flow allowed if source <= destination (upward or equal)
    source_val <= dest_val
}

# Get lattice position value
get_lattice_value(level) := 0 if { level == "LOW" }
get_lattice_value(level) := 1 if { level == "MEDIUM" }
get_lattice_value(level) := 2 if { level == "HIGH" }
get_lattice_value(level) := 3 if { level == "CRITICAL" }

# ============================================================================
# FLOW POLICY DEFINITIONS
# ============================================================================

# Policy: Explicit flows (direct data assignment)
flow_policy_explicit_flows := {
    "name": "explicit_flows",
    "description": "Direct data assignments must respect security lattice",
    "rule": "source_security <= destination_security",
    "examples": {
        "allowed": [
            "PUBLIC → PUBLIC",
            "PUBLIC → INTERNAL",
            "PUBLIC → CONFIDENTIAL",
            "INTERNAL → CONFIDENTIAL"
        ],
        "denied": [
            "CONFIDENTIAL → PUBLIC",
            "CONFIDENTIAL → INTERNAL",
            "INTERNAL → PUBLIC"
        ]
    }
}

# Policy: Implicit flows (control flow dependencies)
flow_policy_implicit_flows := {
    "name": "implicit_flows",
    "description": "Control flow must not leak information",
    "rule": "condition_security <= affected_variable_security",
    "examples": {
        "allowed": [
            "if (public_flag) then public_var = 1",
            "if (internal_config) then internal_state = true"
        ],
        "denied": [
            "if (secret_password) then public_log = 'accessed'",
            "if (confidential_data > 0) then public_counter++"
        ]
    }
}

# Policy: Covert channels (timing and resource-based)
flow_policy_covert_channels := {
    "name": "covert_channels",
    "description": "Prevent information leakage through timing and resources",
    "rule": "execution_time and resource_usage must be independent of secret data",
    "examples": {
        "allowed": [
            "constant-time comparison for public data",
            "fixed-size resource allocation"
        ],
        "denied": [
            "variable-time comparison revealing secret length",
            "early-exit on secret match",
            "resource exhaustion based on secret values"
        ]
    }
}

# ============================================================================
# COVERT CHANNEL DETECTION
# ============================================================================

# Detect timing-based covert channels
has_timing_channel if {
    input.timing_analysis
    timing := input.timing_analysis

    # Check if execution time varies with secret data
    timing.time_variance_with_secret > timing.acceptable_threshold
}

# Detect resource-based covert channels
has_resource_channel if {
    input.resource_analysis
    resource := input.resource_analysis

    # Check if resource usage varies with secret data
    resource.usage_variance_with_secret > resource.acceptable_threshold
}

# Check for any covert channel violations
has_covert_channel_violation if {
    has_timing_channel
}

has_covert_channel_violation if {
    has_resource_channel
}

# ============================================================================
# COMPREHENSIVE FLOW VALIDATION
# ============================================================================

# Validate all aspects of information flow
validate_complete_flow := result if {
    # Compute boolean results directly (Rego evaluates rules to true/false)
    no_explicit_violation := count([1 | has_explicit_flow_violation]) == 0
    no_implicit_violation := count([1 | has_implicit_flow_violation]) == 0
    no_taint_violation := count([1 | has_taint_violation]) == 0
    no_covert_violation := count([1 | has_covert_channel_violation]) == 0

    result := {
        "allowed": no_explicit_violation,
        "checks": {
            "explicit_flows": no_explicit_violation,
            "implicit_flows": no_implicit_violation,
            "taint_tracking": no_taint_violation,
            "covert_channels": no_covert_violation
        },
        "violations": collect_all_violations
    }
}

# Collect all flow violations
collect_all_violations := violations if {
    violations := array.concat(
        array.concat(explicit_violations, implicit_violations),
        array.concat(taint_violations, covert_violations)
    )
}

explicit_violations := [v |
    has_explicit_flow_violation
    v := {"type": "explicit_flow", "source": input.source, "dest": input.destination}
]

implicit_violations := [v |
    has_implicit_flow_violation
    flow := input.control_flow[_]
    has_implicit_flow(flow)
    v := {"type": "implicit_flow", "condition": flow.condition, "variable": flow.variable}
]

taint_violations := [v |
    has_taint_violation
    v := {"type": "taint_violation", "source": input.source, "dest": input.destination}
]

covert_violations := [v |
    has_covert_channel_violation
    v := {"type": "covert_channel"}
]

# ============================================================================
# EXAMPLES OF ALLOWED AND DENIED FLOWS
# ============================================================================

# Example 1: ALLOWED - Public data to internal storage
example_allowed_flow_1 := {
    "description": "Public data flowing to internal storage",
    "source": {"data": "public_announcement", "security_level": "PUBLIC"},
    "destination": {"storage": "internal_db", "security_level": "INTERNAL"},
    "allowed": true,
    "reason": "PUBLIC ≤ INTERNAL in security lattice"
}

# Example 2: DENIED - Confidential data to public API
example_denied_flow_1 := {
    "description": "Confidential data leaking to public API",
    "source": {"data": "user_ssn", "security_level": "CONFIDENTIAL"},
    "destination": {"endpoint": "/public/api", "security_level": "PUBLIC"},
    "allowed": false,
    "reason": "CONFIDENTIAL > PUBLIC violates no-write-down policy"
}

# Example 3: ALLOWED - Trusted agent reading confidential data
example_allowed_flow_2 := {
    "description": "HIGH trust agent accessing confidential resource",
    "source": {"agent": "admin", "trust_level": "HIGH"},
    "destination": {"resource": "/confidential/records", "security_level": "CONFIDENTIAL"},
    "allowed": true,
    "reason": "HIGH trust ≥ CONFIDENTIAL security requirement"
}

# Example 4: DENIED - Untrusted agent writing to confidential storage
example_denied_flow_2 := {
    "description": "LOW trust agent attempting to write confidential data",
    "source": {"agent": "external_api", "trust_level": "LOW"},
    "destination": {"storage": "confidential_vault", "security_level": "CONFIDENTIAL"},
    "allowed": false,
    "reason": "LOW trust < CONFIDENTIAL requirement, taint violation"
}

# Example 5: DENIED - Implicit flow via control dependency
example_denied_flow_3 := {
    "description": "Secret leaking through conditional branch",
    "code": "if (user.password == input) then audit_log.public_counter++",
    "condition_security": "CONFIDENTIAL",
    "variable_security": "PUBLIC",
    "allowed": false,
    "reason": "Implicit flow: CONFIDENTIAL condition affects PUBLIC variable"
}
