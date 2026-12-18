"""
Intent Verifier Service - FastAPI Application Entry Point.

Production-ready FastAPI server for intent verification using semantic similarity.
Provides endpoints for baseline establishment, intent verification, health checks,
and Prometheus metrics.
"""

import logging
from contextlib import asynccontextmanager
from datetime import datetime
from typing import AsyncGenerator

from fastapi import FastAPI, HTTPException, status
from fastapi.middleware.cors import CORSMiddleware
from fastapi.responses import PlainTextResponse
from prometheus_client import Counter, Histogram, generate_latest, CONTENT_TYPE_LATEST

from app.api.config import settings
from app.api.endpoints.health import get_health_status
from app.api.models import (
    BaselineRequest,
    BaselineResponse,
    HealthResponse,
    VerifyRequest,
    VerifyResponse,
)
from app.api.endpoints.verifier import verify_intent as verify_intent_logic
from app.api.endpoints.verifier import establish_baseline as establish_baseline_logic

# Configure logging
logging.basicConfig(
    level=settings.log_level,
    format="%(asctime)s - %(name)s - %(levelname)s - %(message)s"
)
logger = logging.getLogger(__name__)

# Prometheus metrics
VERIFY_REQUESTS = Counter(
    "intent_verifier_requests_total",
    "Total number of verify requests",
    ["endpoint", "status"]
)
VERIFY_DURATION = Histogram(
    "intent_verifier_request_duration_seconds",
    "Request duration in seconds",
    ["endpoint"]
)
BASELINE_REQUESTS = Counter(
    "intent_baseline_requests_total",
    "Total number of baseline establishment requests"
)

# Import health check gauges to register them with Prometheus
from app.api.endpoints.health import MODEL_LOADED_GAUGE, REDIS_CONNECTED_GAUGE


@asynccontextmanager
async def lifespan(app: FastAPI) -> AsyncGenerator[None, None]:
    """
    Application lifespan manager.
    
    Handles startup and shutdown events for resource initialization
    and cleanup.
    """
    # Startup
    logger.info("Starting Intent Verifier Service v0.1.0")
    logger.info(f"Configuration: model={settings.model_name}, "
                f"threshold={settings.similarity_threshold}, "
                f"redis={settings.redis_enabled}")

    logger.info("Service started successfully")

    yield

    # Shutdown
    logger.info("Shutting down Intent Verifier Service")
    logger.info("Service shutdown complete")


# Create FastAPI application
app = FastAPI(
    title="Kawach Intent Verifier",
    description="Semantic intent verification service for AI agent security",
    version="0.1.0",
    lifespan=lifespan,
    docs_url="/docs",
    redoc_url="/redoc",
    openapi_url="/openapi.json"
)

# Add CORS middleware
app.add_middleware(
    CORSMiddleware,
    allow_origins=settings.cors_origins,
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)


@app.get("/health", response_model=HealthResponse, tags=["Health"])
async def health_check() -> HealthResponse:
    """
    Health check endpoint.

    Returns service health status including model and Redis connectivity.
    Used by Kubernetes readiness/liveness probes.

    Checks:
    - ML model loaded status
    - Redis connectivity (via ping)
    - Dependencies availability
    - Service uptime

    Returns:
        HealthResponse: Service health information
    """
    with VERIFY_DURATION.labels(endpoint="/health").time():
        health_status = get_health_status()

    return HealthResponse(
        status=health_status["status"],
        version=app.version,
        model_loaded=health_status["model_loaded"],
        redis_connected=health_status["redis_connected"]
    )


@app.get("/metrics", response_class=PlainTextResponse, tags=["Monitoring"])
async def metrics() -> PlainTextResponse:
    """
    Prometheus metrics endpoint.
    
    Exposes application metrics in Prometheus text format.
    
    Returns:
        PlainTextResponse: Prometheus metrics
    """
    if not settings.prometheus_enabled:
        raise HTTPException(
            status_code=status.HTTP_503_SERVICE_UNAVAILABLE,
            detail="Metrics disabled"
        )
    
    return PlainTextResponse(
        content=generate_latest().decode("utf-8"),
        media_type=CONTENT_TYPE_LATEST
    )


@app.post("/verify", response_model=VerifyResponse, tags=["Verification"])
async def verify_intent(request: VerifyRequest) -> VerifyResponse:
    """
    Verify agent intent against established baseline.

    Compares the current intent statement against the agent's baseline
    using semantic similarity. Returns verification result with confidence
    score and recommendation.

    Args:
        request: VerifyRequest containing agent_id and current_intent

    Returns:
        VerifyResponse: Verification result with scores and recommendation

    Raises:
        HTTPException: If agent not found or verification fails
    """
    logger.info(f"Verify request for agent_id={request.agent_id}")

    try:
        # Execute ML-based verification logic
        with VERIFY_DURATION.labels(endpoint="/verify").time():
            result = await verify_intent_logic(request.agent_id, request.current_intent)

        # Determine confidence level based on similarity score
        if result["verified"]:
            if result["similarity_score"] >= 0.95:
                confidence = "high"
            elif result["similarity_score"] >= 0.90:
                confidence = "medium"
            else:
                confidence = "low"
            recommendation = "allow"
            explanation = f"Intent verified with {result['similarity_score']:.2%} similarity"
        else:
            confidence = "low"
            recommendation = "block"
            explanation = result.get("reason", "Intent verification failed")

        VERIFY_REQUESTS.labels(endpoint="/verify", status="success").inc()

        return VerifyResponse(
            verified=result["verified"],
            similarity_score=result["similarity_score"],
            drift_score=result["drift_score"],
            confidence=confidence,
            recommendation=recommendation,
            explanation=explanation,
            timestamp=datetime.utcnow()
        )

    except Exception as e:
        logger.error(f"Verification failed for agent {request.agent_id}: {e}")
        VERIFY_REQUESTS.labels(endpoint="/verify", status="error").inc()
        raise HTTPException(
            status_code=status.HTTP_500_INTERNAL_SERVER_ERROR,
            detail=f"Verification failed: {str(e)}"
        )


@app.post("/establish-baseline", response_model=BaselineResponse, tags=["Baseline"])
async def establish_baseline(request: BaselineRequest) -> BaselineResponse:
    """
    Establish or update agent intent baseline.

    Stores the baseline intent statement for an agent. This baseline
    is used for future verification requests. Can be called during
    agent registration or to update existing baseline.

    Args:
        request: BaselineRequest containing agent_id and baseline_intent

    Returns:
        BaselineResponse: Confirmation of baseline establishment

    Raises:
        HTTPException: If baseline storage fails
    """
    logger.info(f"Establish baseline for agent_id={request.agent_id}")

    try:
        # Execute baseline establishment logic
        with VERIFY_DURATION.labels(endpoint="/establish-baseline").time():
            result = await establish_baseline_logic(request.agent_id, request.baseline_intent)

        BASELINE_REQUESTS.inc()

        if result["success"]:
            return BaselineResponse(
                success=True,
                agent_id=request.agent_id,
                message=result["message"],
                timestamp=datetime.utcnow()
            )
        else:
            raise HTTPException(
                status_code=status.HTTP_500_INTERNAL_SERVER_ERROR,
                detail=result["message"]
            )

    except HTTPException:
        raise
    except Exception as e:
        logger.error(f"Baseline establishment failed for agent {request.agent_id}: {e}")
        raise HTTPException(
            status_code=status.HTTP_500_INTERNAL_SERVER_ERROR,
            detail=f"Failed to establish baseline: {str(e)}"
        )


@app.get("/", tags=["Root"])
async def root() -> dict[str, str]:
    """
    Root endpoint with service information.

    Returns:
        dict: Service name and version
    """
    return {
        "service": "Kawach Intent Verifier",
        "version": "0.1.0",
        "status": "operational",
        "docs": "/docs"
    }
    
