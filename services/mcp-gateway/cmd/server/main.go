package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kawach/mcp-gateway/internal/config"
	"github.com/kawach/mcp-gateway/internal/db/postgres"
	"github.com/kawach/mcp-gateway/internal/handlers/mcp"
	"github.com/kawach/mcp-gateway/internal/middleware/auth"
	"github.com/kawach/mcp-gateway/internal/middleware/observability"
	"github.com/kawach/mcp-gateway/internal/opa"
	"github.com/kawach/mcp-gateway/internal/redis"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/sirupsen/logrus"
)

var (
	version = "0.1.0"
	log     = logrus.New()
)

func main() {
	// Initialize logger
	log.SetFormatter(&logrus.JSONFormatter{})

	// Set log level from environment
	logLevel := getEnv("LOG_LEVEL", "info")
	level, err := logrus.ParseLevel(logLevel)
	if err != nil {
		log.Warnf("Invalid LOG_LEVEL '%s', defaulting to info", logLevel)
		level = logrus.InfoLevel
	}
	log.SetLevel(level)

	log.WithFields(logrus.Fields{
		"service": "mcp-gateway",
		"version": version,
	}).Info("Starting Kawach MCP Gateway")

	// Initialize secrets loader if USE_AWS is enabled
	ctx := context.Background()
	var jwtSecret string

	if os.Getenv("USE_AWS") == "true" {
		log.Info("AWS Secrets Manager enabled, initializing secrets loader")

		endpoint := os.Getenv("AWS_ENDPOINT")
		region := getEnv("AWS_REGION", "us-east-1")
		secretName := getEnv("AWS_SECRET_NAME", "kawach/gateway/secrets")

		secretsLoader, err := config.NewSecretsLoader(endpoint, region, secretName)
		if err != nil {
			log.Fatalf("Failed to create secrets loader: %v", err)
		}

		jwtSecret, err = secretsLoader.GetJWTSecret(ctx)
		if err != nil {
			log.Fatalf("Failed to load JWT_SECRET from Secrets Manager: %v", err)
		}

		log.Info("Successfully loaded secrets from AWS Secrets Manager")
	} else {
		log.Info("Using environment variables for configuration")
		jwtSecret = os.Getenv("JWT_SECRET")
		if jwtSecret == "" {
			log.Warn("JWT_SECRET not set in environment")
		}
	}

	// Store JWT secret for later use
	if jwtSecret != "" {
		log.Debug("JWT secret loaded successfully")
	}

	// Get configuration from environment
	port := getEnv("PORT", "8080")

	// Initialize PostgreSQL database connection
	log.Info("Initializing PostgreSQL connection...")
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		getEnv("POSTGRES_HOST", "localhost"),
		getEnv("POSTGRES_PORT", "5432"),
		getEnv("POSTGRES_USER", "kawach"),
		getEnv("POSTGRES_PASSWORD", "kawach_dev_password"),
		getEnv("POSTGRES_DB", "kawach"),
		getEnv("POSTGRES_SSL_MODE", "disable"),
	)

	database, err := postgres.NewPostgresDB(connStr)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()
	log.Info("PostgreSQL connection initialized successfully")

	// Initialize Redis client
	log.Info("Initializing Redis client...")
	redisAddr := fmt.Sprintf(
		"%s:%s",
		getEnv("REDIS_HOST", "localhost"),
		getEnv("REDIS_PORT", "6379"),
	)
	redisPassword := getEnv("REDIS_PASSWORD", "")
	redisDB := 0 // Default Redis database

	redisClient, err := redis.NewRedisClient(redisAddr, redisPassword, redisDB)
	if err != nil {
		log.Fatalf("Failed to initialize Redis client: %v", err)
	}
	defer redisClient.Close()
	log.Info("Redis client initialized successfully")

	// Initialize OPA client
	log.Info("Initializing OPA client...")
	opaURL := getEnv("OPA_URL", "http://localhost:8181")
	opaClient := opa.NewClient(opaURL)
	log.WithField("opa_url", opaURL).Info("OPA client initialized successfully")

	// Initialize MCP handler with dependencies
	mcpHandler := mcp.NewMCPHandler(database, opaClient)

	// Initialize Gin router
	router := gin.Default()

	// Add Prometheus metrics middleware
	router.Use(observability.PrometheusMiddleware())

	// Prometheus metrics endpoint
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// Health check endpoint
	router.GET("/health", healthCheckHandler)

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		v1.GET("/status", statusHandler)

		// Protected routes with authentication middleware
		protected := v1.Group("/")
		protected.Use(auth.JWTAuth(database))
		protected.Use(observability.RateLimitMiddleware(redisClient))
		{
			// MCP protocol handlers
			protected.POST("/mcp/request", mcpHandler.HandleMCPRequest)
		}
	}

	// Create HTTP server
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", port),
		Handler: router,
	}

	// Start server in goroutine
	go func() {
		log.Infof("HTTP server listening on :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Info("Server exited")
}

func healthCheckHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

func statusHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"service": "mcp-gateway",
		"version": version,
		"uptime":  time.Since(startTime).String(),
	})
}

var startTime = time.Now()

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
