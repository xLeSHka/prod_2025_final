package statistics

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/xLeSHka/prod_2025_final/internal/app/http/httpErrors"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/customError"
	"go.uber.org/zap"
	"net/http"
)

func (r *Router) GetDailyAdvertiserStat(c *gin.Context) {
	var req advertiserUri
	if err := c.ShouldBindUri(&req); err != nil {
		r.Log.Error("statistics.GetDailyAdvertiserStat: error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, fmt.Errorf("statistics.GetCampStat: %w, error: %w", httpErrors.ErrBadRequest, err)).SendError(c)
		c.Abort()
		return
	}
	if req.AdvertiserID == "00000000-0000-0000-0000-000000000000" {
		r.Log.Error("statistics.GetDailyAdvertiserStat: empty id error: ", zap.Error(httpErrors.ErrBadRequest))
		customError.New(http.StatusBadRequest, fmt.Errorf("statistics.GetDailyAdvertiserStat: %w", httpErrors.ErrBadRequest)).SendError(c)
		c.Abort()
		return
	}
	advertiserID, err := uuid.Parse(req.AdvertiserID)
	if err != nil {
		r.Log.Error("statistics.GetDailyAdvertiserStat: failed parse advertiserID from req, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	prices, cErr := r.AdvertiserService.GetDailyAdvertiserStat(advertiserID)
	if cErr != nil {
		r.Log.Error("statistics.GetDailyAdvertiserStat: failed get statistic, error: ", zap.Error(err))
		cErr.SendError(c)
		c.Abort()
		return
	}

	r.Log.Info("statistic.GetDailyAdvertiserStat: success: ", zap.Any("prices", prices))
	c.JSON(http.StatusOK, mapTDailyStat(prices))
	return
}
