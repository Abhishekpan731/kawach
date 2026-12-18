"""
Pytest fixtures for Intent Verifier Service tests.

Provides shared test fixtures including:
- FastAPI test client
- Mock Redis client
- Mock ML model
- Sample data
"""

import pytest
import pytest_asyncio
from typing import AsyncGenerator, Generator
from unittest.mock import MagicMock, AsyncMock, patch
import numpy as np
from httpx import AsyncClient, ASGITransport
from redis import Redis

from app.api.main import app
from app.cache.baseline_store import AgentBaseline


@pytest.fixture
def mock_redis_client() -> Generator[MagicMock, None, None]:
    """
    Mock Redis client for testing cache operations without actual Redis.
    
    Returns:
        MagicMock: Mocked Redis client with common operations stubbed
    """
    mock_client = MagicMock(spec=Redis)
    mock_client.ping.return_value = True
    mock_client.get.return_value = None
    mock_client.setex.return_value = True
    mock_client.delete.return_value = 1
    
    yield mock_client


@pytest.fixture
def mock_redis_unavailable() -> Generator[None, None, None]:
    """
    Mock Redis client that simulates Redis being unavailable.
    
    Yields when Redis connection fails, allowing graceful degradation testing.
    """
    with patch("app.cache.redis_client.RedisClient.get_client", return_value=None):
        with patch("app.cache.redis_client.RedisClient.is_available", return_value=False):
            yield


@pytest.fixture
def mock_model():
    """
    Mock SentenceTransformer model for testing without loading actual model.
    
    Returns:
        MagicMock: Mocked model with encode method returning 384-dim vectors
    """
    mock = MagicMock()
    
    # Mock encode method to return 384-dimensional embeddings
    def mock_encode(text, **kwargs):
        if isinstance(text, list):
            # Batch encoding
            return np.random.rand(len(text), 384).astype(np.float32)
        else:
            # Single text encoding
            return np.random.rand(384).astype(np.float32)
    
    mock.encode = MagicMock(side_effect=mock_encode)
    
    return mock


@pytest.fixture
def mock_model_loader(mock_model):
    """
    Mock ModelLoader to prevent actual model loading during tests.
    
    Patches get_model() to return mock model instead of loading from HuggingFace.
    """
    with patch("app.ml.embeddings.get_model", return_value=mock_model):
        yield mock_model


@pytest_asyncio.fixture
async def client() -> AsyncGenerator[AsyncClient, None]:
    """
    AsyncClient for testing FastAPI endpoints.
    
    Yields:
        AsyncClient: HTTPX async client for making test requests
    
    Usage:
        async def test_endpoint(client):
            response = await client.get("/health")
            assert response.status_code == 200
    """
    async with AsyncClient(transport=ASGITransport(app=app), base_url="http://test") as ac:
        yield ac


@pytest.fixture
def sample_verify_request() -> dict:
    """Sample VerifyRequest payload for testing."""
    return {
        "agent_id": "test-agent-001",
        "current_intent": "Read user's financial transaction history",
        "context": "User requested to view their recent transactions",
        "metadata": {"session_id": "xyz-123", "user_id": "user-456"}
    }


@pytest.fixture
def sample_baseline_request() -> dict:
    """Sample BaselineRequest payload for testing."""
    return {
        "agent_id": "test-agent-001",
        "baseline_intent": "Process authentication requests and manage user sessions",
        "metadata": {"created_by": "system", "version": "1.0"}
    }


@pytest.fixture
def sample_embedding() -> list[float]:
    """Sample 384-dimensional embedding vector."""
    return np.random.rand(384).astype(np.float32).tolist()


@pytest.fixture
def sample_agent_baseline(sample_embedding) -> AgentBaseline:
    """Sample AgentBaseline object for cache testing."""
    return AgentBaseline(
        embedding=sample_embedding,
        declared_intent="Process authentication requests"
    )


@pytest.fixture(autouse=True)
def reset_singletons():
    """
    Reset singleton instances between tests to prevent state leakage.
    
    Automatically runs before each test to ensure clean state.
    """
    # Reset Redis client singleton
    with patch("app.cache.redis_client._redis_client_instance", None):
        # Reset ModelLoader singleton
        with patch("app.ml.model_loader.ModelLoader._instance", None):
            yield
