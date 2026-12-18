package observability

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kawach/mcp-gateway/internal/middleware/auth"
	"github.com/kawach/mcp-gateway/internal/redis"
	"github.com/sirupsen/logrus"
)

var rateLimitLog = logrus.New()

// RateLimitConfig holds rate limiting configuration
type RateLimitConfig struct {
	Limit  int64         // Maximum requests per window
	Window time.Duration // Time window for rate limiting
}

// Default rate limit configuration
var defaultRateLimitConfig = RateLimitConfig{
	Limit:  100,             // 100 requests
	Window: 1 * time.Minute, // per minute
}

// RateLimitMiddleware returns a Gin middleware that enforces rate limiting per agent
func RateLimitMiddleware(redisClient *redis.RedisClient) gin.HandlerFunc {
	return RateLimitMiddlewareWithConfig(redisClient, defaultRateLimitConfig)
}

// RateLimitMiddlewareWithConfig returns a Gin middleware with custom configuration
func RateLimitMiddlewareWithConfig(redisClient *redis.RedisClient, config RateLimitConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract agent from context (set by JWT middleware)
		agent, exists := auth.GetAgentFromContext(c)
		if !exists {
			// If no agent in context, skip rate limiting (let auth middleware handle it)
			c.Next()
			return
		}

		// Use agent ID as rate limit key
		rateLimitKey := agent.ID

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		// Check and increment rate limit counter
		count, err := redisClient.SetRateLimit(ctx, rateLimitKey, config.Limit, config.Window)
		if err != nil {
			rateLimitLog.WithError(err).Error("Rate limit check failed")
			// On error, allow request through (fail open)
			c.Next()
			return
		}

		// Set rate limit headers
		c.Header("X-RateLimit-Limit", strconv.FormatInt(config.Limit, 10))
		c.Header("X-RateLimit-Remaining", strconv.FormatInt(max(0, config.Limit-count), 10))
		c.Header("X-RateLimit-Reset", strconv.FormatInt(int64(config.Window.Seconds()), 10))

		// Check if rate limit exceeded
		if count > config.Limit {
			rateLimitLog.WithFields(logrus.Fields{
				"agent_id": agent.ID,
				"count":    count,
				"limit":    config.Limit,
			}).Warn("Rate limit exceeded")

			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":       "Rate limit exceeded",
				"limit":       config.Limit,
				"retry_after": int64(config.Window.Seconds()),
			})
			c.Abort()
			return
		}

		rateLimitLog.WithFields(logrus.Fields{
			"agent_id":  agent.ID,
			"count":     count,
			"remaining": config.Limit - count,
		}).Debug("Rate limit check passed")

		c.Next()
	}
}

// max returns the maximum of two int64 values
func max(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
