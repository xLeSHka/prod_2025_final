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

func (r *Router) GetCompaigns(c *gin.Context) {
	var req getCampaigns
	if err := c.ShouldBindQuery(&req); err != nil {
		r.Log.Error("campaign.GetCompaigns: error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	var uri advertiserUri
	if err := c.ShouldBindUri(&uri); err != nil {
		r.Log.Error("campaign.GetCompaigns: error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	if uri.AdvertiserID == "00000000-0000-0000-0000-000000000000" {
		r.Log.Error("campaign.GetCompaigns: empty id error: ", zap.Error(httpErrors.ErrBadRequest))
		customError.New(http.StatusBadRequest, fmt.Errorf("campaign.GetCompaigns:  %w", httpErrors.ErrBadRequest)).SendError(c)
		c.Abort()
		return
	}

	advertiserID, err := uuid.Parse(uri.AdvertiserID)
	if err != nil {
		r.Log.Error("campaign.GetCompaigns: failed parse advertiserID from uri, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	if req.Size == 0 {
		req.Size = 10
	}

	campaigns, totalCount, cErr := r.CampaignService.GetCampaigns(advertiserID, req.Size, req.Page)
	if cErr != nil {
		r.Log.Error("campaign.GetCompaigns: failed get campaigns, error: ", zap.Error(cErr))
		cErr.SendError(c)
		c.Abort()
		return
	}
	if totalCount == 0 {
		r.Log.Info("campaign.GetCompaigns: no campaigns found")
		customError.New(http.StatusNotFound, fmt.Errorf("campaigns not found")).SendError(c)
		c.Abort()
		return
	}
	c.Header("X-Total-Count", fmt.Sprintf("%d", totalCount))

	resp := make([]*respCampaign, len(campaigns))
	for i, campaign := range campaigns {
		resp[i] = mapCampaign(campaign)
	}

	r.Log.Info("campaign.GetCompaign:  success get campaign: ", zap.Int64("total count", totalCount))
	c.JSON(http.StatusOK, resp)
}
