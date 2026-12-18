package models

import (
	"fmt"
	"os"

	"github.com/kawach/mcp-gateway/internal/db/postgres"
	"github.com/sirupsen/logrus"
)

var log = logrus.New()

// Example usage of the PostgreSQL connection pool and helper functions
// This file demonstrates how to use the database package in your application

func ExampleUsage() {
	// 1. Build connection string from environment variables
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		getEnv("POSTGRES_HOST", "localhost"),
		getEnv("POSTGRES_PORT", "5432"),
		getEnv("POSTGRES_USER", "kawach"),
		getEnv("POSTGRES_PASSWORD", "kawach_dev_password"),
		getEnv("POSTGRES_DB", "kawach"),
		getEnv("POSTGRES_SSL_MODE", "disable"),
	)

	// 2. Initialize database connection pool
	db, err := postgres.NewPostgresDB(connStr)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// 3. Retrieve an agent by ID
	agentID := "00000000-0000-0000-0000-000000000001"
	agent, err := postgres.GetAgent(db, agentID)
	if err != nil {
		log.Errorf("Failed to get agent: %v", err)
		return
	}
	log.Infof("Retrieved agent: %s (trust_level: %s)", agent.Name, agent.TrustLevel)

	// 4. Retrieve policies for the agent
	policies, err := postgres.GetPolicies(db, agentID)
	if err != nil {
		log.Errorf("Failed to get policies: %v", err)
		return
	}
	log.Infof("Agent has %d policies", len(policies))

	// Print policy details
	for _, policy := range policies {
		log.Infof("Policy: %s %s %s (allow: %v, priority: %d)",
			policy.ResourcePattern,
			policy.Action,
			policy.AgentID,
			policy.Allow,
			policy.Priority,
		)
	}

	// 5. Insert audit log entry
	metadata := []byte(`{"ip": "192.168.1.1", "user_agent": "MCP-Client/1.0"}`)
	err = postgres.InsertAuditLog(db, &agentID, "READ", "/api/sensitive/data", "DENY", metadata)
	if err != nil {
		log.Errorf("Failed to insert audit log: %v", err)
		return
	}
	log.Info("Audit log entry created successfully")
}

// getEnv retrieves an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// Example: Using the database in a Gin handler
/*
func createAgentHandler(c *gin.Context) {
	// Get database connection from context
	db := c.MustGet("db").(*sql.DB)

	// Parse request
	var req struct {
		AgentID string `json:"agent_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Retrieve agent from database
	agent, err := GetAgent(db, req.AgentID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Agent not found"})
		return
	}

	// Retrieve policies
	policies, err := GetPolicies(db, req.AgentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve policies"})
		return
	}

	// Return response
	c.JSON(http.StatusOK, gin.H{
		"agent":    agent,
		"policies": policies,
	})
}
*/

// Example: Database initialization in main.go
/*
func main() {
	// Load configuration
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		os.Getenv("POSTGRES_HOST"),
		os.Getenv("POSTGRES_PORT"),
		os.Getenv("POSTGRES_USER"),
		os.Getenv("POSTGRES_PASSWORD"),
		os.Getenv("POSTGRES_DB"),
		os.Getenv("POSTGRES_SSL_MODE"),
	)

	// Initialize database
	db, err := NewPostgresDB(connStr)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Initialize Gin router
	router := gin.Default()

	// Add database to context
	router.Use(func(c *gin.Context) {
		c.Set("db", db)
		c.Next()
	})

	// Set up routes
	router.GET("/agents/:id", getAgentHandler)
	router.GET("/agents/:id/policies", getPoliciesHandler)

	// Start server
	router.Run(":8080")
}
*/
