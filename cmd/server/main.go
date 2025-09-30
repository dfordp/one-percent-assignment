package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"time"
	"net/http"

	"github.com/gin-gonic/gin"
	"caching-proxy/internal/api"
	"caching-proxy/internal/cache"
	"caching-proxy/internal/middleware"
)

func main() {
	// Configurable TTL
	ttl := 30 * time.Second
	if os.Getenv("CACHE_TTL") != "" {
		parsed, err := time.ParseDuration(os.Getenv("CACHE_TTL"))
		if err == nil {
			ttl = parsed
		}
	}

	c := cache.NewCache()
	c.StartEviction(10 * time.Second) // clean expired entries every 10s

	r := gin.Default()
	r.SetTrustedProxies(nil) // silence proxy warning

	// API routes with caching middleware
	r.GET("/posts/:id", CacheMiddleware(c, 30*time.Second, true, true), api.GetPostHandler)
	r.GET("/todos/:id", CacheMiddleware(c, 30*time.Second, true, true), api.GetTodoHandler)

	// Cache management endpoints
	r.POST("/cache/clear", func(ctx *gin.Context) {
		c.Clear()
		ctx.JSON(200, gin.H{"message": "cache cleared"})
	})
	r.GET("/cache/stats", func(ctx *gin.Context) {
		ctx.JSON(200, c.Stats())
	})

	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	// Graceful shutdown on CTRL+C
	go func() {
		log.Println("Server started at :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exiting gracefully")
}
