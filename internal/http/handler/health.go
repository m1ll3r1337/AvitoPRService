package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type HealthService interface {
	CheckDB(ctx context.Context) error
}
type HealthHandler struct {
	service HealthService
}

func NewHealthHandler(service HealthService) *HealthHandler {
	return &HealthHandler{service: service}
}

func (h *HealthHandler) Check(ctx *gin.Context) {
	health := map[string]string{
		"status":    "OK",
		"timestamp": time.Now().Format(time.RFC3339),
	}
	if err := h.service.CheckDB(ctx); err != nil {
		health["database"] = "unhealthy"
		ctx.JSON(http.StatusServiceUnavailable, health)
		return
	}
	health["database"] = "healthy"

	ctx.JSON(http.StatusOK, health)
}
