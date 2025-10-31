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

func (r *Router) CreateAdvertisers(c *gin.Context) {
	var req []createAdvertiser
	if err := c.ShouldBindJSON(&req); err != nil {
		r.Log.Error("advertiser.CreateAdvertisers: failed bind request body, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	if len(req) == 0 {
		r.Log.Error("client.createClients: empty body")
		customError.New(http.StatusBadRequest, fmt.Errorf("client.createClients: no clients to create, %w", httpErrors.ErrBadRequest)).SendError(c)
		c.Abort()
		return
	}
	advertisers := make([]*models.Advertiser, len(req))
	for i, req := range req {
		if req.AdvertiserID == "00000000-0000-0000-0000-000000000000" {
			r.Log.Error("advertiser.CreateAdvertisers: empty id error: ", zap.Error(httpErrors.ErrBadRequest))
			customError.New(http.StatusBadRequest, fmt.Errorf("advertiser.CreateAdvertisers: %w", httpErrors.ErrBadRequest)).SendError(c)
			c.Abort()
			return
		}
		advertiserID, err := uuid.Parse(req.AdvertiserID)
		if err != nil {
			r.Log.Error("advertiser.CreateAdvertisers: failed parse advertiserID from uri, error: ", zap.Error(err))
			customError.New(http.StatusBadRequest, err).SendError(c)
			c.Abort()
			return
		}
		advertiser := &models.Advertiser{
			ID:   advertiserID,
			Name: req.Name,
		}
		advertisers[i] = advertiser
	}
	cErr := r.AdvertiserService.CreateAdvertisers(advertisers)
	if cErr != nil {
		r.Log.Error("advertiser.CreateAdvertisers: failed get advertiser, error: ", zap.Error(cErr))
		cErr.SendError(c)
		c.Abort()
		return
	}
	resp := make([]*respAdvertiser, len(advertisers))
	for i, advertiser := range advertisers {
		resp[i] = mapAdvertiser(advertiser)
	}
	r.Log.Info("advertiser.CreateAdvertisers: success create", zap.Any("advertisers", advertisers))
	c.JSON(http.StatusCreated, resp)
}
