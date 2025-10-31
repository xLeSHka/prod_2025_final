package botkit

import (
	fsm "github.com/Feolius/telegram-bot-fsm"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/google/uuid"
	"golang.org/x/net/context"
)

type AuthedMenuStateHandler struct {
}

func getAuthedMenuButton() tgbotapi.ReplyKeyboardMarkup {
	keyboardButtonRows := make([][]tgbotapi.KeyboardButton, 6)
	keyboardButtonRows[0] = tgbotapi.NewKeyboardButtonRow(tgbotapi.NewKeyboardButton(CreateAd))
	keyboardButtonRows[1] = tgbotapi.NewKeyboardButtonRow(tgbotapi.NewKeyboardButton(AdsList))
	keyboardButtonRows[2] = tgbotapi.NewKeyboardButtonRow(tgbotapi.NewKeyboardButton(GetAd))
	keyboardButtonRows[3] = tgbotapi.NewKeyboardButtonRow(tgbotapi.NewKeyboardButton(StatAdv))
	keyboardButtonRows[4] = tgbotapi.NewKeyboardButtonRow(tgbotapi.NewKeyboardButton(DailyStatAdv))
	keyboardButtonRows[5] = tgbotapi.NewKeyboardButtonRow(tgbotapi.NewKeyboardButton(Back))

	return tgbotapi.NewOneTimeReplyKeyboard(keyboardButtonRows...)
}
func (h AuthedMenuStateHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Выберите что вы хотите сделать"
	msg.ReplyMarkup = getAuthedMenuButton()
	return msg
}
func (h AuthedMenuStateHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Выберите что вы хотите сделать"
		transition.ReplyMarkup = getAuthedMenuButton()
		return transition, data
	}
	data.ChatID = update.FromChat().ID
	switch update.Message.Text {
	case CreateAd:
		return fsm.StateTransition(AddImpressionsLimitState), data
	case AdsList:
		data.List = &List{Offset: 0}
		return fsm.StateTransition(ListOfAdsState), data
	case GetAd:
		return fsm.StateTransition(GetAdState), data
	case StatAdv:
		data.Stat = &DailyStat{}
		return fsm.StateTransition(StatAdvState), data
	case DailyStatAdv:
		data.Stat = &DailyStat{Day: 0}
		data.List = &List{Offset: 0}
		return fsm.StateTransition(DailyStatAdvState), data
	case Back:
		data.AdvertiserID = uuid.Nil
		return fsm.StateTransition(MenuState), data
	default:
		transition.Text = "Выберите что вы хотите сделать"
		transition.ReplyMarkup = getAuthedMenuButton()
		return transition, data
	}
}

func (h AuthedMenuStateHandler) RemoveKeyboardAfter() bool {
	return true
}
