package botkit

import (
	fsm "github.com/Feolius/telegram-bot-fsm"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"golang.org/x/net/context"
)

func getMenuButtons() tgbotapi.ReplyKeyboardMarkup {
	keyboardButtonRows := make([][]tgbotapi.KeyboardButton, 3)
	keyboardButtonRows[0] = tgbotapi.NewKeyboardButtonRow(tgbotapi.NewKeyboardButton(CreateAdvertiser))
	keyboardButtonRows[1] = tgbotapi.NewKeyboardButtonRow(tgbotapi.NewKeyboardButton(SelectAdvertiser))
	keyboardButtonRows[2] = tgbotapi.NewKeyboardButtonRow(tgbotapi.NewKeyboardButton(SetModeration), tgbotapi.NewKeyboardButton(SetGeneration))
	return tgbotapi.NewOneTimeReplyKeyboard(keyboardButtonRows...)
}

type MenuStateHandler struct{}

func (h MenuStateHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	messageConfig := fsm.MessageConfig{}
	messageConfig.Text = "Выберите что вы хотите сделать"
	messageConfig.ReplyMarkup = getMenuButtons()
	return messageConfig
}

func (h MenuStateHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста нажмите на одну из кнопок"
		transition.ReplyMarkup = getMenuButtons()
		return transition, data
	}
	switch update.Message.Text {
	case CreateAdvertiser:
		return fsm.StateTransition(AddAdvertiserUUIDState), data
	case SelectAdvertiser:
		return fsm.StateTransition(SelectAdvertiserState), data
	case SetModeration:
		return fsm.StateTransition(SetModerationState), data
	case SetGeneration:
		return fsm.StateTransition(SetGenerationState), data
	default:
		transition.Text = "Пожалуйста нажмите на одну из кнопок"
		transition.ReplyMarkup = getMenuButtons()
		return transition, data
	}
}

func (h MenuStateHandler) RemoveKeyboardAfter() bool {
	return true
}
