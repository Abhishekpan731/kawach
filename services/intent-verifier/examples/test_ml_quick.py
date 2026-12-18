#!/usr/bin/env python3
"""
Quick test to verify ML module implementation without running the model.

This tests the structure and imports without loading the actual model,
which requires downloading ~90MB and takes 2-3 seconds.
"""

import sys
import os

# Add app directory to Python path
sys.path.insert(0, os.path.join(os.path.dirname(__file__), 'app'))


def test_imports():
    """Test that all modules can be imported."""
    print("[1] Testing imports...")
    
    try:
        from ml import (
            get_model,
            ModelLoader,
            encode_text,
            encode_batch,
            cosine_similarity,
            get_model_info
        )
        print("   ✓ All imports successful")
        return True
    except ImportError as e:
        print(f"   ✗ Import failed: {e}")
        return False


def test_model_loader_structure():
    """Test ModelLoader class structure without loading model."""
    print("\n[2] Testing ModelLoader structure...")
    
    try:
        from ml.model_loader import ModelLoader
        
        # Check singleton pattern
        loader1 = ModelLoader()
        loader2 = ModelLoader()
        
        if loader1 is loader2:
            print("   ✓ Singleton pattern verified (same instance)")
        else:
            print("   ✗ Singleton pattern failed (different instances)")
            return False
        
        # Check properties exist
        assert hasattr(loader1, 'model_name'), "Missing model_name property"
        assert hasattr(loader1, 'is_loaded'), "Missing is_loaded property"
        assert hasattr(loader1, 'get_memory_usage'), "Missing get_memory_usage method"
        
        print(f"   ✓ Model name configured: {loader1.model_name}")
        print(f"   ✓ Model loaded: {loader1.is_loaded}")
        
        return True
        
    except Exception as e:
        print(f"   ✗ Structure test failed: {e}")
        return False


def test_embeddings_structure():
    """Test embeddings module structure without encoding."""
    print("\n[3] Testing embeddings module structure...")
    
    try:
        from ml import embeddings
        
        # Check functions exist
        assert hasattr(embeddings, 'encode_text'), "Missing encode_text function"
        assert hasattr(embeddings, 'encode_batch'), "Missing encode_batch function"
        assert hasattr(embeddings, 'cosine_similarity'), "Missing cosine_similarity function"
        assert hasattr(embeddings, 'batch_cosine_similarity'), "Missing batch_cosine_similarity function"
        
        print("   ✓ All embedding functions present")
        
        # Check function signatures
        import inspect
        
        sig_encode = inspect.signature(embeddings.encode_text)
        assert 'text' in sig_encode.parameters, "encode_text missing 'text' parameter"
        
        sig_batch = inspect.signature(embeddings.encode_batch)
        assert 'texts' in sig_batch.parameters, "encode_batch missing 'texts' parameter"
        assert 'batch_size' in sig_batch.parameters, "encode_batch missing 'batch_size' parameter"
        
        sig_cosine = inspect.signature(embeddings.cosine_similarity)
        assert 'embedding1' in sig_cosine.parameters, "cosine_similarity missing 'embedding1' parameter"
        assert 'embedding2' in sig_cosine.parameters, "cosine_similarity missing 'embedding2' parameter"
        
        print("   ✓ All function signatures valid")
        
        return True
        
    except Exception as e:
        print(f"   ✗ Structure test failed: {e}")
        return False


def test_package_init():
    """Test package __init__ exports."""
    print("\n[4] Testing package __init__ exports...")
    
    try:
        import ml
        
        expected_exports = [
            'get_model',
            'ModelLoader',
            'encode_text',
            'encode_batch',
            'cosine_similarity',
        ]
        
        for export in expected_exports:
            if not hasattr(ml, export):
                print(f"   ✗ Missing export: {export}")
                return False
        
        print(f"   ✓ All {len(expected_exports)} exports present")
        return True
        
    except Exception as e:
        print(f"   ✗ Package init test failed: {e}")
        return False


def main():
    print("=" * 60)
    print("ML Module Quick Structure Test")
    print("=" * 60)
    
    tests = [
        test_imports,
        test_model_loader_structure,
        test_embeddings_structure,
        test_package_init,
    ]
    
    results = [test() for test in tests]
    
    print("\n" + "=" * 60)
    print("Test Summary")
    print("=" * 60)
    
    passed = sum(results)
    total = len(results)
    
    print(f"   Passed: {passed}/{total}")
    
    if all(results):
        print("\n✓ All structure tests passed!")
        print("\nTo test actual model loading and encoding:")
        print("   python verify_ml_setup.py")
        return 0
    else:
        print("\n✗ Some tests failed!")
        return 1


if __name__ == "__main__":
    sys.exit(main())
