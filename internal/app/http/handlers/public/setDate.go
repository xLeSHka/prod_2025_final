package public

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/xLeSHka/prod_2025_final/internal/app/http/httpErrors"
	"github.com/xLeSHka/prod_2025_final/internal/models"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/customError"
	"go.uber.org/zap"
	"net/http"
)

func (r *Router) SetTime(c *gin.Context) {
	var req SetTime
	if err := c.ShouldBind(&req); err != nil {
		r.Log.Error("public.SetTime: error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, fmt.Errorf("public.SetTime: %w, error: %w", httpErrors.ErrBadRequest, err)).SendError(c)
		c.Abort()
		return
	}
	date := r.Cache.Get()

	if req.CurrentDate != nil {
		if date > *req.CurrentDate {
			r.Log.Error("public.SetTime: greetings from the future, error: ", zap.Error(httpErrors.ErrBadRequest))
			customError.New(http.StatusBadRequest, fmt.Errorf("public.SetTime: greetings from the future, error: %w", httpErrors.ErrBadRequest)).SendError(c)
			c.Abort()
			return
		}
		result := r.DB.Updates(&models.Day{ID: 1, CurrentDate: *req.CurrentDate})
		if result.Error != nil {
			r.Log.Error("public.SetTime: error: ", zap.Error(result.Error))
			customError.New(http.StatusInternalServerError, fmt.Errorf("public.SetTime: error: %w", result.Error)).SendError(c)
			c.Abort()
			return
		}
		r.Cache.Set(*req.CurrentDate)

		c.JSON(http.StatusOK, req)
		return
	}

	result := r.DB.Updates(&models.Day{ID: 1, CurrentDate: date + 1})
	if result.Error != nil {
		r.Log.Error("public.SetTime: error: ", zap.Error(result.Error))
		customError.New(http.StatusInternalServerError, fmt.Errorf("public.SetTime: error: %w", result.Error)).SendError(c)
		c.Abort()
		return
	}

	r.Cache.Set(date + 1)
	c.JSON(http.StatusOK, req)
	return
}
