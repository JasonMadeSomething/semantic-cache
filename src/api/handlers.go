package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"semantic-cache/src/cache"
	"semantic-cache/src/models"
)

// Handler represents the API handler
type Handler struct {
	cacheService cache.ServiceInterface
}

// NewHandler creates a new API handler
func NewHandler(cacheService cache.ServiceInterface) *Handler {
	return &Handler{
		cacheService: cacheService,
	}
}

// SetupRoutes sets up the API routes
func SetupRoutes(router *gin.Engine, handler *Handler) {
	router.POST("/cache", handler.HandleCache)
	router.GET("/cache/health", handler.HandleHealth)
}

// HandleCache handles the POST /cache endpoint
func (h *Handler) HandleCache(c *gin.Context) {
	var req models.CacheRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	// Set default value for AllowFallback if not provided
	if _, exists := c.GetPostForm("allow_fallback"); !exists {
		req.AllowFallback = true
	}

	// Process the cache request
	resp, err := h.cacheService.ProcessRequest(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// HandleHealth handles the GET /cache/health endpoint
func (h *Handler) HandleHealth(c *gin.Context) {
	mongoHealth, openAIHealth := h.cacheService.HealthCheck(c.Request.Context())

	status := "healthy"
	if !mongoHealth || !openAIHealth {
		status = "degraded"
	}

	c.JSON(http.StatusOK, models.HealthResponse{
		Status:    status,
		MongoDB:   mongoHealth,
		OpenAI:    openAIHealth,
		Timestamp: time.Now().Format(time.RFC3339),
	})
}
