package config

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewSecretsLoader(t *testing.T) {
	tests := []struct {
		name       string
		endpoint   string
		region     string
		secretName string
		wantErr    bool
	}{
		{
			name:       "valid configuration",
			endpoint:   "",
			region:     "us-east-1",
			secretName: "test-secret",
			wantErr:    false,
		},
		{
			name:       "valid configuration with LocalStack endpoint",
			endpoint:   "http://localhost:4566",
			region:     "us-east-1",
			secretName: "test-secret",
			wantErr:    false,
		},
		{
			name:       "default region",
			endpoint:   "",
			region:     "",
			secretName: "test-secret",
			wantErr:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			loader, err := NewSecretsLoader(tt.endpoint, tt.region, tt.secretName)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, loader)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, loader)
				assert.NotNil(t, loader.client)
				assert.Equal(t, tt.secretName, loader.secretName)
			}
		})
	}
}

func TestGetJWTSecret_Fallback(t *testing.T) {
	// Save original environment
	originalUseAWS := os.Getenv("USE_AWS")
	originalJWTSecret := os.Getenv("JWT_SECRET")
	defer func() {
		os.Setenv("USE_AWS", originalUseAWS)
		os.Setenv("JWT_SECRET", originalJWTSecret)
	}()

	tests := []struct {
		name      string
		useAWS    string
		jwtSecret string
		wantErr   bool
		wantValue string
	}{
		{
			name:      "fallback to environment variable",
			useAWS:    "false",
			jwtSecret: "test-jwt-secret",
			wantErr:   false,
			wantValue: "test-jwt-secret",
		},
		{
			name:      "missing JWT_SECRET in environment",
			useAWS:    "false",
			jwtSecret: "",
			wantErr:   true,
			wantValue: "",
		},
		{
			name:      "USE_AWS not set defaults to fallback",
			useAWS:    "",
			jwtSecret: "fallback-secret",
			wantErr:   false,
			wantValue: "fallback-secret",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os.Setenv("USE_AWS", tt.useAWS)
			os.Setenv("JWT_SECRET", tt.jwtSecret)

			loader, err := NewSecretsLoader("", "us-east-1", "test-secret")
			require.NoError(t, err)

			ctx := context.Background()
			secret, err := loader.GetJWTSecret(ctx)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Empty(t, secret)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantValue, secret)
			}
		})
	}
}

func TestGetDatabaseURL_Fallback(t *testing.T) {
	// Save original environment
	originalUseAWS := os.Getenv("USE_AWS")
	originalDatabaseURL := os.Getenv("DATABASE_URL")
	defer func() {
		os.Setenv("USE_AWS", originalUseAWS)
		os.Setenv("DATABASE_URL", originalDatabaseURL)
	}()

	tests := []struct {
		name        string
		useAWS      string
		databaseURL string
		wantErr     bool
		wantValue   string
	}{
		{
			name:        "fallback to environment variable",
			useAWS:      "false",
			databaseURL: "postgres://localhost:5432/test",
			wantErr:     false,
			wantValue:   "postgres://localhost:5432/test",
		},
		{
			name:        "missing DATABASE_URL in environment",
			useAWS:      "false",
			databaseURL: "",
			wantErr:     true,
			wantValue:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os.Setenv("USE_AWS", tt.useAWS)
			os.Setenv("DATABASE_URL", tt.databaseURL)

			loader, err := NewSecretsLoader("", "us-east-1", "test-secret")
			require.NoError(t, err)

			ctx := context.Background()
			dbURL, err := loader.GetDatabaseURL(ctx)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Empty(t, dbURL)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantValue, dbURL)
			}
		})
	}
}
