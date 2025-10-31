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

func (r *Router) GetCampStat(c *gin.Context) {
	var req campaignUri
	if err := c.ShouldBindUri(&req); err != nil {
		r.Log.Error("statistics.GetCampStat: error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, fmt.Errorf("statistics.GetCampStat: %w, error: %w", httpErrors.ErrBadRequest, err)).SendError(c)
		c.Abort()
		return
	}
	if req.CampaignID == "00000000-0000-0000-0000-000000000000" {
		r.Log.Error("statistics.GetCampStat: empty id error: ", zap.Error(httpErrors.ErrBadRequest))
		customError.New(http.StatusBadRequest, fmt.Errorf("statistics.GetCampStat: %w", httpErrors.ErrBadRequest)).SendError(c)
		c.Abort()
		return
	}
	campaignID, err := uuid.Parse(req.CampaignID)
	if err != nil {
		r.Log.Error("statistics.GetCampStat: failed parse campaignID from req, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	prices, cErr := r.AdvertiserService.GetCampStat(campaignID)
	if cErr != nil {
		r.Log.Error("statistics.GetCampStat: failed get statistic, error: ", zap.Error(err))
		cErr.SendError(c)
		c.Abort()
		return
	}

	r.Log.Info("statistic.GetCampStat: success: ", zap.Any("prices", prices))
	c.JSON(http.StatusOK, mapTotalStat(prices))
	return
}
func mapTotalStat(price *models.Price) *respTotalStat {
	var resp respTotalStat
	resp.ImpressionsCount = price.ImpressionsCount
	resp.ClicksCount = price.ClicksCount
	if price.SpentClicks == math.NaN() || price.SpentClicks == math.Inf(1) {
		resp.SpentClicks = 0
	} else {
		resp.SpentClicks = price.SpentClicks
	}
	if price.SpentImpressions == math.NaN() || price.SpentImpressions == math.Inf(1) {
		resp.SpentImpressions = 0
	} else {
		resp.SpentImpressions = price.SpentImpressions
	}
	resp.SpentTotal = resp.SpentImpressions + resp.SpentClicks
	if resp.ImpressionsCount > 0 {
		resp.Conversion = float64(resp.ClicksCount) / float64(resp.ImpressionsCount) * 100
	} else {
		resp.Conversion = 0
	}
	return &resp
}
