package botkit

import (
	"errors"
	"fmt"
	fsm "github.com/Feolius/telegram-bot-fsm"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/google/uuid"
	"github.com/xLeSHka/prod_2025_final/internal/app/service"
	"github.com/xLeSHka/prod_2025_final/internal/app/tg/handler"
	"golang.org/x/net/context"
)

type ListOfAdsHandler struct {
	Handler *handler.TGHandler
}

func (d Data) getlistOfCampaign(handler *handler.TGHandler) tgbotapi.InlineKeyboardMarkup {

	cmps, total, err := handler.CampaignService.GetCampaigns(d.AdvertiserID, 10, d.List.Offset)
	keyboardButtonRows := make([][]tgbotapi.InlineKeyboardButton, 0, 2+min(total-int64(d.List.Offset*10), 10))
	if err != nil {
		keyboardButtonRows = append(keyboardButtonRows, tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData(Back, Back)))
		return tgbotapi.NewInlineKeyboardMarkup(keyboardButtonRows...)
	}
	d.List.AllPages = int((total - 1) / 10)

	if total == 0 {
		keyboardButtonRows = append(keyboardButtonRows, tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData(Back, Back)))
		return tgbotapi.NewInlineKeyboardMarkup(keyboardButtonRows...)
	}

	for i := 0; i < 10 && int64(i) < total-int64(d.List.Offset*10); i++ {
		keyboardButtonRows = append(keyboardButtonRows, tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData(cmps[i].ID.String(), cmps[i].ID.String())))
	}
	navigation := tgbotapi.NewInlineKeyboardRow()
	if d.List.Offset > 0 {
		navigation = append(navigation, tgbotapi.NewInlineKeyboardButtonData(Left, Left))
	}
	if d.List.Offset < d.List.AllPages {
		navigation = append(navigation, tgbotapi.NewInlineKeyboardButtonData(Right, Right))
	}
	if d.List.Offset > 0 || d.List.Offset < d.List.AllPages {
		keyboardButtonRows = append(keyboardButtonRows, navigation)
	}
	keyboardButtonRows = append(keyboardButtonRows, tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData(Back, Back)))
	return tgbotapi.NewInlineKeyboardMarkup(keyboardButtonRows...)
}
func (h ListOfAdsHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {

	msg := fsm.MessageConfig{}
	msg.ReplyMarkup = data.getlistOfCampaign(h.Handler)
	msg.Text = fmt.Sprintf("Список рекламных кампаний\nСтраница %d\\%d", data.List.Offset+1, data.List.AllPages+1)
	return msg
}

func (h ListOfAdsHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.CallbackQuery == nil {
		transition.ReplyMarkup = data.getlistOfCampaign(h.Handler)
		transition.Text = fmt.Sprintf("Пожалуйста нажмите на кнопку!\nСписок рекламных кампаний\nСтраница %d\\%d", data.List.Offset+1, data.List.AllPages+1)
		return transition, data
	}
	msg := update.CallbackQuery.Data
	switch msg {
	case Back:
		data.List = nil
		return fsm.StateTransition(AuthedMenuState), data
	case Left:
		data.List.Offset -= 1
		transition.ReplyMarkup = data.getlistOfCampaign(h.Handler)
		transition.Text = fmt.Sprintf("Список рекламных кампаний\nСтраница %d\\%d", data.List.Offset+1, data.List.AllPages+1)
		return transition, data
	case Right:
		data.List.Offset += 1
		transition.ReplyMarkup = data.getlistOfCampaign(h.Handler)
		transition.Text = fmt.Sprintf("Список рекламных кампаний\nСтраница %d\\%d", data.List.Offset+1, data.List.AllPages+1)
		return transition, data
	default:
		id, err := uuid.Parse(msg)
		if err != nil {
			transition.ReplyMarkup = data.getlistOfCampaign(h.Handler)
			transition.Text = fmt.Sprintf("Пожалуйста выберите одну из кнопок!\nСписок рекламных кампаний\nСтраница %d\\%d", data.List.Offset+1, data.List.AllPages+1)
			return transition, data
		}
		cmp, cErr := h.Handler.CampaignService.GetByID(data.AdvertiserID, id)
		if cErr != nil {
			if errors.Is(cErr.Err, service.ErrNotFound) {
				transition.State = AuthedMenuState
				transition.Text = "Указанная реклама не найдена!"
				transition.ReplyMarkup = getAuthedMenuButton()
				return transition, data
			}
		}
		data.Campaign = cmp
		return fsm.StateTransition(AdState), data
	}
}
func (h ListOfAdsHandler) RemoveKeyboardAfter() bool {
	return true
}
func (h ListOfAdsHandler) RemoveKeyboardBefore() bool {
	return true
}
