package botkit

import (
	fsm "github.com/Feolius/telegram-bot-fsm"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/xLeSHka/prod_2025_final/internal/app/tg/handler"
	"golang.org/x/net/context"
)

type SetModerationHandler struct {
	Handler *handler.TGHandler
}

func getAIButtons() tgbotapi.ReplyKeyboardMarkup {
	keyboardButtonRows := make([][]tgbotapi.KeyboardButton, 2)
	keyboardButtonRows[0] = tgbotapi.NewKeyboardButtonRow(tgbotapi.NewKeyboardButton(SwitchOn))
	keyboardButtonRows[1] = tgbotapi.NewKeyboardButtonRow(tgbotapi.NewKeyboardButton(SwitchOff))

	return tgbotapi.NewOneTimeReplyKeyboard(keyboardButtonRows...)
}
func (h SetModerationHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Включите или отключите модерацию, по умолчанию она выключена"
	msg.ReplyMarkup = getAIButtons()
	return msg
}

func (h SetModerationHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста включите или отключите модерацию, по умолчанию она выключена"
		transition.ReplyMarkup = getAIButtons()
		return transition, data
	}
	switch update.Message.Text {
	case SwitchOn:
		h.Handler.AI.SetModeration(true)
		transition.Text = "Модерация успшно включена!"
		transition.State = MenuState
		transition.ReplyMarkup = getMenuButtons()
		return transition, data
	case SwitchOff:
		h.Handler.AI.SetModeration(false)
		transition.Text = "Модерация успшно отключена!"
		transition.State = MenuState
		transition.ReplyMarkup = getMenuButtons()
		return transition, data
	default:
		transition.Text = "Пожалуйста включите или отключите модерацию, по умолчанию она выключена"
		transition.ReplyMarkup = getAIButtons()
		return transition, data
	}

}

type SetGenerationHandler struct {
	Handler *handler.TGHandler
}

func (h SetGenerationHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Включите или отключите генерацию описания для рекламы, по умолчанию она выключена"
	msg.ReplyMarkup = getAIButtons()
	return msg
}

func (h SetGenerationHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста включите или отключите генерацию описания для рекламы, по умолчанию она выключена"
		transition.ReplyMarkup = getAIButtons()
		return transition, data
	}
	switch update.Message.Text {
	case SwitchOn:
		h.Handler.AI.SetGeneration(true)
		transition.Text = "Генерация успшно включена!"
		transition.State = MenuState
		transition.ReplyMarkup = getMenuButtons()
		return transition, data
	case SwitchOff:
		h.Handler.AI.SetGeneration(false)
		transition.Text = "Генерация успшно отключена!"
		transition.State = MenuState
		transition.ReplyMarkup = getMenuButtons()
		return transition, data
	default:
		transition.Text = "Пожалуйста включите или отключите генерацию описания для рекламы, по умолчанию она выключена"
		transition.ReplyMarkup = getAIButtons()
		return transition, data
	}
}
