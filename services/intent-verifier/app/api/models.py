"""
Pydantic models for request/response validation.

Defines API contracts for Intent Verifier service endpoints.
"""

from datetime import datetime
from typing import Optional

from pydantic import BaseModel, Field, field_validator


class VerifyRequest(BaseModel):
    """
    Request model for intent verification endpoint.
    
    Validates incoming intent verification requests with required fields
    and optional metadata.
    """
    
    agent_id: str = Field(
        ...,
        min_length=1,
        max_length=255,
        description="Unique identifier for the agent",
        examples=["agent-001", "claude-assistant-xyz"]
    )
    current_intent: str = Field(
        ...,
        min_length=1,
        max_length=10000,
        description="Current intent statement to verify",
        examples=["Read user's financial transaction history"]
    )
    context: Optional[str] = Field(
        default=None,
        max_length=50000,
        description="Additional context for verification"
    )
    metadata: Optional[dict[str, str]] = Field(
        default=None,
        description="Additional metadata (key-value pairs)"
    )
    
    @field_validator("agent_id")
    @classmethod
    def validate_agent_id(cls, v: str) -> str:
        """Validate agent_id format."""
        if not v.strip():
            raise ValueError("agent_id cannot be empty or whitespace")
        return v.strip()
    
    @field_validator("current_intent")
    @classmethod
    def validate_intent(cls, v: str) -> str:
        """Validate current_intent is not empty."""
        if not v.strip():
            raise ValueError("current_intent cannot be empty or whitespace")
        return v.strip()


class VerifyResponse(BaseModel):
    """
    Response model for intent verification endpoint.
    
    Returns verification result with confidence scores and recommendations.
    """
    
    verified: bool = Field(
        ...,
        description="Whether the intent passed verification"
    )
    similarity_score: float = Field(
        ...,
        ge=0.0,
        le=1.0,
        description="Cosine similarity score (0.0 to 1.0)"
    )
    drift_score: float = Field(
        ...,
        ge=0.0,
        le=1.0,
        description="Drift from baseline (0.0 = no drift, 1.0 = max drift)"
    )
    confidence: str = Field(
        ...,
        description="Confidence level: high, medium, low",
        examples=["high", "medium", "low"]
    )
    recommendation: str = Field(
        ...,
        description="Action recommendation: allow, review, block"
    )
    explanation: Optional[str] = Field(
        default=None,
        description="Human-readable explanation of the decision"
    )
    timestamp: datetime = Field(
        default_factory=datetime.utcnow,
        description="Verification timestamp (UTC)"
    )
    
    @field_validator("confidence")
    @classmethod
    def validate_confidence(cls, v: str) -> str:
        """Validate confidence is one of allowed values."""
        allowed = {"high", "medium", "low"}
        if v.lower() not in allowed:
            raise ValueError(f"confidence must be one of {allowed}")
        return v.lower()
    
    @field_validator("recommendation")
    @classmethod
    def validate_recommendation(cls, v: str) -> str:
        """Validate recommendation is one of allowed values."""
        allowed = {"allow", "review", "block"}
        if v.lower() not in allowed:
            raise ValueError(f"recommendation must be one of {allowed}")
        return v.lower()


class BaselineRequest(BaseModel):
    """
    Request model for establishing intent baseline.
    
    Used during agent registration to capture the initial intent profile.
    """
    
    agent_id: str = Field(
        ...,
        min_length=1,
        max_length=255,
        description="Unique identifier for the agent"
    )
    baseline_intent: str = Field(
        ...,
        min_length=1,
        max_length=10000,
        description="Baseline intent statement to store"
    )
    description: Optional[str] = Field(
        default=None,
        max_length=5000,
        description="Human-readable description of agent's purpose"
    )
    metadata: Optional[dict[str, str]] = Field(
        default=None,
        description="Additional metadata (key-value pairs)"
    )


class BaselineResponse(BaseModel):
    """
    Response model for baseline establishment endpoint.
    
    Confirms successful baseline creation or update.
    """
    
    success: bool = Field(..., description="Whether baseline was established")
    agent_id: str = Field(..., description="Agent identifier")
    message: str = Field(..., description="Status message")
    timestamp: datetime = Field(
        default_factory=datetime.utcnow,
        description="Baseline creation timestamp (UTC)"
    )


class HealthResponse(BaseModel):
    """Health check response model."""
    
    status: str = Field(..., description="Service status", examples=["ok", "degraded"])
    version: str = Field(..., description="Service version")
    model_loaded: bool = Field(..., description="Whether ML model is loaded")
    redis_connected: bool = Field(..., description="Redis connection status")
