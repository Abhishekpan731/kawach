// Package opa provides HTTP client for Open Policy Agent (OPA) integration
// Task: GW-007
// Purpose: Enable FIDES policy evaluation for MCP Gateway
package opa

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/sirupsen/logrus"
)

// Client represents an OPA HTTP client for policy evaluation
type Client struct {
	baseURL    string
	httpClient *http.Client
	logger     *logrus.Logger
}

// PolicyInput represents the input structure for OPA policy evaluation
type PolicyInput struct {
	Agent    AgentContext    `json:"agent"`
	Resource ResourceContext `json:"resource"`
	Action   string          `json:"action"`
}

// AgentContext contains agent-specific information for policy evaluation
type AgentContext struct {
	ID         string `json:"id"`
	TrustLevel string `json:"trust_level"`
}

// ResourceContext contains resource-specific information for policy evaluation
type ResourceContext struct {
	Path          string `json:"path"`
	SecurityLevel string `json:"security_level"`
}

// PolicyResponse represents the OPA policy evaluation response
type PolicyResponse struct {
	Result PolicyResult `json:"result"`
}

// PolicyResult contains the policy decision and any violations
type PolicyResult struct {
	AllowRequest bool        `json:"allow_request"`
	Violations   []Violation `json:"violations"`
}

// Violation represents a policy violation
type Violation struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// NewClient creates a new OPA client with the given base URL
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		logger: logrus.New(),
	}
}

// Evaluate sends a policy evaluation request to OPA and returns the decision
// Returns: (allow bool, violations []string, error)
func (c *Client) Evaluate(input map[string]interface{}) (bool, []string, error) {
	// Construct OPA request payload
	requestPayload := map[string]interface{}{
		"input": input,
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(requestPayload)
	if err != nil {
		c.logger.WithError(err).Error("Failed to marshal OPA request")
		return false, nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Build request URL
	url := fmt.Sprintf("%s/v1/data/fides/base/allow_request", c.baseURL)
	c.logger.WithFields(logrus.Fields{
		"url":   url,
		"input": input,
	}).Debug("Sending OPA policy evaluation request")

	// Create HTTP request
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		c.logger.WithError(err).Error("Failed to create HTTP request")
		return false, nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	// Execute request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.logger.WithError(err).Error("OPA request failed")
		return false, nil, fmt.Errorf("network error: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.logger.WithError(err).Error("Failed to read OPA response")
		return false, nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Check HTTP status
	if resp.StatusCode != http.StatusOK {
		c.logger.WithFields(logrus.Fields{
			"status_code": resp.StatusCode,
			"body":        string(body),
		}).Error("OPA returned non-200 status")
		return false, nil, fmt.Errorf("OPA returned status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var opaResponse PolicyResponse
	if err := json.Unmarshal(body, &opaResponse); err != nil {
		c.logger.WithError(err).WithField("body", string(body)).Error("Failed to parse OPA response")
		return false, nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Extract violations as string slice
	var violationMessages []string
	for _, v := range opaResponse.Result.Violations {
		violationMessages = append(violationMessages, v.Message)
	}

	c.logger.WithFields(logrus.Fields{
		"allow":      opaResponse.Result.AllowRequest,
		"violations": violationMessages,
	}).Info("OPA policy evaluation completed")

	return opaResponse.Result.AllowRequest, violationMessages, nil
}
