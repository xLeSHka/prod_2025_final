package public

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/customError"
	"go.uber.org/zap"
	"net/http"
)

func (r *Router) SetModeration(c *gin.Context) {
	var req SetMod
	if err := c.ShouldBindJSON(&req); err != nil {
		r.Log.Error("public.SetModeration: failed bind body", zap.Error(err))
		customError.New(http.StatusBadRequest, fmt.Errorf("public.SetModeration: failed bind body, error: %w", err)).SendError(c)
		c.Abort()
		return
	}
	r.AI.SetModeration(*req.Moderation)
	c.JSON(200, gin.H{
		"moderation": *req.Moderation,
	})
}
