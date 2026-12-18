# Test cases for security_labels.rego
package fides.labels_test

import data.fides.labels

# Test trust level values
test_trust_level_values {
    labels.trust_level_value("LOW") == 0
    labels.trust_level_value("MEDIUM") == 1
    labels.trust_level_value("HIGH") == 2
    labels.trust_level_value("CRITICAL") == 3
}

# Test security level values
test_security_level_values {
    labels.security_level_value("PUBLIC") == 0
    labels.security_level_value("INTERNAL") == 1
    labels.security_level_value("CONFIDENTIAL") == 2
}

# Test taint tracking
test_is_tainted {
    labels.is_tainted("LOW")
    labels.is_tainted("MEDIUM")
    not labels.is_tainted("HIGH")
    not labels.is_tainted("CRITICAL")
}

test_is_trusted {
    not labels.is_trusted("LOW")
    not labels.is_trusted("MEDIUM")
    labels.is_trusted("HIGH")
    labels.is_trusted("CRITICAL")
}

# Test sufficient trust
test_sufficient_trust {
    labels.sufficient_trust("LOW", "PUBLIC")
    labels.sufficient_trust("MEDIUM", "INTERNAL")
    labels.sufficient_trust("HIGH", "CONFIDENTIAL")
    not labels.sufficient_trust("LOW", "CONFIDENTIAL")
}

# Test combine_labels
test_combine_labels {
    label1 := {"trust_level": "HIGH", "security_classification": "PUBLIC"}
    label2 := {"trust_level": "LOW", "security_classification": "CONFIDENTIAL"}
    
    result := labels.combine_labels(label1, label2)
    
    # Should take minimum trust (LOW) and maximum security (CONFIDENTIAL)
    result.trust_level == "LOW"
    result.security_classification == "CONFIDENTIAL"
}

# Test declassification
test_can_declassify {
    labels.can_declassify("HIGH")
    labels.can_declassify("CRITICAL")
    not labels.can_declassify("LOW")
    not labels.can_declassify("MEDIUM")
}

# Test endorsement
test_can_endorse {
    labels.can_endorse("CRITICAL")
    not labels.can_endorse("HIGH")
    not labels.can_endorse("MEDIUM")
    not labels.can_endorse("LOW")
}

# Test PII detection
test_contains_sensitive_data {
    # Email detection
    labels.contains_sensitive_data({"data": "contact: user@example.com"})
    
    # Credit card detection
    labels.contains_sensitive_data({"data": "card: 1234-5678-9012-3456"})
    
    # SSN detection
    labels.contains_sensitive_data({"data": "ssn: 123-45-6789"})
    
    # Keyword detection
    labels.contains_sensitive_data({"data": "password: secret123"})
}
