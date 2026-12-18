package audit

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

var log = logrus.New()

// S3Writer handles writing audit logs to S3
type S3Writer struct {
	client *s3.Client
	bucket string
	logger *logrus.Logger
}

// AuditLogEntry represents the JSON structure written to S3
type AuditLogEntry struct {
	AgentID    string    `json:"agent_id"`
	Decision   string    `json:"decision"`
	Tool       string    `json:"tool"`
	Parameters string    `json:"parameters"`
	Violations string    `json:"violations"`
	Timestamp  time.Time `json:"timestamp"`
}

// NewS3Writer creates a new S3Writer with the given configuration
// For LocalStack, use credentials "test"/"test" and custom endpoint
func NewS3Writer(endpoint, region, bucket string) (*S3Writer, error) {
	log.Info("Initializing S3 audit writer")

	ctx := context.Background()

	// Build AWS config options
	var configOptions []func(*config.LoadOptions) error

	// Set region
	if region != "" {
		configOptions = append(configOptions, config.WithRegion(region))
	}

	// Use static credentials for LocalStack
	configOptions = append(configOptions, config.WithCredentialsProvider(
		credentials.NewStaticCredentialsProvider("test", "test", ""),
	))

	// Load AWS config
	cfg, err := config.LoadDefaultConfig(ctx, configOptions...)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	// Create S3 client with custom endpoint if AWS_ENDPOINT is set
	s3Client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		if endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
			o.UsePathStyle = true // Required for LocalStack
		}
	})

	log.WithFields(logrus.Fields{
		"endpoint": endpoint,
		"region":   region,
		"bucket":   bucket,
	}).Info("S3 audit writer initialized")

	return &S3Writer{
		client: s3Client,
		bucket: bucket,
		logger: log,
	}, nil
}

// WriteAuditLog writes an audit log entry to S3
// Key format: audit-logs/YYYY/MM/DD/HH/{uuid}.json
// Returns error if S3 write fails, but this is non-blocking (DB is primary)
func (w *S3Writer) WriteAuditLog(ctx context.Context, agentID, decision, tool, params, violations string) error {
	// Check USE_AWS feature flag
	if os.Getenv("USE_AWS") != "true" {
		w.logger.Debug("S3 audit logging disabled (USE_AWS != true)")
		return nil
	}

	// Create audit log entry
	entry := AuditLogEntry{
		AgentID:    agentID,
		Decision:   decision,
		Tool:       tool,
		Parameters: params,
		Violations: violations,
		Timestamp:  time.Now().UTC(),
	}

	// Marshal to JSON
	data, err := json.Marshal(entry)
	if err != nil {
		// Log error but don't block (DB is primary)
		w.logger.WithError(err).Error("Failed to marshal audit log to JSON")
		return fmt.Errorf("failed to marshal audit log: %w", err)
	}

	// Generate S3 key with timestamp hierarchy
	now := time.Now().UTC()
	key := fmt.Sprintf("audit-logs/%04d/%02d/%02d/%02d/%s.json",
		now.Year(), now.Month(), now.Day(), now.Hour(), uuid.New().String())

	// Put object to S3
	_, err = w.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(w.bucket),
		Key:         aws.String(key),
		Body:        bytes.NewReader(data),
		ContentType: aws.String("application/json"),
	})

	if err != nil {
		// Log error but don't block (DB is primary, S3 is secondary)
		w.logger.WithFields(logrus.Fields{
			"key":    key,
			"bucket": w.bucket,
			"error":  err,
		}).Error("Failed to write audit log to S3 (fallback to DB only)")
		return fmt.Errorf("failed to write to S3: %w", err)
	}

	w.logger.WithFields(logrus.Fields{
		"key":      key,
		"bucket":   w.bucket,
		"agent_id": agentID,
		"decision": decision,
	}).Info("Audit log written to S3")

	return nil
}
