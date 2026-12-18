"""
Health check logic for Intent Verifier Service.

Provides actual component status checking for ML model, Redis, and dependencies.
"""

import importlib.util
import logging
import time
from typing import Dict

from prometheus_client import Gauge

logger = logging.getLogger(__name__)

# Prometheus Gauges for health metrics
MODEL_LOADED_GAUGE = Gauge(
    "intent_verifier_model_loaded",
    "Whether ML model is loaded (0=not loaded, 1=loaded)"
)

REDIS_CONNECTED_GAUGE = Gauge(
    "intent_verifier_redis_connected",
    "Whether Redis is connected (0=disconnected, 1=connected)"
)

# Track service start time for uptime calculation
_service_start_time = time.time()


def get_uptime() -> float:
    """
    Calculate service uptime in seconds.
    
    Returns:
        float: Uptime in seconds since service started
    """
    return time.time() - _service_start_time


def check_model_loaded() -> bool:
    """
    Check if SentenceTransformer model is loaded in memory.
    
    Returns:
        bool: True if model is loaded, False otherwise
    """
    try:
        from app.ml.model_loader import ModelLoader
        
        loader = ModelLoader()
        is_loaded = loader.is_loaded
        
        # Update Prometheus gauge
        MODEL_LOADED_GAUGE.set(1 if is_loaded else 0)
        
        return is_loaded
    except Exception as e:
        logger.error(f"Error checking model status: {e}")
        MODEL_LOADED_GAUGE.set(0)
        return False


def check_redis_connected() -> bool:
    """
    Check if Redis connection is available.
    
    Attempts to ping Redis server to verify connectivity.
    
    Returns:
        bool: True if Redis is connected, False otherwise
    """
    try:
        from app.cache.redis_client import get_redis_client
        
        redis_client = get_redis_client()
        is_connected = redis_client.is_available()
        
        # Update Prometheus gauge
        REDIS_CONNECTED_GAUGE.set(1 if is_connected else 0)
        
        return is_connected
    except Exception as e:
        logger.error(f"Error checking Redis status: {e}")
        REDIS_CONNECTED_GAUGE.set(0)
        return False


def check_dependencies() -> bool:
    """
    Verify that all required dependencies are importable.
    
    Checks for:
    - sentence_transformers
    - torch
    - fastapi
    - redis
    
    Returns:
        bool: True if all dependencies are available, False otherwise
    """
    required_dependencies = [
        "sentence_transformers",
        "torch",
        "fastapi",
        "redis",
    ]
    
    for dependency in required_dependencies:
        if importlib.util.find_spec(dependency) is None:
            logger.error(f"Missing required dependency: {dependency}")
            return False
    
    return True


def get_health_status() -> Dict[str, any]:
    """
    Get comprehensive health status of all service components.
    
    Returns:
        dict: Health status information including:
            - status: "ok" or "degraded"
            - version: App version
            - model_loaded: Whether ML model is loaded
            - redis_connected: Whether Redis is connected
            - dependencies_ok: Whether all dependencies are available
            - uptime: Service uptime in seconds
    """
    model_loaded = check_model_loaded()
    redis_connected = check_redis_connected()
    dependencies_ok = check_dependencies()
    uptime = get_uptime()
    
    # Determine overall status
    # Status is "degraded" if model not loaded or dependencies missing
    # Redis being down is acceptable (graceful degradation)
    if not model_loaded or not dependencies_ok:
        overall_status = "degraded"
    else:
        overall_status = "ok"
    
    return {
        "status": overall_status,
        "model_loaded": model_loaded,
        "redis_connected": redis_connected,
        "dependencies_ok": dependencies_ok,
        "uptime": round(uptime, 2),
    }
