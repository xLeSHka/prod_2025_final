package clients

import (
	"github.com/xLeSHka/prod_2025_final/internal/app/http/routers"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Router struct {
	DB              *gorm.DB
	ClientService   routers.ClientSvr
	CampaignService routers.CampaignSvc
	Routers         *routers.Routers
	Log             *zap.Logger
}

func SetUpRoutes(
	db *gorm.DB,
	clientService routers.ClientSvr,
	campaignService routers.CampaignSvc,
	routers *routers.Routers,
	log *zap.Logger,
) *Router {
	router := &Router{
		DB:              db,
		ClientService:   clientService,
		CampaignService: campaignService,
		Routers:         routers,
		Log:             log,
	}
	routers.Clients.GET("/:clientId", router.GetClient)
	routers.Clients.POST("/", router.CreateClient)
	routers.Clients.POST("/bulk", router.CreateClients)
	return router
}
