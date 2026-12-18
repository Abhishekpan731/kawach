"""
Baseline storage for agent intent embeddings.

Stores and retrieves agent baselines (embeddings + metadata) in Redis.
"""

import json
import logging
from datetime import datetime, timezone
from typing import List, Optional

from pydantic import BaseModel, Field
from redis.exceptions import RedisError

from .redis_client import get_redis_client

logger = logging.getLogger(__name__)


class AgentBaseline(BaseModel):
    """Agent baseline model containing embedding and metadata."""

    embedding: List[float] = Field(
        ..., description="384-dimensional embedding vector", min_length=384, max_length=384
    )
    declared_intent: str = Field(..., description="Agent's declared intent")
    updated_at: str = Field(
        default_factory=lambda: datetime.now(timezone.utc).isoformat(),
        description="Timestamp of last update (ISO 8601)",
    )


class BaselineStore:
    """Store and retrieve agent baselines in Redis."""

    def __init__(self, ttl_seconds: int = 604800):
        """
        Initialize baseline store.

        Args:
            ttl_seconds: Time-to-live in seconds (default: 7 days = 604800)
        """
        self.redis_client = get_redis_client()
        self.ttl_seconds = ttl_seconds

    def _get_key(self, agent_id: str) -> str:
        """
        Generate Redis key for agent baseline.

        Args:
            agent_id: Unique agent identifier

        Returns:
            Redis key string
        """
        return f"baseline:{agent_id}"

    def store_baseline(self, agent_id: str, baseline: AgentBaseline) -> bool:
        """
        Store agent baseline in Redis.

        Args:
            agent_id: Unique agent identifier
            baseline: AgentBaseline to store

        Returns:
            True if stored successfully, False otherwise
        """
        client = self.redis_client.get_client()

        if client is None:
            logger.warning(
                f"Redis unavailable. Cannot store baseline for agent: {agent_id}"
            )
            return False

        try:
            key = self._get_key(agent_id)
            value = baseline.model_dump_json()

            # Store with TTL
            client.setex(key, self.ttl_seconds, value)

            logger.info(
                f"Stored baseline for agent {agent_id} with TTL {self.ttl_seconds}s"
            )
            return True

        except RedisError as e:
            logger.error(f"Failed to store baseline for agent {agent_id}: {e}")
            return False

    def retrieve_baseline(self, agent_id: str) -> Optional[AgentBaseline]:
        """
        Retrieve agent baseline from Redis.

        Args:
            agent_id: Unique agent identifier

        Returns:
            AgentBaseline if found, None otherwise
        """
        client = self.redis_client.get_client()

        if client is None:
            logger.warning(
                f"Redis unavailable. Cannot retrieve baseline for agent: {agent_id}"
            )
            return None

        try:
            key = self._get_key(agent_id)
            value = client.get(key)

            if value is None:
                logger.debug(f"No baseline found for agent: {agent_id}")
                return None

            # Parse JSON and validate with Pydantic
            baseline = AgentBaseline.model_validate_json(value)

            logger.info(f"Retrieved baseline for agent: {agent_id}")
            return baseline

        except json.JSONDecodeError as e:
            logger.error(f"Invalid JSON in baseline for agent {agent_id}: {e}")
            return None
        except RedisError as e:
            logger.error(f"Failed to retrieve baseline for agent {agent_id}: {e}")
            return None

    def delete_baseline(self, agent_id: str) -> bool:
        """
        Delete agent baseline from Redis.

        Args:
            agent_id: Unique agent identifier

        Returns:
            True if deleted successfully, False otherwise
        """
        client = self.redis_client.get_client()

        if client is None:
            logger.warning(
                f"Redis unavailable. Cannot delete baseline for agent: {agent_id}"
            )
            return False

        try:
            key = self._get_key(agent_id)
            deleted_count = client.delete(key)

            if deleted_count > 0:
                logger.info(f"Deleted baseline for agent: {agent_id}")
                return True
            else:
                logger.debug(f"No baseline to delete for agent: {agent_id}")
                return False

        except RedisError as e:
            logger.error(f"Failed to delete baseline for agent {agent_id}: {e}")
            return False
