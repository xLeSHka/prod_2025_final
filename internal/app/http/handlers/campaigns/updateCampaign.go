package campaigns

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

func (r *Router) UpdateCampaign(c *gin.Context) {
	var req updateCampaign
	if err := c.ShouldBindJSON(&req); err != nil {
		r.Log.Error("campaign.UpdateCampaign: error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	var uri campaignUri
	if err := c.ShouldBindUri(&uri); err != nil {
		r.Log.Error("campaign.UpdateCampaign: error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	if uri.AdvertiserID == "00000000-0000-0000-0000-000000000000" || uri.CampaignID == "00000000-0000-0000-0000-000000000000" {
		r.Log.Error("campaign.UpdateCampaign: empty id error: ", zap.Error(httpErrors.ErrBadRequest))
		customError.New(http.StatusBadRequest, fmt.Errorf("campaign.UpdateCampaign: %w", httpErrors.ErrBadRequest)).SendError(c)
		c.Abort()
		return
	}
	advertiserID, err := uuid.Parse(uri.AdvertiserID)
	if err != nil {
		r.Log.Error("campaign.UpdateCampaign: failed parse advertiserID from uri, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	campaignID, err := uuid.Parse(uri.CampaignID)
	if err != nil {
		r.Log.Error("campaign.UpdateCampaign: failed parse campaignID from uri, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	if *req.ClicksLimit > *req.ImpressionsLimit {
		r.Log.Error("campaign.UpdateCampaign: impressions limit can not be less than clicks limit: ", zap.Int("impressions_limit", *req.ImpressionsLimit), zap.Int("clicks_limit", *req.ClicksLimit))
		customError.New(http.StatusBadRequest, fmt.Errorf("campaign.UpdateCampaign: click limit can not be greather than impressions limit: %w", httpErrors.ErrBadRequest)).SendError(c)
		c.Abort()
		return
	}
	if *req.StartDate > *req.EndDate {
		r.Log.Error("campaign.UpdateCampaign: start date can not be after end date: ", zap.Int("start_date", *req.StartDate), zap.Int("end_date", *req.EndDate))
		customError.New(http.StatusBadRequest, fmt.Errorf("campaign.UpdateCampaign: start date can not be after end date: %w", httpErrors.ErrBadRequest)).SendError(c)
		c.Abort()
		return
	}
	campaign := &models.Campaign{
		ImpressionsLimit:  req.ImpressionsLimit,
		ClicksLimit:       req.ClicksLimit,
		StartDate:         req.StartDate,
		EndDate:           req.EndDate,
		CostPerImpression: *req.CostPerImpression,
		CostPerClick:      *req.CostPerClick,
		AdTitle:           *req.AdTitle,
		AdText:            *req.AdText,
		AdvertiserID:      advertiserID,
		ID:                campaignID,
	}
	if req.Targeting != nil {
		if req.Targeting.AgeTo != nil && req.Targeting.AgeFrom != nil {
			if *req.Targeting.AgeFrom > *req.Targeting.AgeTo {
				r.Log.Error("campaign.UpdateCampaign: age_from can not be greater than age_to, error: ", zap.Error(err))
				customError.New(http.StatusBadRequest, fmt.Errorf("campaigns.UpdateCampaign: age_from can not be greather than age_to, error: %w", httpErrors.ErrBadRequest)).SendError(c)
				c.Abort()
				return
			}
		}
		campaign.TargetingAgeTo = req.Targeting.AgeTo

		campaign.TargetingAgeFrom = req.Targeting.AgeFrom

		campaign.TargetingLocation = req.Targeting.Location

		if req.Targeting.Gender != nil {
			if *req.Targeting.Gender != "MALE" && *req.Targeting.Gender != "FEMALE" && *req.Targeting.Gender != "ALL" {
				r.Log.Error("campaign.UpdateCampaign: invalid gender, error: ", zap.Error(err))
				customError.New(http.StatusBadRequest, fmt.Errorf("campaigns.UpdateCampaign: %w, error: %w", httpErrors.ErrInvalidGender, httpErrors.ErrBadRequest)).SendError(c)
				c.Abort()
				return
			}
		}
		campaign.TargetingGender = req.Targeting.Gender
	}
	r.Log.Info("", zap.String("title:", *req.AdTitle), zap.String("text:", *req.AdText))

	cmp, cErr := r.CampaignService.UpdateCampaign(campaign)
	if cErr != nil {
		r.Log.Error("campaign.UpdateCampaign: failed update campaign, error: ", zap.Error(cErr))
		cErr.SendError(c)
		c.Abort()
		return
	}
	r.Log.Info("campaign.UpdateCampaign:  success update campaign: ", zap.Any("campaign", cmp))
	c.JSON(http.StatusOK, mapCampaign(cmp))
	return
}
