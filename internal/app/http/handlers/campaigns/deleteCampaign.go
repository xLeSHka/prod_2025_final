package campaigns

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/xLeSHka/prod_2025_final/internal/app/http/httpErrors"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/customError"
	"go.uber.org/zap"
	"net/http"
)

func (r *Router) DeleteCampaign(c *gin.Context) {
	var uri campaignUri
	if err := c.ShouldBindUri(&uri); err != nil {
		r.Log.Error("campaign.DeleteCampaign: error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	if uri.AdvertiserID == "00000000-0000-0000-0000-000000000000" || uri.CampaignID == "00000000-0000-0000-0000-00000000000" {
		r.Log.Error("campaign.DeleteCampaign: empty id error: ", zap.Error(httpErrors.ErrBadRequest))
		customError.New(http.StatusBadRequest, fmt.Errorf("campaign.DeleteCampaign: %w", httpErrors.ErrBadRequest)).SendError(c)
		c.Abort()
		return
	}
	advertiserID, err := uuid.Parse(uri.AdvertiserID)
	if err != nil {
		r.Log.Error("campaign.DeleteCampaign: failed parse advertiserID from uri, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	campaignID, err := uuid.Parse(uri.CampaignID)
	if err != nil {
		r.Log.Error("campaign.DeleteCampaign: failed parse campaignID from uri, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	cErr := r.CampaignService.DeleteCampaign(advertiserID, campaignID)
	if cErr != nil {
		r.Log.Error("campaigns.DeleteCampaign: failed delete campaign, error: ", zap.Error(cErr))
		cErr.SendError(c)
		c.Abort()
		return
	}
	r.Log.Info("campaigns.DeleteCampaign: success deleted", zap.Any("campaignID", campaignID))
	c.Writer.WriteHeader(http.StatusNoContent)
	return
}
