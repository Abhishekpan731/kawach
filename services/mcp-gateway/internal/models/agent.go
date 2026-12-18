package models

import (
	"time"
)

// Agent represents an AI agent in the system
type Agent struct {
	ID          string    `db:"id" json:"id"`
	Name        string    `db:"name" json:"name"`
	OwnerID     string    `db:"owner_id" json:"owner_id"`
	TrustLevel  string    `db:"trust_level" json:"trust_level"`
	Description *string   `db:"description" json:"description,omitempty"`
	APIKeyHash  *string   `db:"api_key_hash" json:"-"` // Never expose in JSON
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
}

// IsActive returns true if the agent is active (not deleted)
// In this simplified version, we consider all agents as active
// Future: Add deleted_at field for soft deletes
func (a *Agent) IsActive() bool {
	return true
}

// IsTrusted returns true if the agent has TRUSTED trust level
func (a *Agent) IsTrusted() bool {
	return a.TrustLevel == "TRUSTED"
}
