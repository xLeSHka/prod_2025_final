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

func (r *Router) getAdvertiser(c *gin.Context) {
	var uri getAdvertiser
	if err := c.ShouldBindUri(&uri); err != nil {
		r.Log.Error("advertiser.getAdvertiser: error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	if uri.AdvertiserID == "00000000-0000-0000-0000-000000000000" {
		r.Log.Error("advertiser.getAdvertiser: empty id error: ", zap.Error(httpErrors.ErrBadRequest))
		customError.New(http.StatusBadRequest, fmt.Errorf("advertiser.getAdvertiser: %w", httpErrors.ErrBadRequest)).SendError(c)
		c.Abort()
		return
	}
	clientID, err := uuid.Parse(uri.AdvertiserID)
	if err != nil {
		r.Log.Error("advertiser.getAdvertiser: failed parse advertiserID from uri, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	client, cErr := r.AdvertiserService.GetByID(clientID)
	if cErr != nil {
		r.Log.Error("advertiser.getAdvertiser: failed create advertiser, error: ", zap.Error(cErr))
		cErr.SendError(c)
		c.Abort()
		return
	}
	r.Log.Info("advertiser.getAdvertiser:  success create advertiser: ", zap.Any("advertiser", client))
	c.JSON(http.StatusOK, mapAdvertiser(client))
	return
}
func mapAdvertiser(advertiser *models.Advertiser) *respAdvertiser {
	return &respAdvertiser{
		ID:   advertiser.ID,
		Name: advertiser.Name,
	}
}
