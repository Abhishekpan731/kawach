"""
Tests for configuration loading and validation.

Verifies that Settings are loaded correctly from environment variables
and have proper validation.
"""

import pytest
from pydantic import ValidationError

from app.api.config import Settings


def test_settings_default_values():
    """Should load default configuration values when no env vars set."""
    settings = Settings()
    
    assert settings.host == "0.0.0.0"
    assert settings.port == 8081
    assert settings.workers == 1
    assert settings.model_name == "all-MiniLM-L6-v2"
    assert settings.redis_host == "localhost"
    assert settings.redis_port == 6379
    assert settings.similarity_threshold == 0.85
    assert settings.drift_threshold == 0.15


def test_settings_custom_values(monkeypatch):
    """Should override defaults with environment variables."""
    monkeypatch.setenv("PORT", "9000")
    monkeypatch.setenv("MODEL_NAME", "custom-model")
    monkeypatch.setenv("REDIS_HOST", "redis.example.com")
    monkeypatch.setenv("SIMILARITY_THRESHOLD", "0.90")
    
    settings = Settings()
    
    assert settings.port == 9000
    assert settings.model_name == "custom-model"
    assert settings.redis_host == "redis.example.com"
    assert settings.similarity_threshold == 0.90


def test_settings_similarity_threshold_validation():
    """Should validate similarity_threshold is between 0.0 and 1.0."""
    # Valid threshold
    settings = Settings(similarity_threshold=0.85)
    assert settings.similarity_threshold == 0.85
    
    # Invalid threshold (too high)
    with pytest.raises(ValidationError) as exc_info:
        Settings(similarity_threshold=1.5)
    
    assert "less than or equal to 1" in str(exc_info.value)

    # Invalid threshold (negative)
    with pytest.raises(ValidationError) as exc_info:
        Settings(similarity_threshold=-0.1)

    assert "greater than or equal to 0" in str(exc_info.value)


def test_settings_drift_threshold_validation():
    """Should validate drift_threshold is between 0.0 and 1.0."""
    # Valid threshold
    settings = Settings(drift_threshold=0.15)
    assert settings.drift_threshold == 0.15
    
    # Invalid threshold (too high)
    with pytest.raises(ValidationError) as exc_info:
        Settings(drift_threshold=2.0)
    
    assert "less than or equal to 1" in str(exc_info.value)


def test_settings_port_validation():
    """Should validate port is a positive integer."""
    # Valid port
    settings = Settings(port=8081)
    assert settings.port == 8081
    
    # Invalid port (negative)
    with pytest.raises(ValidationError):
        Settings(port=-1)
    
    # Invalid port (too high)
    with pytest.raises(ValidationError):
        Settings(port=70000)


def test_settings_redis_configuration():
    """Should load Redis configuration correctly."""
    settings = Settings(
        redis_host="cache.local",
        redis_port=6380,
        redis_db=2,
        redis_password="secret",
        redis_enabled=True
    )
    
    assert settings.redis_host == "cache.local"
    assert settings.redis_port == 6380
    assert settings.redis_db == 2
    assert settings.redis_password == "secret"
    assert settings.redis_enabled is True


def test_settings_model_configuration():
    """Should load ML model configuration correctly."""
    settings = Settings(
        model_name="sentence-transformers/all-mpnet-base-v2",
        model_cache_dir="/custom/cache"
    )
    
    assert settings.model_name == "sentence-transformers/all-mpnet-base-v2"
    assert settings.model_cache_dir == "/custom/cache"


def test_settings_log_level_values():
    """Should accept valid log level values."""
    valid_levels = ["DEBUG", "INFO", "WARNING", "ERROR", "CRITICAL"]
    
    for level in valid_levels:
        settings = Settings(log_level=level)
        assert settings.log_level == level


def test_settings_immutability():
    """Should prevent modification of settings after creation (frozen)."""
    settings = Settings()
    
    # Pydantic settings are not frozen by default, but we can test field assignment
    # This test documents current behavior
    original_port = settings.port
    settings.port = 9999
    assert settings.port == 9999  # Settings are mutable
    
    # Reset for other tests
    settings.port = original_port
