#!/usr/bin/env python3
"""
FastAPI Server Setup Verification Script.

Verifies that the FastAPI server skeleton is correctly configured and can start.
Tests all endpoints with dummy data.
"""

import asyncio
import sys
from pathlib import Path

# Add app directory to path
sys.path.insert(0, str(Path(__file__).parent))

try:
    from app.api.main import app
    from app.api.config import settings
    from app.api.models import (
        VerifyRequest,
        BaselineRequest,
        HealthResponse,
        VerifyResponse,
        BaselineResponse,
    )
    print("✓ All imports successful")
except ImportError as e:
    print(f"✗ Import failed: {e}")
    sys.exit(1)


def test_configuration():
    """Test configuration loading."""
    print("\n--- Testing Configuration ---")
    
    print(f"Port: {settings.port}")
    print(f"Host: {settings.host}")
    print(f"Model Name: {settings.model_name}")
    print(f"Similarity Threshold: {settings.similarity_threshold}")
    print(f"Redis Host: {settings.redis_host}")
    print(f"Redis Port: {settings.redis_port}")
    print(f"Log Level: {settings.log_level}")
    print(f"Prometheus Enabled: {settings.prometheus_enabled}")
    
    assert settings.port == 8081, "Port should be 8081"
    assert 0.0 <= settings.similarity_threshold <= 1.0, "Threshold must be in [0, 1]"
    
    print("✓ Configuration valid")


def test_pydantic_models():
    """Test Pydantic model validation."""
    print("\n--- Testing Pydantic Models ---")
    
    # Test VerifyRequest
    verify_req = VerifyRequest(
        agent_id="test-agent-001",
        current_intent="Read user profile data",
        context="User requested profile information",
        metadata={"source": "test"}
    )
    print(f"✓ VerifyRequest validated: {verify_req.agent_id}")
    
    # Test BaselineRequest
    baseline_req = BaselineRequest(
        agent_id="test-agent-001",
        baseline_intent="Read user profile data for display purposes",
        description="Customer support agent"
    )
    print(f"✓ BaselineRequest validated: {baseline_req.agent_id}")
    
    # Test validation error
    try:
        VerifyRequest(agent_id="", current_intent="test")
        print("✗ Should have raised validation error for empty agent_id")
    except ValueError:
        print("✓ Validation correctly rejects empty agent_id")
    
    print("✓ All Pydantic models validated")


def test_app_structure():
    """Test FastAPI app structure."""
    print("\n--- Testing FastAPI App Structure ---")
    
    # Check app attributes
    assert app.title == "Kawach Intent Verifier", "App title mismatch"
    assert app.version == "0.1.0", "App version mismatch"
    
    # Check routes
    routes = [route.path for route in app.routes]
    print(f"Available routes: {routes}")
    
    required_routes = ["/health", "/metrics", "/verify", "/establish-baseline", "/"]
    for route in required_routes:
        assert route in routes, f"Missing route: {route}"
        print(f"✓ Route exists: {route}")
    
    print("✓ FastAPI app structure valid")


async def test_endpoints():
    """Test endpoint responses (without server running)."""
    print("\n--- Testing Endpoint Logic ---")
    
    from fastapi.testclient import TestClient
    
    client = TestClient(app)
    
    # Test health endpoint
    response = client.get("/health")
    assert response.status_code == 200, f"Health check failed: {response.status_code}"
    health_data = response.json()
    assert health_data["status"] == "ok"
    print(f"✓ Health endpoint: {health_data}")
    
    # Test root endpoint
    response = client.get("/")
    assert response.status_code == 200
    root_data = response.json()
    assert root_data["service"] == "Kawach Intent Verifier"
    print(f"✓ Root endpoint: {root_data}")
    
    # Test verify endpoint (dummy response)
    verify_payload = {
        "agent_id": "test-agent-001",
        "current_intent": "Read user financial data",
        "context": "User requested transaction history"
    }
    response = client.post("/verify", json=verify_payload)
    assert response.status_code == 200
    verify_data = response.json()
    assert "verified" in verify_data
    assert "similarity_score" in verify_data
    print(f"✓ Verify endpoint: verified={verify_data['verified']}, "
          f"score={verify_data['similarity_score']}")
    
    # Test baseline endpoint (dummy response)
    baseline_payload = {
        "agent_id": "test-agent-001",
        "baseline_intent": "Read user data for support purposes"
    }
    response = client.post("/establish-baseline", json=baseline_payload)
    assert response.status_code == 200
    baseline_data = response.json()
    assert baseline_data["success"] is True
    print(f"✓ Baseline endpoint: {baseline_data['message']}")
    
    # Test metrics endpoint
    response = client.get("/metrics")
    assert response.status_code == 200
    assert "intent_verifier" in response.text
    print("✓ Metrics endpoint working")
    
    print("✓ All endpoints working correctly")


def main():
    """Run all verification tests."""
    print("=" * 60)
    print("FastAPI Server Setup Verification")
    print("=" * 60)
    
    try:
        test_configuration()
        test_pydantic_models()
        test_app_structure()
        asyncio.run(test_endpoints())
        
        print("\n" + "=" * 60)
        print("✓ ALL TESTS PASSED")
        print("=" * 60)
        print(f"\nServer ready to start on {settings.host}:{settings.port}")
        print(f"Start command: uvicorn app.main:app --host {settings.host} --port {settings.port}")
        
        return 0
        
    except AssertionError as e:
        print(f"\n✗ Test failed: {e}")
        return 1
    except Exception as e:
        print(f"\n✗ Unexpected error: {e}")
        import traceback
        traceback.print_exc()
        return 1


if __name__ == "__main__":
    sys.exit(main())
