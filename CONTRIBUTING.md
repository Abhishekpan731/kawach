# Contributing to Kawach

Thank you for your interest in contributing to Kawach! This document provides guidelines for contributing to the project.

## 📋 Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Workflow](#development-workflow)
- [Coding Standards](#coding-standards)
- [Pull Request Process](#pull-request-process)
- [Testing Requirements](#testing-requirements)

## 🤝 Code of Conduct

By participating in this project, you agree to abide by our Code of Conduct:

- Be respectful and inclusive
- Welcome newcomers and help them get started
- Focus on constructive feedback
- Respect different viewpoints and experiences

## 🚀 Getting Started

### Prerequisites

- Go 1.22+ (for MCP Gateway)
- Python 3.11+ (for Intent Verifier)
- Docker & Docker Compose
- Git

### Setup Development Environment

```bash
# 1. Fork the repository
# 2. Clone your fork
git clone https://github.com/YOUR_USERNAME/kawach.git
cd kawach

# 3. Add upstream remote
git remote add upstream https://github.com/original/kawach.git

# 4. Install dependencies
make setup

# 5. Start development services
docker-compose up -d

# 6. Run tests to verify setup
make test
```

## 💻 Development Workflow

### Branch Naming Convention

- `feature/` - New features (e.g., `feature/fides-policy-engine`)
- `bugfix/` - Bug fixes (e.g., `bugfix/intent-verifier-timeout`)
- `docs/` - Documentation updates (e.g., `docs/update-readme`)
- `refactor/` - Code refactoring (e.g., `refactor/gateway-middleware`)

### Commit Message Format

Follow conventional commits:

```
<type>(<scope>): <subject>

<body>

<footer>
```

**Types**: `feat`, `fix`, `docs`, `style`, `refactor`, `test`, `chore`

**Examples**:
```
feat(fides): add taint tracking for customer data
fix(gateway): resolve race condition in auth middleware
docs(readme): update quick start instructions
```

## 📝 Coding Standards

### Go (MCP Gateway)

- Follow standard Go conventions (`gofmt`, `golint`)
- Use meaningful variable and function names
- Add comments for exported functions
- Keep functions small and focused
- Error handling must be explicit (no ignored errors)

```go
// Good
func (s *Server) HandleRequest(ctx context.Context, req *Request) (*Response, error) {
    if req == nil {
        return nil, errors.New("request cannot be nil")
    }
    // Implementation
}

// Bad
func handleReq(r *Request) *Response {
    // Missing error handling, unclear naming
}
```

### Python (Intent Verifier)

- Follow PEP 8
- Use type hints for all functions
- Maximum line length: 88 characters (Black formatter)
- Add docstrings for all public functions/classes

```python
# Good
def verify_intent(agent_id: str, action: str) -> IntentVerificationResult:
    """
    Verify if an agent action matches its declared intent.
    
    Args:
        agent_id: Unique identifier for the agent
        action: The action to verify
        
    Returns:
        IntentVerificationResult with drift score and decision
    """
    pass

# Bad
def verify(a, b):
    pass  # No type hints, no docstring
```

### OPA Policies (Rego)

- Use descriptive rule names
- Add comments explaining policy logic
- Test all policies with unit tests

## 🔄 Pull Request Process

1. **Create a feature branch** from `main`
2. **Make your changes** following coding standards
3. **Write/update tests** for your changes
4. **Run the full test suite** (`make test`)
5. **Run linters** (`make lint`)
6. **Update documentation** if needed
7. **Commit your changes** with conventional commit messages
8. **Push to your fork**
9. **Open a Pull Request** with:
   - Clear title describing the change
   - Description of what changed and why
   - Link to related issues
   - Screenshots (if UI changes)

### PR Checklist

- [ ] Code follows project coding standards
- [ ] All tests pass (`make test`)
- [ ] New tests added for new functionality
- [ ] Documentation updated (if needed)
- [ ] Commit messages follow conventional format
- [ ] No merge conflicts with `main`
- [ ] PR description is clear and complete

## 🧪 Testing Requirements

### Minimum Coverage

- **Unit Tests**: 80% coverage required
- **Integration Tests**: Critical paths must be tested
- **E2E Tests**: Happy path and major error cases

### Running Tests

```bash
# All tests
make test

# Unit tests only
make test-unit

# Integration tests
make test-integration

# Coverage report
make coverage
```

### Writing Tests

```go
// Go - Table-driven tests
func TestFIDESPolicy(t *testing.T) {
    tests := []struct {
        name    string
        input   PolicyRequest
        want    PolicyDecision
        wantErr bool
    }{
        {
            name: "allow public data access",
            input: PolicyRequest{/* ... */},
            want: PolicyDecision{Allow: true},
            wantErr: false,
        },
        // More test cases...
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := EvaluatePolicy(tt.input)
            if (err != nil) != tt.wantErr {
                t.Errorf("unexpected error: %v", err)
            }
            if got != tt.want {
                t.Errorf("got %v, want %v", got, tt.want)
            }
        })
    }
}
```

## 🐛 Reporting Bugs

Use GitHub Issues with the bug template:

- Clear description of the issue
- Steps to reproduce
- Expected vs actual behavior
- Environment details (OS, Go/Python version)
- Logs/screenshots if applicable

## 💡 Requesting Features

Use GitHub Issues with the feature request template:

- Clear description of the feature
- Use case and motivation
- Proposed implementation (if any)
- Alternatives considered

## 📞 Getting Help

- **GitHub Discussions**: Ask questions and discuss ideas
- **Discord**: Join our community server
- **Email**: dev@kawach.io

---

Thank you for contributing to Kawach! 🛡️
