package config

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

// SecretsLoader handles loading secrets from AWS Secrets Manager
type SecretsLoader struct {
	client     *secretsmanager.Client
	secretName string
}

// NewSecretsLoader creates a new secrets loader with optional LocalStack support
// endpoint: Custom endpoint URL (e.g., http://localhost:4566 for LocalStack)
// region: AWS region (e.g., us-east-1)
// secretName: Name of the secret in Secrets Manager
func NewSecretsLoader(endpoint, region, secretName string) (*SecretsLoader, error) {
	if region == "" {
		region = "us-east-1"
	}

	// Build AWS config options
	configOpts := []func(*config.LoadOptions) error{
		config.WithRegion(region),
	}

	// Use custom endpoint if AWS_ENDPOINT is set (LocalStack)
	if endpoint != "" {
		configOpts = append(configOpts, config.WithEndpointResolverWithOptions(
			aws.EndpointResolverWithOptionsFunc(
				func(service, region string, options ...interface{}) (aws.Endpoint, error) {
					return aws.Endpoint{
						URL:           endpoint,
						SigningRegion: region,
					}, nil
				},
			),
		))

		// Use static credentials for LocalStack
		configOpts = append(configOpts, config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider("test", "test", ""),
		))
	}

	cfg, err := config.LoadDefaultConfig(context.Background(), configOpts...)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	client := secretsmanager.NewFromConfig(cfg)

	return &SecretsLoader{
		client:     client,
		secretName: secretName,
	}, nil
}

// LoadSecrets retrieves secrets from AWS Secrets Manager and returns them as a map
func (s *SecretsLoader) LoadSecrets(ctx context.Context) (map[string]string, error) {
	input := &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(s.secretName),
	}

	result, err := s.client.GetSecretValue(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to get secret value: %w", err)
	}

	if result.SecretString == nil {
		return nil, fmt.Errorf("secret string is nil")
	}

	// Parse JSON response
	var secrets map[string]string
	if err := json.Unmarshal([]byte(*result.SecretString), &secrets); err != nil {
		return nil, fmt.Errorf("failed to parse secret JSON: %w", err)
	}

	return secrets, nil
}

// GetJWTSecret retrieves the JWT_SECRET from Secrets Manager
// Falls back to environment variable if AWS is disabled
func (s *SecretsLoader) GetJWTSecret(ctx context.Context) (string, error) {
	// Check if AWS is disabled via USE_AWS environment variable
	useAWS := os.Getenv("USE_AWS")
	if useAWS != "true" {
		// Fallback to environment variable
		jwtSecret := os.Getenv("JWT_SECRET")
		if jwtSecret == "" {
			return "", fmt.Errorf("JWT_SECRET not found in environment")
		}
		return jwtSecret, nil
	}

	// Load secrets from AWS Secrets Manager
	secrets, err := s.LoadSecrets(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to load secrets from AWS: %w", err)
	}

	jwtSecret, ok := secrets["JWT_SECRET"]
	if !ok {
		return "", fmt.Errorf("JWT_SECRET not found in secrets")
	}

	if jwtSecret == "" {
		return "", fmt.Errorf("JWT_SECRET is empty")
	}

	return jwtSecret, nil
}

// GetDatabaseURL retrieves the DATABASE_URL from Secrets Manager
// Falls back to environment variables if AWS is disabled
func (s *SecretsLoader) GetDatabaseURL(ctx context.Context) (string, error) {
	useAWS := os.Getenv("USE_AWS")
	if useAWS != "true" {
		// Fallback to environment variable
		dbURL := os.Getenv("DATABASE_URL")
		if dbURL == "" {
			return "", fmt.Errorf("DATABASE_URL not found in environment")
		}
		return dbURL, nil
	}

	secrets, err := s.LoadSecrets(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to load secrets from AWS: %w", err)
	}

	dbURL, ok := secrets["DATABASE_URL"]
	if !ok {
		return "", fmt.Errorf("DATABASE_URL not found in secrets")
	}

	if dbURL == "" {
		return "", fmt.Errorf("DATABASE_URL is empty")
	}

	return dbURL, nil
}
