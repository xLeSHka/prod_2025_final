package app

import (
	"github.com/xLeSHka/prod_2025_final/internal/app/http"
	"github.com/xLeSHka/prod_2025_final/internal/app/repository"
	"github.com/xLeSHka/prod_2025_final/internal/app/service"
	"github.com/xLeSHka/prod_2025_final/internal/app/tg"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/ai"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/cache"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/config"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/logger"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/minio"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/postres"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/server"
	"go.uber.org/fx"
)

var App = fx.Options(
	fx.Provide(
		config.New,
		logger.New,
		db.New,
		server.New,
		minio.New,
		cache.New,
		ai.NewAi,
	),
	fx.Invoke(
		db.MigrationDb,
		cache.InitCache,
	),
	repository.Repositories,
	service.Services,
	http.HttpHandlers,
	tg.TGHandlers,
)
