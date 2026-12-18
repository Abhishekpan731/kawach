package observability

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// httpRequestsTotal counts the total number of HTTP requests
	httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests processed by the gateway",
		},
		[]string{"method", "path", "status"},
	)

	// httpRequestDuration measures the duration of HTTP requests in seconds
	httpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests in seconds",
			Buckets: prometheus.DefBuckets, // Default buckets: 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10
		},
		[]string{"method", "path"},
	)

	// opaPolicyEvaluationsTotal counts OPA policy evaluations
	opaPolicyEvaluationsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "opa_policy_evaluations_total",
			Help: "Total number of OPA policy evaluations",
		},
		[]string{"decision"}, // ALLOW or DENY
	)

	// dbQueryDuration measures database query duration in seconds
	dbQueryDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "db_query_duration_seconds",
			Help:    "Duration of database queries in seconds",
			Buckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0},
		},
		[]string{"operation"},
	)

	// activeConnections tracks the number of active connections
	activeConnections = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "active_connections",
			Help: "Number of active connections to the gateway",
		},
	)
)

// PrometheusMiddleware returns a Gin middleware that records Prometheus metrics
// for each HTTP request processed by the gateway
func PrometheusMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip metrics endpoint to avoid self-measurement
		if c.Request.URL.Path == "/metrics" {
			c.Next()
			return
		}

		// Increment active connections
		activeConnections.Inc()
		defer activeConnections.Dec()

		// Record start time
		start := time.Now()

		// Process request
		c.Next()

		// Calculate request duration
		duration := time.Since(start).Seconds()

		// Get request details
		method := c.Request.Method
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}
		status := strconv.Itoa(c.Writer.Status())

		// Record metrics
		httpRequestsTotal.WithLabelValues(method, path, status).Inc()
		httpRequestDuration.WithLabelValues(method, path).Observe(duration)
	}
}

// RecordOPADecision records an OPA policy evaluation decision
func RecordOPADecision(decision string) {
	opaPolicyEvaluationsTotal.WithLabelValues(decision).Inc()
}

// RecordDBQuery records a database query duration
func RecordDBQuery(operation string, duration time.Duration) {
	dbQueryDuration.WithLabelValues(operation).Observe(duration.Seconds())
}

// GetActiveConnections returns the current number of active connections
func GetActiveConnections() float64 {
	// This is a helper function for testing purposes
	// In production, Prometheus will scrape the gauge directly
	return 0 // Placeholder - actual value managed by Prometheus
}
