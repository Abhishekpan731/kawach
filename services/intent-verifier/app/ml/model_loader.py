"""
SentenceTransformer Model Loader with Thread-Safe Singleton Pattern.

Implements lazy loading on first request to reduce cold start time.
Model is cached in memory to avoid re-loading.
"""

import logging
import os
import threading
from typing import Optional

from sentence_transformers import SentenceTransformer

logger = logging.getLogger(__name__)


class ModelLoader:
    """
    Thread-safe singleton for loading and caching SentenceTransformer models.
    
    Implements lazy loading pattern - model is loaded on first request,
    not at startup, to reduce cold start time.
    """
    
    _instance: Optional['ModelLoader'] = None
    _lock = threading.Lock()
    
    def __init__(self):
        """Private constructor. Use get_model() instead."""
        if hasattr(self, '_initialized'):
            return
        self._initialized = True
        self._model: Optional[SentenceTransformer] = None
        self._model_lock = threading.Lock()
        self._model_name: str = os.getenv(
            'INTENT_VERIFIER_MODEL',
            'sentence-transformers/all-MiniLM-L6-v2'
        )
    
    def __new__(cls):
        """Ensure only one instance exists (singleton pattern)."""
        if cls._instance is None:
            with cls._lock:
                if cls._instance is None:
                    cls._instance = super().__new__(cls)
        return cls._instance
    
    def load_model(self) -> SentenceTransformer:
        """
        Load the SentenceTransformer model (lazy loading).
        
        Thread-safe - only one thread will load the model, others will wait.
        
        Returns:
            SentenceTransformer: Loaded model ready for encoding.
        """
        if self._model is None:
            with self._model_lock:
                # Double-check pattern: another thread might have loaded while waiting
                if self._model is None:
                    logger.info(f"Loading model: {self._model_name}")
                    self._model = SentenceTransformer(self._model_name)
                    logger.info(f"Model loaded successfully: {self._model_name}")
        
        return self._model
    
    @property
    def model(self) -> SentenceTransformer:
        """
        Get the loaded model (lazy loading if not already loaded).
        
        Returns:
            SentenceTransformer: Loaded model.
        """
        return self.load_model()
    
    @property
    def model_name(self) -> str:
        """Get the configured model name."""
        return self._model_name
    
    @property
    def is_loaded(self) -> bool:
        """Check if model is currently loaded in memory."""
        return self._model is not None
    
    def get_memory_usage(self) -> dict:
        """
        Get approximate memory usage information.
        
        Returns:
            dict: Memory usage stats (model loaded status, model name).
        """
        import sys
        
        stats = {
            "model_loaded": self.is_loaded,
            "model_name": self._model_name,
        }
        
        if self._model is not None:
            # Approximate model size in memory
            model_size = sys.getsizeof(self._model)
            stats["approximate_model_size_bytes"] = model_size
            stats["approximate_model_size_mb"] = round(model_size / (1024 * 1024), 2)
        
        return stats


# Global singleton instance accessor
def get_model() -> SentenceTransformer:
    """
    Get the global SentenceTransformer model instance.
    
    Lazy loads on first call. Thread-safe singleton pattern ensures
    only one model instance is loaded and shared across all requests.
    
    Returns:
        SentenceTransformer: The loaded model.
    
    Example:
        >>> model = get_model()
        >>> embeddings = model.encode("Answer customer questions")
        >>> print(embeddings.shape)  # (384,)
    """
    loader = ModelLoader()
    return loader.model


def get_model_info() -> dict:
    """
    Get information about the current model configuration and status.
    
    Returns:
        dict: Model information including name, loaded status, and memory usage.
    """
    loader = ModelLoader()
    return loader.get_memory_usage()
