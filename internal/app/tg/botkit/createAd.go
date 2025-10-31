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
	"strconv"
)

type AddImpressionsLimitHandler struct {
}

func (h AddImpressionsLimitHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Введите лимит на показы для рекламы"
	msg.ReplyMarkup = getBackKeybard()
	return msg
}

func (h AddImpressionsLimitHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста введите лимит на показы для рекламы"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	msg := update.Message.Text
	switch msg {
	case Back:
		transition.Text = "Выберите что вы хотите сделать"
		transition.ReplyMarkup = getAuthedMenuButton()
		transition.State = AuthedMenuState
		data.Campaign = nil
		return transition, data
	default:
		limit, err := strconv.Atoi(msg)
		if err != nil {
			transition.Text = "Лимит должен быть натуральным числом!\nПожалуйста введите лимит на показы для рекламы"
			transition.ReplyMarkup = getBackKeybard()
			return transition, data
		}
		if limit <= 0 {
			transition.Text = "Лимит должен быть натуральным числом!\nПожалуйста введите лимит на показы для рекламы"
			transition.ReplyMarkup = getBackKeybard()
			return transition, data
		}
		data.Campaign = &models.Campaign{ImpressionsLimit: &limit}
		return fsm.StateTransition(AddClicksLimitState), data
	}
}

type AddClicksLimitHandler struct {
}

func (h AddClicksLimitHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Введите лимит на переходы для рекламы"
	msg.ReplyMarkup = getBackKeybard()
	return msg
}

func (h AddClicksLimitHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста введите лимит на переходы для рекламы"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	msg := update.Message.Text
	switch msg {
	case Back:
		transition.Text = "Выберите что вы хотите сделать"
		transition.ReplyMarkup = getAuthedMenuButton()
		transition.State = AuthedMenuState
		data.Campaign = nil
		return transition, data
	default:
		limit, err := strconv.Atoi(msg)
		if err != nil {
			transition.Text = "Лимит должен быть натуральным числом!\nПожалуйста введите лимит на переходы для рекламы"
			transition.ReplyMarkup = getBackKeybard()
			return transition, data
		}
		if limit <= 0 {
			transition.Text = "Лимит должен быть натуральным числом!\nПожалуйста введите лимит на переходы для рекламы"
			transition.ReplyMarkup = getBackKeybard()
			return transition, data
		}
		if *data.Campaign.ImpressionsLimit < limit {
			transition.Text = "Лимит на показы не может быть меньше лимита на переходы!\nПожалуйста введите лимит на переходы для рекламы"
			transition.ReplyMarkup = getBackKeybard()
			return transition, data
		}
		data.Campaign.ClicksLimit = &limit
		return fsm.StateTransition(AddCostPerImpressionState), data
	}
}

type AddCostPerImpressionHandler struct {
}

func (h AddCostPerImpressionHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Введите цену за показ для рекламы"
	msg.ReplyMarkup = getBackKeybard()
	return msg
}

func (h AddCostPerImpressionHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста введите цену за показ для рекламы"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	msg := update.Message.Text
	switch msg {
	case Back:
		transition.Text = "Выберите что вы хотите сделать"
		transition.ReplyMarkup = getAuthedMenuButton()
		transition.State = AuthedMenuState
		data.Campaign = nil
		return transition, data
	default:
		cost, err := strconv.ParseFloat(msg, 64)
		if err != nil {
			transition.Text = "Цена должная быть действительным числом!\nПожалуйста введите цену за показ для рекламы"
			transition.ReplyMarkup = getBackKeybard()
			return transition, data
		}
		if cost <= 0 {
			transition.Text = "Цена должна быть больше 0!\nПожалуйста введите цену за показ для рекламы"
			transition.ReplyMarkup = getBackKeybard()
			return transition, data
		}
		data.Campaign.CostPerImpression = cost
		return fsm.StateTransition(AddCostPerClickState), data
	}
}

type AddCostPerClickHandler struct {
}

func (h AddCostPerClickHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Введите цену за переход для рекламы"
	msg.ReplyMarkup = getBackKeybard()
	return msg
}

func (h AddCostPerClickHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста введите цену за переход для рекламы"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	msg := update.Message.Text
	switch msg {
	case Back:
		transition.Text = "Выберите что вы хотите сделать"
		transition.ReplyMarkup = getAuthedMenuButton()
		transition.State = AuthedMenuState
		data.Campaign = nil
		return transition, data
	default:
		cost, err := strconv.ParseFloat(msg, 64)
		if err != nil {
			transition.Text = "Цена должная быть действительным числом!\nПожалуйста введите цену за переход для рекламы"
			transition.ReplyMarkup = getBackKeybard()
			return transition, data
		}
		if cost <= 0 {
			transition.Text = "Цена должна быть больше 0!\nПожалуйста введите цену за переход для рекламы"
			transition.ReplyMarkup = getBackKeybard()
			return transition, data
		}
		data.Campaign.CostPerImpression = cost
		return fsm.StateTransition(AddAdTitleState), data
	}
}

type AddAdTitleHandler struct {
}

func (h AddAdTitleHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Введите название для рекламы"
	msg.ReplyMarkup = getBackKeybard()
	return msg
}

func (h AddAdTitleHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста введите название для рекламы"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	msg := update.Message.Text
	switch msg {
	case Back:
		transition.Text = "Выберите что вы хотите сделать"
		transition.ReplyMarkup = getAuthedMenuButton()
		transition.State = AuthedMenuState
		data.Campaign = nil
		return transition, data
	default:
		title := msg
		if len(title) > 300 {
			transition.Text = "Слишком длинное название!\n Пожалуйста введите название для рекламы"
			transition.ReplyMarkup = getBackKeybard()
			return transition, data
		}
		data.Campaign.AdTitle = title
		return fsm.StateTransition(AddAdTextState), data
	}
}

type AddAdTextHandler struct {
}

func (h AddAdTextHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Введите текст для рекламы"
	msg.ReplyMarkup = getBackKeybard()
	return msg
}

func (h AddAdTextHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста введите текст для рекламы"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	msg := update.Message.Text
	switch msg {
	case Back:
		transition.Text = "Выберите что вы хотите сделать"
		transition.ReplyMarkup = getAuthedMenuButton()
		transition.State = AuthedMenuState
		data.Campaign = nil
		return transition, data
	default:
		title := msg
		if len(title) > 300 {
			transition.Text = "Слишком длинный текст!\n Пожалуйста введите текст для рекламы"
			transition.ReplyMarkup = getBackKeybard()
			return transition, data
		}
		data.Campaign.AdTitle = title
		return fsm.StateTransition(AddStartDateState), data
	}
}

type AddStartDateHandler struct {
	Handler *handler.TGHandler
}

func (h AddStartDateHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Введите дату начала для рекламы"
	msg.ReplyMarkup = getBackKeybard()
	return msg
}

func (h AddStartDateHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста введите дату начала для рекламы"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	msg := update.Message.Text
	switch msg {
	case Back:
		transition.Text = "Выберите что вы хотите сделать"
		transition.ReplyMarkup = getAuthedMenuButton()
		transition.State = AuthedMenuState
		data.Campaign = nil
		return transition, data
	default:
		date, err := strconv.Atoi(msg)
		if err != nil {
			transition.Text = "Дата должна быть целым числом!\nПожалуйста введите дату начала для рекламы"
			transition.ReplyMarkup = getBackKeybard()
			return transition, data
		}
		curDate := h.Handler.Cache.Get()
		if date < curDate {
			transition.Text = "Дата начала не может быть меньше текущей даты!\nПожалуйста введите дату начала для рекламы"
			transition.ReplyMarkup = getBackKeybard()
			return transition, data
		}
		data.Campaign.StartDate = &date
		return fsm.StateTransition(AddEndDateState), data
	}
}

type AddEndDateHandler struct {
}

func (h AddEndDateHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Введите дату окончания для рекламы"
	msg.ReplyMarkup = getBackKeybard()
	return msg
}

func (h AddEndDateHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста введите дату окончания для рекламы"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	msg := update.Message.Text
	switch msg {
	case Back:
		transition.Text = "Выберите что вы хотите сделать"
		transition.ReplyMarkup = getAuthedMenuButton()
		transition.State = AuthedMenuState
		data.Campaign = nil
		return transition, data
	default:
		date, err := strconv.Atoi(msg)
		if err != nil {
			transition.Text = "Дата должная быть целым числом!\nПожалуйста введите дату окончания для рекламы"
			transition.ReplyMarkup = getBackKeybard()
			return transition, data
		}

		if date < *data.Campaign.StartDate {
			transition.Text = "Дата окончания не может быть меньше даты начала!\nПожалуйста введите дату окончания для рекламы"
			transition.ReplyMarkup = getBackKeybard()
			return transition, data
		}
		data.Campaign.EndDate = &date
		return fsm.StateTransition(AddGenderTargetingState), data
	}
}
func getGenderTargetingButton() tgbotapi.ReplyKeyboardMarkup {
	keyboardButtonRows := make([][]tgbotapi.KeyboardButton, 4)
	keyboardButtonRows[0] = tgbotapi.NewKeyboardButtonRow(tgbotapi.NewKeyboardButton(MALEGender))
	keyboardButtonRows[1] = tgbotapi.NewKeyboardButtonRow(tgbotapi.NewKeyboardButton(FEMALEGender))
	keyboardButtonRows[2] = tgbotapi.NewKeyboardButtonRow(tgbotapi.NewKeyboardButton(SkipTargeting))
	keyboardButtonRows[3] = tgbotapi.NewKeyboardButtonRow(tgbotapi.NewKeyboardButton(Back))
	return tgbotapi.NewOneTimeReplyKeyboard(keyboardButtonRows...)
}

type AddGenderTargetingHandler struct {
}

func (h AddGenderTargetingHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Выберите таргетинг по гендеру"
	msg.ReplyMarkup = getGenderTargetingButton()
	return msg
}

func (h AddGenderTargetingHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста выберите таргетинг по гендеру"
		transition.ReplyMarkup = getGenderTargetingButton()
		return transition, data
	}
	gender := update.Message.Text
	switch gender {
	case MALEGender, FEMALEGender:
		data.Campaign.TargetingGender = &gender
		return fsm.StateTransition(AddAgeFromState), data
	case SkipTargeting:
		return fsm.StateTransition(AddAgeFromState), data
	case Back:
		data.Campaign = nil
		return fsm.StateTransition(AuthedMenuState), data
	default:
		transition.Text = "Пожалуйста выберите таргетинг по гендеру"
		transition.ReplyMarkup = getGenderTargetingButton()
		return transition, data
	}
}
func getSkipButton() tgbotapi.ReplyKeyboardMarkup {
	keyboardButtonRows := make([][]tgbotapi.KeyboardButton, 2)
	keyboardButtonRows[0] = tgbotapi.NewKeyboardButtonRow(tgbotapi.NewKeyboardButton(SkipTargeting))
	keyboardButtonRows[1] = tgbotapi.NewKeyboardButtonRow(tgbotapi.NewKeyboardButton(Back))
	return tgbotapi.NewOneTimeReplyKeyboard(keyboardButtonRows...)
}

type AddAgeFromHandler struct {
}

func (h AddAgeFromHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Введите нижнюю границу возраста для показа рекламы или пропустите этот этап"
	msg.ReplyMarkup = getSkipButton()
	return msg
}

func (h AddAgeFromHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста введите нижнюю границу возраста для показа рекламы или пропустите этот этап"
		transition.ReplyMarkup = getSkipButton()
		return transition, data
	}
	msg := update.Message.Text
	if msg == SkipTargeting {
		return fsm.StateTransition(AddAgeToState), data
	}
	if msg == Back {
		data.Campaign = nil
		return fsm.StateTransition(AuthedMenuState), data
	}
	age, err := strconv.Atoi(msg)
	if err != nil {
		transition.Text = "Возрасть должен быть целым числом!\nПожалуйста введите нижнюю границу возраста для показа рекламы или пропустите этот этап"
		transition.ReplyMarkup = getSkipButton()
		return transition, data
	}
	if age < 0 {
		transition.Text = "Возрасть не может быть меньше 0!\nПожалуйста введите нижнюю границу возраста для показа рекламы или пропустите этот этап"
		transition.ReplyMarkup = getSkipButton()
		return transition, data
	}
	if age > 100 {
		transition.Text = "Возрасть не может быть больше 100!\nПожалуйста введите нижнюю границу возраста для показа рекламы или пропустите этот этап"
		transition.ReplyMarkup = getSkipButton()
		return transition, data
	}
	data.Campaign.TargetingAgeFrom = &age
	return fsm.StateTransition(AddAgeToState), data
}

type AddAgeToHandler struct {
}

func (h AddAgeToHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Введите верхнюю границу возраста для показа рекламы или пропустите этот этап"
	msg.ReplyMarkup = getSkipButton()
	return msg
}

func (h AddAgeToHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста введите верхнюю границу возраста для показа рекламы или пропустите этот этап"
		transition.ReplyMarkup = getSkipButton()
		return transition, data
	}
	msg := update.Message.Text
	if msg == SkipTargeting {
		return fsm.StateTransition(AddLocationTargetingState), data
	}
	if msg == Back {
		data.Campaign = nil
		return fsm.StateTransition(AuthedMenuState), data
	}
	age, err := strconv.Atoi(msg)
	if err != nil {
		transition.Text = "Пожалуйста введите верхнюю границу возраста для показа рекламы или пропустите этот этап"
		transition.ReplyMarkup = getSkipButton()
		return transition, data
	}
	if data.Campaign.TargetingAgeFrom != nil {
		if age < *data.Campaign.TargetingAgeFrom {
			transition.Text = "Верхняя граница возраста не может быть меньше нижней!\nПожалуйста введите верхнюю границу возраста для показа рекламы или пропустите этот этап"
			transition.ReplyMarkup = getSkipButton()
			return transition, data
		}
	}
	if age > 100 {
		transition.Text = "Возрасть не может быть больше 100!\nПожалуйста введите верхнюю границу возраста для показа рекламы или пропустите этот этап"
		transition.ReplyMarkup = getSkipButton()
		return transition, data
	}
	data.Campaign.TargetingAgeTo = &age
	return fsm.StateTransition(AddLocationTargetingState), data
}

type AddLocationTargetingHandler struct {
	Handler *handler.TGHandler
}

func (h AddLocationTargetingHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Введите местоположение для показа рекламы или пропустите этот этап"
	msg.ReplyMarkup = getSkipButton()
	return msg
}

func (h AddLocationTargetingHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста введите местоположение для показа рекламы или пропустите этот этап"
		transition.ReplyMarkup = getSkipButton()
		return transition, data
	}
	msg := update.Message.Text
	if msg == SkipTargeting {
		data.Campaign.ID = uuid.New()
		data.Campaign.AdvertiserID = data.AdvertiserID
		cErr := h.Handler.CampaignService.CreateCampaign(data.Campaign)
		if cErr != nil {
			if errors.Is(cErr.Err, service.ErrNotFound) {
				transition.Text = "Ошибка создания рекламы, рекламодатель не найден!"
				transition.State = MenuState
				transition.ReplyMarkup = getMenuButtons()
				data.Campaign = nil
				data.AdvertiserID = uuid.Nil
				return transition, data
			}
			transition.Text = "Ошибка создания рекламы!"
			transition.ReplyMarkup = getAuthedMenuButton()
			transition.State = AuthedMenuState
			data.Campaign = nil
			return transition, data
		}
		transition.Text = "Реклама успешно создана! Её id = " + data.Campaign.ID.String() + "\n" + buildAd(data.Campaign)
		transition.State = AdState
		transition.ReplyMarkup = getAdButtons()
		return transition, data
	}
	if msg == Back {
		data.Campaign = nil
		return fsm.StateTransition(AuthedMenuState), data
	}
	if len(msg) > 300 {
		transition.Text = "Слишком длинное местоположение!\nПожалуйста введите местоположение для показа рекламы или пропустите этот этап"
		transition.ReplyMarkup = getSkipButton()
		return transition, data
	}
	data.Campaign.TargetingLocation = &msg
	data.Campaign.ID = uuid.New()
	data.Campaign.AdvertiserID = data.AdvertiserID
	cErr := h.Handler.CampaignService.CreateCampaign(data.Campaign)
	if cErr != nil {
		if errors.Is(cErr.Err, service.ErrNotFound) {
			transition.Text = "Ошибка создания рекламы, рекламодатель не найден!"
			transition.State = MenuState
			transition.ReplyMarkup = getMenuButtons()
			data.Campaign = nil
			data.AdvertiserID = uuid.Nil
			return transition, data
		}
		transition.Text = "Ошибка создания рекламы!"
		transition.State = AuthedMenuState
		transition.ReplyMarkup = getAuthedMenuButton()
		data.Campaign = nil
		return transition, data
	}
	transition.Text = "Реклама успешно создана! Её id = " + data.Campaign.ID.String() + "\n" + buildAd(data.Campaign)
	transition.State = AdState
	transition.ReplyMarkup = getAdButtons()
	return transition, data
}
