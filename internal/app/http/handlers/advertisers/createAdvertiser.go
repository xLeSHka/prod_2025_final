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

func (r *Router) CreateAdvertiser(c *gin.Context) {
	var req createAdvertiser
	if err := c.ShouldBindJSON(&req); err != nil {
		r.Log.Error("advertiser.CreateAdvertiser: failed bind request body, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	if req.AdvertiserID == "00000000-0000-0000-0000-000000000000" {
		r.Log.Error("advertiser.CreateAdvertiser: empty id error: ", zap.Error(httpErrors.ErrBadRequest))
		customError.New(http.StatusBadRequest, fmt.Errorf("advertiser.CreateAdvertiser: %w", httpErrors.ErrBadRequest)).SendError(c)
		c.Abort()
		return
	}
	advertiserID, err := uuid.Parse(req.AdvertiserID)
	if err != nil {
		r.Log.Error("advertiser.CreateAdvertiser: failed parse advertiserID from uri, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	advertiser := &models.Advertiser{
		ID:   advertiserID,
		Name: req.Name,
	}
	cErr := r.AdvertiserService.CreateAdvertiser(advertiser)
	if cErr != nil {
		r.Log.Error("advertiser.CreateAdvertiser: failed create advertiser, error: ", zap.Error(cErr))
		cErr.SendError(c)
		c.Abort()
		return
	}
	r.Log.Info("advertiser.CreateAdvertiser: success create", zap.Any("advertiser", advertiser))
	c.JSON(http.StatusCreated, mapAdvertiser(advertiser))
	return
}
