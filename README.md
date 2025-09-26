# Caching Proxy Server (Go)

This project is a simple **caching proxy** for [Typicode JSONPlaceholder](https://jsonplaceholder.typicode.com).  
It caches API responses to minimize upstream calls and supports TTL expiry.


## 🚀 Run locally
```bash
go run ./cmd/server

Server starts at: http://localhost:8080
```

🐳 Run with Docker
```bash
docker build -t caching-proxy .
docker run -p 8080:8080 caching-proxy
```

🔧 Config

- CACHE_TTL — default 30s (time-to-live for cache entries).
Example to override TTL:
```bash
go run ./cmd/server CACHE_TTL=1m 
```

📡 Endpoints

- GET /posts/:id → fetch a post by ID
- GET /todos/:id → fetch a todo by ID
- POST /cache/clear → clear all cache entries
- GET /cache/stats → view cache hits, misses, and current item count

🧪 Example Usage
```bash
# First call -> MISS
curl -i http://localhost:8080/posts/1

# Second call (within TTL) -> HIT
curl -i http://localhost:8080/posts/1

# Clear cache
curl -X POST http://localhost:8080/cache/clear

# After clear -> MISS again
curl -i http://localhost:8080/posts/1
```

Response headers include:

- X-Cache: MISS   # from upstream
- X-Cache: HIT    # from cache

✨ Features

- In-memory cache with TTL
- Background eviction of expired entries
- Configurable TTL (via env var)
- Middleware-based design (configurable per route)
- Logging of HIT/MISS
- Validation for ID params
