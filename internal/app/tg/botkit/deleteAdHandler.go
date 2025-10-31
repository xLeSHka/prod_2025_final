package botkit

import (
	"errors"
	fsm "github.com/Feolius/telegram-bot-fsm"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/xLeSHka/prod_2025_final/internal/app/service"
	"github.com/xLeSHka/prod_2025_final/internal/app/tg/handler"
	"golang.org/x/net/context"
)

type DeleteAdHandler struct {
	Handler *handler.TGHandler
}

func getDeleteButton() tgbotapi.InlineKeyboardMarkup {
	keyboardRows := make([][]tgbotapi.InlineKeyboardButton, 1)
	keyboardRows[0] = tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData(Yes, Yes), tgbotapi.NewInlineKeyboardButtonData(No, No))
	return tgbotapi.NewInlineKeyboardMarkup(keyboardRows...)
}
func (h DeleteAdHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Вы точно хотите удалить эту рекламу?"
	msg.ReplyMarkup = getDeleteButton()
	return msg
}
func (h DeleteAdHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.CallbackQuery == nil {
		transition.Text = "Пожалуйста нажмите на кнопку"
		transition.ReplyMarkup = getDeleteButton()
		return transition, data
	}
	msg := update.CallbackQuery.Data
	switch msg {
	case No:
		return fsm.StateTransition(AdState), data
	case Yes:
		cErr := h.Handler.CampaignService.DeleteCampaign(data.AdvertiserID, data.Campaign.ID)
		if cErr != nil {
			if errors.Is(cErr.Err, service.ErrForbidden) {
				data.Campaign = nil
				transition.Text = "Ошибка удаления рекламы, реклама не принадлежит рекламодателю!"
				transition.ReplyMarkup = getAuthedMenuButton()
				transition.State = AuthedMenuState
				data.Campaign = nil
				return transition, data
			}
			data.Campaign = nil
			transition.Text = "Ошибка удаления рекламы!"
			transition.ReplyMarkup = getAdButtons()
			transition.State = AdState
			return transition, data
		}
		transition.Text = "Реклама успешно удалена!"
		transition.ReplyMarkup = getAuthedMenuButton()
		transition.State = AuthedMenuState
		data.Campaign = nil
		return transition, data
	default:
		transition.Text = "Пожалуйста нажмите на кнопку"
		transition.ReplyMarkup = getDeleteButton()
		return transition, data
	}
}
