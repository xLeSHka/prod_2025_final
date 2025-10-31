package botkit

import (
	"errors"
	fsm "github.com/Feolius/telegram-bot-fsm"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/google/uuid"
	"github.com/xLeSHka/prod_2025_final/internal/app/service"
	"github.com/xLeSHka/prod_2025_final/internal/app/tg/handler"
	"github.com/xLeSHka/prod_2025_final/internal/models"
	"golang.org/x/net/context"
)

func getBackKeybard() tgbotapi.ReplyKeyboardMarkup {
	keyboardButtonRows := make([][]tgbotapi.KeyboardButton, 1)
	keyboardButtonRows[0] = tgbotapi.NewKeyboardButtonRow(tgbotapi.NewKeyboardButton(Back))
	return tgbotapi.NewOneTimeReplyKeyboard(keyboardButtonRows...)
}

type AddAdvertiserUUIDHandler struct {
}

func (h AddAdvertiserUUIDHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Введите uuid рекламодателя"
	msg.ReplyMarkup = getBackKeybard()
	return msg
}

func (h AddAdvertiserUUIDHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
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
			transition.Text = "Пожалуйста введите uuid рекламодателя"
			transition.ReplyMarkup = getBackKeybard()
			return transition, data
		}
		data.AdvertiserID = id
		return fsm.StateTransition(AddAdvertiserNameState), data
	}
}

type AddAdvertiserNameHandler struct {
	Handler *handler.TGHandler
}

func (h AddAdvertiserNameHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Введите имя рекламодателя"
	msg.ReplyMarkup = getBackKeybard()
	return msg
}

func (h AddAdvertiserNameHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста введите имя рекламодателя"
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
		cErr := h.Handler.AdvertiserService.CreateAdvertiser(&models.Advertiser{
			Name: msg,
			ID:   data.AdvertiserID,
		})
		if cErr != nil {
			if errors.Is(cErr.Err, service.ErrDuplicate) {
				data.AdvertiserID = uuid.Nil
				transition.Text = "Рекламодатель с таким uuid уже зарегистрирован!\nПожалуйста введите uuid рекламодателя"
				transition.State = AddAdvertiserUUIDState
				return transition, data
			}
			transition.Text = "Ошибка при создании рекламодателя!"
			transition.State = MenuState
			transition.ReplyMarkup = getMenuButtons()
			return transition, data
		}
		transition.State = AuthedMenuState
		transition.ReplyMarkup = getAuthedMenuButton()
		transition.Text = "Рекламодатель успешно добавлен!"
		return transition, data
	}
}
