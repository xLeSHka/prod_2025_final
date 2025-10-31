package campaigns

import (
	"github.com/xLeSHka/prod_2025_final/internal/app/http/routers"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Router struct {
	DB                *gorm.DB
	CampaignService   routers.CampaignSvc
	AdvertiserService routers.AdvertiserSvc
	Routers           *routers.Routers
	Log               *zap.Logger
}

func SetUpRoutes(
	db *gorm.DB,
	campaignService routers.CampaignSvc,
	advertiserService routers.AdvertiserSvc,
	routers *routers.Routers,
	log *zap.Logger,
) *Router {
	router := &Router{
		DB:                db,
		CampaignService:   campaignService,
		AdvertiserService: advertiserService,
		Routers:           routers,
		Log:               log,
	}
	routers.Campaigns.POST("", router.CreateCampaign)
	routers.Campaigns.DELETE("/:campaignId", router.DeleteCampaign)
	routers.Campaigns.GET("/:campaignId", router.GetCompaign)
	routers.Campaigns.GET("", router.GetCompaigns)
	routers.Campaigns.PUT("/:campaignId", router.UpdateCampaign)
	routers.Campaigns.POST("/:campaignId/addimage", router.UploadCampaignImage)
	return router
}
