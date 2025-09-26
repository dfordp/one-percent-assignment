package middleware

import (
	"bytes"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"caching-proxy/internal/cache")

type responseWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w responseWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func CacheMiddleware(c *cache.Cache, ttl time.Duration, enabled bool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !enabled {
			ctx.Next()
			return
		}

		key := ctx.Request.URL.Path
		if data, ok := c.Get(key); ok {
			log.Println("Cache HIT:", key)
			ctx.Header("X-Cache", "HIT")
			ctx.Data(http.StatusOK, "application/json", data)
			ctx.Abort()
			return
		}

		// Capture fresh response
		rw := &responseWriter{ResponseWriter: ctx.Writer, body: bytes.NewBuffer(nil)}
		ctx.Writer = rw

		ctx.Next()

		if ctx.Writer.Status() == http.StatusOK {
			c.Set(key, rw.body.Bytes(), ttl)
			log.Println("Cache MISS:", key, "-> storing in cache")
			ctx.Header("X-Cache", "MISS")
		}
	}
}
