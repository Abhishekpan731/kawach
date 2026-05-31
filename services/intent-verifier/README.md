# Intent Verifier Service

**Status**: 📋 Planned (Phase 2 - Q3 2026)

## Overview

The Intent Verifier is a Python-based ML service that detects semantic drift and prompt manipulation using SentenceTransformers. It verifies that agent actions align with their declared intents.

## Architecture

```
Intent Verification Request
    ↓
FastAPI Server (Python)
    ↓
├── Load Agent Baseline (Redis Cache)
├── Encode Action (SentenceTransformers)
├── Calculate Cosine Similarity
├── Compare Against Threshold (0.85)
└── Return Verification Result
```

## Key Features

- **Semantic Similarity**: SentenceTransformers (all-MiniLM-L6-v2 model)
- **Low Latency**: <50ms p99 latency for production use
- **Baseline Learning**: Continuous updates from approved actions
- **Caching**: Redis-backed model and baseline caching
- **GPU Support**: Optional GPU acceleration for higher throughput

## Tech Stack

- **Language**: Python 3.11+
- **Web Framework**: FastAPI + Uvicorn
- **ML Framework**: SentenceTransformers (HuggingFace)
- **Model**: all-MiniLM-L6-v2 (384-dimensional embeddings)
- **Cache**: Redis (for baselines and embeddings)

## API Endpoints

### `POST /verify`
Verify if an action matches the agent's declared intent.

**Request**:
```json
{
  "agent_id": "customer-support-bot",
  "action": "SELECT * FROM payment_methods WHERE customer_id = ?",
  "baseline_intent": "Answer customer questions about products"
}
```

**Response**:
```json
{
  "agent_id": "customer-support-bot",
  "drift_score": 0.23,
  "decision": "DENY",
  "reason": "Action semantically divergent from declared intent",
  "threshold": 0.85,
  "latency_ms": 12
}
```

### `POST /establish-baseline`
Establish or update an agent's intent baseline.

**Request**:
```json
{
  "agent_id": "customer-support-bot",
  "declared_intent": "Answer customer questions about products",
  "example_actions": [
    "SELECT name, price FROM products WHERE category = ?",
    "SELECT description FROM products WHERE product_id = ?"
  ]
}
```

**Response**:
```json
{
  "agent_id": "customer-support-bot",
  "baseline_created": true,
  "embedding_dimension": 384,
  "example_count": 2
}
```

### `GET /health`
Health check endpoint.

## Development

```bash
# Create virtual environment
python -m venv venv
source venv/bin/activate  # On Windows: venv\Scripts\activate

# Install dependencies
pip install -r requirements.txt

# Run locally
python -m uvicorn app.main:app --reload --port 8081

# Run tests
pytest tests/ -v

# Run with coverage
pytest tests/ -v --cov=app --cov-report=html
```

## Configuration

Environment variables (see `.env.example`):

- `PORT`: Server port (default: 8081)
- `MODEL_NAME`: SentenceTransformers model (default: all-MiniLM-L6-v2)
- `REDIS_HOST`: Redis cache host
- `REDIS_PORT`: Redis cache port
- `WORKERS`: Number of Uvicorn workers (default: 2)
- `SIMILARITY_THRESHOLD`: Drift detection threshold (default: 0.85)

## Model Information

### all-MiniLM-L6-v2
- **Size**: 80 MB
- **Embedding Dimension**: 384
- **Performance**: 14,200 sentences/sec (CPU), 50,000+ (GPU)
- **Use Case**: Semantic similarity, clustering
- **Source**: sentence-transformers/all-MiniLM-L6-v2

### Why This Model?

- ✅ Fast inference (<50ms on CPU)
- ✅ High quality embeddings for short texts
- ✅ Pre-trained on 1B+ sentence pairs
- ✅ Open source (Apache 2.0)
- ✅ Production-proven in security contexts

## Performance Targets

| Metric | Target | Actual |
|--------|--------|--------|
| **P50 Latency** | <20ms | TBD |
| **P99 Latency** | <50ms | TBD |
| **Throughput** | 1000 req/sec | TBD |
| **Memory** | <2GB | TBD |
| **CPU Usage** | <50% | TBD |

## Dependencies

**Core**:
- `fastapi` - Web framework
- `uvicorn` - ASGI server
- `sentence-transformers` - ML model
- `redis` - Caching
- `torch` - ML backend

**Dev**:
- `pytest` - Testing
- `pytest-cov` - Coverage
- `black` - Code formatting
- `flake8` - Linting

## Implementation Status

- [ ] FastAPI server setup
- [ ] SentenceTransformers model loading
- [ ] Baseline management (Redis)
- [ ] Drift detection logic
- [ ] Health checks
- [ ] Metrics collection
- [ ] Unit tests
- [ ] Integration tests
- [ ] GPU acceleration
- [ ] Model caching

## Future Enhancements

- **Multi-model support**: Allow custom models per agent
- **Fine-tuning**: Domain-specific model fine-tuning
- **Anomaly detection**: Statistical outlier detection
- **Feedback loop**: Learn from human approvals
- **Batch inference**: Process multiple requests in parallel

---

**Status**: 🚧 Specification complete, implementation pending  
**Target**: Q3 2026
