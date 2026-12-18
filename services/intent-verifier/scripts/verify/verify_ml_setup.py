#!/usr/bin/env python3
"""
Verification script for ML model loading and embedding generation.

Tests:
1. Model loading (lazy initialization)
2. Embedding generation (384-dim vectors)
3. Cosine similarity (identical strings should = 1.0)
4. Memory usage reporting
"""

import sys
import os

# Add app directory to Python path
sys.path.insert(0, os.path.join(os.path.dirname(__file__), 'app'))

from ml import encode_text, cosine_similarity, get_model_info


def main():
    print("=" * 60)
    print("ML Model Loader Verification")
    print("=" * 60)
    
    # Test 1: Check model info before loading
    print("\n[1] Model Info (before loading):")
    info = get_model_info()
    print(f"   Model Name: {info['model_name']}")
    print(f"   Model Loaded: {info['model_loaded']}")
    
    # Test 2: Encode sample text
    print("\n[2] Encoding sample text: 'Answer customer questions'")
    sample_text = "Answer customer questions"
    embedding = encode_text(sample_text)
    
    print(f"   Output Shape: {embedding.shape}")
    print(f"   Expected Shape: (384,)")
    print(f"   Shape Match: {embedding.shape == (384,)}")
    print(f"   Data Type: {embedding.dtype}")
    
    # Show first 5 values as preview
    print(f"   First 5 values: {embedding[:5]}")
    
    # Test 3: Verify cosine similarity between identical strings
    print("\n[3] Testing cosine similarity (identical strings):")
    embedding2 = encode_text(sample_text)
    similarity = cosine_similarity(embedding, embedding2)
    
    print(f"   Text 1: '{sample_text}'")
    print(f"   Text 2: '{sample_text}'")
    print(f"   Cosine Similarity: {similarity:.6f}")
    print(f"   Expected: ~1.000000")
    print(f"   Match (≥0.9999): {similarity >= 0.9999}")
    
    # Test 4: Test different texts
    print("\n[4] Testing cosine similarity (different texts):")
    text_a = "Answer customer questions"
    text_b = "Process payment transactions"
    
    emb_a = encode_text(text_a)
    emb_b = encode_text(text_b)
    diff_similarity = cosine_similarity(emb_a, emb_b)
    
    print(f"   Text 1: '{text_a}'")
    print(f"   Text 2: '{text_b}'")
    print(f"   Cosine Similarity: {diff_similarity:.6f}")
    print(f"   Expected: < 1.0 (different semantic meaning)")
    
    # Test 5: Memory usage after loading
    print("\n[5] Model Info (after loading):")
    info_after = get_model_info()
    print(f"   Model Loaded: {info_after['model_loaded']}")
    if 'approximate_model_size_mb' in info_after:
        print(f"   Approximate Size: {info_after['approximate_model_size_mb']} MB")
    
    # Summary
    print("\n" + "=" * 60)
    print("Verification Summary")
    print("=" * 60)
    
    all_checks = [
        ("Model name configured", info['model_name'] is not None),
        ("Embedding shape (384,)", embedding.shape == (384,)),
        ("Cosine similarity (identical) ≥ 0.9999", similarity >= 0.9999),
        ("Model loaded successfully", info_after['model_loaded']),
    ]
    
    for check_name, passed in all_checks:
        status = "✓ PASS" if passed else "✗ FAIL"
        print(f"   {status}: {check_name}")
    
    all_passed = all(passed for _, passed in all_checks)
    
    if all_passed:
        print("\n✓ All verification checks passed!")
        return 0
    else:
        print("\n✗ Some verification checks failed!")
        return 1


if __name__ == "__main__":
    sys.exit(main())
