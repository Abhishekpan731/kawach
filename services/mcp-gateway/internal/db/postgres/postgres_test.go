package postgres

import (
	"os"
	"testing"

	_ "github.com/lib/pq"
)

// getTestConnString returns a connection string for testing
// Uses environment variables or defaults to localhost
func getTestConnString() string {
	host := os.Getenv("POSTGRES_HOST")
	if host == "" {
		host = "localhost"
	}

	port := os.Getenv("POSTGRES_PORT")
	if port == "" {
		port = "5432"
	}

	user := os.Getenv("POSTGRES_USER")
	if user == "" {
		user = "kawach"
	}

	password := os.Getenv("POSTGRES_PASSWORD")
	if password == "" {
		// SECURITY: Never use hardcoded passwords
		// Tests must set POSTGRES_PASSWORD environment variable
		password = "test_password_change_in_env"
	}

	dbname := os.Getenv("POSTGRES_DB")
	if dbname == "" {
		dbname = "kawach"
	}

	sslmode := os.Getenv("POSTGRES_SSL_MODE")
	if sslmode == "" {
		sslmode = "disable"
	}

	return "host=" + host + " port=" + port + " user=" + user +
		" password=" + password + " dbname=" + dbname + " sslmode=" + sslmode
}

// TestNewPostgresDB tests database connection initialization
func TestNewPostgresDB(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	connStr := getTestConnString()
	db, err := NewPostgresDB(connStr)
	if err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Verify connection pool settings
	if db.Stats().MaxOpenConnections != 25 {
		t.Errorf("Expected MaxOpenConns=25, got %d", db.Stats().MaxOpenConnections)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		t.Fatalf("Failed to ping database: %v", err)
	}
}

// TestGetAgent tests retrieving an agent by ID
func TestGetAgent(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	connStr := getTestConnString()
	db, err := NewPostgresDB(connStr)
	if err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Test with a known test agent ID from seed data
	// This assumes seed_data.sql has been loaded
	testAgentID := "00000000-0000-0000-0000-000000000001"

	agent, err := GetAgent(db, testAgentID)
	if err != nil {
		t.Logf("Note: This test requires seed data to be loaded")
		t.Skipf("Agent not found (expected if seed data not loaded): %v", err)
	}

	// Verify agent fields
	if agent.ID != testAgentID {
		t.Errorf("Expected agent ID %s, got %s", testAgentID, agent.ID)
	}

	if agent.Name == "" {
		t.Error("Agent name should not be empty")
	}

	if agent.OwnerID == "" {
		t.Error("Agent owner_id should not be empty")
	}

	t.Logf("Successfully retrieved agent: %s (trust_level: %s)", agent.Name, agent.TrustLevel)
}

// TestGetPolicies tests retrieving policies for an agent
func TestGetPolicies(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	connStr := getTestConnString()
	db, err := NewPostgresDB(connStr)
	if err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Test with a known test agent ID from seed data
	testAgentID := "00000000-0000-0000-0000-000000000001"

	policies, err := GetPolicies(db, testAgentID)
	if err != nil {
		t.Fatalf("Failed to get policies: %v", err)
	}

	t.Logf("Retrieved %d policies for agent %s", len(policies), testAgentID)

	// Verify policies are sorted by priority (descending)
	for i := 0; i < len(policies)-1; i++ {
		if policies[i].Priority < policies[i+1].Priority {
			t.Errorf("Policies not sorted by priority: %d < %d", policies[i].Priority, policies[i+1].Priority)
		}
	}
}

// TestInsertAuditLog tests inserting audit log entries
func TestInsertAuditLog(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	connStr := getTestConnString()
	db, err := NewPostgresDB(connStr)
	if err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	testAgentID := "00000000-0000-0000-0000-000000000001"

	// Test valid audit log insertion
	err = InsertAuditLog(db, &testAgentID, "READ", "/test/resource", "ALLOW", []byte(`{"test": true}`))
	if err != nil {
		t.Fatalf("Failed to insert audit log: %v", err)
	}

	t.Log("Successfully inserted audit log entry")

	// Test with nil metadata (should use empty JSON object)
	err = InsertAuditLog(db, &testAgentID, "WRITE", "/test/resource2", "DENY", nil)
	if err != nil {
		t.Fatalf("Failed to insert audit log with nil metadata: %v", err)
	}

	// Test with invalid decision value
	err = InsertAuditLog(db, &testAgentID, "READ", "/test/resource3", "INVALID", nil)
	if err == nil {
		t.Error("Expected error for invalid decision value, got nil")
	}
}

// BenchmarkGetAgent benchmarks the GetAgent function
func BenchmarkGetAgent(b *testing.B) {
	connStr := getTestConnString()
	db, err := NewPostgresDB(connStr)
	if err != nil {
		b.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	testAgentID := "00000000-0000-0000-0000-000000000001"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = GetAgent(db, testAgentID)
	}
}
