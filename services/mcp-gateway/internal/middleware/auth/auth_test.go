package auth

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/kawach/mcp-gateway/internal/models"
	"github.com/stretchr/testify/assert"
)

// setupTestRouter creates a test router with the auth middleware
func setupTestRouter(db *sql.DB) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(JWTAuth(db))
	router.GET("/protected", func(c *gin.Context) {
		agent, exists := GetAgentFromContext(c)
		if !exists {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "agent not in context"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"agent_id": agent.ID})
	})
	return router
}

// createTestJWT creates a JWT token for testing
func createTestJWT(agentID string, secret string) (string, error) {
	claims := &JWTClaims{
		AgentID: agentID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// TestJWTAuthMissingHeader tests missing Authorization header
func TestJWTAuthMissingHeader(t *testing.T) {
	db, _, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	router := setupTestRouter(db)

	req := httptest.NewRequest("GET", "/protected", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "Authorization header required")
}

// TestJWTAuthInvalidFormat tests invalid Authorization header format
func TestJWTAuthInvalidFormat(t *testing.T) {
	tests := []struct {
		name   string
		header string
	}{
		{
			name:   "no bearer prefix",
			header: "some-token",
		},
		{
			name:   "wrong prefix",
			header: "Basic some-token",
		},
		{
			name:   "empty token",
			header: "Bearer ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, _, err := sqlmock.New()
			assert.NoError(t, err)
			defer db.Close()

			router := setupTestRouter(db)

			req := httptest.NewRequest("GET", "/protected", nil)
			req.Header.Set("Authorization", tt.header)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusUnauthorized, w.Code)
		})
	}
}

// TestJWTAuthValidToken tests successful JWT authentication
func TestJWTAuthValidToken(t *testing.T) {
	secret := "test-secret-key"
	os.Setenv("JWT_SECRET", secret)
	defer os.Unsetenv("JWT_SECRET")

	agentID := "agent-123"
	token, err := createTestJWT(agentID, secret)
	assert.NoError(t, err)

	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	// Mock database query for agent
	rows := sqlmock.NewRows([]string{"id", "name", "owner_id", "trust_level", "description", "api_key_hash", "created_at", "updated_at"}).
		AddRow(agentID, "Test Agent", "owner-123", "TRUSTED", nil, nil, time.Now(), time.Now())

	mock.ExpectQuery("SELECT (.+) FROM agents WHERE id").
		WithArgs(agentID).
		WillReturnRows(rows)

	router := setupTestRouter(db)

	req := httptest.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), agentID)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestJWTAuthExpiredToken tests expired JWT token
func TestJWTAuthExpiredToken(t *testing.T) {
	secret := "test-secret-key"
	os.Setenv("JWT_SECRET", secret)
	defer os.Unsetenv("JWT_SECRET")

	// Create expired token
	claims := &JWTClaims{
		AgentID: "agent-123",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secret))
	assert.NoError(t, err)

	db, _, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	router := setupTestRouter(db)

	req := httptest.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "Invalid or expired token")
}

// TestJWTAuthInvalidSignature tests JWT with invalid signature
func TestJWTAuthInvalidSignature(t *testing.T) {
	secret := "test-secret-key"
	os.Setenv("JWT_SECRET", secret)
	defer os.Unsetenv("JWT_SECRET")

	// Create token with wrong secret
	token, err := createTestJWT("agent-123", "wrong-secret")
	assert.NoError(t, err)

	db, _, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	router := setupTestRouter(db)

	req := httptest.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// TestJWTAuthMissingAgentID tests token without agent_id claim
func TestJWTAuthMissingAgentID(t *testing.T) {
	secret := "test-secret-key"
	os.Setenv("JWT_SECRET", secret)
	defer os.Unsetenv("JWT_SECRET")

	// Create token without agent_id
	claims := &JWTClaims{
		AgentID: "", // Empty agent ID
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secret))
	assert.NoError(t, err)

	db, _, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	router := setupTestRouter(db)

	req := httptest.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "missing agent_id claim")
}

// TestJWTAuthAgentNotFound tests agent not found in database
func TestJWTAuthAgentNotFound(t *testing.T) {
	secret := "test-secret-key"
	os.Setenv("JWT_SECRET", secret)
	defer os.Unsetenv("JWT_SECRET")

	token, err := createTestJWT("nonexistent-agent", secret)
	assert.NoError(t, err)

	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	// Mock agent not found
	mock.ExpectQuery("SELECT (.+) FROM agents WHERE id").
		WithArgs("nonexistent-agent").
		WillReturnError(sql.ErrNoRows)

	router := setupTestRouter(db)

	req := httptest.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Contains(t, w.Body.String(), "Agent not found")
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestJWTAuthDatabaseError tests database error
func TestJWTAuthDatabaseError(t *testing.T) {
	secret := "test-secret-key"
	os.Setenv("JWT_SECRET", secret)
	defer os.Unsetenv("JWT_SECRET")

	token, err := createTestJWT("agent-123", secret)
	assert.NoError(t, err)

	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	// Mock database error
	mock.ExpectQuery("SELECT (.+) FROM agents WHERE id").
		WithArgs("agent-123").
		WillReturnError(assert.AnError)

	router := setupTestRouter(db)

	req := httptest.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestGetAgentFromContext tests retrieving agent from context
func TestGetAgentFromContext(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("agent exists in context", func(t *testing.T) {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		expectedAgent := &models.Agent{
			ID:         "agent-123",
			Name:       "Test Agent",
			TrustLevel: "TRUSTED",
		}
		c.Set(string(AgentContextKey), expectedAgent)

		agent, exists := GetAgentFromContext(c)

		assert.True(t, exists)
		assert.Equal(t, expectedAgent, agent)
	})

	t.Run("agent not in context", func(t *testing.T) {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())

		agent, exists := GetAgentFromContext(c)

		assert.False(t, exists)
		assert.Nil(t, agent)
	})

	t.Run("wrong type in context", func(t *testing.T) {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Set(string(AgentContextKey), "not-an-agent")

		agent, exists := GetAgentFromContext(c)

		assert.False(t, exists)
		assert.Nil(t, agent)
	})
}
