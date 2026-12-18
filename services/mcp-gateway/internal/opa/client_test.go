package opa

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestEvaluate tests OPA policy evaluation
func TestEvaluate(t *testing.T) {
	tests := []struct {
		name           string
		input          map[string]interface{}
		mockResponse   PolicyResponse
		mockStatusCode int
		wantAllow      bool
		wantViolations []string
		wantErr        bool
	}{
		{
			name: "allow request with no violations",
			input: map[string]interface{}{
				"agent": map[string]interface{}{
					"id":          "agent-123",
					"trust_level": "TRUSTED",
				},
				"resource": map[string]interface{}{
					"path":           "/data/public",
					"security_level": "PUBLIC",
				},
				"action": "READ",
			},
			mockResponse: PolicyResponse{
				Result: PolicyResult{
					AllowRequest: true,
					Violations:   []Violation{},
				},
			},
			mockStatusCode: http.StatusOK,
			wantAllow:      true,
			wantViolations: nil,
			wantErr:        false,
		},
		{
			name: "deny request with violations",
			input: map[string]interface{}{
				"agent": map[string]interface{}{
					"id":          "agent-456",
					"trust_level": "UNTRUSTED",
				},
				"resource": map[string]interface{}{
					"path":           "/data/sensitive",
					"security_level": "CONFIDENTIAL",
				},
				"action": "WRITE",
			},
			mockResponse: PolicyResponse{
				Result: PolicyResult{
					AllowRequest: false,
					Violations: []Violation{
						{Type: "TRUST_LEVEL", Message: "Agent trust level insufficient"},
						{Type: "RESOURCE_ACCESS", Message: "Cannot write to confidential resources"},
					},
				},
			},
			mockStatusCode: http.StatusOK,
			wantAllow:      false,
			wantViolations: []string{
				"Agent trust level insufficient",
				"Cannot write to confidential resources",
			},
			wantErr: false,
		},
		{
			name: "OPA server error",
			input: map[string]interface{}{
				"agent": map[string]interface{}{
					"id": "agent-789",
				},
			},
			mockResponse:   PolicyResponse{},
			mockStatusCode: http.StatusInternalServerError,
			wantAllow:      false,
			wantViolations: nil,
			wantErr:        true,
		},
		{
			name: "malformed response",
			input: map[string]interface{}{
				"agent": map[string]interface{}{
					"id": "agent-999",
				},
			},
			mockResponse:   PolicyResponse{},
			mockStatusCode: http.StatusOK,
			wantAllow:      false,
			wantViolations: nil,
			wantErr:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create mock OPA server
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "POST", r.Method)
				assert.Equal(t, "/v1/data/fides/base/allow_request", r.URL.Path)
				assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

				w.WriteHeader(tt.mockStatusCode)
				if tt.mockStatusCode == http.StatusOK && tt.name != "malformed response" {
					json.NewEncoder(w).Encode(tt.mockResponse)
				} else if tt.name == "malformed response" {
					w.Write([]byte("invalid json"))
				}
			}))
			defer server.Close()

			// Create client with mock server URL
			client := NewClient(server.URL)

			// Execute test
			allow, violations, err := client.Evaluate(tt.input)

			// Assertions
			if tt.wantErr {
				assert.Error(t, err)
			} else if tt.name == "malformed response" {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantAllow, allow)
				assert.Equal(t, tt.wantViolations, violations)
			}
		})
	}
}

// TestNewClient tests OPA client creation
func TestNewClient(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
	}{
		{
			name:    "valid URL",
			baseURL: "http://localhost:8181",
		},
		{
			name:    "custom URL",
			baseURL: "https://opa.example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := NewClient(tt.baseURL)
			assert.NotNil(t, client)
			assert.Equal(t, tt.baseURL, client.baseURL)
			assert.NotNil(t, client.httpClient)
			assert.NotNil(t, client.logger)
		})
	}
}

// TestEvaluateNetworkError tests network error handling
func TestEvaluateNetworkError(t *testing.T) {
	// Create client with invalid URL to trigger network error
	client := NewClient("http://invalid-host-that-does-not-exist:9999")

	input := map[string]interface{}{
		"agent": map[string]interface{}{
			"id": "test-agent",
		},
	}

	allow, violations, err := client.Evaluate(input)

	assert.Error(t, err)
	assert.False(t, allow)
	assert.Nil(t, violations)
}

// TestEvaluateEmptyInput tests evaluation with empty input
func TestEvaluateEmptyInput(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(PolicyResponse{
			Result: PolicyResult{
				AllowRequest: false,
				Violations: []Violation{
					{Type: "VALIDATION", Message: "Empty input provided"},
				},
			},
		})
	}))
	defer server.Close()

	client := NewClient(server.URL)
	allow, violations, err := client.Evaluate(map[string]interface{}{})

	assert.NoError(t, err)
	assert.False(t, allow)
	assert.Len(t, violations, 1)
	assert.Equal(t, "Empty input provided", violations[0])
}

// TestEvaluateNullViolations tests response with null violations
func TestEvaluateNullViolations(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(PolicyResponse{
			Result: PolicyResult{
				AllowRequest: true,
				Violations:   nil,
			},
		})
	}))
	defer server.Close()

	client := NewClient(server.URL)
	allow, violations, err := client.Evaluate(map[string]interface{}{
		"agent": map[string]interface{}{"id": "test"},
	})

	assert.NoError(t, err)
	assert.True(t, allow)
	assert.Empty(t, violations)
}

// BenchmarkEvaluate benchmarks policy evaluation
func BenchmarkEvaluate(b *testing.B) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(PolicyResponse{
			Result: PolicyResult{
				AllowRequest: true,
				Violations:   []Violation{},
			},
		})
	}))
	defer server.Close()

	client := NewClient(server.URL)
	input := map[string]interface{}{
		"agent": map[string]interface{}{
			"id":          "agent-123",
			"trust_level": "TRUSTED",
		},
		"resource": map[string]interface{}{
			"path": "/data/public",
		},
		"action": "READ",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		client.Evaluate(input)
	}
}
