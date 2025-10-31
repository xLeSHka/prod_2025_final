package botkit

import (
	"context"
	fsm "github.com/Feolius/telegram-bot-fsm"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/google/uuid"
	"github.com/xLeSHka/prod_2025_final/internal/app/tg/handler"
	"github.com/xLeSHka/prod_2025_final/internal/models"
	"go.uber.org/zap"
)

type Bot struct {
	handler *handler.TGHandler
	Log     *zap.Logger
}
type DailyStat struct {
	Day    int
	price  *models.Price
	Prices []*models.Price
}
type List struct {
	Offset   int
	AllPages int
}
type UpdateCampaign struct {
	Day     int
	updated *models.Campaign
}
type Data struct {
	ChatID         int64
	List           *List
	Stat           *DailyStat
	updateCampaign *UpdateCampaign
	AdvertiserID   uuid.UUID
	Campaign       *models.Campaign
}

func New(handlers *handler.TGHandler, log *zap.Logger) *Bot {
	return &Bot{
		handler: handlers,
		Log:     log,
	}
}

func (b *Bot) Run() error {
	u := tgbotapi.NewUpdate(0)
	updates := b.handler.Api.GetUpdatesChan(u)

	configs := make(map[fsm.State]fsm.StateHandler[Data])
	configs[MenuState] = MenuStateHandler{}
	configs[AddAdvertiserNameState] = AddAdvertiserNameHandler{Handler: b.handler}
	configs[AddAdvertiserUUIDState] = AddAdvertiserUUIDHandler{}
	configs[SelectAdvertiserState] = SelectAdvertiserhandler{Handler: b.handler}
	configs[fsm.UndefinedState] = UndefinedStateHandler{}
	configs[AuthedMenuState] = AuthedMenuStateHandler{}
	configs[ListOfAdsState] = ListOfAdsHandler{Handler: b.handler}
	configs[AdState] = AdHandler{Handler: b.handler}
	configs[DeleteAdState] = DeleteAdHandler{Handler: b.handler}
	configs[UpdateImpressionsLimitState] = UpdateImpressionsLimitHandler{Handler: b.handler}
	configs[UpdateClicksLimitState] = UpdateClicksLimitHandler{}
	configs[UpdateCostPerImpressionState] = UpdateCostPerImpressionHandler{}
	configs[UpdateCostPerClickState] = UpdateCostPerClickHandler{}
	configs[UpdateAdTitleState] = UpdateAdTitleHandler{}
	configs[UpdateAdTextState] = UpdateAdTextHandler{}
	configs[UpdateStartDateState] = UpdateStartDateHandler{}
	configs[UpdateEndDateState] = UpdateEndDateHandler{}
	configs[UpdateGenderTargetingState] = UpdateGenderTargetingHandler{}
	configs[UpdateAgeFromState] = UpdateAgeFromHandler{}
	configs[UpdateAgeToState] = UpdateAgeToHandler{}
	configs[UpdateLocationTargetingState] = UpdateLocationTargetingHandler{Handler: b.handler}
	configs[GetAdState] = GetAdhandler{Handler: b.handler}
	configs[DailyStatAdState] = DailyAdStatHandler{Handler: b.handler}
	configs[StatAdvState] = AdvStatHandler{Handler: b.handler}
	configs[DailyStatAdvState] = DailyAdvStatHandler{Handler: b.handler}
	configs[StatAdState] = AdStatHandler{Handler: b.handler}
	configs[SetGenerationState] = SetGenerationHandler{Handler: b.handler}
	configs[SetModerationState] = SetModerationHandler{Handler: b.handler}
	configs[AddImpressionsLimitState] = AddImpressionsLimitHandler{}
	configs[AddClicksLimitState] = AddClicksLimitHandler{}
	configs[AddCostPerImpressionState] = AddCostPerImpressionHandler{}
	configs[AddCostPerClickState] = AddCostPerClickHandler{}
	configs[AddAdTitleState] = AddAdTitleHandler{}
	configs[AddAdTextState] = AddAdTextHandler{}
	configs[AddStartDateState] = AddStartDateHandler{Handler: b.handler}
	configs[AddEndDateState] = AddEndDateHandler{}
	configs[AddGenderTargetingState] = AddGenderTargetingHandler{}
	configs[AddAgeFromState] = AddAgeFromHandler{}
	configs[AddAgeToState] = AddAgeToHandler{}
	configs[AddImageState] = AddImageHandler{Handler: b.handler}
	configs[AddLocationTargetingState] = AddLocationTargetingHandler{Handler: b.handler}
	commands := make(map[string]fsm.TransitionProvider[Data])
	commands["start"] = StartCommandHandler{}

	botFsm := fsm.NewBotFsm(
		b.handler.Api,
		configs,
		fsm.WithCommands[Data](commands),
		fsm.WithUnknownCommandMessageConfigProvider[Data](UnknownCommandMessageProvider{}),
	)
	ctx := context.TODO()
	for update := range updates {
		err := botFsm.HandleUpdate(ctx, &update)
		if err != nil {
			b.Log.Error(err.Error())
			continue
		}
	}
	return nil
}
