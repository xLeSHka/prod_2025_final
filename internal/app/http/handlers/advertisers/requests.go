package advertisers

import "github.com/google/uuid"

type createAdvertiser struct {
	AdvertiserID string `json:"advertiser_id" binding:"required,uuid"`
	Name         string `json:"name" binding:"required,gte=1"`
}
type getAdvertiser struct {
	AdvertiserID string `uri:"advertiserId" binding:"required,uuid"`
}
type respAdvertiser struct {
	ID   uuid.UUID `json:"advertiser_id"`
	Name string    `json:"name"`
}
type setMlScore struct {
	AdvertiserID string `json:"advertiser_id" binding:"required,uuid"`
	ClientID     string `json:"client_id" binding:"required,uuid"`
	Score        *int   `json:"score" binding:"required,gte=0"`
}
