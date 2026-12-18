package postgres

import (
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

// TestGetAgentUnit tests GetAgent with mock database
func TestGetAgentUnit(t *testing.T) {
	tests := []struct {
		name      string
		agentID   string
		mockSetup func(sqlmock.Sqlmock)
		wantErr   bool
		wantAgent *Agent
	}{
		{
			name:    "successful agent retrieval",
			agentID: "agent-123",
			mockSetup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "name", "owner_id", "trust_level", "metadata", "created_at", "updated_at"}).
					AddRow("agent-123", "Test Agent", "owner-456", "TRUSTED", []byte(`{"key":"value"}`), time.Now(), time.Now())
				mock.ExpectQuery("SELECT (.+) FROM agents WHERE id").
					WithArgs("agent-123").
					WillReturnRows(rows)
			},
			wantErr: false,
			wantAgent: &Agent{
				ID:         "agent-123",
				Name:       "Test Agent",
				OwnerID:    "owner-456",
				TrustLevel: "TRUSTED",
			},
		},
		{
			name:    "agent not found",
			agentID: "nonexistent",
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT (.+) FROM agents WHERE id").
					WithArgs("nonexistent").
					WillReturnError(sql.ErrNoRows)
			},
			wantErr:   true,
			wantAgent: nil,
		},
		{
			name:    "database error",
			agentID: "agent-error",
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT (.+) FROM agents WHERE id").
					WithArgs("agent-error").
					WillReturnError(assert.AnError)
			},
			wantErr:   true,
			wantAgent: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			assert.NoError(t, err)
			defer db.Close()

			tt.mockSetup(mock)

			agent, err := GetAgent(db, tt.agentID)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, agent)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, agent)
				assert.Equal(t, tt.wantAgent.ID, agent.ID)
				assert.Equal(t, tt.wantAgent.Name, agent.Name)
				assert.Equal(t, tt.wantAgent.TrustLevel, agent.TrustLevel)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// TestGetPoliciesUnit tests GetPolicies with mock database
func TestGetPoliciesUnit(t *testing.T) {
	tests := []struct {
		name          string
		agentID       string
		mockSetup     func(sqlmock.Sqlmock)
		wantErr       bool
		wantPolicyLen int
	}{
		{
			name:    "successful policies retrieval",
			agentID: "agent-123",
			mockSetup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "agent_id", "resource_pattern", "action", "allow", "priority", "created_at", "updated_at"}).
					AddRow("policy-1", "agent-123", "/data/*", "READ", true, 100, time.Now(), time.Now()).
					AddRow("policy-2", "agent-123", "/config/*", "WRITE", false, 50, time.Now(), time.Now())
				mock.ExpectQuery("SELECT (.+) FROM policies WHERE agent_id").
					WithArgs("agent-123").
					WillReturnRows(rows)
			},
			wantErr:       false,
			wantPolicyLen: 2,
		},
		{
			name:    "no policies found",
			agentID: "agent-456",
			mockSetup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "agent_id", "resource_pattern", "action", "allow", "priority", "created_at", "updated_at"})
				mock.ExpectQuery("SELECT (.+) FROM policies WHERE agent_id").
					WithArgs("agent-456").
					WillReturnRows(rows)
			},
			wantErr:       false,
			wantPolicyLen: 0,
		},
		{
			name:    "database error",
			agentID: "agent-error",
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT (.+) FROM policies WHERE agent_id").
					WithArgs("agent-error").
					WillReturnError(assert.AnError)
			},
			wantErr:       true,
			wantPolicyLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			assert.NoError(t, err)
			defer db.Close()

			tt.mockSetup(mock)

			policies, err := GetPolicies(db, tt.agentID)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Len(t, policies, tt.wantPolicyLen)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// TestInsertAuditLogUnit tests InsertAuditLog with mock database
func TestInsertAuditLogUnit(t *testing.T) {
	tests := []struct {
		name      string
		agentID   *string
		action    string
		resource  string
		decision  string
		metadata  []byte
		mockSetup func(sqlmock.Sqlmock)
		wantErr   bool
	}{
		{
			name:     "successful audit log insertion",
			agentID:  stringPtr("agent-123"),
			action:   "READ",
			resource: "/data/file.txt",
			decision: "ALLOW",
			metadata: []byte(`{"user":"test"}`),
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec("INSERT INTO audit_log").
					WithArgs("agent-123", "READ", "/data/file.txt", "ALLOW", []byte(`{"user":"test"}`)).
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			wantErr: false,
		},
		{
			name:     "nil metadata defaults to empty JSON",
			agentID:  stringPtr("agent-456"),
			action:   "WRITE",
			resource: "/config/settings",
			decision: "DENY",
			metadata: nil,
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec("INSERT INTO audit_log").
					WithArgs("agent-456", "WRITE", "/config/settings", "DENY", []byte("{}")).
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			wantErr: false,
		},
		{
			name:     "invalid decision",
			agentID:  stringPtr("agent-789"),
			action:   "DELETE",
			resource: "/data/file",
			decision: "INVALID",
			metadata: nil,
			mockSetup: func(mock sqlmock.Sqlmock) {
				// No DB call expected
			},
			wantErr: true,
		},
		{
			name:     "null agent ID",
			agentID:  nil,
			action:   "READ",
			resource: "/public",
			decision: "ALLOW",
			metadata: nil,
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec("INSERT INTO audit_log").
					WithArgs(nil, "READ", "/public", "ALLOW", []byte("{}")).
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			assert.NoError(t, err)
			defer db.Close()

			tt.mockSetup(mock)

			err = InsertAuditLog(db, tt.agentID, tt.action, tt.resource, tt.decision, tt.metadata)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// Helper function to create string pointer
func stringPtr(s string) *string {
	return &s
}
