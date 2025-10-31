package http

import (
	"github.com/xLeSHka/prod_2025_final/internal/app/http/handlers/ads"
	"github.com/xLeSHka/prod_2025_final/internal/app/http/handlers/advertisers"
	"github.com/xLeSHka/prod_2025_final/internal/app/http/handlers/campaigns"
	"github.com/xLeSHka/prod_2025_final/internal/app/http/handlers/clients"
	"github.com/xLeSHka/prod_2025_final/internal/app/http/handlers/public"
	"github.com/xLeSHka/prod_2025_final/internal/app/http/handlers/statistics"
	"github.com/xLeSHka/prod_2025_final/internal/app/http/routers"
	"go.uber.org/fx"
)

var HttpHandlers = fx.Module("httpHandlers",
	fx.Provide(
		routers.CreateRoutes,
		fx.Private,
	),
	fx.Invoke(
		public.SetUpRoutes,
		ads.SetUpRoutes,
		statistics.SetUpRoutes,
		clients.SetUpRoutes,
		advertisers.SetUpRoutes,
		campaigns.SetUpRoutes,
	),
)
