package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/kawach/mcp-gateway/internal/middleware/observability"
	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
)

var log = logrus.New()

// Agent represents an agent record from the database
type Agent struct {
	ID         string
	Name       string
	OwnerID    string
	TrustLevel string
	Metadata   []byte // JSONB stored as bytes
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// Policy represents a policy record from the database
type Policy struct {
	ID              string
	AgentID         string
	ResourcePattern string
	Action          string
	Allow           bool
	Priority        int
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// AuditLog represents an audit log entry
type AuditLog struct {
	ID        string
	AgentID   *string // Nullable
	Action    string
	Resource  string
	Decision  string
	Timestamp time.Time
	Metadata  []byte // JSONB stored as bytes
}

// NewPostgresDB creates a new PostgreSQL connection pool with optimal settings
func NewPostgresDB(connStr string) (*sql.DB, error) {
	log.Info("Initializing PostgreSQL connection pool...")

	// Open database connection
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Configure connection pool settings
	db.SetMaxOpenConns(25)                 // Maximum number of open connections
	db.SetMaxIdleConns(5)                  // Maximum number of idle connections
	db.SetConnMaxLifetime(5 * time.Minute) // Maximum lifetime of a connection

	// Test connection with context (30 second timeout)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Info("PostgreSQL connection pool initialized successfully")
	return db, nil
}

// GetAgent retrieves an agent by ID
func GetAgent(db *sql.DB, agentID string) (*Agent, error) {
	start := time.Now()
	defer func() {
		// Record database query duration metric
		// This will be wired up via observability.RecordDBQuery
		recordDBQueryMetric("GetAgent", time.Since(start))
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		SELECT id, name, owner_id, trust_level, metadata, created_at, updated_at
		FROM agents
		WHERE id = $1
	`

	agent := &Agent{}
	err := db.QueryRowContext(ctx, query, agentID).Scan(
		&agent.ID,
		&agent.Name,
		&agent.OwnerID,
		&agent.TrustLevel,
		&agent.Metadata,
		&agent.CreatedAt,
		&agent.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("agent not found: %s", agentID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query agent: %w", err)
	}

	log.WithFields(logrus.Fields{
		"agent_id":    agent.ID,
		"agent_name":  agent.Name,
		"trust_level": agent.TrustLevel,
	}).Debug("Agent retrieved successfully")

	return agent, nil
}

// GetPolicies retrieves all policies for a given agent
func GetPolicies(db *sql.DB, agentID string) ([]Policy, error) {
	start := time.Now()
	defer func() {
		recordDBQueryMetric("GetPolicies", time.Since(start))
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		SELECT id, agent_id, resource_pattern, action, allow, priority, created_at, updated_at
		FROM policies
		WHERE agent_id = $1
		ORDER BY priority DESC
	`

	rows, err := db.QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query policies: %w", err)
	}
	defer rows.Close()

	var policies []Policy
	for rows.Next() {
		var policy Policy
		err := rows.Scan(
			&policy.ID,
			&policy.AgentID,
			&policy.ResourcePattern,
			&policy.Action,
			&policy.Allow,
			&policy.Priority,
			&policy.CreatedAt,
			&policy.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan policy row: %w", err)
		}
		policies = append(policies, policy)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating policy rows: %w", err)
	}

	log.WithFields(logrus.Fields{
		"agent_id":     agentID,
		"policy_count": len(policies),
	}).Debug("Policies retrieved successfully")

	return policies, nil
}

// InsertAuditLog inserts a new audit log entry
func InsertAuditLog(db *sql.DB, agentID *string, action, resource, decision string, metadata []byte) error {
	start := time.Now()
	defer func() {
		recordDBQueryMetric("InsertAuditLog", time.Since(start))
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Validate decision value
	if decision != "ALLOW" && decision != "DENY" && decision != "ERROR" {
		return fmt.Errorf("invalid decision value: %s (must be ALLOW, DENY, or ERROR)", decision)
	}

	query := `
		INSERT INTO audit_log (agent_id, action, resource, decision, metadata)
		VALUES ($1, $2, $3, $4, $5)
	`

	// Use empty JSON object if metadata is nil
	if metadata == nil {
		metadata = []byte("{}")
	}

	_, err := db.ExecContext(ctx, query, agentID, action, resource, decision, metadata)
	if err != nil {
		return fmt.Errorf("failed to insert audit log: %w", err)
	}

	log.WithFields(logrus.Fields{
		"agent_id": agentID,
		"action":   action,
		"resource": resource,
		"decision": decision,
	}).Info("Audit log entry created")

	return nil
}

// recordDBQueryMetric is a helper to record database query duration metrics
func recordDBQueryMetric(operation string, duration time.Duration) {
	observability.RecordDBQuery(operation, duration)
}
