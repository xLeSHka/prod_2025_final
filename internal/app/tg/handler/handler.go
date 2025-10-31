package handler

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/xLeSHka/prod_2025_final/internal/app/http/routers"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/ai"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/cache"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type TGHandler struct {
	DB                *gorm.DB
	Api               *tgbotapi.BotAPI
	AdvertiserService routers.AdvertiserSvc
	CampaignService   routers.CampaignSvc
	AI                *ai.AI
	Log               *zap.Logger
	Cache             *cache.Cache
}

func New(
	db *gorm.DB,
	api *tgbotapi.BotAPI,
	advertiserService routers.AdvertiserSvc,
	campaignService routers.CampaignSvc,
	ai *ai.AI,
	log *zap.Logger,
	cache *cache.Cache,
) *TGHandler {
	return &TGHandler{
		DB:                db,
		Api:               api,
		AdvertiserService: advertiserService,
		CampaignService:   campaignService,
		AI:                ai,
		Log:               log,
		Cache:             cache,
	}
}
func (h *TGHandler) Send(c tgbotapi.MessageConfig) (tgbotapi.Message, error) {
	return h.Api.Send(c)
}
