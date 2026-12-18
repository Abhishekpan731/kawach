"""
Cache package for Intent Verifier Service.

Provides Redis-backed storage for agent baselines and embeddings.
"""

from .redis_client import get_redis_client, RedisClient
from .baseline_store import BaselineStore, AgentBaseline

__all__ = [
    "get_redis_client",
    "RedisClient",
    "BaselineStore",
    "AgentBaseline",
]
