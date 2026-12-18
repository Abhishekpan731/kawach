package audit

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"

	"github.com/kawach/mcp-gateway/internal/db/postgres"
	"github.com/sirupsen/logrus"
)

// DualWriteAuditLog demonstrates dual-writing audit logs to PostgreSQL (primary) and S3 (secondary)
// PostgreSQL is the source of truth; S3 provides long-term archival and analytics
func DualWriteAuditLog(
	pgDB *sql.DB,
	s3Writer *S3Writer,
	agentID, tool, decision string,
	params map[string]interface{},
	violations []string,
) error {
	log := logrus.New()
	ctx := context.Background()

	// 1. Marshal parameters to JSON for storage
	paramsJSON, err := json.Marshal(params)
	if err != nil {
		return fmt.Errorf("failed to marshal parameters: %w", err)
	}

	// 2. Marshal violations to JSON
	violationsJSON, err := json.Marshal(violations)
	if err != nil {
		return fmt.Errorf("failed to marshal violations: %w", err)
	}

	// 3. Write to PostgreSQL (PRIMARY - blocking, must succeed)
	metadata := map[string]interface{}{
		"tool":       tool,
		"params":     params,
		"violations": violations,
	}
	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	err = postgres.InsertAuditLog(pgDB, &agentID, tool, fmt.Sprintf("%v", params), decision, metadataJSON)
	if err != nil {
		log.WithError(err).Error("Failed to write audit log to PostgreSQL")
		return fmt.Errorf("failed to write to PostgreSQL: %w", err)
	}

	log.WithFields(logrus.Fields{
		"agent_id": agentID,
		"tool":     tool,
		"decision": decision,
	}).Info("Audit log written to PostgreSQL")

	// 4. Write to S3 (SECONDARY - non-blocking, best-effort)
	if s3Writer != nil {
		err = s3Writer.WriteAuditLog(
			ctx,
			agentID,
			decision,
			tool,
			string(paramsJSON),
			string(violationsJSON),
		)
		if err != nil {
			// Log error but don't fail the request - DB is source of truth
			log.WithError(err).Warn("Failed to write audit log to S3 (continuing with DB-only)")
		} else {
			log.Info("Audit log successfully written to both PostgreSQL and S3")
		}
	}

	return nil
}

// Example demonstrates how to use the dual-write audit logger
func Example() {
	// Initialize PostgreSQL connection
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		connStr = "postgres://kawach:kawach_dev_password@localhost:5432/kawach?sslmode=disable"
	}

	pgDB, err := postgres.NewPostgresDB(connStr)
	if err != nil {
		logrus.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}
	defer pgDB.Close()

	// Initialize S3 writer (optional - controlled by USE_AWS env var)
	var s3Writer *S3Writer
	if os.Getenv("USE_AWS") == "true" {
		endpoint := os.Getenv("AWS_ENDPOINT")
		if endpoint == "" {
			endpoint = "http://localhost:4566" // LocalStack default
		}

		region := os.Getenv("AWS_REGION")
		if region == "" {
			region = "us-east-1"
		}

		bucket := os.Getenv("AUDIT_BUCKET")
		if bucket == "" {
			bucket = "audit-logs"
		}

		s3Writer, err = NewS3Writer(endpoint, region, bucket)
		if err != nil {
			logrus.Warnf("Failed to initialize S3 writer: %v (continuing with PostgreSQL-only)", err)
		}
	}

	// Example: Log a policy decision
	err = DualWriteAuditLog(
		pgDB,
		s3Writer,
		"agent-123",
		"read_file",
		"DENY",
		map[string]interface{}{
			"path": "/etc/passwd",
			"mode": "read",
		},
		[]string{"Unauthorized file access", "Sensitive file pattern"},
	)

	if err != nil {
		logrus.Errorf("Failed to write audit log: %v", err)
	}

	logrus.Info("Audit log example completed")
}
