# FIDES Policy Engine

**Status**: 🔨 In Development (Phase 1 MVP)

## Overview

The FIDES Policy Engine is built on Open Policy Agent (OPA) and enforces information flow control policies to prevent prompt injection and data exfiltration attacks.

## Architecture

```
Policy Evaluation Request
    ↓
OPA Server (Rego)
    ↓
├── Load Policy Bundle
├── Evaluate Request Against Policies
├── Check Information Flow Rules
├── Apply Security Labels
└── Return Allow/Deny Decision
```

## Key Concepts

### FIDES (Flow-based Intent-Driven Enforcement System)

**Core Principle**: Control **information flow**, not content detection.

**How It Works**:
1. **Tag Content by Origin**:
   - `TRUSTED` - Internal systems, verified sources
   - `UNTRUSTED` - User inputs, external APIs, emails

2. **Classify Tools by Sensitivity**:
   - `PUBLIC` - Read-only public data
   - `INTERNAL` - Internal data access
   - `CONFIDENTIAL` - Customer PII, financial data
   - `SECRET` - Keys, credentials, admin tools

3. **Enforce Flow Rules**:
   ```
   UNTRUSTED content → CONFIDENTIAL tool = DENY
   UNTRUSTED content → PUBLIC tool = ALLOW
   TRUSTED content → CONFIDENTIAL tool = ALLOW
   ```

## Policy Structure

### Security Labels (Lattice)

```
       SECRET
         ↑
    CONFIDENTIAL
         ↑
      INTERNAL
         ↑
       PUBLIC
```

Information can flow **up** the lattice (to higher security levels) but **not down** without explicit policy.

### Example Policy (Rego)

```rego
package kawach.fides

# Default deny
default allow = false

# Allow if content is trusted OR tool is public
allow {
    input.content_label == "TRUSTED"
}

allow {
    input.tool_label == "PUBLIC"
}

# Deny if untrusted content tries to access confidential tools
deny {
    input.content_label == "UNTRUSTED"
    input.tool_label == "CONFIDENTIAL"
}

deny {
    input.content_label == "UNTRUSTED"
    input.tool_label == "SECRET"
}
```

## Policy Files

```
policies/
├── fides/
│   ├── base.rego              # Core FIDES rules
│   ├── security_labels.rego   # Label definitions
│   └── flow_control.rego      # Information flow rules
├── intent/
│   └── verification.rego      # Intent verification policies
├── auth/
│   └── rbac.rego             # Role-based access control
└── audit/
    └── logging.rego           # Audit log policies
```

## API Usage

### Policy Evaluation Endpoint

**Request**:
```bash
curl -X POST http://localhost:8181/v1/data/kawach/fides/allow \
  -H "Content-Type: application/json" \
  -d '{
    "input": {
      "agent_id": "customer-support-bot",
      "content_label": "UNTRUSTED",
      "tool_name": "export_customer_data",
      "tool_label": "CONFIDENTIAL",
      "action": "export_to_csv"
    }
  }'
```

**Response**:
```json
{
  "result": false
}
```

### Policy Decision with Reason

**Request**:
```bash
curl -X POST http://localhost:8181/v1/data/kawach/fides/decision \
  -H "Content-Type: application/json" \
  -d '{
    "input": {
      "content_label": "UNTRUSTED",
      "tool_label": "CONFIDENTIAL"
    }
  }'
```

**Response**:
```json
{
  "result": {
    "allow": false,
    "reason": "UNTRUSTED content cannot access CONFIDENTIAL tools",
    "policy": "fides.flow_control",
    "violated_rule": "untrusted_to_confidential"
  }
}
```

## Testing Policies

```bash
# Run policy tests
opa test policies/ -v

# Test specific policy file
opa test policies/fides/base.rego -v

# Run with coverage
opa test policies/ -v --coverage
```

### Example Test (Rego)

```rego
package kawach.fides

test_allow_trusted_to_confidential {
    allow with input as {
        "content_label": "TRUSTED",
        "tool_label": "CONFIDENTIAL"
    }
}

test_deny_untrusted_to_confidential {
    not allow with input as {
        "content_label": "UNTRUSTED",
        "tool_label": "CONFIDENTIAL"
    }
}
```

## Development

```bash
# Install OPA
brew install opa  # macOS
# Or download from https://www.openpolicyagent.org/

# Run OPA server
opa run --server --addr :8181 policies/

# Watch for policy changes
opa run --server --watch policies/

# Validate policy syntax
opa check policies/
```

## Performance

| Metric | Target | OPA Capability |
|--------|--------|----------------|
| **Evaluations/sec** | 100K+ | 1M+ |
| **Latency (p50)** | <1ms | <0.5ms |
| **Latency (p99)** | <5ms | <2ms |
| **Memory** | <100MB | <50MB |

## Implementation Status

- [ ] Base FIDES policies (flow control)
- [ ] Security label definitions
- [ ] Content tagging logic
- [ ] Tool classification
- [ ] Audit log integration
- [ ] Policy bundle management
- [ ] OPA integration tests
- [ ] Performance benchmarks

## Policy Management

### Loading Policies

**Bundle Approach** (Recommended):
```bash
opa run --server --bundle policies/
```

**API Upload**:
```bash
curl -X PUT http://localhost:8181/v1/policies/fides \
  --data-binary @policies/fides/base.rego
```

### Policy Versioning

- Use Git for version control
- Tag releases: `v1.0.0-fides-policy`
- Test before deployment

---

**Status**: 🚧 Core policies defined, implementation in progress  
**Target**: Phase 1 MVP (Q2 2026)
