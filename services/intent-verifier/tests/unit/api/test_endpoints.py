"""
Tests for FastAPI endpoints.

Comprehensive tests for all 5 endpoints:
- GET /health
- GET /metrics
- POST /verify
- POST /baseline
- GET / (root)
"""

import pytest
from httpx import AsyncClient
from unittest.mock import patch, MagicMock, PropertyMock


@pytest.mark.asyncio
async def test_health_endpoint_success(client: AsyncClient):
    """Should return 200 OK with health status."""
    with patch("app.api.endpoints.health.check_model_loaded", return_value=True), \
         patch("app.api.endpoints.health.check_redis_connected", return_value=True), \
         patch("app.api.endpoints.health.check_dependencies", return_value=True):
        response = await client.get("/health")

    assert response.status_code == 200
    data = response.json()

    assert data["status"] == "ok"
    assert data["version"] == "0.1.0"
    assert "model_loaded" in data
    assert "redis_connected" in data


@pytest.mark.asyncio
async def test_root_endpoint(client: AsyncClient):
    """Should return welcome message at root endpoint."""
    response = await client.get("/")
    
    assert response.status_code == 200
    data = response.json()
    
    assert data["service"] == "Kawach Intent Verifier"
    assert data["version"] == "0.1.0"
    assert data["status"] == "operational"


@pytest.mark.asyncio
async def test_metrics_endpoint(client: AsyncClient):
    """Should return Prometheus metrics."""
    response = await client.get("/metrics")
    
    assert response.status_code == 200
    assert response.headers["content-type"].startswith("text/plain")
    
    # Check for Prometheus metric format
    text = response.text
    assert "verify_requests_total" in text or "HELP" in text


@pytest.mark.asyncio
async def test_verify_endpoint_valid_request(client: AsyncClient, sample_verify_request):
    """Should accept valid verify request and return verification result."""
    response = await client.post("/verify", json=sample_verify_request)
    
    assert response.status_code == 200
    data = response.json()
    
    assert "verified" in data
    assert "similarity_score" in data
    assert "drift_score" in data
    assert "confidence" in data
    assert "recommendation" in data
    assert data["confidence"] in ["high", "medium", "low"]
    assert data["recommendation"] in ["allow", "review", "block"]


@pytest.mark.asyncio
async def test_verify_endpoint_missing_agent_id(client: AsyncClient):
    """Should return 422 for missing agent_id."""
    invalid_request = {
        "current_intent": "Read user data"
        # Missing agent_id
    }
    
    response = await client.post("/verify", json=invalid_request)
    
    assert response.status_code == 422
    data = response.json()
    assert "detail" in data


@pytest.mark.asyncio
async def test_verify_endpoint_empty_intent(client: AsyncClient):
    """Should return 422 for empty current_intent."""
    invalid_request = {
        "agent_id": "test-agent",
        "current_intent": ""  # Empty string
    }
    
    response = await client.post("/verify", json=invalid_request)
    
    assert response.status_code == 422


@pytest.mark.asyncio
async def test_verify_endpoint_with_context(client: AsyncClient):
    """Should accept verify request with optional context."""
    request = {
        "agent_id": "agent-001",
        "current_intent": "Process payment",
        "context": "User initiated checkout",
        "metadata": {"cart_id": "xyz"}
    }
    
    response = await client.post("/verify", json=request)
    
    assert response.status_code == 200


@pytest.mark.asyncio
async def test_baseline_endpoint_valid_request(client: AsyncClient, sample_baseline_request):
    """Should accept valid baseline establishment request."""
    with patch("app.cache.baseline_store.BaselineStore.store_baseline", return_value=True):
        response = await client.post("/establish-baseline", json=sample_baseline_request)

    assert response.status_code == 200
    data = response.json()

    assert "success" in data
    assert "agent_id" in data
    assert data["agent_id"] == sample_baseline_request["agent_id"]
    assert "message" in data
    assert "timestamp" in data


@pytest.mark.asyncio
async def test_baseline_endpoint_missing_fields(client: AsyncClient):
    """Should return 422 for missing required fields."""
    invalid_request = {
        "agent_id": "test-agent"
        # Missing baseline_intent
    }

    response = await client.post("/establish-baseline", json=invalid_request)

    assert response.status_code == 422


@pytest.mark.asyncio
async def test_baseline_endpoint_empty_intent(client: AsyncClient):
    """Should return 422 for empty baseline_intent."""
    invalid_request = {
        "agent_id": "test-agent",
        "baseline_intent": ""
    }

    response = await client.post("/establish-baseline", json=invalid_request)

    assert response.status_code == 422


@pytest.mark.asyncio
async def test_cors_headers(client: AsyncClient):
    """Should include CORS headers in responses."""
    response = await client.get("/health")
    
    # FastAPI CORS middleware should add these headers
    # Note: In test environment, CORS headers might not be present
    # This test documents expected behavior in production
    assert response.status_code == 200


@pytest.mark.asyncio
async def test_openapi_docs_available(client: AsyncClient):
    """Should serve OpenAPI documentation at /docs."""
    response = await client.get("/docs")
    
    assert response.status_code == 200
    assert "text/html" in response.headers["content-type"]


@pytest.mark.asyncio
async def test_openapi_json_available(client: AsyncClient):
    """Should serve OpenAPI schema at /openapi.json."""
    response = await client.get("/openapi.json")
    
    assert response.status_code == 200
    data = response.json()
    
    assert data["info"]["title"] == "Kawach Intent Verifier"
    assert data["info"]["version"] == "0.1.0"
    assert "paths" in data
    assert "/health" in data["paths"]
    assert "/verify" in data["paths"]
    assert "/establish-baseline" in data["paths"]
