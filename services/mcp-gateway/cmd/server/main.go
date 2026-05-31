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
	"github.com/sirupsen/logrus"
)

var (
	version = "0.1.0"
	log     = logrus.New()
)

func main() {
	// Initialize logger
	log.SetFormatter(&logrus.JSONFormatter{})
	log.SetLevel(logrus.DebugLevel)

	log.WithFields(logrus.Fields{
		"service": "mcp-gateway",
		"version": version,
	}).Info("Starting Kawach MCP Gateway")

	// Get configuration from environment
	port := getEnv("PORT", "8080")

	// Initialize Gin router
	router := gin.Default()

	// Health check endpoint
	router.GET("/health", healthCheckHandler)

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		v1.GET("/status", statusHandler)
		// TODO: Add FIDES policy enforcement routes
		// TODO: Add MCP protocol handlers
		// TODO: Add authentication middleware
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
		"status":  "healthy",
		"service": "mcp-gateway",
		"version": version,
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
