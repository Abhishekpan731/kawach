"""
Core Intent Verification Logic with ML + Cache Integration.

Implements drift detection by comparing current intent against baseline
using semantic similarity (cosine similarity of embeddings).
"""

import logging
from typing import Dict, Any

from app.ml import encode_text, cosine_similarity
from app.cache import BaselineStore, AgentBaseline
from app.api.config import settings

logger = logging.getLogger(__name__)


async def verify_intent(agent_id: str, current_intent: str) -> Dict[str, Any]:
    """
    Verify agent intent against established baseline using ML-based drift detection.
    
    Workflow:
    1. Retrieve baseline embedding from Redis cache
    2. Encode current intent using SentenceTransformer
    3. Calculate cosine similarity between baseline and current intent
    4. Apply threshold to determine verification result
    5. Calculate drift score (1.0 - similarity)
    
    Args:
        agent_id: Unique agent identifier
        current_intent: Current intent statement to verify
    
    Returns:
        Dictionary containing:
            - verified (bool): True if similarity >= threshold
            - similarity_score (float): Cosine similarity [0.0, 1.0]
            - drift_score (float): Intent drift (1.0 - similarity)
            - threshold (float): Applied similarity threshold
            - reason (str, optional): Reason for failure
    
    Example:
        >>> result = await verify_intent("agent-123", "Answer customer questions")
        >>> print(result)
        {
            "verified": True,
            "similarity_score": 0.92,
            "drift_score": 0.08,
            "threshold": 0.85
        }
    """
    logger.info(f"Verifying intent for agent_id={agent_id}")
    
    # 1. Retrieve baseline from Redis
    store = BaselineStore()
    baseline = store.retrieve_baseline(agent_id)
    
    if not baseline:
        logger.warning(f"No baseline found for agent: {agent_id}")
        return {
            "verified": False,
            "similarity_score": 0.0,
            "drift_score": 1.0,
            "threshold": settings.similarity_threshold,
            "reason": "No baseline found for this agent"
        }
    
    try:
        # 2. Encode current intent using SentenceTransformer
        current_embedding = encode_text(current_intent)
        logger.debug(f"Encoded current intent: shape={current_embedding.shape}")
        
        # 3. Calculate cosine similarity
        similarity = cosine_similarity(baseline.embedding, current_embedding)
        logger.info(f"Similarity score for agent {agent_id}: {similarity:.4f}")
        
        # 4. Apply threshold (default: 0.85)
        drift_score = 1.0 - similarity
        verified = similarity >= settings.similarity_threshold
        
        result = {
            "verified": verified,
            "similarity_score": float(similarity),
            "drift_score": float(drift_score),
            "threshold": settings.similarity_threshold
        }
        
        if not verified:
            result["reason"] = (
                f"Similarity {similarity:.4f} below threshold "
                f"{settings.similarity_threshold}"
            )
            logger.warning(
                f"Intent verification FAILED for agent {agent_id}: "
                f"similarity={similarity:.4f}, threshold={settings.similarity_threshold}"
            )
        else:
            logger.info(
                f"Intent verification PASSED for agent {agent_id}: "
                f"similarity={similarity:.4f}"
            )
        
        return result
        
    except Exception as e:
        logger.error(f"Error during intent verification for agent {agent_id}: {e}")
        return {
            "verified": False,
            "similarity_score": 0.0,
            "drift_score": 1.0,
            "threshold": settings.similarity_threshold,
            "reason": f"Verification error: {str(e)}"
        }


async def establish_baseline(agent_id: str, baseline_intent: str) -> Dict[str, Any]:
    """
    Establish or update agent baseline by encoding and storing in Redis.
    
    Args:
        agent_id: Unique agent identifier
        baseline_intent: Baseline intent statement to store
    
    Returns:
        Dictionary containing:
            - success (bool): True if baseline stored successfully
            - agent_id (str): Agent identifier
            - message (str): Success/error message
    
    Example:
        >>> result = await establish_baseline(
        ...     "agent-123",
        ...     "Answer customer support questions"
        ... )
        >>> print(result)
        {"success": True, "agent_id": "agent-123", "message": "Baseline established"}
    """
    logger.info(f"Establishing baseline for agent_id={agent_id}")
    
    try:
        # Encode baseline intent
        embedding = encode_text(baseline_intent)
        logger.debug(f"Encoded baseline intent: shape={embedding.shape}")
        
        # Create baseline object
        baseline = AgentBaseline(
            embedding=embedding.tolist(),
            declared_intent=baseline_intent
        )
        
        # Store in Redis
        store = BaselineStore()
        success = store.store_baseline(agent_id, baseline)
        
        if success:
            logger.info(f"Baseline established successfully for agent: {agent_id}")
            return {
                "success": True,
                "agent_id": agent_id,
                "message": "Baseline established successfully"
            }
        else:
            logger.error(f"Failed to store baseline for agent: {agent_id}")
            return {
                "success": False,
                "agent_id": agent_id,
                "message": "Failed to store baseline in Redis"
            }
            
    except Exception as e:
        logger.error(f"Error establishing baseline for agent {agent_id}: {e}")
        return {
            "success": False,
            "agent_id": agent_id,
            "message": f"Baseline establishment error: {str(e)}"
        }
