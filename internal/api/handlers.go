package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"caching-proxy/internal/client"
)

func validateID(ctx *gin.Context) (string, bool) {
	id := ctx.Param("id")
	if _, err := strconv.Atoi(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id must be a valid integer"})
		return "", false
	}
	return id, true
}

func GetPostHandler(ctx *gin.Context) {
	id, ok := validateID(ctx)
	if !ok {
		return
	}
	data, err := client.Fetch("posts", id)
	if err != nil {
		ctx.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	ctx.Data(http.StatusOK, "application/json", data)
}

func GetTodoHandler(ctx *gin.Context) {
	id, ok := validateID(ctx)
	if !ok {
		return
	}
	data, err := client.Fetch("todos", id)
	if err != nil {
		ctx.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	ctx.Data(http.StatusOK, "application/json", data)
}
