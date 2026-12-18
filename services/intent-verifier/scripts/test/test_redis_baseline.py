#!/usr/bin/env python3
"""
Verification script for Redis baseline cache implementation.

Tests:
1. Redis connection status
2. Store dummy baseline for agent_id="test-bot"
3. Retrieve and verify JSON structure
4. Check TTL is set correctly
"""

import sys
import time
from pathlib import Path

# Add app to path
sys.path.insert(0, str(Path(__file__).parent))

import os

# Set default Redis configuration for testing
os.environ.setdefault("REDIS_HOST", "localhost")
os.environ.setdefault("REDIS_PORT", "6379")
os.environ.setdefault("REDIS_PASSWORD", "kawach_redis_dev")
os.environ.setdefault("REDIS_DB", "0")

from app.cache import BaselineStore, AgentBaseline, get_redis_client


def main():
    """Run verification tests."""
    print("=" * 70)
    print("Redis Baseline Cache Verification")
    print("=" * 70)
    print()

    # Test 1: Redis Connection Status
    print("TEST 1: Redis Connection Status")
    print("-" * 70)
    redis_client = get_redis_client()
    is_available = redis_client.is_available()

    if is_available:
        print("✅ Redis connection: SUCCESSFUL")
        client = redis_client.get_client()
        info = client.info("server")
        print(f"   - Redis version: {info.get('redis_version', 'unknown')}")
        print(f"   - Uptime: {info.get('uptime_in_seconds', 0)} seconds")
    else:
        print("❌ Redis connection: FAILED (graceful fallback mode)")
        print("   Note: Redis operations will return None/False gracefully")
    print()

    # Test 2: Store Dummy Baseline
    print("TEST 2: Store Baseline for agent_id='test-bot'")
    print("-" * 70)

    # Create dummy baseline with 384-dimensional embedding
    test_baseline = AgentBaseline(
        embedding=[0.1] * 384,  # 384 floats
        declared_intent="Process user authentication requests securely",
    )

    baseline_store = BaselineStore(ttl_seconds=604800)  # 7 days
    store_success = baseline_store.store_baseline("test-bot", test_baseline)

    if store_success:
        print("✅ Baseline storage: SUCCESSFUL")
        print(f"   - Agent ID: test-bot")
        print(f"   - Embedding dimension: {len(test_baseline.embedding)}")
        print(f"   - Declared intent: {test_baseline.declared_intent}")
        print(f"   - Updated at: {test_baseline.updated_at}")
        print(f"   - TTL: 604800 seconds (7 days)")
    else:
        print("❌ Baseline storage: FAILED")
    print()

    # Test 3: Retrieve and Verify JSON Structure
    print("TEST 3: Retrieve and Verify Baseline")
    print("-" * 70)

    retrieved_baseline = baseline_store.retrieve_baseline("test-bot")

    if retrieved_baseline:
        print("✅ Baseline retrieval: SUCCESSFUL")
        print(f"   - Agent ID: test-bot")
        print(f"   - Embedding dimension: {len(retrieved_baseline.embedding)}")
        print(f"   - Declared intent: {retrieved_baseline.declared_intent}")
        print(f"   - Updated at: {retrieved_baseline.updated_at}")

        # Verify structure
        assert len(retrieved_baseline.embedding) == 384, "Embedding must be 384-dimensional"
        assert retrieved_baseline.declared_intent == test_baseline.declared_intent
        print("   ✓ JSON structure validated")
    else:
        print("❌ Baseline retrieval: FAILED")
    print()

    # Test 4: Check TTL
    print("TEST 4: Verify TTL Configuration")
    print("-" * 70)

    if is_available:
        client = redis_client.get_client()
        key = "agent:test-bot:baseline"
        ttl = client.ttl(key)

        if ttl > 0:
            print("✅ TTL verification: SUCCESSFUL")
            print(f"   - Remaining TTL: {ttl} seconds")
            print(f"   - Expected: ~604800 seconds (7 days)")
            print(f"   - Configured correctly: {580000 < ttl <= 604800}")
        else:
            print("❌ TTL verification: FAILED")
            print(f"   - TTL value: {ttl} (should be > 0)")
    else:
        print("⚠️  TTL verification: SKIPPED (Redis unavailable)")
    print()

    # Test 5: Test Non-Existent Agent
    print("TEST 5: Retrieve Non-Existent Agent")
    print("-" * 70)

    non_existent = baseline_store.retrieve_baseline("non-existent-agent")

    if non_existent is None:
        print("✅ Non-existent agent handling: CORRECT (returned None)")
    else:
        print("❌ Non-existent agent handling: INCORRECT (should return None)")
    print()

    # Test 6: Delete Baseline
    print("TEST 6: Delete Baseline")
    print("-" * 70)

    delete_success = baseline_store.delete_baseline("test-bot")

    if delete_success:
        print("✅ Baseline deletion: SUCCESSFUL")

        # Verify deletion
        verify_deleted = baseline_store.retrieve_baseline("test-bot")
        if verify_deleted is None:
            print("   ✓ Baseline confirmed deleted")
        else:
            print("   ✗ Baseline still exists after deletion")
    else:
        print("❌ Baseline deletion: FAILED")
    print()

    # Summary
    print("=" * 70)
    print("VERIFICATION SUMMARY")
    print("=" * 70)
    print(f"Redis Available: {'✅ YES' if is_available else '❌ NO (graceful fallback)'}")
    print(f"Store Baseline: {'✅ PASS' if store_success else '❌ FAIL'}")
    print(f"Retrieve Baseline: {'✅ PASS' if retrieved_baseline else '❌ FAIL'}")
    print(f"Delete Baseline: {'✅ PASS' if delete_success else '❌ FAIL'}")
    print("=" * 70)


if __name__ == "__main__":
    main()
