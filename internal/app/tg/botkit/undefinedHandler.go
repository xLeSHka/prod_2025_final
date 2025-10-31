package botkit

import (
	fsm "github.com/Feolius/telegram-bot-fsm"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"golang.org/x/net/context"
)

type UndefinedStateHandler struct{}

func (h UndefinedStateHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	// It can be used for some general information.
	return fsm.TextMessageConfig("Введите /start чтобы перейти к меню")
}

func (h UndefinedStateHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	return fsm.Transition{}, data
}

type UnknownCommandMessageProvider struct{}

func (u UnknownCommandMessageProvider) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	// This message will be shown, if user enters command which is not handled by this bot.
	return fsm.TextMessageConfig("Неизвестная команда")
}
