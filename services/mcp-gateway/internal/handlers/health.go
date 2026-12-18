package handlers

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// HealthHandler manages health check endpoints for Kubernetes probes
type HealthHandler struct {
	db        *sql.DB
	redis     *redis.Client
	startTime time.Time
}

// NewHealthHandler creates a new health check handler instance
func NewHealthHandler(db *sql.DB, redis *redis.Client) *HealthHandler {
	return &HealthHandler{
		db:        db,
		redis:     redis,
		startTime: time.Now(),
	}
}

// HealthResponse represents the health check response structure
type HealthResponse struct {
	Status     string                     `json:"status"`
	Components map[string]ComponentStatus `json:"components,omitempty"`
	Uptime     string                     `json:"uptime,omitempty"`
}

// ComponentStatus represents the health status of a component
type ComponentStatus struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
	Latency string `json:"latency,omitempty"`
}

// Live handles the liveness probe endpoint
// GET /health/live - Always returns 200 OK if server is running
func (h *HealthHandler) Live(c *gin.Context) {
	c.JSON(http.StatusOK, HealthResponse{
		Status: "ok",
	})
}

// Ready handles the readiness probe endpoint
// GET /health/ready - Returns 200 when dependencies are healthy, 503 otherwise
func (h *HealthHandler) Ready(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	dbHealthy := h.checkDatabase(ctx)
	redisHealthy := h.checkRedis(ctx)

	if dbHealthy && redisHealthy {
		c.JSON(http.StatusOK, HealthResponse{
			Status: "ok",
		})
	} else {
		c.JSON(http.StatusServiceUnavailable, HealthResponse{
			Status: "down",
		})
	}
}

// Status handles the detailed status endpoint
// GET /health/status - Returns detailed health information with component-level checks
func (h *HealthHandler) Status(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	components := make(map[string]ComponentStatus)

	// Check database health
	dbStatus := h.getDatabaseStatus(ctx)
	components["database"] = dbStatus

	// Check Redis health
	redisStatus := h.getRedisStatus(ctx)
	components["redis"] = redisStatus

	// Determine overall status
	overallStatus := "ok"
	if dbStatus.Status == "down" || redisStatus.Status == "down" {
		overallStatus = "down"
	} else if dbStatus.Status == "degraded" || redisStatus.Status == "degraded" {
		overallStatus = "degraded"
	}

	// Calculate uptime
	uptime := time.Since(h.startTime).Round(time.Second).String()

	statusCode := http.StatusOK
	if overallStatus == "down" {
		statusCode = http.StatusServiceUnavailable
	}

	c.JSON(statusCode, HealthResponse{
		Status:     overallStatus,
		Components: components,
		Uptime:     uptime,
	})
}

// checkDatabase performs a simple database connectivity check
func (h *HealthHandler) checkDatabase(ctx context.Context) bool {
	if h.db == nil {
		return false
	}
	err := h.db.PingContext(ctx)
	return err == nil
}

// checkRedis performs a simple Redis connectivity check
func (h *HealthHandler) checkRedis(ctx context.Context) bool {
	if h.redis == nil {
		return false
	}
	err := h.redis.Ping(ctx).Err()
	return err == nil
}

// getDatabaseStatus returns detailed database health status
func (h *HealthHandler) getDatabaseStatus(ctx context.Context) ComponentStatus {
	if h.db == nil {
		return ComponentStatus{
			Status:  "down",
			Message: "database not initialized",
		}
	}

	start := time.Now()
	err := h.db.PingContext(ctx)
	latency := time.Since(start)

	if err != nil {
		return ComponentStatus{
			Status:  "down",
			Message: err.Error(),
			Latency: latency.Round(time.Millisecond).String(),
		}
	}

	return ComponentStatus{
		Status:  "ok",
		Latency: latency.Round(time.Millisecond).String(),
	}
}

// getRedisStatus returns detailed Redis health status
func (h *HealthHandler) getRedisStatus(ctx context.Context) ComponentStatus {
	if h.redis == nil {
		return ComponentStatus{
			Status:  "down",
			Message: "redis not initialized",
		}
	}

	start := time.Now()
	err := h.redis.Ping(ctx).Err()
	latency := time.Since(start)

	if err != nil {
		return ComponentStatus{
			Status:  "down",
			Message: err.Error(),
			Latency: latency.Round(time.Millisecond).String(),
		}
	}

	return ComponentStatus{
		Status:  "ok",
		Latency: latency.Round(time.Millisecond).String(),
	}
}
