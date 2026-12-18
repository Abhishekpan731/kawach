"""
Tests for Redis baseline cache operations.

Tests BaselineStore CRUD operations with mocked Redis client
to verify caching logic without requiring actual Redis connection.
"""

import pytest
import json
import numpy as np
from unittest.mock import patch, MagicMock, AsyncMock
from datetime import datetime

from app.cache import BaselineStore, AgentBaseline
from app.cache.redis_client import RedisClient, get_redis_client


class TestAgentBaseline:
    """Test suite for AgentBaseline Pydantic model."""
    
    def test_valid_agent_baseline(self, sample_embedding):
        """Should create valid AgentBaseline with required fields."""
        baseline = AgentBaseline(
            embedding=sample_embedding,
            declared_intent="Process authentication requests"
        )
        
        assert len(baseline.embedding) == 384
        assert baseline.declared_intent == "Process authentication requests"
        assert isinstance(baseline.updated_at, str)
    
    def test_baseline_embedding_validation_wrong_size(self):
        """Should reject embedding with wrong dimensions."""
        from pydantic import ValidationError
        
        with pytest.raises(ValidationError) as exc_info:
            AgentBaseline(
                embedding=[0.1] * 100,  # Wrong size
                declared_intent="Test"
            )
        
        assert "384" in str(exc_info.value)
    
    def test_baseline_serialization(self, sample_agent_baseline):
        """Should serialize to JSON correctly."""
        json_str = sample_agent_baseline.model_dump_json()
        
        assert isinstance(json_str, str)
        data = json.loads(json_str)
        assert "embedding" in data
        assert "declared_intent" in data
        assert "updated_at" in data
        assert len(data["embedding"]) == 384
    
    def test_baseline_deserialization(self, sample_embedding):
        """Should deserialize from JSON correctly."""
        json_data = {
            "embedding": sample_embedding,
            "declared_intent": "Test intent",
            "updated_at": datetime.utcnow().isoformat()
        }
        
        baseline = AgentBaseline(**json_data)
        
        assert len(baseline.embedding) == 384
        assert baseline.declared_intent == "Test intent"


class TestRedisClient:
    """Test suite for RedisClient singleton."""
    
    def test_redis_client_singleton(self):
        """Should return same instance on multiple calls."""
        with patch("app.cache.redis_client.ConnectionPool"):
            with patch("app.cache.redis_client.Redis") as mock_redis:
                mock_instance = MagicMock()
                mock_instance.ping.return_value = True
                mock_redis.return_value = mock_instance
                
                # Reset singleton
                RedisClient._instance = None
                
                client1 = RedisClient()
                client2 = RedisClient()
                
                assert client1 is client2
    
    def test_redis_client_initialization(self):
        """Should initialize with environment configuration."""
        with patch("app.cache.redis_client.ConnectionPool") as mock_pool:
            with patch("app.cache.redis_client.Redis") as mock_redis:
                mock_instance = MagicMock()
                mock_instance.ping.return_value = True
                mock_redis.return_value = mock_instance
                
                # Reset singleton
                RedisClient._instance = None
                
                client = RedisClient()
                
                assert mock_pool.called
                assert mock_redis.called
    
    def test_redis_client_graceful_fallback(self):
        """Should handle connection failures gracefully."""
        with patch("app.cache.redis_client.ConnectionPool"):
            with patch("app.cache.redis_client.Redis") as mock_redis:
                mock_instance = MagicMock()
                mock_instance.ping.side_effect = Exception("Connection failed")
                mock_redis.return_value = mock_instance
                
                # Reset singleton
                RedisClient._instance = None
                
                client = RedisClient()
                
                # Should not raise, returns None client
                assert client.get_client() is None
                assert client.is_available() is False


class TestBaselineStore:
    """Test suite for BaselineStore operations."""
    
    def test_store_baseline_success(self, mock_redis_client, sample_agent_baseline):
        """Should store baseline in Redis with TTL."""
        with patch("app.cache.redis_client.RedisClient.get_client", return_value=mock_redis_client):
            store = BaselineStore()
            
            result = store.store_baseline("agent-001", sample_agent_baseline)
            
            assert result is True
            mock_redis_client.setex.assert_called_once()
            
            # Verify key format
            call_args = mock_redis_client.setex.call_args
            key = call_args[0][0]
            assert key == "baseline:agent-001"
    
    def test_store_baseline_ttl_default(self, mock_redis_client, sample_agent_baseline):
        """Should use 7-day default TTL."""
        with patch("app.cache.redis_client.RedisClient.get_client", return_value=mock_redis_client):
            store = BaselineStore()
            
            store.store_baseline("agent-001", sample_agent_baseline)
            
            call_args = mock_redis_client.setex.call_args
            ttl = call_args[0][1]
            assert ttl == 7 * 24 * 60 * 60  # 7 days in seconds
    
    def test_store_baseline_custom_ttl(self, mock_redis_client, sample_agent_baseline):
        """Should allow custom TTL."""
        with patch("app.cache.redis_client.RedisClient.get_client", return_value=mock_redis_client):
            custom_ttl = 3600  # 1 hour
            store = BaselineStore(ttl_seconds=custom_ttl)
            
            store.store_baseline("agent-001", sample_agent_baseline)
            
            call_args = mock_redis_client.setex.call_args
            ttl = call_args[0][1]
            assert ttl == custom_ttl
    
    def test_retrieve_baseline_success(self, mock_redis_client, sample_agent_baseline):
        """Should retrieve baseline from Redis."""
        # Mock Redis to return serialized baseline
        mock_redis_client.get.return_value = sample_agent_baseline.model_dump_json()
        
        with patch("app.cache.redis_client.RedisClient.get_client", return_value=mock_redis_client):
            store = BaselineStore()
            
            result = store.retrieve_baseline("agent-001")
            
            assert result is not None
            assert isinstance(result, AgentBaseline)
            assert len(result.embedding) == 384
            mock_redis_client.get.assert_called_once_with("baseline:agent-001")
    
    def test_retrieve_baseline_not_found(self, mock_redis_client):
        """Should return None when baseline not found."""
        mock_redis_client.get.return_value = None
        
        with patch("app.cache.redis_client.RedisClient.get_client", return_value=mock_redis_client):
            store = BaselineStore()
            
            result = store.retrieve_baseline("nonexistent-agent")
            
            assert result is None
    
    def test_baseline_operations_redis_unavailable(self, mock_redis_unavailable, sample_agent_baseline):
        """Should gracefully handle Redis being unavailable."""
        store = BaselineStore()

        # Store should return False when Redis unavailable
        result = store.store_baseline("agent-001", sample_agent_baseline)
        assert result is False

        # Retrieve should return None when Redis unavailable
        result = store.retrieve_baseline("agent-001")
        assert result is None


class TestVerifierLogic:
    """Tests for core verify_intent and establish_baseline verifier functions."""

    @pytest.mark.asyncio
    async def test_verify_intent_no_baseline(self, mock_redis_unavailable, mock_model_loader):
        """Should return verified=False when no baseline exists for agent."""
        from app.api.endpoints.verifier import verify_intent

        result = await verify_intent("unknown-agent", "Some intent")

        assert result["verified"] is False
        assert result["similarity_score"] == 0.0
        assert result["drift_score"] == 1.0
        assert "No baseline" in result["reason"]

    @pytest.mark.asyncio
    async def test_verify_intent_with_baseline(self, mock_model_loader, sample_agent_baseline):
        """Should compute similarity when baseline exists and return verification result."""
        from app.api.endpoints.verifier import verify_intent

        # Return a fixed embedding so similarity is deterministic (identical vectors → 1.0)
        fixed_embedding = np.array(sample_agent_baseline.embedding, dtype=np.float32)
        mock_model_loader.encode = MagicMock(return_value=fixed_embedding)

        with patch("app.cache.baseline_store.BaselineStore.retrieve_baseline", return_value=sample_agent_baseline):
            result = await verify_intent("agent-001", "Process authentication requests")

        assert "verified" in result
        assert "similarity_score" in result
        assert "drift_score" in result
        assert isinstance(result["similarity_score"], float)
        assert -1.0 <= result["similarity_score"] <= 1.0

    @pytest.mark.asyncio
    async def test_establish_baseline_success(self, mock_model_loader, mock_redis_client):
        """Should return success=True when baseline stored successfully."""
        from app.api.endpoints.verifier import establish_baseline

        with patch("app.cache.baseline_store.BaselineStore.store_baseline", return_value=True):
            result = await establish_baseline("agent-001", "Provide customer support")

        assert result["success"] is True
        assert result["agent_id"] == "agent-001"
        assert "message" in result

    @pytest.mark.asyncio
    async def test_establish_baseline_storage_failure(self, mock_model_loader):
        """Should return success=False when Redis storage fails."""
        from app.api.endpoints.verifier import establish_baseline

        with patch("app.cache.baseline_store.BaselineStore.store_baseline", return_value=False):
            result = await establish_baseline("agent-001", "Provide customer support")

        assert result["success"] is False
        assert result["agent_id"] == "agent-001"
