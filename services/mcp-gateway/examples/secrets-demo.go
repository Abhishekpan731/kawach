package main

import (
	"context"
	"fmt"
	"os"

	"github.com/kawach/mcp-gateway/internal/config"
)

// Example demonstration of the Secrets Manager loader
func main() {
	ctx := context.Background()

	fmt.Println("=== Kawach Secrets Manager Demo ===")

	// Check if AWS is enabled
	useAWS := os.Getenv("USE_AWS")
	fmt.Printf("USE_AWS: %s\n", useAWS)

	if useAWS == "true" {
		fmt.Println("\n📦 Loading secrets from AWS Secrets Manager...")
		demoAWSSecretsManager(ctx)
	} else {
		fmt.Println("\n📄 Loading secrets from environment variables...")
		demoEnvironmentVariables(ctx)
	}
}

func demoAWSSecretsManager(ctx context.Context) {
	endpoint := os.Getenv("AWS_ENDPOINT")
	region := getEnvOrDefault("AWS_REGION", "us-east-1")
	secretName := getEnvOrDefault("AWS_SECRET_NAME", "kawach/gateway/secrets")

	fmt.Printf("  AWS_ENDPOINT: %s\n", endpoint)
	fmt.Printf("  AWS_REGION: %s\n", region)
	fmt.Printf("  AWS_SECRET_NAME: %s\n\n", secretName)

	// Create secrets loader
	loader, err := config.NewSecretsLoader(endpoint, region, secretName)
	if err != nil {
		fmt.Printf("❌ Failed to create secrets loader: %v\n", err)
		return
	}

	fmt.Println("✅ Secrets loader created successfully")

	// Load all secrets
	fmt.Println("Loading all secrets...")
	secrets, err := loader.LoadSecrets(ctx)
	if err != nil {
		fmt.Printf("❌ Failed to load secrets: %v\n", err)
		return
	}

	fmt.Printf("✅ Loaded %d secrets:\n", len(secrets))
	for key := range secrets {
		fmt.Printf("  - %s: [REDACTED]\n", key)
	}

	// Load JWT secret
	fmt.Println("\nLoading JWT_SECRET...")
	jwtSecret, err := loader.GetJWTSecret(ctx)
	if err != nil {
		fmt.Printf("❌ Failed to load JWT_SECRET: %v\n", err)
		return
	}

	fmt.Printf("✅ JWT_SECRET loaded (length: %d)\n", len(jwtSecret))

	// Load Database URL
	fmt.Println("\nLoading DATABASE_URL...")
	dbURL, err := loader.GetDatabaseURL(ctx)
	if err != nil {
		fmt.Printf("❌ Failed to load DATABASE_URL: %v\n", err)
		return
	}

	fmt.Printf("✅ DATABASE_URL loaded: %s\n", maskConnectionString(dbURL))

	fmt.Println("\n🎉 All secrets loaded successfully from AWS Secrets Manager!")
}

func demoEnvironmentVariables(ctx context.Context) {
	// Create loader (will use fallback)
	loader, err := config.NewSecretsLoader("", "us-east-1", "dummy-secret")
	if err != nil {
		fmt.Printf("❌ Failed to create secrets loader: %v\n", err)
		return
	}

	fmt.Println("✅ Secrets loader created (will use environment fallback)")

	// Load JWT secret from environment
	fmt.Println("Loading JWT_SECRET from environment...")
	jwtSecret, err := loader.GetJWTSecret(ctx)
	if err != nil {
		fmt.Printf("❌ Failed to load JWT_SECRET: %v\n", err)
		fmt.Println("  Make sure JWT_SECRET is set in your environment")
		return
	}

	fmt.Printf("✅ JWT_SECRET loaded from environment (length: %d)\n", len(jwtSecret))

	// Load Database URL from environment
	fmt.Println("\nLoading DATABASE_URL from environment...")
	dbURL, err := loader.GetDatabaseURL(ctx)
	if err != nil {
		fmt.Printf("❌ Failed to load DATABASE_URL: %v\n", err)
		fmt.Println("  Make sure DATABASE_URL is set in your environment")
		return
	}

	fmt.Printf("✅ DATABASE_URL loaded from environment: %s\n", maskConnectionString(dbURL))

	fmt.Println("\n🎉 All secrets loaded successfully from environment variables!")
}

// Helper function to get environment variable with default value
func getEnvOrDefault(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// Helper function to mask sensitive parts of connection strings
func maskConnectionString(connStr string) string {
	if len(connStr) < 20 {
		return "[REDACTED]"
	}
	// Show first 10 chars and last 10 chars
	return connStr[:10] + "..." + connStr[len(connStr)-10:]
}
