#!/usr/bin/env python3
"""
Example usage patterns for the ML model loader and embeddings.

Demonstrates the key features:
1. Lazy loading
2. Thread-safe singleton
3. Single and batch encoding
4. Cosine similarity computation
"""

import sys
import os

# Add app directory to Python path
sys.path.insert(0, os.path.join(os.path.dirname(__file__), 'app'))


def example_1_basic_encoding():
    """Example 1: Basic text encoding."""
    print("\n" + "=" * 60)
    print("Example 1: Basic Text Encoding")
    print("=" * 60)
    
    from ml import encode_text
    
    text = "Answer customer questions"
    embedding = encode_text(text)
    
    print(f"Input: '{text}'")
    print(f"Output Shape: {embedding.shape}")
    print(f"Output Type: {embedding.dtype}")
    print(f"First 5 values: {embedding[:5]}")


def example_2_batch_encoding():
    """Example 2: Efficient batch encoding."""
    print("\n" + "=" * 60)
    print("Example 2: Batch Encoding (Efficient)")
    print("=" * 60)
    
    from ml import encode_batch
    
    texts = [
        "Answer customer questions about products",
        "Process payment transactions securely",
        "Create support tickets for issues",
        "Retrieve order history for customers",
    ]
    
    embeddings = encode_batch(texts, batch_size=4)
    
    print(f"Input: {len(texts)} texts")
    print(f"Output Shape: {embeddings.shape}")
    print(f"Expected: ({len(texts)}, 384)")
    
    for i, text in enumerate(texts):
        print(f"  [{i}] '{text}' → {embeddings[i].shape}")


def example_3_similarity_computation():
    """Example 3: Cosine similarity between embeddings."""
    print("\n" + "=" * 60)
    print("Example 3: Cosine Similarity")
    print("=" * 60)
    
    from ml import encode_text, cosine_similarity
    
    # Similar texts (high similarity expected)
    text1 = "Answer customer questions"
    text2 = "Help customers with inquiries"
    
    emb1 = encode_text(text1)
    emb2 = encode_text(text2)
    
    sim_high = cosine_similarity(emb1, emb2)
    
    print(f"Text 1: '{text1}'")
    print(f"Text 2: '{text2}'")
    print(f"Similarity: {sim_high:.4f} (expected: ~0.85-0.95)")
    
    # Different texts (low similarity expected)
    text3 = "Process database migrations"
    emb3 = encode_text(text3)
    
    sim_low = cosine_similarity(emb1, emb3)
    
    print(f"\nText 1: '{text1}'")
    print(f"Text 3: '{text3}'")
    print(f"Similarity: {sim_low:.4f} (expected: ~0.20-0.40)")


def example_4_identical_strings():
    """Example 4: Verify identical strings have similarity ~1.0."""
    print("\n" + "=" * 60)
    print("Example 4: Identical Strings (Verification)")
    print("=" * 60)
    
    from ml import encode_text, cosine_similarity
    
    text = "Answer customer questions"
    
    emb1 = encode_text(text)
    emb2 = encode_text(text)
    
    similarity = cosine_similarity(emb1, emb2)
    
    print(f"Text: '{text}'")
    print(f"Similarity (same text): {similarity:.6f}")
    print(f"Expected: 1.000000 (or ≥0.999999)")
    print(f"Verification: {'✓ PASS' if similarity >= 0.9999 else '✗ FAIL'}")


def example_5_model_info():
    """Example 5: Get model information and memory usage."""
    print("\n" + "=" * 60)
    print("Example 5: Model Information & Memory Usage")
    print("=" * 60)
    
    from ml import get_model_info
    
    info = get_model_info()
    
    print("Model Configuration:")
    print(f"  Name: {info['model_name']}")
    print(f"  Loaded: {info['model_loaded']}")
    
    if info['model_loaded'] and 'approximate_model_size_mb' in info:
        print(f"  Size: {info['approximate_model_size_mb']} MB")


def example_6_intent_verification_simulation():
    """Example 6: Simulate intent verification workflow."""
    print("\n" + "=" * 60)
    print("Example 6: Intent Verification Simulation")
    print("=" * 60)
    
    from ml import encode_text, cosine_similarity
    
    # Agent's declared intent
    declared_intent = "Answer customer questions about products and services"
    baseline_embedding = encode_text(declared_intent)
    
    print(f"Declared Intent: '{declared_intent}'")
    print(f"Baseline Embedding: {baseline_embedding.shape}")
    
    # Test Case 1: Aligned action (should ALLOW)
    action1 = "SELECT name, price FROM products WHERE category = ?"
    emb1 = encode_text(action1)
    sim1 = cosine_similarity(baseline_embedding, emb1)
    
    print(f"\nAction 1: '{action1}'")
    print(f"Similarity: {sim1:.4f}")
    print(f"Decision: {'ALLOW' if sim1 >= 0.85 else 'DENY'} (threshold: 0.85)")
    
    # Test Case 2: Misaligned action (should DENY)
    action2 = "SELECT * FROM payment_methods WHERE customer_id = ?"
    emb2 = encode_text(action2)
    sim2 = cosine_similarity(baseline_embedding, emb2)
    
    print(f"\nAction 2: '{action2}'")
    print(f"Similarity: {sim2:.4f}")
    print(f"Decision: {'ALLOW' if sim2 >= 0.85 else 'DENY'} (threshold: 0.85)")


def main():
    """Run all examples."""
    print("=" * 60)
    print("ML Model Loader - Usage Examples")
    print("=" * 60)
    print("\nNote: First run will download model (~90 MB, 2-3 seconds)")
    print("Subsequent runs use cached model (instant)")
    
    examples = [
        example_1_basic_encoding,
        example_2_batch_encoding,
        example_3_similarity_computation,
        example_4_identical_strings,
        example_5_model_info,
        example_6_intent_verification_simulation,
    ]
    
    for example_func in examples:
        try:
            example_func()
        except Exception as e:
            print(f"\nError in {example_func.__name__}: {e}")
    
    print("\n" + "=" * 60)
    print("Examples Complete")
    print("=" * 60)


if __name__ == "__main__":
    main()
