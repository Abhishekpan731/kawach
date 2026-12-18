package mcp

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kawach/mcp-gateway/internal/db/postgres"
	"github.com/kawach/mcp-gateway/internal/middleware/auth"
	"github.com/kawach/mcp-gateway/internal/middleware/observability"
	"github.com/kawach/mcp-gateway/internal/opa"
	"github.com/sirupsen/logrus"
)

var log = logrus.New()

// MCPHandler handles MCP requests with Auth -> OPA -> Tool Execution pipeline
type MCPHandler struct {
	database  *sql.DB
	opaClient *opa.Client
}

// MCPRequest represents the incoming MCP request body
type MCPRequest struct {
	AgentID    string                 `json:"agent_id" binding:"required"`
	Tool       string                 `json:"tool" binding:"required"`
	Resource   string                 `json:"resource" binding:"required"`
	Action     string                 `json:"action" binding:"required"`
	Parameters map[string]interface{} `json:"parameters"`
}

// MCPResponse represents the response returned to the client
type MCPResponse struct {
	Result     map[string]interface{} `json:"result"`
	Decision   string                 `json:"decision"`
	Violations []string               `json:"violations,omitempty"`
}

// NewMCPHandler creates a new MCP handler instance
func NewMCPHandler(database *sql.DB, opaClient *opa.Client) *MCPHandler {
	return &MCPHandler{
		database:  database,
		opaClient: opaClient,
	}
}

// HandleMCPRequest processes MCP requests through the Auth -> OPA -> Execute pipeline
// POST /api/v1/mcp/request
func (h *MCPHandler) HandleMCPRequest(c *gin.Context) {
	// Step 1: Extract agent from context (set by JWT middleware)
	agent, exists := auth.GetAgentFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Agent not found in context. Authentication required.",
		})
		return
	}

	// Parse request body
	var req MCPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
		})
		return
	}

	// Validate that request agent_id matches authenticated agent
	if req.AgentID != agent.ID {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Agent ID mismatch",
		})
		return
	}

	log.WithFields(logrus.Fields{
		"agent_id": agent.ID,
		"tool":     req.Tool,
		"resource": req.Resource,
		"action":   req.Action,
	}).Info("Processing MCP request")

	// Step 2: Load policies from database for agent
	policies, err := postgres.GetPolicies(h.database, agent.ID)
	if err != nil {
		log.WithError(err).Error("Failed to load policies")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to load policies",
		})
		return
	}

	log.WithField("policy_count", len(policies)).Debug("Policies loaded successfully")

	// Step 3: Evaluate with OPA (agent context + resource + action)
	opaInput := map[string]interface{}{
		"agent": map[string]interface{}{
			"id":          agent.ID,
			"trust_level": agent.TrustLevel,
		},
		"resource": map[string]interface{}{
			"path":           req.Resource,
			"security_level": "STANDARD", // Default security level
		},
		"action": req.Action,
	}

	allowRequest, violations, err := h.opaClient.Evaluate(opaInput)
	if err != nil {
		log.WithError(err).Error("OPA evaluation failed")

		// Log error in audit log
		metadata, marshalErr := json.Marshal(map[string]interface{}{
			"error": err.Error(),
			"tool":  req.Tool,
		})
		if marshalErr != nil {
			log.WithError(marshalErr).Warn("Failed to marshal audit metadata")
			metadata = []byte("{}")
		}
		if auditErr := postgres.InsertAuditLog(h.database, &agent.ID, req.Action, req.Resource, "ERROR", metadata); auditErr != nil {
			log.WithError(auditErr).Error("Failed to write ERROR audit log")
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Policy evaluation failed",
		})
		return
	}

	// Step 4: Handle DENY decision
	if !allowRequest {
		// Record OPA DENY metric
		observability.RecordOPADecision("DENY")
		log.WithFields(logrus.Fields{
			"agent_id":   agent.ID,
			"violations": violations,
		}).Warn("Request DENIED by policy")

		// Log audit DENY
		metadata, marshalErr := json.Marshal(map[string]interface{}{
			"tool":       req.Tool,
			"parameters": req.Parameters,
			"violations": violations,
		})
		if marshalErr != nil {
			log.WithError(marshalErr).Warn("Failed to marshal audit metadata")
			metadata = []byte("{}")
		}
		if auditErr := postgres.InsertAuditLog(h.database, &agent.ID, req.Action, req.Resource, "DENY", metadata); auditErr != nil {
			log.WithError(auditErr).Error("Failed to write DENY audit log")
		}

		c.JSON(http.StatusForbidden, MCPResponse{
			Result:     map[string]interface{}{},
			Decision:   "DENY",
			Violations: violations,
		})
		return
	}

	// Step 5: ALLOW - Execute tool (stub for now)
	// Record OPA ALLOW metric
	observability.RecordOPADecision("ALLOW")

	result := h.executeTool(req)

	log.WithFields(logrus.Fields{
		"agent_id": agent.ID,
		"tool":     req.Tool,
	}).Info("Request ALLOWED by policy, tool executed")

	// Log audit ALLOW
	metadata, marshalErr := json.Marshal(map[string]interface{}{
		"tool":       req.Tool,
		"parameters": req.Parameters,
		"result":     result,
	})
	if marshalErr != nil {
		log.WithError(marshalErr).Warn("Failed to marshal audit metadata")
		metadata = []byte("{}")
	}
	if auditErr := postgres.InsertAuditLog(h.database, &agent.ID, req.Action, req.Resource, "ALLOW", metadata); auditErr != nil {
		log.WithError(auditErr).Error("Failed to write ALLOW audit log")
	}

	// Return success response
	c.JSON(http.StatusOK, MCPResponse{
		Result:     result,
		Decision:   "ALLOW",
		Violations: []string{},
	})
}

// executeTool executes the requested tool with given parameters
// This is a stub implementation - will be replaced with actual tool execution
func (h *MCPHandler) executeTool(req MCPRequest) map[string]interface{} {
	log.WithFields(logrus.Fields{
		"tool":   req.Tool,
		"action": req.Action,
	}).Debug("Executing tool (stub)")

	// Stub implementation - returns mock result
	return map[string]interface{}{
		"status":  "executed",
		"tool":    req.Tool,
		"action":  req.Action,
		"message": "Tool execution stub - implementation pending",
	}
}
