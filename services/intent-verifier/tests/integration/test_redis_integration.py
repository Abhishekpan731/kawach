"""
Integration tests for Redis baseline storage.

Tests real Redis operations including:
- Connection status
- Store and retrieve baselines
- TTL verification
- Error handling
"""

import os
import time
from datetime import datetime

import pytest

# Set test Redis configuration before imports
os.environ.setdefault("REDIS_HOST", "localhost")
os.environ.setdefault("REDIS_PORT", "6379")
os.environ.setdefault("REDIS_PASSWORD", "kawach_redis_dev")
os.environ.setdefault("REDIS_DB", "1")  # Use separate DB for tests

from app.cache import AgentBaseline, BaselineStore, get_redis_client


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
def redis_client():
    """Fixture to provide Redis client for tests."""
    client = get_redis_client()
    yield client
    # Cleanup: flush test database after all tests
    if client.is_available():
        client.get_client().flushdb()


@pytest.fixture
def baseline_store():
    """Fixture to provide BaselineStore instance."""
    return BaselineStore(ttl_seconds=60)  # Short TTL for tests


@pytest.fixture
def sample_baseline():
    """Fixture to provide sample baseline data."""
    return AgentBaseline(
        embedding=[0.1] * 384,  # 384-dimensional vector
        declared_intent="Test agent for customer support",
        updated_at=datetime.utcnow().isoformat(),
    )


class TestRedisConnection:
    """Test Redis connection and availability."""

    @redis_required
    def test_redis_connection_available(self, redis_client):
        """Test that Redis connection is available."""
        assert redis_client.is_available(), "Redis should be available for integration tests"

    def test_redis_ping(self, redis_client):
        """Test Redis ping command."""
        if redis_client.is_available():
            client = redis_client.get_client()
            assert client.ping() is True


class TestBaselineStorage:
    """Test baseline storage and retrieval operations."""

    @redis_required
    def test_store_and_retrieve_baseline(self, baseline_store, sample_baseline):
        """Test storing and retrieving a baseline."""
        agent_id = "test-agent-001"

        # Store baseline
        success = baseline_store.store_baseline(agent_id, sample_baseline)
        assert success is True, "Baseline storage should succeed"

        # Retrieve baseline
        retrieved = baseline_store.retrieve_baseline(agent_id)
        assert retrieved is not None, "Baseline should be retrievable"
        assert retrieved.declared_intent == sample_baseline.declared_intent
        assert len(retrieved.embedding) == 384

    def test_retrieve_nonexistent_baseline(self, baseline_store):
        """Test retrieving a baseline that doesn't exist."""
        retrieved = baseline_store.retrieve_baseline("nonexistent-agent")
        assert retrieved is None, "Nonexistent baseline should return None"

    def test_baseline_ttl(self, baseline_store, sample_baseline, redis_client):
        """Test that baseline has correct TTL set."""
        agent_id = "test-agent-ttl"
        baseline_store.store_baseline(agent_id, sample_baseline)

        if redis_client.is_available():
            client = redis_client.get_client()
            key = f"agent:{agent_id}:baseline"
            ttl = client.ttl(key)
            assert 0 < ttl <= 60, f"TTL should be set (got {ttl})"

    @redis_required
    def test_baseline_expiration(self, sample_baseline):
        """Test that baseline expires after TTL."""
        # Use very short TTL for this test
        short_ttl_store = BaselineStore(ttl_seconds=2)
        agent_id = "test-agent-expire"

        # Store baseline
        short_ttl_store.store_baseline(agent_id, sample_baseline)

        # Verify it exists
        retrieved = short_ttl_store.retrieve_baseline(agent_id)
        assert retrieved is not None

        # Wait for expiration
        time.sleep(3)

        # Verify it's gone
        retrieved = short_ttl_store.retrieve_baseline(agent_id)
        assert retrieved is None, "Baseline should expire after TTL"

    @redis_required
    def test_update_existing_baseline(self, baseline_store, sample_baseline):
        """Test updating an existing baseline (overwrites)."""
        agent_id = "test-agent-update"

        # Store initial baseline
        baseline_store.store_baseline(agent_id, sample_baseline)

        # Update with new baseline
        updated_baseline = AgentBaseline(
            embedding=[0.2] * 384,
            declared_intent="Updated intent",
            updated_at=datetime.utcnow().isoformat(),
        )
        baseline_store.store_baseline(agent_id, updated_baseline)

        # Retrieve and verify update
        retrieved = baseline_store.retrieve_baseline(agent_id)
        assert retrieved is not None
        assert retrieved.declared_intent == "Updated intent"
        assert retrieved.embedding[0] == 0.2


class TestRedisErrorHandling:
    """Test error handling when Redis is unavailable."""

    def test_graceful_degradation_when_redis_down(self, sample_baseline):
        """Test that operations fail gracefully when Redis is unavailable."""
        # Use invalid Redis configuration
        os.environ["REDIS_HOST"] = "nonexistent-host"
        os.environ["REDIS_PORT"] = "9999"

        # Create new client with bad config
        from app.cache.redis_client import RedisClient
        bad_client = RedisClient()

        assert bad_client.is_available() is False

        # Create store with bad client
        store = BaselineStore()
        store.redis_client = bad_client

        # Operations should fail gracefully
        success = store.store_baseline("test", sample_baseline)
        assert success is False

        retrieved = store.retrieve_baseline("test")
        assert retrieved is None

        # Restore environment
        os.environ["REDIS_HOST"] = "localhost"
        os.environ["REDIS_PORT"] = "6379"
