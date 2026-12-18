//go:build integration
// +build integration

package integration

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/kawach/mcp-gateway/internal/db/postgres"
	"github.com/kawach/mcp-gateway/internal/handlers"
	"github.com/kawach/mcp-gateway/internal/handlers/mcp"
	"github.com/kawach/mcp-gateway/internal/middleware/auth"
	"github.com/kawach/mcp-gateway/internal/middleware/observability"
	"github.com/kawach/mcp-gateway/internal/opa"
	"github.com/kawach/mcp-gateway/internal/redis"
	"github.com/stretchr/testify/require"
)

// TestEnvironment holds all test infrastructure
type TestEnvironment struct {
	DB          *sql.DB
	RedisClient *redis.RedisClient
	OPAClient   *opa.Client
	Router      *gin.Engine
}

// Cleanup cleans up test resources
func (e *TestEnvironment) Cleanup() {
	if e.DB != nil {
		e.DB.Close()
	}
	if e.RedisClient != nil {
		e.RedisClient.Close()
	}
}

// setupTestEnvironment initializes the test environment with real services
func setupTestEnvironment(t *testing.T) *TestEnvironment {
	// Get configuration from environment variables
	postgresHost := getEnv("POSTGRES_HOST", "localhost")
	postgresPort := getEnv("POSTGRES_PORT", "5432")
	postgresUser := getEnv("POSTGRES_USER", "kawach")
	postgresPassword := getEnv("POSTGRES_PASSWORD", "kawach_dev_password")
	postgresDB := getEnv("POSTGRES_DB", "kawach")

	redisHost := getEnv("REDIS_HOST", "localhost")
	redisPort := getEnv("REDIS_PORT", "6379")

	opaURL := getEnv("OPA_URL", "http://localhost:8181")

	// Initialize PostgreSQL connection
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		postgresHost, postgresPort, postgresUser, postgresPassword, postgresDB)

	database, err := db.NewPostgresDB(connStr)
	require.NoError(t, err, "Failed to connect to PostgreSQL")

	// Verify database has test data
	verifyTestData(t, database)

	// Initialize Redis client
	redisAddr := fmt.Sprintf("%s:%s", redisHost, redisPort)
	redisClient, err := redis.NewRedisClient(redisAddr, "", 0)
	require.NoError(t, err, "Failed to connect to Redis")

	// Clear Redis cache before tests
	ctx := context.Background()
	err = redisClient.FlushDB(ctx)
	require.NoError(t, err, "Failed to flush Redis")

	// Initialize OPA client
	opaClient := opa.NewClient(opaURL)
	require.NotNil(t, opaClient, "Failed to create OPA client")

	// Verify OPA is reachable
	verifyOPAConnection(t, opaClient)

	// Setup Gin router with middleware
	router := setupRouter(database, redisClient, opaClient)

	return &TestEnvironment{
		DB:          database,
		RedisClient: redisClient,
		OPAClient:   opaClient,
		Router:      router,
	}
}

// setupRouter creates a Gin router with all middleware
func setupRouter(database *sql.DB, redisClient *redis.RedisClient, opaClient *opa.Client) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Add middleware
	router.Use(observability.PrometheusMiddleware())
	router.Use(gin.Recovery())

	// Health check endpoints
	healthHandler := handlers.NewHealthHandler(database, redisClient.GetRawClient())
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
	router.GET("/health/live", healthHandler.Live)
	router.GET("/health/ready", healthHandler.Ready)

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Status endpoint
		v1.GET("/status", healthHandler.Status)

		// MCP routes with JWT authentication
		mcpHandler := mcp.NewMCPHandler(database, opaClient)
		mcpRoutes := v1.Group("/mcp")
		mcpRoutes.Use(auth.JWTAuth(database))
		mcpRoutes.Use(observability.RateLimitMiddleware(redisClient))
		{
			mcpRoutes.POST("/request", mcpHandler.HandleMCPRequest)
		}
	}

	return router
}

// verifyTestData ensures seed data is present
func verifyTestData(t *testing.T, database *sql.DB) {
	// Check for test agents
	agent, err := db.GetAgent(database, "00000000-0000-0000-0000-000000000001")
	require.NoError(t, err, "Test agent 1 should exist (run seed_data.sql)")
	require.NotNil(t, agent)

	agent2, err := db.GetAgent(database, "00000000-0000-0000-0000-000000000002")
	require.NoError(t, err, "Test agent 2 should exist (run seed_data.sql)")
	require.NotNil(t, agent2)
}

// verifyOPAConnection checks OPA is running and has policies loaded
func verifyOPAConnection(t *testing.T, client *opa.Client) {
	// Make a simple policy evaluation to verify OPA is working
	testInput := map[string]interface{}{
		"agent": map[string]interface{}{
			"id":          "test",
			"trust_level": "HIGH",
		},
		"resource": map[string]interface{}{
			"path":           "/tools/public/test",
			"security_level": "PUBLIC",
		},
		"action": "READ",
	}

	_, _, err := client.Evaluate(testInput)
	require.NoError(t, err, "OPA should be reachable and have policies loaded")
}

// generateTestJWT generates a valid JWT for testing
func generateTestJWT(t *testing.T, agentID string) string {
	// Use a test secret (in production, this would come from environment)
	secret := []byte("test-jwt-secret-key-for-integration-tests-only")

	// Create claims
	claims := jwt.MapClaims{
		"agent_id": agentID,
		"exp":      time.Now().Add(1 * time.Hour).Unix(),
		"iat":      time.Now().Unix(),
	}

	// Create token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(secret)
	require.NoError(t, err, "Failed to sign JWT")

	return tokenString
}

// getAuditLogs retrieves audit logs for a specific agent
func getAuditLogs(t *testing.T, database *sql.DB, agentID string) []db.AuditLog {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		SELECT id, agent_id, action, resource, decision, timestamp, metadata
		FROM audit_log
		WHERE agent_id = $1
		ORDER BY timestamp DESC
		LIMIT 10
	`

	rows, err := database.QueryContext(ctx, query, agentID)
	require.NoError(t, err, "Failed to query audit logs")
	defer rows.Close()

	var logs []db.AuditLog
	for rows.Next() {
		var log db.AuditLog
		err := rows.Scan(
			&log.ID,
			&log.AgentID,
			&log.Action,
			&log.Resource,
			&log.Decision,
			&log.Timestamp,
			&log.Metadata,
		)
		require.NoError(t, err)
		logs = append(logs, log)
	}

	return logs
}

// getEnv retrieves environment variable with default fallback
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// cleanupTestData removes test data created during tests
func cleanupTestData(t *testing.T, database *sql.DB) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Delete test audit logs (keep seed data intact)
	_, err := database.ExecContext(ctx, `
		DELETE FROM audit_log
		WHERE timestamp > NOW() - INTERVAL '1 hour'
	`)
	require.NoError(t, err, "Failed to cleanup audit logs")
}
