# Kawach FIDES - Security Label Definitions
# Task: OPA-002
# Purpose: Define security labels and taint tracking for information flow control

package fides.labels

import future.keywords.if
import future.keywords.in

# ============================================================================
# SECURITY LABEL DEFINITIONS
# ============================================================================

# Trust levels for agents (from lowest to highest)
trust_levels := ["LOW", "MEDIUM", "HIGH", "CRITICAL"]

# Security classifications for resources (from least to most sensitive)
security_classifications := ["PUBLIC", "INTERNAL", "CONFIDENTIAL"]

# ============================================================================
# TAINT TRACKING
# ============================================================================

# Determine if data is tainted (untrusted)
is_tainted(agent_trust) if {
    agent_trust in ["LOW", "MEDIUM"]
}

# Determine if data is trusted
is_trusted(agent_trust) if {
    agent_trust in ["HIGH", "CRITICAL"]
}

# ============================================================================
# SECURITY LABEL COMPARISON
# ============================================================================

# Get numeric trust level for comparison
trust_level_value(level) := 0 if { level == "LOW" }
trust_level_value(level) := 1 if { level == "MEDIUM" }
trust_level_value(level) := 2 if { level == "HIGH" }
trust_level_value(level) := 3 if { level == "CRITICAL" }

# Get numeric security classification for comparison
security_level_value(level) := 0 if { level == "PUBLIC" }
security_level_value(level) := 1 if { level == "INTERNAL" }
security_level_value(level) := 2 if { level == "CONFIDENTIAL" }

# Check if trust level is sufficient for security classification
sufficient_trust(agent_trust, resource_security) if {
    trust_val := trust_level_value(agent_trust)
    security_val := security_level_value(resource_security)
    
    # Trust level must be at least as high as security level
    # LOW (0) -> PUBLIC (0) ✓
    # MEDIUM (1) -> INTERNAL (1) ✓
    # HIGH (2) -> CONFIDENTIAL (2) ✓
    trust_val >= security_val
}

# ============================================================================
# LABEL PROPAGATION RULES
# ============================================================================

# When combining data from multiple sources, take the most restrictive label
# Takes two label objects with trust_level and security_classification
# Returns: Combined label with minimum trust and maximum security
combine_labels(label1, label2) := result if {
    # Get trust level values
    trust1 := trust_level_value(label1.trust_level)
    trust2 := trust_level_value(label2.trust_level)

    # Take minimum trust (most conservative)
    min_trust_val := min([trust1, trust2])

    # Get security classification values
    sec1 := security_level_value(label1.security_classification)
    sec2 := security_level_value(label2.security_classification)

    # Take maximum security (most restrictive)
    max_sec_val := max([sec1, sec2])

    # Convert back to labels
    result := {
        "trust_level": trust_label_from_value(min_trust_val),
        "security_classification": security_label_from_value(max_sec_val)
    }
}

# Helper functions to convert numeric values back to labels
trust_label_from_value(0) := "LOW"
trust_label_from_value(1) := "MEDIUM"
trust_label_from_value(2) := "HIGH"
trust_label_from_value(3) := "CRITICAL"

security_label_from_value(0) := "PUBLIC"
security_label_from_value(1) := "INTERNAL"
security_label_from_value(2) := "CONFIDENTIAL"

# ============================================================================
# DECLASSIFICATION RULES
# ============================================================================

# Check if declassification is allowed (requires HIGH or CRITICAL trust)
can_declassify(agent_trust) if {
    agent_trust in ["HIGH", "CRITICAL"]
}

# Declassify data (reduce security level)
declassify(current_level, target_level, agent_trust) := allowed if {
    can_declassify(agent_trust)
    
    # Can only declassify to lower or equal security level
    current_val := security_level_value(current_level)
    target_val := security_level_value(target_level)
    
    allowed := target_val <= current_val
}

# ============================================================================
# ENDORSEMENT RULES
# ============================================================================

# Check if agent can endorse (upgrade trust of) data
can_endorse(agent_trust) if {
    agent_trust == "CRITICAL"  # Only CRITICAL agents can endorse
}

# Endorse data (increase trust level)
endorse(data_trust, target_trust, agent_trust) := allowed if {
    can_endorse(agent_trust)
    
    # Can endorse up to agent's own trust level
    agent_val := trust_level_value(agent_trust)
    target_val := trust_level_value(target_trust)
    
    allowed := target_val <= agent_val
}

# ============================================================================
# CONTEXT-BASED LABELS
# ============================================================================

# Infer security label from context
infer_label_from_context(context) := context.classification if {
    # Check for explicit classification in context
    context.classification
}

infer_label_from_context(context) := "CONFIDENTIAL" if {
    # No explicit classification, check for sensitive data
    not context.classification
    contains_sensitive_data(context)
}

infer_label_from_context(context) := "PUBLIC" if {
    # No explicit classification, no sensitive data
    not context.classification
    not contains_sensitive_data(context)
}

# Detect sensitive data patterns
contains_sensitive_data(context) if {
    # Check for PII patterns
    regex.match(`\b[A-Z0-9._%+-]+@[A-Z0-9.-]+\.[A-Z]{2,}\b`, context.data)
}

contains_sensitive_data(context) if {
    # Check for credit card patterns
    regex.match(`\b\d{4}[-\s]?\d{4}[-\s]?\d{4}[-\s]?\d{4}\b`, context.data)
}

contains_sensitive_data(context) if {
    # Check for SSN patterns
    regex.match(`\b\d{3}-\d{2}-\d{4}\b`, context.data)
}

contains_sensitive_data(context) if {
    # Check for sensitive keywords
    sensitive_keywords := ["password", "secret", "token", "key", "credential"]
    keyword := sensitive_keywords[_]
    contains(lower(context.data), keyword)
}
