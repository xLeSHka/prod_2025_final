package botkit

import (
	fsm "github.com/Feolius/telegram-bot-fsm"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/xLeSHka/prod_2025_final/internal/app/tg/handler"
	"go.uber.org/zap"
	"golang.org/x/net/context"
)

type AdvStatHandler struct {
	Handler *handler.TGHandler
}

func (h AdvStatHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.ReplyMarkup = getBackButton()
	prices, err := h.Handler.AdvertiserService.GetAdvertiserStat(data.AdvertiserID)
	if err != nil {
		h.Handler.Log.Error("failed get adv stat", zap.Error(err))
		msg.Text = "Не получилось получить статистику по рекламодателю!"
		return msg
	}
	data.Stat.price = prices
	msg.Text = buildStat(prices, nil)
	return msg
}

func (h AdvStatHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.CallbackQuery == nil {
		transition.Text = "Пожалуйста нажмите на кнопку!\n" + buildStat(data.Stat.price, nil)
		transition.ReplyMarkup = getBackButton()
		return transition, data
	}
	switch update.CallbackQuery.Data {
	case Back:
		data.Stat = nil
		return fsm.StateTransition(AuthedMenuState), data
	default:
		transition.Text = "Пожалуйста нажмите на кнопку!\n" + buildStat(data.Stat.price, nil)
		transition.ReplyMarkup = getBackButton()
		return transition, data
	}
}

type DailyAdvStatHandler struct {
	Handler *handler.TGHandler
}

func (h DailyAdvStatHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	prices, err := h.Handler.AdvertiserService.GetDailyAdvertiserStat(data.AdvertiserID)
	if err != nil {
		h.Handler.Log.Error("failed get cmp stat", zap.Error(err))
		msg.Text = "Не получилось получить ежедневную статистику по рекламодателю!"
		msg.ReplyMarkup = getBackButton()
		return msg
	}
	data.Stat.Prices = prices

	msg.ReplyMarkup = getDailyStat(data.Stat.Prices, data.Stat.Day)
	if len(data.Stat.Prices) > 0 {
		date := data.Stat.Prices[data.Stat.Day].Date
		msg.Text = buildStat(data.Stat.Prices[data.Stat.Day], &date)
	} else {
		msg.Text = "Статистика не найдена!"
	}
	return msg
}

func (h DailyAdvStatHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.CallbackQuery == nil {
		transition.ReplyMarkup = getDailyStat(data.Stat.Prices, data.Stat.Day)
		date := data.Stat.Prices[data.Stat.Day].Date
		transition.Text = "Пожалуйста нажмите на кнопку!\n" + buildStat(data.Stat.Prices[data.Stat.Day], &date)
		return transition, data
	}
	msg := update.CallbackQuery.Data
	switch msg {
	case Left:
		data.Stat.Day -= 1
		transition.ReplyMarkup = getDailyStat(data.Stat.Prices, data.Stat.Day)
		date := data.Stat.Prices[data.Stat.Day].Date
		transition.Text = buildStat(data.Stat.Prices[data.Stat.Day], &date)
		return transition, data
	case Right:
		data.Stat.Day += 1
		transition.ReplyMarkup = getDailyStat(data.Stat.Prices, data.Stat.Day)
		date := data.Stat.Prices[data.Stat.Day].Date
		transition.Text = buildStat(data.Stat.Prices[data.Stat.Day], &date)
		return transition, data
	case Back:
		data.Stat = nil
		data.List = nil
		return fsm.StateTransition(AuthedMenuState), data
	default:
		transition.ReplyMarkup = getDailyStat(data.Stat.Prices, data.Stat.Day)
		if len(data.Stat.Prices) > 0 {

			date := data.Stat.Prices[data.Stat.Day].Date
			transition.Text = "Пожалуйста нажмите на кнопку!\n" + buildStat(data.Stat.Prices[data.Stat.Day], &date)
		} else {
			transition.Text = "Статистика не найдена!"
		}
		return transition, data
	}
}
