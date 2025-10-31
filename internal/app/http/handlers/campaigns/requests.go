package campaigns

import "github.com/google/uuid"

type advertiserUri struct {
	AdvertiserID string `uri:"advertiserId" binding:"required,uuid"`
}
type campaignUri struct {
	CampaignID   string `uri:"campaignId" binding:"required,uuid"`
	AdvertiserID string `uri:"advertiserId" binding:"required,uuid"`
}
type createCampaign struct {
	ImpressionsLimit  *int      `json:"impressions_limit" binding:"required,gte=0"`
	ClicksLimit       *int      `json:"clicks_limit" binding:"required,gte=0"`
	CostPerImpression *float64  `json:"cost_per_impression" binding:"required,gte=0"`
	CostPerClick      *float64  `json:"cost_per_click" binding:"required,gte=0"`
	AdTitle           string    `json:"ad_title" binding:"required,lte=300"`
	AdText            string    `json:"ad_text" binding:"required,lte=300"`
	StartDate         *int      `json:"start_date" binding:"required,gte=0"`
	EndDate           *int      `json:"end_date" binding:"required,gte=0"`
	Targeting         targeting `json:"targeting" binding:"omitempty"`
}
type targeting struct {
	AgeFrom  *int    `json:"age_from" binding:"omitempty,gte=0"`
	AgeTo    *int    `json:"age_to" binding:"omitempty,gte=0"`
	Location *string `json:"location" binding:"omitempty"`
	Gender   *string `json:"gender" binding:"omitempty"`
}
type respCampaign struct {
	ID                uuid.UUID  `json:"campaign_id" `
	AdvertiserID      uuid.UUID  `json:"advertiser_id"`
	ImageUrl          *string    `json:"image_url,omitempty"`
	Description       *string    `json:"description,omitempty"`
	ImpressionsLimit  int        `json:"impressions_limit"`
	ClicksLimit       int        `json:"clicks_limit" `
	CostPerImpression float64    `json:"cost_per_impression" `
	CostPerClick      float64    `json:"cost_per_click" `
	AdTitle           string     `json:"ad_title" `
	AdText            string     `json:"ad_text"`
	StartDate         int        `json:"start_date"`
	EndDate           int        `json:"end_date" `
	Targeting         *targeting `json:"targeting,omitempty"`
}
type getCampaigns struct {
	Size int `form:"size" binding:"omitempty,gte=0"`
	Page int `form:"page" binding:"omitempty,gte=0"`
}
type updateCampaign struct {
	ImpressionsLimit  *int             `json:"impressions_limit" binding:"required,gte=0"`
	ClicksLimit       *int             `json:"clicks_limit" binding:"required,gte=0"`
	CostPerImpression *float64         `json:"cost_per_impression" binding:"required,gte=0"`
	CostPerClick      *float64         `json:"cost_per_click" binding:"required,gte=0"`
	AdTitle           *string          `json:"ad_title" binding:"required,lte=300"`
	AdText            *string          `json:"ad_text" binding:"required,lte=300"`
	StartDate         *int             `json:"start_date" binding:"required,gte=0"`
	EndDate           *int             `json:"end_date" binding:"required,gte=0"`
	Targeting         *updateTargeting `json:"targeting" binding:"omitempty"`
}
type updateTargeting struct {
	AgeFrom  *int    `json:"age_from" binding:"omitempty,gte=0"`
	AgeTo    *int    `json:"age_to" binding:"omitempty,gte=0"`
	Location *string `json:"location" binding:"omitempty,gte=0"`
	Gender   *string `json:"gender" binding:"omitempty,gte=0"`
}
