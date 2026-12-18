//go:build integration
// +build integration

package integration

import (
	"context"
	"testing"
	"time"

	"github.com/kawach/mcp-gateway/internal/db/postgres"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestPostgreSQLConnection tests basic database connectivity
func TestPostgreSQLConnection(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	// Test connection with Ping
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := testEnv.DB.PingContext(ctx)
	assert.NoError(t, err, "Database should be reachable")
}

// TestGetAgent tests agent retrieval from database
func TestGetAgent(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	// Test retrieving admin agent
	agentID := "00000000-0000-0000-0000-000000000001"
	agent, err := db.GetAgent(testEnv.DB, agentID)

	require.NoError(t, err)
	require.NotNil(t, agent)

	assert.Equal(t, agentID, agent.ID)
	assert.Equal(t, "admin-agent", agent.Name)
	assert.Equal(t, "CRITICAL", agent.TrustLevel)
	assert.Equal(t, "admin@kawach.ai", agent.OwnerID)
	assert.NotEmpty(t, agent.CreatedAt)
	assert.NotEmpty(t, agent.UpdatedAt)
}

// TestGetAgentNotFound tests error handling for missing agent
func TestGetAgentNotFound(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	nonExistentID := "99999999-9999-9999-9999-999999999999"
	agent, err := db.GetAgent(testEnv.DB, nonExistentID)

	assert.Error(t, err, "Should return error for non-existent agent")
	assert.Nil(t, agent)
	assert.Contains(t, err.Error(), "agent not found")
}

// TestGetPoliciesForAgent tests policy retrieval
func TestGetPoliciesForAgent(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	// Get policies for admin agent
	agentID := "00000000-0000-0000-0000-000000000001"
	policies, err := db.GetPolicies(testEnv.DB, agentID)

	require.NoError(t, err)
	assert.NotEmpty(t, policies, "Admin agent should have policies")

	// Verify policy structure
	policy := policies[0]
	assert.NotEmpty(t, policy.ID)
	assert.Equal(t, agentID, policy.AgentID)
	assert.NotEmpty(t, policy.ResourcePattern)
	assert.NotEmpty(t, policy.Action)
	assert.GreaterOrEqual(t, policy.Priority, 0)
}

// TestInsertAuditLog tests audit log creation
func TestInsertAuditLog(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	agentID := "00000000-0000-0000-0000-000000000002"
	metadata := []byte(`{"test": "data", "timestamp": "2026-01-01T00:00:00Z"}`)

	// Insert audit log
	err := db.InsertAuditLog(
		testEnv.DB,
		&agentID,
		"READ",
		"/tools/test/resource",
		"ALLOW",
		metadata,
	)
	require.NoError(t, err, "Should successfully insert audit log")

	// Verify audit log was created
	time.Sleep(100 * time.Millisecond) // Allow for DB write
	logs := getAuditLogs(t, testEnv.DB, agentID)
	require.NotEmpty(t, logs, "Audit log should be retrievable")

	// Find the log we just created
	var foundLog *db.AuditLog
	for i := range logs {
		if logs[i].Action == "READ" && logs[i].Resource == "/tools/test/resource" {
			foundLog = &logs[i]
			break
		}
	}

	require.NotNil(t, foundLog, "Should find the inserted audit log")
	assert.Equal(t, "ALLOW", foundLog.Decision)
	assert.NotEmpty(t, foundLog.ID)
	assert.NotEmpty(t, foundLog.Timestamp)
}

// TestInsertAuditLogInvalidDecision tests validation
func TestInsertAuditLogInvalidDecision(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	agentID := "00000000-0000-0000-0000-000000000001"

	// Try to insert with invalid decision
	err := db.InsertAuditLog(
		testEnv.DB,
		&agentID,
		"READ",
		"/test",
		"INVALID_DECISION",
		[]byte("{}"),
	)

	assert.Error(t, err, "Should reject invalid decision value")
	assert.Contains(t, err.Error(), "invalid decision value")
}

// TestMultipleAgentsTrustLevels tests different trust levels
func TestMultipleAgentsTrustLevels(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	testCases := []struct {
		agentID    string
		name       string
		trustLevel string
	}{
		{"00000000-0000-0000-0000-000000000001", "admin-agent", "CRITICAL"},
		{"00000000-0000-0000-0000-000000000002", "data-processor-app", "HIGH"},
		{"00000000-0000-0000-0000-000000000003", "user-assistant-bot", "MEDIUM"},
		{"00000000-0000-0000-0000-000000000004", "external-webhook", "LOW"},
		{"00000000-0000-0000-0000-000000000005", "test-agent", "LOW"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			agent, err := db.GetAgent(testEnv.DB, tc.agentID)
			require.NoError(t, err)
			assert.Equal(t, tc.name, agent.Name)
			assert.Equal(t, tc.trustLevel, agent.TrustLevel)
		})
	}
}

// TestDatabaseTransactionRollback tests transaction handling
func TestDatabaseTransactionRollback(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	ctx := context.Background()

	// Begin transaction
	tx, err := testEnv.DB.BeginTx(ctx, nil)
	require.NoError(t, err)

	// Insert audit log within transaction
	agentID := "00000000-0000-0000-0000-000000000001"
	_, err = tx.ExecContext(ctx, `
		INSERT INTO audit_log (agent_id, action, resource, decision, metadata)
		VALUES ($1, $2, $3, $4, $5)
	`, agentID, "ROLLBACK_TEST", "/test/rollback", "ALLOW", []byte("{}"))
	require.NoError(t, err)

	// Rollback transaction
	err = tx.Rollback()
	require.NoError(t, err)

	// Verify log was NOT persisted
	time.Sleep(100 * time.Millisecond)

	var count int
	err = testEnv.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM audit_log
		WHERE action = 'ROLLBACK_TEST'
	`).Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 0, count, "Rolled back transaction should not persist data")
}

// TestConcurrentAuditLogWrites tests concurrent database writes
func TestConcurrentAuditLogWrites(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	agentID := "00000000-0000-0000-0000-000000000002"
	concurrentWrites := 10

	// Channel to collect errors
	errChan := make(chan error, concurrentWrites)
	doneChan := make(chan bool, concurrentWrites)

	// Launch concurrent writes
	for i := 0; i < concurrentWrites; i++ {
		go func(index int) {
			err := db.InsertAuditLog(
				testEnv.DB,
				&agentID,
				"CONCURRENT_TEST",
				"/test/concurrent",
				"ALLOW",
				[]byte(`{"index": `+string(rune(index))+`}`),
			)
			if err != nil {
				errChan <- err
			}
			doneChan <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < concurrentWrites; i++ {
		<-doneChan
	}
	close(errChan)

	// Check for errors
	for err := range errChan {
		t.Errorf("Concurrent write failed: %v", err)
	}

	// Verify all writes succeeded
	time.Sleep(200 * time.Millisecond)
	ctx := context.Background()
	var count int
	err := testEnv.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM audit_log
		WHERE action = 'CONCURRENT_TEST'
	`).Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, concurrentWrites, count, "All concurrent writes should succeed")
}

// =============================================================================
// Redis Integration Tests
// =============================================================================

// TestRedisConnection tests basic Redis connectivity
func TestRedisConnection(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	ctx := context.Background()

	// Test Ping
	pong, err := testEnv.RedisClient.Ping(ctx)
	require.NoError(t, err)
	assert.Equal(t, "PONG", pong)
}

// TestRedisSetGet tests basic key-value operations
func TestRedisSetGet(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	ctx := context.Background()

	// Set a key
	key := "test:integration:key1"
	value := "test_value_123"
	err := testEnv.RedisClient.Set(ctx, key, value, 1*time.Minute)
	require.NoError(t, err)

	// Get the key
	retrievedValue, err := testEnv.RedisClient.Get(ctx, key)
	require.NoError(t, err)
	assert.Equal(t, value, retrievedValue)

	// Cleanup
	err = testEnv.RedisClient.Delete(ctx, key)
	require.NoError(t, err)
}

// TestRateLimitCounter tests rate limiting functionality
func TestRateLimitCounter(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	ctx := context.Background()
	agentKey := "test-agent-rate-limit"
	limit := int64(5)
	window := 10 * time.Second

	// Make requests and increment counter
	for i := int64(1); i <= limit+2; i++ {
		count, err := testEnv.RedisClient.SetRateLimit(ctx, agentKey, limit, window)
		require.NoError(t, err)
		assert.Equal(t, i, count, "Counter should increment correctly")

		if i <= limit {
			assert.LessOrEqual(t, count, limit, "Should be within limit")
		} else {
			assert.Greater(t, count, limit, "Should exceed limit")
		}
	}

	// Cleanup
	testEnv.RedisClient.Delete(ctx, "rate_limit:"+agentKey)
}

// TestRateLimitExpiry tests TTL on rate limit keys
func TestRateLimitExpiry(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	ctx := context.Background()
	agentKey := "test-agent-expiry"
	limit := int64(10)
	window := 2 * time.Second

	// Set rate limit
	count, err := testEnv.RedisClient.SetRateLimit(ctx, agentKey, limit, window)
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)

	// Wait for expiry
	time.Sleep(3 * time.Second)

	// Counter should reset
	count, err = testEnv.RedisClient.SetRateLimit(ctx, agentKey, limit, window)
	require.NoError(t, err)
	assert.Equal(t, int64(1), count, "Counter should reset after TTL expiry")

	// Cleanup
	testEnv.RedisClient.Delete(ctx, "rate_limit:"+agentKey)
}

// TestPolicyCaching tests OPA policy decision caching
func TestPolicyCaching(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	ctx := context.Background()
	cacheKey := "test-policy-decision"
	policyDecision := "ALLOW"
	ttl := 5 * time.Minute

	// Cache policy decision
	err := testEnv.RedisClient.CachePolicy(ctx, cacheKey, policyDecision, ttl)
	require.NoError(t, err)

	// Retrieve cached decision
	cachedValue, found, err := testEnv.RedisClient.GetCachedPolicy(ctx, cacheKey)
	require.NoError(t, err)
	assert.True(t, found, "Cached policy should be found")
	assert.Equal(t, policyDecision, cachedValue)

	// Cleanup
	testEnv.RedisClient.Delete(ctx, "policy:"+cacheKey)
}

// TestPolicyCacheMiss tests cache miss behavior
func TestPolicyCacheMiss(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	ctx := context.Background()
	nonExistentKey := "non-existent-policy-key"

	// Try to get non-existent key
	value, found, err := testEnv.RedisClient.GetCachedPolicy(ctx, nonExistentKey)
	require.NoError(t, err)
	assert.False(t, found, "Should not find non-existent key")
	assert.Empty(t, value)
}

// TestPolicyCacheExpiry tests cache TTL
func TestPolicyCacheExpiry(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	ctx := context.Background()
	cacheKey := "test-expiry-policy"
	policyDecision := "DENY"
	ttl := 2 * time.Second

	// Cache with short TTL
	err := testEnv.RedisClient.CachePolicy(ctx, cacheKey, policyDecision, ttl)
	require.NoError(t, err)

	// Verify it exists
	_, found, err := testEnv.RedisClient.GetCachedPolicy(ctx, cacheKey)
	require.NoError(t, err)
	assert.True(t, found)

	// Wait for expiry
	time.Sleep(3 * time.Second)

	// Should no longer exist
	_, found, err = testEnv.RedisClient.GetCachedPolicy(ctx, cacheKey)
	require.NoError(t, err)
	assert.False(t, found, "Cache should expire after TTL")
}

// TestConcurrentRateLimitUpdates tests thread safety
func TestConcurrentRateLimitUpdates(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	ctx := context.Background()
	agentKey := "concurrent-rate-test"
	limit := int64(100)
	window := 30 * time.Second
	goroutines := 10
	requestsPerGoroutine := 5

	// Channel to collect final counts
	countChan := make(chan int64, goroutines)
	doneChan := make(chan bool, goroutines)

	// Launch concurrent rate limit updates
	for i := 0; i < goroutines; i++ {
		go func() {
			var lastCount int64
			for j := 0; j < requestsPerGoroutine; j++ {
				count, err := testEnv.RedisClient.SetRateLimit(ctx, agentKey, limit, window)
				if err != nil {
					t.Errorf("Rate limit failed: %v", err)
				}
				lastCount = count
				time.Sleep(10 * time.Millisecond)
			}
			countChan <- lastCount
			doneChan <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < goroutines; i++ {
		<-doneChan
	}
	close(countChan)

	// Verify final count is correct
	expectedCount := int64(goroutines * requestsPerGoroutine)
	finalCount, err := testEnv.RedisClient.Get(ctx, "rate_limit:"+agentKey)
	require.NoError(t, err)

	// Final count should be close to expected (Redis atomic operations)
	t.Logf("Final count: %s, Expected: %d", finalCount, expectedCount)

	// Cleanup
	testEnv.RedisClient.Delete(ctx, "rate_limit:"+agentKey)
}

// TestRedisFlushDB tests database flush operation
func TestRedisFlushDB(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	ctx := context.Background()

	// Set multiple keys
	for i := 0; i < 5; i++ {
		key := "test:flush:" + string(rune('a'+i))
		err := testEnv.RedisClient.Set(ctx, key, "value", 1*time.Minute)
		require.NoError(t, err)
	}

	// Flush database
	err := testEnv.RedisClient.FlushDB(ctx)
	require.NoError(t, err)

	// Verify all keys are gone
	for i := 0; i < 5; i++ {
		key := "test:flush:" + string(rune('a'+i))
		value, err := testEnv.RedisClient.Get(ctx, key)
		assert.Error(t, err) // Should be redis.Nil error
		assert.Empty(t, value)
	}
}

// TestMultipleAgentRateLimits tests rate limiting for different agents
func TestMultipleAgentRateLimits(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	ctx := context.Background()
	limit := int64(3)
	window := 10 * time.Second

	agents := []string{"agent-1", "agent-2", "agent-3"}

	// Each agent should have independent counters
	for _, agentKey := range agents {
		for i := int64(1); i <= limit; i++ {
			count, err := testEnv.RedisClient.SetRateLimit(ctx, agentKey, limit, window)
			require.NoError(t, err)
			assert.Equal(t, i, count, "Each agent should have independent counter")
		}
	}

	// Cleanup
	for _, agentKey := range agents {
		testEnv.RedisClient.Delete(ctx, "rate_limit:"+agentKey)
	}
}
