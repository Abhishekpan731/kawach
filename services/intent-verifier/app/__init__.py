"""
Intent Verifier Service - FastAPI Application Package.

Production-ready microservice for intent verification using semantic similarity.
"""

__version__ = "0.1.0"
__author__ = "Kawach Security Team"

from app.api.main import app

__all__ = ["app"]
