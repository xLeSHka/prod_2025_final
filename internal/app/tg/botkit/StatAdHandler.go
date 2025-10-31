package botkit

import (
	"fmt"
	fsm "github.com/Feolius/telegram-bot-fsm"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/xLeSHka/prod_2025_final/internal/app/tg/handler"
	"github.com/xLeSHka/prod_2025_final/internal/models"
	"go.uber.org/zap"
	"golang.org/x/net/context"
	"math"
	"strings"
)

type AdStatHandler struct {
	Handler *handler.TGHandler
}

func getBackButton() tgbotapi.InlineKeyboardMarkup {
	keyboard := make([][]tgbotapi.InlineKeyboardButton, 1)
	keyboard[0] = tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData(Back, Back))
	return tgbotapi.NewInlineKeyboardMarkup(keyboard...)
}
func buildStat(price *models.Price, day *int) string {
	builder := strings.Builder{}
	builder.WriteString(fmt.Sprintf("Статистика \nКоличество показов: %d\nКоличество переходов: %d\n", price.ImpressionsCount, price.ClicksCount))
	if price.SpentClicks == math.NaN() || price.SpentClicks == math.Inf(1) {
		price.SpentClicks = 0
	}
	if price.SpentImpressions == math.NaN() || price.SpentImpressions == math.Inf(1) {
		price.SpentImpressions = 0
	}
	builder.WriteString(fmt.Sprintf("Потрачено на показы: %.2f\nПотрачено на переходы: %.2f\nВсего потрачено: %.2f\n",
		price.SpentImpressions, price.SpentClicks, price.SpentClicks+price.SpentImpressions))
	if price.ImpressionsCount > 0 {
		builder.WriteString(fmt.Sprintf("Конверсия: %.2f", float64(price.ClicksCount)/float64(price.ImpressionsCount)*100))
	} else {
		builder.WriteString(fmt.Sprintf("Конверсия: %.2f", 0.0))
	}
	if day != nil {
		builder.WriteString(fmt.Sprintf("\nДень: %d", *day))
	}
	return builder.String()
}
func (h AdStatHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.ReplyMarkup = getBackButton()
	prices, err := h.Handler.AdvertiserService.GetCampStat(data.Campaign.ID)
	if err != nil {
		h.Handler.Log.Error("failed get cmp stat", zap.Error(err))
		msg.Text = "Не получилось получить статистику по промокоду!"
		return msg
	}
	data.Stat.price = prices
	msg.Text = buildStat(prices, nil)
	return msg
}

func (h AdStatHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.CallbackQuery == nil {
		transition.Text = "Пожалуйста нажмите на кнопку!\n" + buildStat(data.Stat.price, nil)
		transition.ReplyMarkup = getBackButton()
		return transition, data
	}
	switch update.CallbackQuery.Data {
	case Back:
		data.Stat = nil
		return fsm.StateTransition(AdState), data
	default:
		transition.Text = "Пожалуйста нажмите на кнопку!\n" + buildStat(data.Stat.price, nil)
		transition.ReplyMarkup = getBackButton()
		return transition, data
	}
}
func getDailyStat(prices []*models.Price, day int) tgbotapi.InlineKeyboardMarkup {
	keyboardButtonRows := make([][]tgbotapi.InlineKeyboardButton, 0, 2)

	if len(prices) == 0 {
		keyboardButtonRows = append(keyboardButtonRows, tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData(Back, Back)))
		return tgbotapi.NewInlineKeyboardMarkup(keyboardButtonRows...)
	}
	navigation := tgbotapi.NewInlineKeyboardRow()
	if len(prices) > 1 && day > 0 {
		navigation = append(navigation, tgbotapi.NewInlineKeyboardButtonData(Left, Left))
	}
	if len(prices) > 1 && day < len(prices) {
		navigation = append(navigation, tgbotapi.NewInlineKeyboardButtonData(Right, Right))
	}
	if len(prices) > 1 && (day > 0 || day < len(prices)) {
		keyboardButtonRows = append(keyboardButtonRows, navigation)
	}
	keyboardButtonRows = append(keyboardButtonRows, tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData(Back, Back)))
	return tgbotapi.NewInlineKeyboardMarkup(keyboardButtonRows...)
}

type DailyAdStatHandler struct {
	Handler *handler.TGHandler
}

func (h DailyAdStatHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	prices, err := h.Handler.AdvertiserService.GetDailyCampStat(data.Campaign.ID)
	if err != nil {
		h.Handler.Log.Error("failed get daily scmp stat", zap.Error(err))

		return fsm.TextMessageConfig("Не получилось ежедневную статистику по рекламе!")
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

func (h DailyAdStatHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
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
		return fsm.StateTransition(AdState), data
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
