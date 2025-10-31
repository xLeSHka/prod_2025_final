package statistics

import (
	"github.com/xLeSHka/prod_2025_final/internal/app/http/routers"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Router struct {
	DB                *gorm.DB
	AdvertiserService routers.AdvertiserSvc
	CampaignService   routers.CampaignSvc
	Routers           *routers.Routers
	Log               *zap.Logger
}

func SetUpRoutes(
	db *gorm.DB,
	advertiserService routers.AdvertiserSvc,
	campaignService routers.CampaignSvc,
	routers *routers.Routers,
	log *zap.Logger,
) *Router {
	router := &Router{
		DB:                db,
		AdvertiserService: advertiserService,
		CampaignService:   campaignService,
		Routers:           routers,
		Log:               log,
	}
	routers.Statistics.GET("/campaigns/:campaignId", router.GetCampStat)
	routers.Statistics.GET("/advertisers/:advertiserId/campaigns", router.GetAdvertiserStat)
	routers.Statistics.GET("/campaigns/:campaignId/daily", router.GetDailyCampStat)
	routers.Statistics.GET("/advertisers/:advertiserId/campaigns/daily", router.GetDailyAdvertiserStat)
	return router
}
