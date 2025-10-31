package routers

import (
	gin "github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/xLeSHka/prod_2025_final/internal/models"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/customError"
)

type AdvertiserSvc interface {
	GetByID(advertiserID uuid.UUID) (*models.Advertiser, *customError.CustomError)
	CreateAdvertiser(advertiser *models.Advertiser) *customError.CustomError
	CreateAdvertisers(advertisers []*models.Advertiser) *customError.CustomError
	SetMlScore(score *models.Score) *customError.CustomError
	GetCampStat(campaignID uuid.UUID) (*models.Price, *customError.CustomError)
	GetAdvertiserStat(advertiserID uuid.UUID) (*models.Price, *customError.CustomError)
	GetDailyCampStat(campaignID uuid.UUID) ([]*models.Price, *customError.CustomError)
	GetDailyAdvertiserStat(advertiserID uuid.UUID) ([]*models.Price, *customError.CustomError)
}
type CampaignSvc interface {
	CreateCampaign(campaign *models.Campaign) *customError.CustomError
	DeleteCampaign(advertiserID, campaignID uuid.UUID) *customError.CustomError
	GetByID(advertiserID, campaignID uuid.UUID) (*models.Campaign, *customError.CustomError)
	GetCampaigns(advertiserID uuid.UUID, size, page int) ([]*models.Campaign, int64, *customError.CustomError)
	UpdateCampaign(campaign *models.Campaign) (*models.Campaign, *customError.CustomError)
	AddImage(file *models.File, campaignID, advertiserID uuid.UUID) (string, *customError.CustomError)
	GetImage(imageURL string) (*minio.Object, int64, *customError.CustomError)
	AddDescription(description string, campaignID uuid.UUID) error
}
type ClientSvr interface {
	GetByID(clientID uuid.UUID) (*models.Client, *customError.CustomError)
	CreateClient(client *models.Client) *customError.CustomError
	CreateClients(clients []*models.Client) *customError.CustomError
	ImpressAd(clientID uuid.UUID) (*models.Campaign, *customError.CustomError)
	ClickAd(clientID, campaignID uuid.UUID) *customError.CustomError
}
type Routers struct {
	Clients     *gin.RouterGroup
	Advertisers *gin.RouterGroup
	Campaigns   *gin.RouterGroup
	Ads         *gin.RouterGroup
	Statistics  *gin.RouterGroup
	Public      *gin.RouterGroup
}

func CreateRoutes(g *gin.Engine) *Routers {
	g.MaxMultipartMemory = 1 << 19
	publicRouter := g.Group("")
	statisticsRouter := publicRouter.Group("/stats")

	adsRouter := publicRouter.Group("/ads")

	advertisersRouter := publicRouter.Group("/advertisers")
	campaignsRouter := advertisersRouter.Group("/:advertiserId/campaigns")

	clientsRouter := publicRouter.Group("/clients")
	publicRouter.Static("/uploads/", "./uploads/")
	return &Routers{
		Public:      publicRouter,
		Statistics:  statisticsRouter,
		Clients:     clientsRouter,
		Advertisers: advertisersRouter,
		Campaigns:   campaignsRouter,
		Ads:         adsRouter,
	}
}
