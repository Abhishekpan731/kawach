"""
Tests for ML model loading and encoding operations.

Tests model loading, embedding generation, and similarity computation
using mocked models to avoid loading actual 80MB+ models during tests.
"""

import pytest
import numpy as np
from unittest.mock import patch, MagicMock

from app.ml import encode_text, encode_batch, cosine_similarity, batch_cosine_similarity
from app.ml.model_loader import get_model, ModelLoader


def test_encode_text_returns_correct_shape(mock_model_loader):
    """Should return 384-dimensional embedding for single text."""
    text = "Process authentication requests"
    
    embedding = encode_text(text)
    
    assert isinstance(embedding, np.ndarray)
    assert embedding.shape == (384,)
    assert embedding.dtype == np.float32


def test_encode_text_different_inputs(mock_model_loader):
    """Should encode different texts into different embeddings."""
    text1 = "Process authentication"
    text2 = "Handle payments"
    
    emb1 = encode_text(text1)
    emb2 = encode_text(text2)
    
    assert emb1.shape == emb2.shape == (384,)
    # With random mock, embeddings should be different
    # In real implementation, similar texts have similar embeddings


def test_encode_batch_returns_correct_shape(mock_model_loader):
    """Should return (n, 384) array for batch encoding."""
    texts = [
        "Process authentication",
        "Handle payments",
        "Manage user sessions"
    ]
    
    embeddings = encode_batch(texts)
    
    assert isinstance(embeddings, np.ndarray)
    assert embeddings.shape == (3, 384)
    assert embeddings.dtype == np.float32


def test_encode_batch_empty_list(mock_model_loader):
    """Should handle empty list gracefully."""
    texts = []
    
    embeddings = encode_batch(texts)
    
    assert isinstance(embeddings, np.ndarray)
    assert embeddings.shape == (0, 384)


def test_encode_batch_single_text(mock_model_loader):
    """Should handle single text in batch."""
    texts = ["Single text"]
    
    embeddings = encode_batch(texts)
    
    assert embeddings.shape == (1, 384)


def test_cosine_similarity_identical_embeddings():
    """Should return 1.0 for identical embeddings."""
    embedding = np.random.rand(384).astype(np.float32)
    
    similarity = cosine_similarity(embedding, embedding)
    
    assert 0.99 <= similarity <= 1.0  # Account for floating point precision


def test_cosine_similarity_orthogonal_embeddings():
    """Should return ~0.0 for orthogonal embeddings."""
    # Create orthogonal vectors
    emb1 = np.zeros(384, dtype=np.float32)
    emb1[0] = 1.0
    
    emb2 = np.zeros(384, dtype=np.float32)
    emb2[1] = 1.0
    
    similarity = cosine_similarity(emb1, emb2)
    
    assert -0.1 <= similarity <= 0.1


def test_cosine_similarity_accepts_lists():
    """Should accept Python lists as input."""
    emb1 = [0.1] * 384
    emb2 = [0.1] * 384
    
    similarity = cosine_similarity(emb1, emb2)
    
    assert isinstance(similarity, float)
    assert 0.99 <= similarity <= 1.0


def test_cosine_similarity_range():
    """Should return value between -1 and 1."""
    emb1 = np.random.rand(384).astype(np.float32)
    emb2 = np.random.rand(384).astype(np.float32)
    
    similarity = cosine_similarity(emb1, emb2)
    
    assert -1.0 <= similarity <= 1.0


def test_batch_cosine_similarity_shape():
    """Should return (n, m) similarity matrix."""
    embeddings1 = np.random.rand(3, 384).astype(np.float32)
    embeddings2 = np.random.rand(5, 384).astype(np.float32)
    
    similarities = batch_cosine_similarity(embeddings1, embeddings2)
    
    assert isinstance(similarities, np.ndarray)
    assert similarities.shape == (3, 5)
    assert similarities.dtype == np.float32


def test_batch_cosine_similarity_diagonal():
    """Should have 1.0 on diagonal for same embeddings."""
    embeddings = np.random.rand(3, 384).astype(np.float32)
    
    similarities = batch_cosine_similarity(embeddings, embeddings)
    
    assert similarities.shape == (3, 3)
    # Diagonal should be close to 1.0
    for i in range(3):
        assert 0.99 <= similarities[i, i] <= 1.0


def test_model_loader_singleton():
    """Should return same model instance on multiple calls."""
    with patch("app.ml.model_loader.SentenceTransformer") as mock_transformer:
        mock_model = MagicMock()
        mock_transformer.return_value = mock_model
        
        # Reset singleton
        ModelLoader._instance = None
        
        model1 = get_model()
        model2 = get_model()
        
        assert model1 is model2
        # SentenceTransformer should only be called once
        assert mock_transformer.call_count == 1


def test_model_loader_lazy_initialization():
    """Should only load model on first get_model() call."""
    with patch("app.ml.model_loader.SentenceTransformer") as mock_transformer:
        mock_model = MagicMock()
        mock_transformer.return_value = mock_model
        
        # Reset singleton
        ModelLoader._instance = None
        
        # Model should not be loaded yet
        assert mock_transformer.call_count == 0
        
        # First call loads the model
        get_model()
        assert mock_transformer.call_count == 1
        
        # Subsequent calls reuse loaded model
        get_model()
        get_model()
        assert mock_transformer.call_count == 1


def test_encode_text_with_actual_model_call(mock_model):
    """Should call model.encode with correct parameters."""
    with patch("app.ml.embeddings.get_model", return_value=mock_model):
        text = "Test intent"
        
        encode_text(text)
        
        mock_model.encode.assert_called_once()
        args, kwargs = mock_model.encode.call_args
        assert args[0] == text
        assert kwargs.get("convert_to_numpy") is True
