package statistics

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/xLeSHka/prod_2025_final/internal/app/http/httpErrors"
	"github.com/xLeSHka/prod_2025_final/internal/models"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/customError"
	"go.uber.org/zap"
	"math"
	"net/http"
)

func (r *Router) GetDailyCampStat(c *gin.Context) {
	var req campaignUri
	if err := c.ShouldBindUri(&req); err != nil {
		r.Log.Error("statistics.GetDailyAdvertiserStat: error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, fmt.Errorf("statistics.GetCampStat: %w, error: %w", httpErrors.ErrBadRequest, err)).SendError(c)
		c.Abort()
		return
	}
	if req.CampaignID == "00000000-0000-0000-0000-000000000000" {
		r.Log.Error("statistics.GetDailyAdvertiserStat: empty id error: ", zap.Error(httpErrors.ErrBadRequest))
		customError.New(http.StatusBadRequest, fmt.Errorf("statistics.GetDailyAdvertiserStat: %w", httpErrors.ErrBadRequest)).SendError(c)
		c.Abort()
		return
	}
	campaignID, err := uuid.Parse(req.CampaignID)
	if err != nil {
		r.Log.Error("statistics.GetDailyAdvertiserStat: failed parse campaignID from req, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	prices, cErr := r.AdvertiserService.GetDailyCampStat(campaignID)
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
func mapTDailyStat(prices []*models.Price) []*respDailyStat {
	resp := make([]*respDailyStat, len(prices))
	for i, price := range prices {
		var r respDailyStat
		r.ImpressionsCount = price.ImpressionsCount
		r.ClicksCount = price.ClicksCount
		if price.SpentClicks == math.NaN() || price.SpentClicks == math.Inf(1) {
			r.SpentClicks = 0
		} else {
			r.SpentClicks = price.SpentClicks
		}
		if price.SpentImpressions == math.NaN() || price.SpentImpressions == math.Inf(1) {
			r.SpentImpressions = 0
		} else {
			r.SpentImpressions = price.SpentImpressions
		}
		r.SpentTotal = r.SpentImpressions + r.SpentClicks
		if r.ImpressionsCount > 0 {
			r.Conversion = float64(r.ClicksCount) / float64(r.ImpressionsCount) * 100
		} else {
			r.Conversion = 0
		}
		r.Date = price.Date
		resp[i] = &r
	}

	return resp
}
