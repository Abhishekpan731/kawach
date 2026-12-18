package auth

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/kawach/mcp-gateway/internal/models"
)

// ContextKey type for context keys to avoid collisions
type ContextKey string

const (
	// AgentContextKey is the key for storing the authenticated agent in the context
	AgentContextKey ContextKey = "agent"
)

// JWTClaims represents the JWT claims structure
type JWTClaims struct {
	AgentID string `json:"agent_id"`
	jwt.RegisteredClaims
}

// JWTAuth returns a Gin middleware handler that validates JWT tokens
// and attaches the authenticated agent to the request context
func JWTAuth(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract token from Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authorization header required",
			})
			c.Abort()
			return
		}

		// Check for Bearer token format
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid authorization header format. Expected: Bearer <token>",
			})
			c.Abort()
			return
		}

		tokenString := parts[1]

		// Parse and validate JWT token
		claims := &JWTClaims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			// Validate signing method
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}

			// Get JWT secret from environment
			secret := os.Getenv("JWT_SECRET")
			if secret == "" {
				return nil, fmt.Errorf("JWT_SECRET environment variable not set")
			}

			return []byte(secret), nil
		})

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid or expired token",
			})
			c.Abort()
			return
		}

		if !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid token",
			})
			c.Abort()
			return
		}

		// Extract agent_id from claims
		agentID := claims.AgentID
		if agentID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Token missing agent_id claim",
			})
			c.Abort()
			return
		}

		// Load agent from database
		agent, err := loadAgentFromDB(db, agentID)
		if err != nil {
			if err == sql.ErrNoRows {
				c.JSON(http.StatusForbidden, gin.H{
					"error": "Agent not found or has been deleted",
				})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Failed to load agent",
				})
			}
			c.Abort()
			return
		}

		// Check if agent is active
		if !agent.IsActive() {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Agent is inactive or deleted",
			})
			c.Abort()
			return
		}

		// Attach agent to context
		c.Set(string(AgentContextKey), agent)

		// Continue to next handler
		c.Next()
	}
}

// loadAgentFromDB retrieves an agent from the database by ID
func loadAgentFromDB(db *sql.DB, agentID string) (*models.Agent, error) {
	query := `
		SELECT id, name, owner_id, trust_level, description, api_key_hash, created_at, updated_at
		FROM agents
		WHERE id = $1
	`

	agent := &models.Agent{}
	err := db.QueryRow(query, agentID).Scan(
		&agent.ID,
		&agent.Name,
		&agent.OwnerID,
		&agent.TrustLevel,
		&agent.Description,
		&agent.APIKeyHash,
		&agent.CreatedAt,
		&agent.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return agent, nil
}

// GetAgentFromContext retrieves the authenticated agent from the Gin context
func GetAgentFromContext(c *gin.Context) (*models.Agent, bool) {
	value, exists := c.Get(string(AgentContextKey))
	if !exists {
		return nil, false
	}

	agent, ok := value.(*models.Agent)
	return agent, ok
}
