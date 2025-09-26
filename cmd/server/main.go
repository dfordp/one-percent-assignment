package main

import (
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
    "caching-proxy/internal/api"
    "caching-proxy/internal/cache"
    "caching-proxy/internal/middleware"
)

func main() {
	// Configurable TTL
	ttl := 30 * time.Second
	if os.Getenv("CACHE_TTL") != "" {
		ttl, _ = time.ParseDuration(os.Getenv("CACHE_TTL"))
	}

	c := cache.NewCache()
	c.StartEviction(10 * time.Second) 

	r := gin.Default()
	r.SetTrustedProxies(nil)


	// Posts route with caching enabled
	r.GET("/posts/:id", 
		middleware.CacheMiddleware(c, ttl, true), 
		api.GetPostHandler,
	)

	// Todos route with caching enabled
	r.GET("/todos/:id", 
		middleware.CacheMiddleware(c, ttl, true), 
		api.GetTodoHandler,
	)

	// Optional: endpoint to clear cache
	r.POST("/cache/clear", func(ctx *gin.Context) {
		c.Clear()
		ctx.JSON(200, gin.H{"message": "cache cleared"})
	})

	log.Println("Server started at :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
