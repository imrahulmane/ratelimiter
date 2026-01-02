# Rate Limiter in Go

A production-ready rate limiting library implementing Token Bucket and Leaky Bucket algorithms with Redis-backed distributed support.

## Features

- **Multiple Algorithms**: Token Bucket (allows bursts) and Leaky Bucket (constant rate)
- **Distributed Rate Limiting**: Redis-backed implementations for multi-server deployments
- **Lock-free Design**: Goroutine-per-limiter pattern with channel-based communication
- **Atomic Operations**: Lua scripts ensure race-condition-free Redis operations

## Quick Start

### Run with Docker Compose

```bash
# Start Redis + application
docker-compose up --build

# Test the endpoints
curl http://localhost:8080/token/user1    # Token bucket (allows bursts)
curl http://localhost:8080/leaky/user1    # Leaky bucket (constant rate)
```

### Run Locally

```bash
# Start Redis
docker run -d -p 6379:6379 redis:7-alpine

# Run the server
go run main.go
```

## Testing Distributed Rate Limiting

Scale to multiple instances to verify shared rate limits across servers:

```bash
# Start 3 app instances (ports 8080, 8081, 8082)
docker-compose up --build --scale app=3
```

Test that rate limits are shared across instances:

```bash
# Hit different instances - all share the same rate limit via Redis
curl http://localhost:8080/token/user1
curl http://localhost:8081/token/user1
curl http://localhost:8082/token/user1

# Burst test across instances (10 requests allowed, then blocked)
for i in {1..15}; do
  port=$((8080 + i % 3))
  curl -s http://localhost:$port/token/testuser &
done
wait
```

## API Endpoints

| Endpoint | Algorithm | Behavior |
|----------|-----------|----------|
| `/token/{id}` | Token Bucket | Allows bursts up to capacity, refills over time |
| `/leaky/{id}` | Leaky Bucket | Enforces constant rate, no bursts allowed |

## Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `REDIS_ADDR` | Redis server address | `localhost:6379` |
| `PORT` | HTTP server port | `8080` |

### Using as a Library

```go
import (
    "github.com/imrahulmane/ratelimiter/ratelimiter/tokenbucket"
    "github.com/imrahulmane/ratelimiter/ratelimiter/leakybucket"
)

// Token bucket - allows bursts (good for APIs)
tb := tokenbucket.NewRedisTokenBucket(
    "localhost:6379",
    tokenbucket.WithCapacity(100),
    tokenbucket.WithRefillRate(10.0),
)

// Leaky bucket - constant rate (good for auth/payments)
lb := leakybucket.NewRedisLeakyBucket(
    "localhost:6379",
    leakybucket.WithCapacity(10),
    leakybucket.WithLeakRate(5.0),
)

// Same interface for both
if tb.Allow("user123") {
    // Request allowed
}
```

## Architecture

```
ratelimiter/
├── main.go                              # HTTP server
├── docker-compose.yml
├── ratelimiter/
│   ├── ratelimiter.go                   # RateLimiter interface
│   ├── tokenbucket/
│   │   ├── tokenbucket.go               # In-memory implementation
│   │   ├── redis_token_bucket.go        # Redis implementation
│   │   └── lua.go                       # Embedded Lua script
│   └── leakybucket/
│       ├── leakybucket.go               # In-memory implementation
│       ├── redis_leaky_bucket.go        # Redis implementation
│       └── lua.go                       # Embedded Lua script
└── scripts/                             # Lua scripts source
```

### Concurrency Model

```
HTTP Handlers (concurrent) → Request Channel → Manager Goroutine → Response Channel
                                                  (owns state)
```

Each rate limiter runs a single manager goroutine that owns all state - no mutex locks needed.

## Algorithms

### Token Bucket
- Bucket starts full with `capacity` tokens
- Each request consumes 1 token
- Tokens refill at `refillRate` per second
- **Allows bursts** when tokens are saved up

### Leaky Bucket
- Queue with fixed `capacity`
- Requests "leak" out at `leakRate` per second
- **No bursts** - enforces smooth, constant rate

## Limitations

- No automatic cleanup of user keys (memory/Redis grows indefinitely)
- Missing HTTP rate limit headers (X-RateLimit-*)
- In-memory implementations don't persist across restarts

## License

MIT
