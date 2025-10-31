package public

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/customError"
	"go.uber.org/zap"
	"net/http"
)

func (r *Router) SetGeneration(c *gin.Context) {
	var req SetGen
	if err := c.ShouldBindJSON(&req); err != nil {
		r.Log.Error("public.SetGeneration: failed bind body", zap.Error(err))
		customError.New(http.StatusBadRequest, fmt.Errorf("public.SetGeneration: failed bind body, error: %w", err)).SendError(c)
		c.Abort()
		return
	}
	r.AI.SetGeneration(*req.Generation)
	c.JSON(200, gin.H{
		"generation": *req.Generation,
	})
}
