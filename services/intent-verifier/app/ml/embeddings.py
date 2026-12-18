"""
Text Encoding and Similarity Computation using SentenceTransformers.

Provides functions to encode text into 384-dimensional vectors and
compute cosine similarity between embeddings.
"""

from typing import List, Union

import numpy as np
from numpy.typing import NDArray
from sklearn.metrics.pairwise import cosine_similarity as sklearn_cosine_similarity

from .model_loader import get_model


def encode_text(text: str) -> NDArray[np.float32]:
    """
    Encode a single text string into a 384-dimensional embedding vector.
    
    Args:
        text: Input text to encode.
    
    Returns:
        NDArray: 384-dimensional numpy array of type float32.
    
    Example:
        >>> embedding = encode_text("Answer customer questions")
        >>> print(embedding.shape)
        (384,)
        >>> print(embedding.dtype)
        float32
    """
    model = get_model()
    embedding = model.encode(text, convert_to_numpy=True)
    return embedding.astype(np.float32)


def encode_batch(texts: List[str], batch_size: int = 32) -> NDArray[np.float32]:
    """
    Encode multiple texts into embeddings efficiently (batch processing).
    
    Args:
        texts: List of text strings to encode.
        batch_size: Number of texts to process in each batch (default: 32).
    
    Returns:
        NDArray: Array of shape (n_texts, 384) where each row is an embedding.
    
    Example:
        >>> texts = ["Answer customer questions", "Process payment"]
        >>> embeddings = encode_batch(texts)
        >>> print(embeddings.shape)
        (2, 384)
    """
    if not texts:
        return np.zeros((0, 384), dtype=np.float32)
    model = get_model()
    embeddings = model.encode(
        texts,
        batch_size=batch_size,
        convert_to_numpy=True,
        show_progress_bar=False
    )
    return embeddings.astype(np.float32)


def cosine_similarity(
    embedding1: Union[NDArray[np.float32], List[float]],
    embedding2: Union[NDArray[np.float32], List[float]]
) -> float:
    """
    Compute cosine similarity between two embeddings.
    
    Args:
        embedding1: First embedding vector (384-dim).
        embedding2: Second embedding vector (384-dim).
    
    Returns:
        float: Cosine similarity score in range [-1, 1].
               1.0 = identical, 0.0 = orthogonal, -1.0 = opposite.
    
    Example:
        >>> emb1 = encode_text("Answer customer questions")
        >>> emb2 = encode_text("Answer customer questions")
        >>> similarity = cosine_similarity(emb1, emb2)
        >>> print(f"{similarity:.4f}")  # Should be ~1.0000
        1.0000
    """
    # Convert to numpy arrays if needed
    arr1 = np.array(embedding1, dtype=np.float32).reshape(1, -1)
    arr2 = np.array(embedding2, dtype=np.float32).reshape(1, -1)
    
    # Compute cosine similarity
    similarity_matrix = sklearn_cosine_similarity(arr1, arr2)
    
    # Extract scalar value, clipped to valid [-1, 1] range
    return float(np.clip(similarity_matrix[0, 0], -1.0, 1.0))


def batch_cosine_similarity(
    embeddings1: NDArray[np.float32],
    embeddings2: NDArray[np.float32]
) -> NDArray[np.float32]:
    """
    Compute pairwise cosine similarities between two sets of embeddings.
    
    Args:
        embeddings1: Array of shape (n, 384).
        embeddings2: Array of shape (m, 384).
    
    Returns:
        NDArray: Similarity matrix of shape (n, m).
    
    Example:
        >>> texts1 = ["Answer questions", "Process payment"]
        >>> texts2 = ["Help customers", "Handle transactions"]
        >>> emb1 = encode_batch(texts1)
        >>> emb2 = encode_batch(texts2)
        >>> similarities = batch_cosine_similarity(emb1, emb2)
        >>> print(similarities.shape)
        (2, 2)
    """
    similarity_matrix = sklearn_cosine_similarity(embeddings1, embeddings2)
    return np.clip(similarity_matrix, -1.0, 1.0).astype(np.float32)
