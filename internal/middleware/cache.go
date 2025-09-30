package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"caching-proxy/internal/cache"
	"caching-proxy/internal/client"
	"golang.org/x/sync/singleflight"
)

// singleflight group to deduplicate concurrent fetches
var requestGroup singleflight.Group

// CacheMiddleware returns a Gin middleware for caching API responses
func CacheMiddleware(c *cache.Cache, ttl time.Duration, enabled bool, simulateDelay bool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !enabled {
			ctx.Next()
			return
		}

		cacheKey := ctx.Request.URL.Path

		// Try fetching from cache first
		if data, ok := c.Get(cacheKey); ok {
			ctx.Header("X-Cache", "HIT")
			ctx.Data(http.StatusOK, "application/json", data)
			ctx.Abort()
			return
		}

		// Cache MISS: deduplicate concurrent requests using singleflight
		data, err, _ := requestGroup.Do(cacheKey, func() (interface{}, error) {
			fmt.Println("Fetching from upstream for", cacheKey)

			if simulateDelay {
				// Simulate slow upstream call
				time.Sleep(10 * time.Second)
			}

			var fetched []byte
			var fetchErr error

			switch ctx.FullPath() {
			case "/posts/:id":
				id := ctx.Param("id")
				fetched, fetchErr = client.Fetch("posts", id)
			case "/todos/:id":
				id := ctx.Param("id")
				fetched, fetchErr = client.Fetch("todos", id)
			default:
				fetchErr = fmt.Errorf("unknown route")
			}

			if fetchErr != nil {
				return nil, fetchErr
			}

			// Store result in cache for future requests
			c.Set(cacheKey, fetched, ttl)
			return fetched, nil
		})

		if err != nil {
			ctx.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			ctx.Abort()
			return
		}

		ctx.Header("X-Cache", "MISS")
		ctx.Data(http.StatusOK, "application/json", data.([]byte))
		ctx.Abort()
	}
}
