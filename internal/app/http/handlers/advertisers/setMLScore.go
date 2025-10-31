package advertisers

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/xLeSHka/prod_2025_final/internal/app/http/httpErrors"
	"github.com/xLeSHka/prod_2025_final/internal/models"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/customError"
	"go.uber.org/zap"
	"net/http"
)

func (r *Router) SetMlScore(c *gin.Context) {
	var req setMlScore
	if err := c.ShouldBindJSON(&req); err != nil {
		r.Log.Error("advertiser.SetMlScore: error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	if req.AdvertiserID == "00000000-0000-0000-0000-000000000000" || req.ClientID == "00000000-0000-0000-0000-000000000000" {
		r.Log.Error("campaign.SetMlScore: empty id error: ", zap.Error(httpErrors.ErrBadRequest))
		customError.New(http.StatusBadRequest, fmt.Errorf("advertiser.SetMlScore: %w", httpErrors.ErrBadRequest)).SendError(c)
		c.Abort()
		return
	}
	advertiserID, err := uuid.Parse(req.AdvertiserID)
	if err != nil {
		r.Log.Error("advertiser.SetMlScore: failed parse advertiserID from uri, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	clientID, err := uuid.Parse(req.ClientID)
	if err != nil {
		r.Log.Error("advertiser.SetMlScore: failed parse cliendID from uri, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	score := &models.Score{
		AdvertiserID: advertiserID,
		ClientID:     clientID,
		Score:        *req.Score,
	}
	cErr := r.AdvertiserService.SetMlScore(score)
	if cErr != nil {
		r.Log.Error("advertiser.SetMlScore: failed set MLScore, error: ", zap.Error(cErr))
		cErr.SendError(c)
		c.Abort()
		return
	}

	r.Log.Info("advertiser.SetMlScore: success create", zap.Any("ml score", score))
	c.Writer.WriteHeader(http.StatusOK)
	return
}
