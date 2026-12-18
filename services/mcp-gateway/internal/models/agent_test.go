package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestIsActive tests the IsActive method
func TestIsActive(t *testing.T) {
	tests := []struct {
		name  string
		agent Agent
		want  bool
	}{
		{
			name: "agent is active",
			agent: Agent{
				ID:         "agent-123",
				Name:       "Test Agent",
				TrustLevel: "TRUSTED",
				CreatedAt:  time.Now(),
				UpdatedAt:  time.Now(),
			},
			want: true,
		},
		{
			name: "newly created agent",
			agent: Agent{
				ID:         "agent-456",
				Name:       "New Agent",
				TrustLevel: "UNTRUSTED",
				CreatedAt:  time.Now(),
				UpdatedAt:  time.Now(),
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.agent.IsActive()
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestIsTrusted tests the IsTrusted method
func TestIsTrusted(t *testing.T) {
	tests := []struct {
		name       string
		trustLevel string
		want       bool
	}{
		{
			name:       "trusted agent",
			trustLevel: "TRUSTED",
			want:       true,
		},
		{
			name:       "untrusted agent",
			trustLevel: "UNTRUSTED",
			want:       false,
		},
		{
			name:       "unknown trust level",
			trustLevel: "UNKNOWN",
			want:       false,
		},
		{
			name:       "empty trust level",
			trustLevel: "",
			want:       false,
		},
		{
			name:       "case sensitive check",
			trustLevel: "trusted",
			want:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			agent := Agent{
				ID:         "test-agent",
				Name:       "Test",
				TrustLevel: tt.trustLevel,
			}
			got := agent.IsTrusted()
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestAgentFields tests agent field population
func TestAgentFields(t *testing.T) {
	now := time.Now()
	description := "Test Description"
	apiKeyHash := "hashed-api-key"

	agent := Agent{
		ID:          "agent-123",
		Name:        "Test Agent",
		OwnerID:     "owner-456",
		TrustLevel:  "TRUSTED",
		Description: &description,
		APIKeyHash:  &apiKeyHash,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	assert.Equal(t, "agent-123", agent.ID)
	assert.Equal(t, "Test Agent", agent.Name)
	assert.Equal(t, "owner-456", agent.OwnerID)
	assert.Equal(t, "TRUSTED", agent.TrustLevel)
	assert.NotNil(t, agent.Description)
	assert.Equal(t, description, *agent.Description)
	assert.NotNil(t, agent.APIKeyHash)
	assert.Equal(t, apiKeyHash, *agent.APIKeyHash)
	assert.Equal(t, now, agent.CreatedAt)
	assert.Equal(t, now, agent.UpdatedAt)
}

// TestAgentNullableFields tests nullable fields
func TestAgentNullableFields(t *testing.T) {
	agent := Agent{
		ID:          "agent-789",
		Name:        "Minimal Agent",
		OwnerID:     "owner-123",
		TrustLevel:  "UNTRUSTED",
		Description: nil,
		APIKeyHash:  nil,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	assert.Nil(t, agent.Description)
	assert.Nil(t, agent.APIKeyHash)
	assert.True(t, agent.IsActive())
	assert.False(t, agent.IsTrusted())
}

// TestAgentTrustLevels tests various trust level scenarios
func TestAgentTrustLevels(t *testing.T) {
	trustLevels := []struct {
		level     string
		isTrusted bool
	}{
		{"TRUSTED", true},
		{"UNTRUSTED", false},
		{"RESTRICTED", false},
		{"PRIVILEGED", false},
		{"", false},
	}

	for _, tl := range trustLevels {
		t.Run("trust_level_"+tl.level, func(t *testing.T) {
			agent := Agent{
				ID:         "test",
				TrustLevel: tl.level,
			}
			assert.Equal(t, tl.isTrusted, agent.IsTrusted())
		})
	}
}
