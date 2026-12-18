"""
Tests for Pydantic models validation.

Verifies request/response models enforce correct data types,
constraints, and validation rules.
"""

import pytest
from datetime import datetime
from pydantic import ValidationError

from app.api.models import (
    VerifyRequest,
    VerifyResponse,
    BaselineRequest,
    BaselineResponse,
    HealthResponse
)


class TestVerifyRequest:
    """Test suite for VerifyRequest model validation."""
    
    def test_valid_verify_request(self):
        """Should accept valid VerifyRequest with all fields."""
        request = VerifyRequest(
            agent_id="test-agent-001",
            current_intent="Read user's transaction history",
            context="User requested recent transactions",
            metadata={"session_id": "xyz-123"}
        )
        
        assert request.agent_id == "test-agent-001"
        assert request.current_intent == "Read user's transaction history"
        assert request.context == "User requested recent transactions"
        assert request.metadata == {"session_id": "xyz-123"}
    
    def test_verify_request_minimal_fields(self):
        """Should accept VerifyRequest with only required fields."""
        request = VerifyRequest(
            agent_id="agent-123",
            current_intent="Process authentication"
        )
        
        assert request.agent_id == "agent-123"
        assert request.current_intent == "Process authentication"
        assert request.context is None
        assert request.metadata is None
    
    def test_verify_request_missing_agent_id(self):
        """Should reject VerifyRequest without agent_id."""
        with pytest.raises(ValidationError) as exc_info:
            VerifyRequest(current_intent="Process authentication")
        
        errors = exc_info.value.errors()
        assert any(err["loc"] == ("agent_id",) for err in errors)
    
    def test_verify_request_empty_agent_id(self):
        """Should reject VerifyRequest with empty agent_id."""
        with pytest.raises(ValidationError) as exc_info:
            VerifyRequest(agent_id="", current_intent="Test")
        
        errors = exc_info.value.errors()
        assert any("at least 1 character" in str(err) for err in errors)
    
    def test_verify_request_empty_intent(self):
        """Should reject VerifyRequest with empty current_intent."""
        with pytest.raises(ValidationError) as exc_info:
            VerifyRequest(agent_id="agent-123", current_intent="")
        
        errors = exc_info.value.errors()
        assert any("at least 1 character" in str(err) for err in errors)
    
    def test_verify_request_intent_max_length(self):
        """Should reject current_intent exceeding max length."""
        long_intent = "x" * 10001  # Max is 10000
        
        with pytest.raises(ValidationError) as exc_info:
            VerifyRequest(agent_id="agent-123", current_intent=long_intent)
        
        errors = exc_info.value.errors()
        assert any("at most 10000 characters" in str(err) for err in errors)
    
    def test_verify_request_context_max_length(self):
        """Should reject context exceeding max length."""
        long_context = "x" * 50001  # Max is 50000
        
        with pytest.raises(ValidationError) as exc_info:
            VerifyRequest(
                agent_id="agent-123",
                current_intent="Test",
                context=long_context
            )
        
        errors = exc_info.value.errors()
        assert any("at most 50000 characters" in str(err) for err in errors)


class TestVerifyResponse:
    """Test suite for VerifyResponse model validation."""
    
    def test_valid_verify_response(self):
        """Should accept valid VerifyResponse with all fields."""
        response = VerifyResponse(
            verified=True,
            similarity_score=0.92,
            drift_score=0.08,
            confidence="high",
            recommendation="allow",
            explanation="Intent matches baseline",
            timestamp=datetime.utcnow()
        )
        
        assert response.verified is True
        assert response.similarity_score == 0.92
        assert response.drift_score == 0.08
        assert response.confidence == "high"
        assert response.recommendation == "allow"
    
    def test_verify_response_confidence_validation(self):
        """Should validate confidence is one of allowed values."""
        # Valid confidence values
        for conf in ["high", "medium", "low"]:
            response = VerifyResponse(
                verified=True,
                similarity_score=0.9,
                drift_score=0.1,
                confidence=conf,
                recommendation="allow"
            )
            assert response.confidence == conf
        
        # Invalid confidence
        with pytest.raises(ValidationError) as exc_info:
            VerifyResponse(
                verified=True,
                similarity_score=0.9,
                drift_score=0.1,
                confidence="invalid",
                recommendation="allow"
            )
        
        assert "confidence must be one of" in str(exc_info.value)
    
    def test_verify_response_similarity_score_bounds(self):
        """Should validate similarity_score is between 0.0 and 1.0."""
        # Valid score
        response = VerifyResponse(
            verified=True,
            similarity_score=0.85,
            drift_score=0.15,
            confidence="high",
            recommendation="allow"
        )
        assert response.similarity_score == 0.85
        
        # Invalid score (too high)
        with pytest.raises(ValidationError):
            VerifyResponse(
                verified=True,
                similarity_score=1.5,
                drift_score=0.1,
                confidence="high",
                recommendation="allow"
            )
    
    def test_verify_response_drift_score_bounds(self):
        """Should validate drift_score is between 0.0 and 1.0."""
        # Valid score
        response = VerifyResponse(
            verified=True,
            similarity_score=0.9,
            drift_score=0.1,
            confidence="high",
            recommendation="allow"
        )
        assert response.drift_score == 0.1
        
        # Invalid score (negative)
        with pytest.raises(ValidationError):
            VerifyResponse(
                verified=True,
                similarity_score=0.9,
                drift_score=-0.1,
                confidence="high",
                recommendation="allow"
            )


class TestBaselineRequest:
    """Test suite for BaselineRequest model validation."""

    def test_valid_baseline_request(self):
        """Should accept valid BaselineRequest."""
        request = BaselineRequest(
            agent_id="agent-001",
            baseline_intent="Process authentication requests",
            metadata={"version": "1.0"}
        )

        assert request.agent_id == "agent-001"
        assert request.baseline_intent == "Process authentication requests"
        assert request.metadata == {"version": "1.0"}

    def test_baseline_request_minimal(self):
        """Should accept BaselineRequest with only required fields."""
        request = BaselineRequest(
            agent_id="agent-001",
            baseline_intent="Handle user sessions"
        )

        assert request.agent_id == "agent-001"
        assert request.metadata is None


class TestBaselineResponse:
    """Test suite for BaselineResponse model validation."""

    def test_valid_baseline_response(self):
        """Should accept valid BaselineResponse."""
        response = BaselineResponse(
            success=True,
            agent_id="agent-001",
            message="Baseline established successfully"
        )

        assert response.success is True
        assert response.agent_id == "agent-001"
        assert response.message == "Baseline established successfully"
        assert isinstance(response.timestamp, datetime)


class TestHealthResponse:
    """Test suite for HealthResponse model validation."""

    def test_valid_health_response(self):
        """Should accept valid HealthResponse."""
        response = HealthResponse(
            status="ok",
            version="0.1.0",
            model_loaded=True,
            redis_connected=True
        )

        assert response.status == "ok"
        assert response.version == "0.1.0"
        assert response.model_loaded is True
        assert response.redis_connected is True
