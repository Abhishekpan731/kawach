"""
Configuration management for Intent Verifier service.

Loads settings from environment variables with sensible defaults.
Uses pydantic-settings for validation and type safety.
"""

from functools import lru_cache
from typing import Optional

from pydantic import Field, field_validator
from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    """
    Application settings loaded from environment variables.
    
    Environment variables can be set in .env file or system environment.
    """
    
    # Server Configuration
    port: int = Field(default=8081, ge=1, le=65535, description="Server port")
    host: str = Field(default="0.0.0.0", description="Server host")
    workers: int = Field(default=1, description="Number of worker processes")
    reload: bool = Field(default=False, description="Enable auto-reload (dev only)")
    
    # Model Configuration
    model_name: str = Field(
        default="all-MiniLM-L6-v2",
        description="Sentence transformer model name"
    )
    model_cache_dir: Optional[str] = Field(
        default=None,
        description="Directory to cache model files"
    )
    
    # Redis Configuration
    redis_host: str = Field(default="localhost", description="Redis server host")
    redis_port: int = Field(default=6379, description="Redis server port")
    redis_db: int = Field(default=0, description="Redis database number")
    redis_password: Optional[str] = Field(default=None, description="Redis password")
    redis_enabled: bool = Field(default=True, description="Enable Redis caching")
    
    # Intent Verification Configuration
    similarity_threshold: float = Field(
        default=0.85,
        ge=0.0,
        le=1.0,
        description="Minimum cosine similarity for intent match"
    )
    drift_threshold: float = Field(
        default=0.15,
        ge=0.0,
        le=1.0,
        description="Maximum allowed drift from baseline"
    )
    
    # Database Configuration (PostgreSQL)
    database_url: Optional[str] = Field(
        default=None,
        description="PostgreSQL connection URL (required via DATABASE_URL environment variable)"
    )
    
    # Monitoring & Observability
    log_level: str = Field(default="INFO", description="Logging level")
    prometheus_enabled: bool = Field(default=True, description="Enable Prometheus metrics")
    
    # Security
    cors_origins: list[str] = Field(
        default=[],
        description="Allowed CORS origins (MUST be explicitly configured for production)"
    )
    
    model_config = SettingsConfigDict(
        env_file=".env",
        env_file_encoding="utf-8",
        case_sensitive=False,
        extra="ignore"
    )
    
    @field_validator("log_level")
    @classmethod
    def validate_log_level(cls, v: str) -> str:
        """Validate log level is one of the standard levels."""
        valid_levels = {"DEBUG", "INFO", "WARNING", "ERROR", "CRITICAL"}
        v_upper = v.upper()
        if v_upper not in valid_levels:
            raise ValueError(f"log_level must be one of {valid_levels}")
        return v_upper


@lru_cache()
def get_settings() -> Settings:
    """
    Get cached settings instance.
    
    Uses lru_cache to ensure single instance across application.
    
    Returns:
        Settings: Application settings
    """
    return Settings()


# Global settings instance
settings = get_settings()
