package ads

import "github.com/google/uuid"

type clientQuery struct {
	ClientID string `form:"client_id" binding:"required"`
}
type impressAd struct {
	AdID         uuid.UUID `json:"ad_id"`
	AdTitle      string    `json:"ad_title"`
	AdText       string    `json:"ad_text"`
	Description  *string   `json:"ad_description,omitempty"`
	AdvertiserID uuid.UUID `json:"advertiser_id"`
}

type clientBody struct {
	ClientID string `json:"client_id" binding:"required"`
}
type getAd struct {
	AdID string `uri:"adId" binding:"required"`
}
