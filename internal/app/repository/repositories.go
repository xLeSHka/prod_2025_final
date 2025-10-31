package repository

import (
	"github.com/xLeSHka/prod_2025_final/internal/app/service"
	"go.uber.org/fx"
)

var Repositories = fx.Provide(
	fx.Annotate(NewAdvertiserRepository,
		fx.As(new(service.AdvertiserRepo))),
	fx.Annotate(NewCampaignRepository,
		fx.As(new(service.CampaignRepo))),
	fx.Annotate(NewClientRepository,
		fx.As(new(service.ClientRepo))),
	fx.Annotate(NewMinioRepository,
		fx.As(new(service.MinioRepo))),
)
