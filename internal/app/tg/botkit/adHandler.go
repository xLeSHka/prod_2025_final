package botkit

import (
	"fmt"
	fsm "github.com/Feolius/telegram-bot-fsm"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/xLeSHka/prod_2025_final/internal/app/tg/handler"
	"github.com/xLeSHka/prod_2025_final/internal/models"
	"go.uber.org/zap"
	"golang.org/x/net/context"
	"strings"
)

type AdHandler struct {
	Handler *handler.TGHandler
}

func getAdButtons() tgbotapi.InlineKeyboardMarkup {
	keyboardRows := make([][]tgbotapi.InlineKeyboardButton, 6)
	keyboardRows[0] = tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData(StatAd, StatAd))
	keyboardRows[1] = tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData(DailyStatAd, DailyStatAd))
	keyboardRows[2] = tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData(UpdateAd, UpdateAd))
	keyboardRows[3] = tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData(AddImage, AddImage))
	keyboardRows[4] = tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData(DeleteAd, DeleteAd))
	keyboardRows[5] = tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData(Back, Back))
	return tgbotapi.NewInlineKeyboardMarkup(keyboardRows...)
}
func buildAd(cmp *models.Campaign) string {
	builder := strings.Builder{}
	builder.WriteString("Реклама\n")
	if cmp.Description != nil {
		builder.WriteString(fmt.Sprintf("Описание: %s", *cmp.Description))
	}
	builder.WriteString(fmt.Sprintf("Название: %s\nТекст рекламы: %s\nЛимит показов: %d\nЛимит переходов: %d\nЦена за показ: %.2f\nЦена за переход: %.2f\nДата начала: %d\nДата конца: %d", cmp.AdTitle, cmp.AdTitle, *cmp.ImpressionsLimit, *cmp.ClicksLimit, cmp.CostPerImpression, cmp.CostPerClick, *cmp.StartDate, *cmp.EndDate))
	if cmp.TargetingAgeFrom != nil {
		builder.WriteString(fmt.Sprintf("\nНижняя граница возраста: %d", *cmp.TargetingAgeFrom))
	}
	if cmp.TargetingAgeTo != nil {
		builder.WriteString(fmt.Sprintf("\nВерхняя граница возраста: %d", *cmp.TargetingAgeTo))
	}
	if cmp.TargetingGender != nil {
		builder.WriteString(fmt.Sprintf("\nГендер: %s", *cmp.TargetingGender))
	}
	if cmp.TargetingLocation != nil {
		builder.WriteString(fmt.Sprintf("\nМестоположение: %s", *cmp.TargetingLocation))
	}
	return builder.String()
}
func (h AdHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	cmp, cErr := h.Handler.CampaignService.GetByID(data.AdvertiserID, data.Campaign.ID)
	if cErr != nil {
		h.Handler.Log.Error("", zap.Error(cErr.Err))
		msg.Text = "Не получилось найти рекламу!"
		msg.ReplyMarkup = getAdButtons()
		return msg
	}
	data.Campaign = cmp
	if data.Campaign.ImageUrl != nil {
		err := data.SendImage(h.Handler, *data.Campaign.ImageUrl)
		if err != nil {
			h.Handler.Log.Error(err.Error())
		}
	}
	msg.Text = buildAd(data.Campaign)
	msg.ReplyMarkup = getAdButtons()
	return msg
}

func (h AdHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}

	if update.CallbackQuery == nil {
		transition.Text = "Пожалуйста нажмите на кнопку"
		transition.ReplyMarkup = getAdButtons()
		return transition, data
	}

	msg := update.CallbackQuery.Data
	switch msg {
	case StatAd:
		data.Stat = &DailyStat{}
		return fsm.StateTransition(StatAdState), data
	case DailyStatAd:
		data.Stat = &DailyStat{Day: 0}
		return fsm.StateTransition(DailyStatAdState), data
	case UpdateAd:
		return fsm.StateTransition(UpdateImpressionsLimitState), data
	case AddImage:
		return fsm.StateTransition(AddImageState), data
	case DeleteAd:
		return fsm.StateTransition(DeleteAdState), data
	case Back:
		data.Campaign = nil
		if data.List == nil {
			data.List = &List{Offset: 0}
		}
		return fsm.StateTransition(ListOfAdsState), data
	default:
		transition.Text = "Пожалуйста нажмите на кнопку"
		transition.ReplyMarkup = getAdButtons()
		return transition, data
	}
}
func (h AdHandler) RemoveKeyboardBefore() bool {
	return true
}
func (h AdHandler) RemoveKeyboardAfter() bool {
	return true
}
