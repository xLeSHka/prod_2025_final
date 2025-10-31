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

type GetAdhandler struct {
	Handler *handler.TGHandler
}

func (h GetAdhandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Введите uuid рекламы"
	msg.ReplyMarkup = getBackKeybard()
	return msg
}

func (h GetAdhandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}

	if update.Message == nil {
		transition.Text = "Пожалуйста введите uuid рекламы"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	msg := update.Message.Text
	switch msg {
	case Back:
		return fsm.StateTransition(AuthedMenuState), data
	default:
		id, err := uuid.Parse(msg)
		if err != nil {
			transition.Text = "Не валидный uuid!\nПожалуйста введите uuid рекламы"
			transition.ReplyMarkup = getBackKeybard()
			return transition, data
		}
		cmp, cErr := h.Handler.CampaignService.GetByID(data.AdvertiserID, id)
		if cErr != nil {
			if errors.Is(cErr.Err, service.ErrForbidden) {
				transition.Text = "Указанная реклама не принадлежит рекламодателю!\nПожалуйста введите uuid рекламы"
				transition.ReplyMarkup = getBackKeybard()
				return transition, data
			}
			transition.Text = "Указанная реклама не надена!\nПожалуйста введите uuid рекламы"
			transition.ReplyMarkup = getBackKeybard()
			return transition, data
		}
		data.Campaign = cmp
		return fsm.StateTransition(AdState), data
	}
}
