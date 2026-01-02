package main

import (
	"fmt"
	"github.com/imrahulmane/ratelimiter/ratelimiter"
	"github.com/imrahulmane/ratelimiter/ratelimiter/leakybucket"
	"github.com/imrahulmane/ratelimiter/ratelimiter/tokenbucket"
	"net/http"
	"os"
)

var tokenBucketLimiter ratelimiter.RateLimiter
var leakyBucketLimiter ratelimiter.RateLimiter

func main() {
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	tokenBucketLimiter = tokenbucket.NewRedisTokenBucket(
		redisAddr,
		tokenbucket.WithCapacity(10),
		tokenbucket.WithRefillRate(10.0),
	)

	leakyBucketLimiter = leakybucket.NewRedisLeakyBucket(
		redisAddr,
		leakybucket.WithCapacity(10),
		leakybucket.WithLeakRate(10.0),
	)

	http.HandleFunc("/token/{id}", tokenBucketHandler)
	http.HandleFunc("/leaky/{id}", leakyBucketHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server listening on port: %s\n", port)
	fmt.Printf("Redis address: %s\n", redisAddr)

	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		return
	}
}

func tokenBucketHandler(w http.ResponseWriter, r *http.Request) {
	userId := r.PathValue("id")

	if tokenBucketLimiter.Allow(userId) {
		w.WriteHeader(http.StatusOK)
		_, err := fmt.Fprintf(w, "✓ Token bucket allowed\n")
		if err != nil {
			return
		}
	} else {
		w.WriteHeader(http.StatusTooManyRequests)
		_, err := fmt.Fprintf(w, "✗ Token bucket denied\n")
		if err != nil {
			return
		}
	}
}

func leakyBucketHandler(w http.ResponseWriter, r *http.Request) {
	userId := r.PathValue("id")

	if leakyBucketLimiter.Allow(userId) {
		w.WriteHeader(http.StatusOK)
		_, err := fmt.Fprintf(w, "✓ Leaky bucket allowed\n")
		if err != nil {
			return
		}
	} else {
		w.WriteHeader(http.StatusTooManyRequests)
		_, err := fmt.Fprintf(w, "✗ Leaky bucket denied\n")
		if err != nil {
			return
		}
	}
}
