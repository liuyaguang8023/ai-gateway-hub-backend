package handler

import (
	"time"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler { return &HealthHandler{} }

func (h *HealthHandler) Health(c *gin.Context) {
	c.JSON(200, gin.H{"status": "ok", "timestamp": time.Now().Format(time.RFC3339)})
}
