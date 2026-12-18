"""
ML Package for Intent Verifier Service.

Provides SentenceTransformer model loading and embedding generation.
"""

from .model_loader import get_model, ModelLoader
from .embeddings import encode_text, encode_batch, cosine_similarity, batch_cosine_similarity

__all__ = [
    "get_model",
    "ModelLoader",
    "encode_text",
    "encode_batch",
    "cosine_similarity",
    "batch_cosine_similarity",
]
