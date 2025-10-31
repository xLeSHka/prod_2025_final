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

func (r *Router) CreateCampaign(c *gin.Context) {
	var req createCampaign
	if err := c.ShouldBindJSON(&req); err != nil {
		r.Log.Error("campaigns.CreateCampaign: error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	var reqUri advertiserUri
	if err := c.ShouldBindUri(&reqUri); err != nil {
		r.Log.Error("campaigns.CreateCampaign: error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	if reqUri.AdvertiserID == "00000000-0000-0000-0000-000000000000" {
		r.Log.Error("campaigns.CreateCampaign: empty id error: ", zap.Error(httpErrors.ErrBadRequest))
		customError.New(http.StatusBadRequest, fmt.Errorf("campaigns.CreateCampaign: %w", httpErrors.ErrBadRequest)).SendError(c)
		c.Abort()
		return
	}
	advertiserID, err := uuid.Parse(reqUri.AdvertiserID)
	if err != nil {
		r.Log.Error("campaigns.CreateCampaign: failed parse advertiserID from uri, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	if *req.ClicksLimit > *req.ImpressionsLimit {
		r.Log.Error("campaigns.CreateCampaign: click limit can not be greather than impression limit")
		customError.New(http.StatusBadRequest, httpErrors.ErrBadRequest).SendError(c)
		c.Abort()
		return
	}
	if *req.StartDate > *req.EndDate {
		r.Log.Error("campaigns.CreateCampaign: end date can not be early then start date, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, fmt.Errorf("campaigns.CreateCampaign:  end date can not be early then start date, %w", httpErrors.ErrBadRequest)).SendError(c)
		c.Abort()
		return
	}
	campaign := &models.Campaign{
		ID:                uuid.New(),
		AdvertiserID:      advertiserID,
		ImpressionsLimit:  req.ImpressionsLimit,
		ClicksLimit:       req.ClicksLimit,
		CostPerImpression: *req.CostPerImpression,
		CostPerClick:      *req.CostPerClick,
		AdTitle:           req.AdTitle,
		AdText:            req.AdText,
		StartDate:         req.StartDate,
		EndDate:           req.EndDate,
	}

	if req.Targeting.AgeFrom != nil && req.Targeting.AgeTo != nil {
		if *req.Targeting.AgeTo < *req.Targeting.AgeFrom {
			r.Log.Error("campaigns.CreateCampaign: age_to can not be less than age_from, error: ", zap.Error(err))
			customError.New(http.StatusBadRequest, fmt.Errorf("campaigns.CreateCampaign: age_from can not be greather than age_to, %w", httpErrors.ErrBadRequest)).SendError(c)
			c.Abort()
			return
		}
	}
	if req.Targeting.AgeFrom != nil {
		campaign.TargetingAgeFrom = req.Targeting.AgeFrom
	}
	if req.Targeting.AgeTo != nil {
		campaign.TargetingAgeTo = req.Targeting.AgeTo
	}
	if req.Targeting.Location != nil {
		campaign.TargetingLocation = req.Targeting.Location
	}
	if req.Targeting.Gender != nil {
		if *req.Targeting.Gender != "MALE" && *req.Targeting.Gender != "FEMALE" && *req.Targeting.Gender != "ALL" {
			r.Log.Error("campaign.CreateCampaign: invalid gender, error: ", zap.Error(err))
			customError.New(http.StatusBadRequest, fmt.Errorf("campaigns.CreateCampaign: age_from can not be greather than age_to, %w", httpErrors.ErrBadRequest)).SendError(c)
			c.Abort()
			return
		}
		campaign.TargetingGender = req.Targeting.Gender
	}
	r.Log.Info("", zap.String("title:", req.AdTitle), zap.String("text:", req.AdText))

	cErr := r.CampaignService.CreateCampaign(campaign)
	if cErr != nil {
		r.Log.Error("campaigns.CreateCampaign: failed create campaign, error: ", zap.Error(cErr))
		cErr.SendError(c)
		c.Abort()
		return
	}
	r.Log.Info("campaigns.CreateCampaign: success create", zap.Any("campaign", campaign))
	c.JSON(http.StatusCreated, mapCampaign(campaign))
	return
}
func mapCampaign(campaign *models.Campaign) *respCampaign {
	var result respCampaign
	result.ID = campaign.ID
	result.AdvertiserID = campaign.AdvertiserID
	result.ImpressionsLimit = *campaign.ImpressionsLimit
	result.ClicksLimit = *campaign.ClicksLimit
	result.CostPerImpression = campaign.CostPerImpression
	result.CostPerClick = campaign.CostPerClick
	result.AdTitle = campaign.AdTitle
	result.AdText = campaign.AdText
	result.StartDate = *campaign.StartDate
	result.EndDate = *campaign.EndDate
	if campaign.ImageUrl != nil {
		imagePath := "/uploads/" + *campaign.ImageUrl
		result.ImageUrl = &imagePath
	}
	if campaign.Description != nil {
		result.Description = campaign.Description
	}
	target := &targeting{}
	if campaign.TargetingAgeTo != nil {
		target.AgeTo = campaign.TargetingAgeTo
	}
	if campaign.TargetingLocation != nil {
		target.Location = campaign.TargetingLocation
	}
	if campaign.TargetingGender != nil {
		target.Gender = campaign.TargetingGender
	}
	if campaign.TargetingAgeFrom != nil {
		target.AgeFrom = campaign.TargetingAgeFrom
	}
	result.Targeting = target

	return &result

}
