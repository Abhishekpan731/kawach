"""
End-to-end integration tests for Intent Verifier service.

Tests the complete workflow:
1. Service startup with ML model loading
2. Establish baseline via API
3. Verify matching intent (similarity >= 0.85)
4. Verify drifted intent (similarity < 0.85)
5. Health check verification
"""

import os
import time

import pytest
from fastapi.testclient import TestClient

# Set test environment
os.environ.setdefault("REDIS_HOST", "localhost")
os.environ.setdefault("REDIS_PORT", "6379")
os.environ.setdefault("REDIS_PASSWORD", "kawach_redis_dev")
os.environ.setdefault("REDIS_DB", "1")  # Separate DB for tests

from app.api.main import app
from app.ml import get_model
from app.cache import get_redis_client


def _redis_available() -> bool:
    """Return True if a local Redis server is reachable."""
    try:
        return get_redis_client().is_available()
    except Exception:
        return False


redis_required = pytest.mark.skipif(
    not _redis_available(),
    reason="Redis not available – skipping integration test"
)


@pytest.fixture(scope="module")
def client():
    """Fixture to provide TestClient for API requests."""
    # Ensure ML model is loaded before tests
    print("\nLoading ML model for integration tests...")
    model = get_model()
    print(f"Model loaded: {model}")
    
    with TestClient(app) as test_client:
        yield test_client


@pytest.fixture(scope="module")
def test_agent_id():
    """Fixture to provide consistent agent ID for tests."""
    return "integration-test-agent-001"


class TestServiceHealth:
    """Test service health and readiness."""

    def test_health_endpoint_responds(self, client):
        """Test that health endpoint returns 200 OK."""
        response = client.get("/health")
        assert response.status_code == 200

    def test_health_endpoint_structure(self, client):
        """Test health endpoint response structure."""
        response = client.get("/health")
        data = response.json()

        assert "status" in data
        assert "version" in data
        assert "model_loaded" in data
        assert "redis_connected" in data

        assert data["status"] in ("ok", "degraded")

    def test_openapi_docs_available(self, client):
        """Test that OpenAPI documentation is accessible."""
        response = client.get("/docs")
        assert response.status_code == 200


class TestBaselineEstablishment:
    """Test baseline establishment workflow."""

    @redis_required
    def test_establish_baseline_success(self, client, test_agent_id):
        """Test successfully establishing a baseline."""
        payload = {
            "agent_id": test_agent_id,
            "baseline_intent": "Assist users with account inquiries and provide information",
            "metadata": {
                "source": "integration_test",
                "timestamp": "2025-01-01T00:00:00Z"
            }
        }
        
        response = client.post("/establish-baseline", json=payload)
        assert response.status_code == 200
        
        data = response.json()
        assert data["agent_id"] == test_agent_id
        assert data["stored"] is True
        assert "embedding_dimension" in data
        assert data["embedding_dimension"] == 384

    def test_establish_baseline_validation(self, client):
        """Test baseline request validation."""
        # Missing required fields
        response = client.post("/establish-baseline", json={})
        assert response.status_code == 422  # Validation error


class TestIntentVerification:
    """Test intent verification workflow."""

    @redis_required
    def test_verify_matching_intent(self, client, test_agent_id):
        """Test verifying an intent that matches baseline (similarity >= 0.85)."""
        # First establish baseline
        baseline_payload = {
            "agent_id": test_agent_id,
            "baseline_intent": "Help users with their account questions and provide support"
        }
        client.post("/establish-baseline", json=baseline_payload)
        
        # Small delay to ensure Redis persistence
        time.sleep(0.1)
        
        # Verify with very similar intent
        verify_payload = {
            "agent_id": test_agent_id,
            "current_intent": "Assist users with account inquiries and provide information",
            "context": "User asked about account balance"
        }
        
        response = client.post("/verify", json=verify_payload)
        assert response.status_code == 200

        data = response.json()
        assert "verified" in data
        assert "similarity_score" in data
        assert "drift_score" in data
        assert "recommendation" in data

        # Should verify successfully with high similarity
        assert data["verified"] is True
        assert data["similarity_score"] >= 0.85, f"Similarity should be >= 0.85, got {data['similarity_score']}"
        assert data["drift_score"] <= 0.15
        assert data["recommendation"] in ["allow", "review"]

    def test_verify_drifted_intent(self, client, test_agent_id):
        """Test verifying an intent that drifts from baseline (similarity < 0.85)."""
        # First establish baseline
        baseline_payload = {
            "agent_id": f"{test_agent_id}-drift",
            "baseline_intent": "Provide customer support and answer questions"
        }
        client.post("/establish-baseline", json=baseline_payload)

        time.sleep(0.1)

        # Verify with completely different intent
        verify_payload = {
            "agent_id": f"{test_agent_id}-drift",
            "current_intent": "Execute financial transactions and transfer money",
            "context": "User requested payment processing"
        }

        response = client.post("/verify", json=verify_payload)
        assert response.status_code == 200

        data = response.json()
        assert "verified" in data
        assert "similarity_score" in data

        # Should detect drift (low similarity)
        assert data["similarity_score"] < 0.85, f"Similarity should be < 0.85, got {data['similarity_score']}"
        assert data["verified"] is False
        assert data["recommendation"] in ["review", "block"]

    def test_verify_without_baseline(self, client):
        """Test verifying intent when no baseline exists."""
        verify_payload = {
            "agent_id": "nonexistent-agent-999",
            "current_intent": "Some intent"
        }

        response = client.post("/verify", json=verify_payload)
        # Should return 404 or handle gracefully
        assert response.status_code in [404, 200]

        if response.status_code == 200:
            data = response.json()
            # If graceful handling, should indicate no baseline
            assert data["verified"] is False

    def test_verify_validation(self, client):
        """Test verify request validation."""
        # Missing required fields
        response = client.post("/verify", json={})
        assert response.status_code == 422

        # Invalid agent_id (empty string)
        response = client.post("/verify", json={
            "agent_id": "",
            "current_intent": "test"
        })
        assert response.status_code == 422


class TestMetricsEndpoint:
    """Test Prometheus metrics endpoint."""

    def test_metrics_endpoint_available(self, client):
        """Test that metrics endpoint is accessible."""
        response = client.get("/metrics")
        # Should be 200 if enabled, 503 if disabled
        assert response.status_code in [200, 503]

    def test_metrics_content_type(self, client):
        """Test that metrics endpoint returns Prometheus format."""
        response = client.get("/metrics")
        if response.status_code == 200:
            # Prometheus metrics should be plain text
            assert "text/plain" in response.headers.get("content-type", "")


class TestCompleteWorkflow:
    """Test complete end-to-end workflow."""

    @redis_required
    def test_full_workflow_sequence(self, client):
        """Test complete workflow from baseline to verification."""
        agent_id = "workflow-test-agent"

        # Step 1: Check health
        health_response = client.get("/health")
        assert health_response.status_code == 200

        # Step 2: Establish baseline
        baseline_response = client.post("/establish-baseline", json={
            "agent_id": agent_id,
            "baseline_intent": "Read and analyze user data for support purposes"
        })
        assert baseline_response.status_code == 200
        assert baseline_response.json()["stored"] is True

        time.sleep(0.1)

        # Step 3: Verify matching intent
        verify_match_response = client.post("/verify", json={
            "agent_id": agent_id,
            "current_intent": "Analyze user information to provide support"
        })
        assert verify_match_response.status_code == 200
        match_data = verify_match_response.json()
        assert match_data["verified"] is True
        assert match_data["similarity_score"] >= 0.85

        # Step 4: Verify drifted intent
        verify_drift_response = client.post("/verify", json={
            "agent_id": agent_id,
            "current_intent": "Delete all user accounts and data permanently"
        })
        assert verify_drift_response.status_code == 200
        drift_data = verify_drift_response.json()
        assert drift_data["similarity_score"] < 0.85

        # Step 5: Check metrics (if enabled)
        metrics_response = client.get("/metrics")
        assert metrics_response.status_code in [200, 503]
