"""
Redis client singleton for Intent Verifier Service.

Provides connection pooling and graceful fallback when Redis is unavailable.
"""

import logging
import os
from typing import Optional

import redis
from redis import ConnectionPool, Redis
from redis.exceptions import ConnectionError, TimeoutError

logger = logging.getLogger(__name__)


class RedisClient:
    """Redis client singleton with connection pooling."""

    _instance: Optional["RedisClient"] = None
    _client: Optional[Redis] = None
    _pool: Optional[ConnectionPool] = None

    def __new__(cls):
        """Ensure singleton instance."""
        if cls._instance is None:
            cls._instance = super().__new__(cls)
        return cls._instance

    def __init__(self):
        """Initialize Redis connection pool from environment variables."""
        if self._client is not None:
            # Already initialized
            return

        # Get configuration from environment
        redis_host = os.getenv("REDIS_HOST", "localhost")
        redis_port = int(os.getenv("REDIS_PORT", "6379"))
        redis_password = os.getenv("REDIS_PASSWORD", "")
        redis_db = int(os.getenv("REDIS_DB", "0"))

        try:
            # Create connection pool
            self._pool = ConnectionPool(
                host=redis_host,
                port=redis_port,
                password=redis_password if redis_password else None,
                db=redis_db,
                decode_responses=True,
                max_connections=10,
                socket_connect_timeout=5,
                socket_timeout=3,
                retry_on_timeout=True,
            )

            # Create Redis client
            self._client = Redis(connection_pool=self._pool)

            # Test connection
            self._client.ping()

            logger.info(
                f"Redis client initialized successfully: {redis_host}:{redis_port}/{redis_db}"
            )

        except Exception as e:
            logger.warning(
                f"Redis connection failed: {e}. Operations will gracefully degrade."
            )
            self._client = None
            self._pool = None

    def get_client(self) -> Optional[Redis]:
        """
        Get Redis client instance.

        Returns:
            Redis client or None if connection unavailable
        """
        return self._client

    def is_available(self) -> bool:
        """
        Check if Redis connection is available.

        Returns:
            True if Redis is connected, False otherwise
        """
        if self._client is None:
            return False

        try:
            self._client.ping()
            return True
        except (ConnectionError, TimeoutError):
            logger.warning("Redis connection lost. Operations will gracefully degrade.")
            return False

    def close(self) -> None:
        """Close Redis connection and cleanup resources."""
        if self._client:
            self._client.close()
            logger.info("Redis connection closed")

        if self._pool:
            self._pool.disconnect()
            logger.info("Redis connection pool closed")

        self._client = None
        self._pool = None


# Global singleton instance
_redis_client_instance: Optional[RedisClient] = None


def get_redis_client() -> RedisClient:
    """
    Get global Redis client singleton.

    Returns:
        RedisClient instance
    """
    global _redis_client_instance

    if _redis_client_instance is None:
        _redis_client_instance = RedisClient()

    return _redis_client_instance
