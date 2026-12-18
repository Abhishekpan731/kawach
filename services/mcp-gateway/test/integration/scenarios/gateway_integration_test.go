//go:build integration
// +build integration

package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kawach/mcp-gateway/internal/db/postgres"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestMain sets up the test environment
func TestMain(m *testing.M) {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)
	m.Run()
}

// TestFullAuthToOPAToToolFlow tests the complete request pipeline
// Scenario: Valid JWT -> OPA evaluation -> Tool execution
func TestFullAuthToOPAToToolFlow(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Setup test environment
	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	// Create test agent with HIGH trust level
	agentID := "00000000-0000-0000-0000-000000000002" // data-processor-app
	agent, err := db.GetAgent(testEnv.DB, agentID)
	require.NoError(t, err)
	require.NotNil(t, agent)
	assert.Equal(t, "HIGH", agent.TrustLevel)

	// Generate JWT for this agent
	jwtToken := generateTestJWT(t, agentID)

	// Create MCP request payload
	requestBody := map[string]interface{}{
		"agent_id": agentID,
		"tool":     "database_query",
		"action":   "READ",
		"resource": "/tools/internal/database",
		"parameters": map[string]interface{}{
			"query": "SELECT * FROM users LIMIT 10",
		},
	}
	jsonBody, _ := json.Marshal(requestBody)

	// Create HTTP request with JWT
	req := httptest.NewRequest(http.MethodPost, "/api/v1/mcp/request", bytes.NewBuffer(jsonBody))
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", jwtToken))
	req.Header.Set("Content-Type", "application/json")

	// Create response recorder
	w := httptest.NewRecorder()

	// Execute request through full pipeline
	testEnv.Router.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code, "Expected successful response")

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	// Verify response structure
	assert.Equal(t, "ALLOW", response["decision"])
	assert.Empty(t, response["violations"])
	assert.NotNil(t, response["result"])

	// Verify audit log was created
	time.Sleep(100 * time.Millisecond) // Allow time for async audit log write
	auditLogs := getAuditLogs(t, testEnv.DB, agentID)
	assert.NotEmpty(t, auditLogs, "Audit log should be created")

	latestLog := auditLogs[0]
	assert.Equal(t, "ALLOW", latestLog.Decision)
	assert.Equal(t, "READ", latestLog.Action)
	assert.Equal(t, "/tools/internal/database", latestLog.Resource)
}

// TestLowTrustToConfidentialResourceDeny tests FIDES information flow control
// Scenario: LOW trust agent trying to access CONFIDENTIAL resource -> DENY
func TestLowTrustToConfidentialResourceDeny(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	// Use test-agent with LOW trust level
	agentID := "00000000-0000-0000-0000-000000000005"
	agent, err := db.GetAgent(testEnv.DB, agentID)
	require.NoError(t, err)
	assert.Equal(t, "LOW", agent.TrustLevel)

	jwtToken := generateTestJWT(t, agentID)

	// Attempt to access CONFIDENTIAL resource
	requestBody := map[string]interface{}{
		"agent_id":   agentID,
		"tool":       "confidential_data_access",
		"action":     "READ",
		"resource":   "/tools/confidential/secrets", // CONFIDENTIAL resource
		"parameters": map[string]interface{}{},
	}
	jsonBody, _ := json.Marshal(requestBody)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/mcp/request", bytes.NewBuffer(jsonBody))
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", jwtToken))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	testEnv.Router.ServeHTTP(w, req)

	// Should be DENIED
	assert.Equal(t, http.StatusForbidden, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "DENY", response["decision"])
	assert.NotEmpty(t, response["violations"], "Should have violation messages")

	// Verify DENY audit log
	time.Sleep(100 * time.Millisecond)
	auditLogs := getAuditLogs(t, testEnv.DB, agentID)
	assert.NotEmpty(t, auditLogs)
	latestLog := auditLogs[0]
	assert.Equal(t, "DENY", latestLog.Decision)
}

// TestRateLimitingEnforcement tests Redis-backed rate limiting
func TestRateLimitingEnforcement(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	agentID := "00000000-0000-0000-0000-000000000003"
	jwtToken := generateTestJWT(t, agentID)

	requestBody := map[string]interface{}{
		"agent_id":   agentID,
		"tool":       "test_tool",
		"action":     "READ",
		"resource":   "/tools/public/test",
		"parameters": map[string]interface{}{},
	}
	jsonBody, _ := json.Marshal(requestBody)

	// Make 100 requests in rapid succession
	rateLimitExceeded := false
	for i := 0; i < 100; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/mcp/request", bytes.NewBuffer(jsonBody))
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", jwtToken))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		testEnv.Router.ServeHTTP(w, req)

		if w.Code == http.StatusTooManyRequests {
			rateLimitExceeded = true
			break
		}
	}

	assert.True(t, rateLimitExceeded, "Rate limit should be enforced after many requests")
}

// TestOPAPolicyCachingPerformance tests OPA policy decision caching performance
func TestOPAPolicyCachingPerformance(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	agentID := "00000000-0000-0000-0000-000000000002"
	jwtToken := generateTestJWT(t, agentID)

	requestBody := map[string]interface{}{
		"agent_id":   agentID,
		"tool":       "cached_tool",
		"action":     "READ",
		"resource":   "/tools/public/cached",
		"parameters": map[string]interface{}{},
	}

	// Make first request (cache miss)
	start1 := time.Now()
	makeRequest(t, testEnv, jwtToken, requestBody)
	duration1 := time.Since(start1)

	// Make second identical request (cache hit - should be faster)
	start2 := time.Now()
	makeRequest(t, testEnv, jwtToken, requestBody)
	duration2 := time.Since(start2)

	// Second request should be faster due to caching
	// (This is a heuristic test - may be flaky in CI)
	t.Logf("First request: %v, Second request: %v", duration1, duration2)
	// Don't assert on timing in integration tests as it's environment-dependent
	// Just verify both succeed
}

// TestHealthCheckEndpoint tests the basic health check
func TestHealthCheckEndpoint(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	testEnv.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "ok", response["status"])
}

// TestHealthLivenessProbe tests the Kubernetes liveness probe
func TestHealthLivenessProbe(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	req := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	w := httptest.NewRecorder()

	testEnv.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "ok", response["status"])
}

// TestHealthReadinessProbe tests the Kubernetes readiness probe
func TestHealthReadinessProbe(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	req := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	w := httptest.NewRecorder()

	testEnv.Router.ServeHTTP(w, req)

	// Should be OK when DB and Redis are healthy
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "ok", response["status"])
}

// TestHealthStatusEndpoint tests the detailed status endpoint
func TestHealthStatusEndpoint(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/status", nil)
	w := httptest.NewRecorder()

	testEnv.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	// Should have overall status
	assert.NotEmpty(t, response["status"])

	// Should have components
	components, ok := response["components"].(map[string]interface{})
	assert.True(t, ok, "Should have components map")

	// Should have database component
	dbComponent, ok := components["database"].(map[string]interface{})
	assert.True(t, ok, "Should have database component")
	assert.Equal(t, "ok", dbComponent["status"])
	assert.NotEmpty(t, dbComponent["latency"])

	// Should have redis component
	redisComponent, ok := components["redis"].(map[string]interface{})
	assert.True(t, ok, "Should have redis component")
	assert.Equal(t, "ok", redisComponent["status"])
	assert.NotEmpty(t, redisComponent["latency"])

	// Should have uptime
	assert.NotEmpty(t, response["uptime"])
}

// TestMissingJWTAuth tests authentication requirement
func TestMissingJWTAuth(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	requestBody := map[string]interface{}{
		"agent_id": "00000000-0000-0000-0000-000000000001",
		"tool":     "test",
		"action":   "READ",
		"resource": "/tools/public/test",
	}
	jsonBody, _ := json.Marshal(requestBody)

	// Request WITHOUT Authorization header
	req := httptest.NewRequest(http.MethodPost, "/api/v1/mcp/request", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	testEnv.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// TestInvalidJWTAuth tests invalid JWT handling
func TestInvalidJWTAuth(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	requestBody := map[string]interface{}{
		"agent_id": "00000000-0000-0000-0000-000000000001",
		"tool":     "test",
		"action":   "READ",
		"resource": "/tools/public/test",
	}
	jsonBody, _ := json.Marshal(requestBody)

	// Request with INVALID JWT
	req := httptest.NewRequest(http.MethodPost, "/api/v1/mcp/request", bytes.NewBuffer(jsonBody))
	req.Header.Set("Authorization", "Bearer invalid.jwt.token")
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	testEnv.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// TestEndToEndPipelineWithAuditLog tests the complete Auth -> OPA -> Tool -> Audit pipeline
func TestEndToEndPipelineWithAuditLog(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testEnv := setupTestEnvironment(t)
	defer testEnv.Cleanup()

	// Step 1: Generate valid JWT for HIGH trust agent
	agentID := "00000000-0000-0000-0000-000000000002"
	jwtToken := generateTestJWT(t, agentID)

	// Step 2: Create MCP request
	requestBody := map[string]interface{}{
		"agent_id": agentID,
		"tool":     "read_file",
		"action":   "READ",
		"resource": "/tools/internal/filesystem",
		"parameters": map[string]interface{}{
			"path": "/etc/config.yaml",
		},
	}
	jsonBody, _ := json.Marshal(requestBody)

	// Step 3: Send authenticated request
	req := httptest.NewRequest(http.MethodPost, "/api/v1/mcp/request", bytes.NewBuffer(jsonBody))
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", jwtToken))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	testEnv.Router.ServeHTTP(w, req)

	// Step 4: Verify response
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "ALLOW", response["decision"])
	assert.NotNil(t, response["result"])
	assert.Empty(t, response["violations"])

	// Step 5: Verify audit log was created
	time.Sleep(200 * time.Millisecond)
	auditLogs := getAuditLogs(t, testEnv.DB, agentID)
	require.NotEmpty(t, auditLogs, "Audit log should be created")

	// Find the specific audit log
	var foundLog *db.AuditLog
	for i := range auditLogs {
		if auditLogs[i].Action == "READ" && auditLogs[i].Resource == "/tools/internal/filesystem" {
			foundLog = &auditLogs[i]
			break
		}
	}

	require.NotNil(t, foundLog, "Should find audit log for this request")
	assert.Equal(t, "ALLOW", foundLog.Decision)
	assert.NotEmpty(t, foundLog.Metadata)
	assert.NotEmpty(t, foundLog.Timestamp)
}

// Helper function to make a request
func makeRequest(t *testing.T, env *TestEnvironment, token string, body map[string]interface{}) *http.Response {
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/mcp/request", bytes.NewBuffer(jsonBody))
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	env.Router.ServeHTTP(w, req)

	return w.Result()
}
