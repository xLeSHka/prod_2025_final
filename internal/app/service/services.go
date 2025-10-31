package service

import (
	"github.com/xLeSHka/prod_2025_final/internal/app/http/routers"
	"go.uber.org/fx"
)

var Services = fx.Provide(
	fx.Annotate(NewAdvertiserService,
		fx.As(new(routers.AdvertiserSvc))),
	fx.Annotate(NewClientService,
		fx.As(new(routers.ClientSvr))),
	fx.Annotate(NewCampaignService,
		fx.As(new(routers.CampaignSvc))),
)
