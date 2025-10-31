package botkit

import (
	"errors"
	fsm "github.com/Feolius/telegram-bot-fsm"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/google/uuid"
	"github.com/xLeSHka/prod_2025_final/internal/app/service"
	"github.com/xLeSHka/prod_2025_final/internal/app/tg/handler"
	"golang.org/x/net/context"
)

type SelectAdvertiserhandler struct {
	Handler *handler.TGHandler
}

func (h SelectAdvertiserhandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Введите uuid рекламодателя"
	msg.ReplyMarkup = getBackKeybard()
	return msg
}

func (h SelectAdvertiserhandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста введите uuid рекламодателя"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	msg := update.Message.Text
	switch msg {
	case Back:
		transition.ReplyMarkup = getMenuButtons()
		transition.State = MenuState
		return transition, data
	default:

		id, err := uuid.Parse(msg)
		if err != nil {
			transition.Text = "Не валидный uuid!\nПожалуйста введите uuid рекламодателя"
			transition.ReplyMarkup = getBackKeybard()
			return transition, data
		}
		_, cErr := h.Handler.AdvertiserService.GetByID(id)
		if cErr != nil {
			if errors.Is(cErr.Err, service.ErrNotFound) {
				transition.Text = "Указанный рекламодатель не наден!\nПожалуйста введите uuid рекламодателя"
				transition.ReplyMarkup = getBackKeybard()
				return transition, data
			}
		}
		transition.Text = "Успешный селект рекламодателя!"
		transition.State = AuthedMenuState
		transition.ReplyMarkup = getAuthedMenuButton()
		data.AdvertiserID = id
		return transition, data
	}
}
