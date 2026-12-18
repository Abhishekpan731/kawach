package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

var log = logrus.New()

// RedisClient wraps the redis.Client with helper methods
type RedisClient struct {
	client *redis.Client
	log    *logrus.Logger
}

// NewRedisClient creates and initializes a new Redis client
// Returns error if connection fails or ping test fails
func NewRedisClient(addr, password string, db int) (*RedisClient, error) {
	// Initialize logger
	log.SetFormatter(&logrus.JSONFormatter{})
	log.SetLevel(logrus.InfoLevel)

	log.WithFields(logrus.Fields{
		"addr": addr,
		"db":   db,
	}).Info("Initializing Redis client")

	// Create Redis client
	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           db,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     10,
		MinIdleConns: 5,
	})

	// Test connection with ping
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pong, err := client.Ping(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("redis ping failed: %w", err)
	}

	log.WithField("response", pong).Info("Redis connection successful")

	return &RedisClient{
		client: client,
		log:    log,
	}, nil
}

// Close closes the Redis client connection
func (r *RedisClient) Close() error {
	r.log.Info("Closing Redis connection")
	return r.client.Close()
}

// SetRateLimit sets a rate limit counter for the given key
// Increments the counter and sets expiry on first call within the window
// Returns the current count and error if operation fails
func (r *RedisClient) SetRateLimit(ctx context.Context, key string, limit int64, window time.Duration) (int64, error) {
	rateLimitKey := fmt.Sprintf("rate_limit:%s", key)

	// Use pipeline for atomic operations
	pipe := r.client.Pipeline()
	incr := pipe.Incr(ctx, rateLimitKey)
	pipe.Expire(ctx, rateLimitKey, window)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return 0, fmt.Errorf("rate limit set failed: %w", err)
	}

	count := incr.Val()

	r.log.WithFields(logrus.Fields{
		"key":   key,
		"count": count,
		"limit": limit,
	}).Debug("Rate limit updated")

	return count, nil
}

// CheckRateLimit checks if the rate limit has been exceeded for the given key
// Returns true if under limit, false if exceeded, and error if operation fails
func (r *RedisClient) CheckRateLimit(ctx context.Context, key string, limit int64) (bool, int64, error) {
	rateLimitKey := fmt.Sprintf("rate_limit:%s", key)

	count, err := r.client.Get(ctx, rateLimitKey).Int64()
	if err == redis.Nil {
		// Key doesn't exist, under limit
		return true, 0, nil
	}
	if err != nil {
		return false, 0, fmt.Errorf("rate limit check failed: %w", err)
	}

	allowed := count < limit

	r.log.WithFields(logrus.Fields{
		"key":     key,
		"count":   count,
		"limit":   limit,
		"allowed": allowed,
	}).Debug("Rate limit checked")

	return allowed, count, nil
}

// CachePolicy stores a policy decision in cache with TTL
// Returns error if cache operation fails
func (r *RedisClient) CachePolicy(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	cacheKey := fmt.Sprintf("policy:%s", key)

	err := r.client.Set(ctx, cacheKey, value, ttl).Err()
	if err != nil {
		return fmt.Errorf("cache policy failed: %w", err)
	}

	r.log.WithFields(logrus.Fields{
		"key": key,
		"ttl": ttl,
	}).Debug("Policy cached")

	return nil
}

// GetCachedPolicy retrieves a cached policy decision
// Returns the value, true if found, false if not found, and error if operation fails
func (r *RedisClient) GetCachedPolicy(ctx context.Context, key string) (string, bool, error) {
	cacheKey := fmt.Sprintf("policy:%s", key)

	value, err := r.client.Get(ctx, cacheKey).Result()
	if err == redis.Nil {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("get cached policy failed: %w", err)
	}

	r.log.WithField("key", key).Debug("Policy cache hit")
	return value, true, nil
}

// GetRawClient returns the underlying redis.Client for direct access
func (r *RedisClient) GetRawClient() *redis.Client {
	return r.client
}

// Ping sends a PING command to Redis
func (r *RedisClient) Ping(ctx context.Context) (string, error) {
	return r.client.Ping(ctx).Result()
}

// Set sets a key-value pair with TTL
func (r *RedisClient) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return r.client.Set(ctx, key, value, ttl).Err()
}

// Get retrieves a value by key
func (r *RedisClient) Get(ctx context.Context, key string) (string, error) {
	return r.client.Get(ctx, key).Result()
}

// Delete removes a key from Redis
func (r *RedisClient) Delete(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}

// FlushDB removes all keys from the current database
func (r *RedisClient) FlushDB(ctx context.Context) error {
	return r.client.FlushDB(ctx).Err()
}
