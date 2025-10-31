package public

import (
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/xLeSHka/prod_2025_final/internal/app/http/routers"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/ai"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/cache"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Router struct {
	Routers *routers.Routers
	Log     *zap.Logger
	Cache   *cache.Cache
	AI      *ai.AI
	DB      *gorm.DB
}

func SetUpRoutes(
	routers *routers.Routers,
	log *zap.Logger,
	cache *cache.Cache,
	ai *ai.AI,
	db *gorm.DB,
) *Router {
	router := &Router{
		Routers: routers,
		Log:     log,
		Cache:   cache,
		AI:      ai,
		DB:      db,
	}
	routers.Public.GET("/metrics", gin.WrapH(promhttp.Handler()))
	routers.Public.POST("/time/advance", router.SetTime)
	routers.Public.POST("/ai/moderation", router.SetModeration)
	routers.Public.POST("/ai/generation", router.SetGeneration)
	return router
}
