package botkit

import (
	"errors"
	fsm "github.com/Feolius/telegram-bot-fsm"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/google/uuid"
	"github.com/xLeSHka/prod_2025_final/internal/app/service"
	"github.com/xLeSHka/prod_2025_final/internal/app/tg/handler"
	"github.com/xLeSHka/prod_2025_final/internal/models"
	"go.uber.org/zap"
	"golang.org/x/net/context"
	"strconv"
)

type UpdateImpressionsLimitHandler struct {
	Handler *handler.TGHandler
}

func (h UpdateImpressionsLimitHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	data.Campaign, _ = h.Handler.CampaignService.GetByID(data.AdvertiserID, data.Campaign.ID)
	msg.Text = "Введите лимит на показы для рекламы если реклама еще не началась, иначе введите старое значение"
	tgbotapi.NewEditMessageText()
	msg.ReplyMarkup = getBackKeybard()
	return msg
}

func (h UpdateImpressionsLimitHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}

	if update.Message == nil {
		transition.Text = "Пожалуйста введите лимит на показы для рекламы если реклама еще не началась, иначе введите старое значение"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	msg := update.Message.Text
	if msg == Back {
		data.updateCampaign = nil
		return fsm.StateTransition(AdState), data
	}
	limit, err := strconv.Atoi(msg)
	if err != nil {
		transition.Text = "Лимит должен быть натуральным числом!\nПожалуйста введите лимит на показы для рекламы если реклама еще не началась, иначе введите старое значение"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	if limit <= 0 {
		transition.Text = "Лимит должен быть натуральным числом!\nПожалуйста введите лимит на показы для рекламы если реклама еще не началась, иначе введите старое значение"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	curDay := h.Handler.Cache.Get()
	if *data.Campaign.StartDate <= curDay && *data.Campaign.EndDate >= curDay {
		if limit != *data.Campaign.ImpressionsLimit {
			transition.Text = "Нельзя изменять лимит на показы после старта рекламы!\nПожалуйста введите лимит на показы для рекламы если реклама еще не началась, иначе введите старое значение"
			transition.ReplyMarkup = getBackKeybard()
			return transition, data
		}
	} else if *data.Campaign.EndDate < curDay {
		transition.Text = "Нельзя изменять рекламную кампанию после конца!"
		transition.ReplyMarkup = getAuthedMenuButton()
		transition.State = AuthedMenuState
		data.Campaign = nil
		return transition, data
	}
	data.updateCampaign = &UpdateCampaign{
		Day:     curDay,
		updated: &models.Campaign{ImpressionsLimit: &limit},
	}
	return fsm.StateTransition(UpdateClicksLimitState), data
}

type UpdateClicksLimitHandler struct {
}

func (h UpdateClicksLimitHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Введите лимит на переходы для рекламы если реклама еще не началась, иначе введите старое значение"
	msg.ReplyMarkup = getBackKeybard()
	return msg
}

func (h UpdateClicksLimitHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста введите лимит на переходы для рекламы если реклама еще не началась, иначе введите старое значение"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	msg := update.Message.Text
	if msg == Back {
		data.updateCampaign = nil
		return fsm.StateTransition(AdState), data
	}
	limit, err := strconv.Atoi(msg)
	if err != nil {
		transition.Text = "Лимит должен быть натуральным числом!\nПожалуйста введите лимит на переходы для рекламы если реклама еще не началась, иначе введите старое значение"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	if limit <= 0 {
		transition.Text = "Лимит должен быть натуральным числом!\nПожалуйста введите лимит на переходы для рекламы если реклама еще не началась, иначе введите старое значение"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	if *data.Campaign.StartDate <= data.updateCampaign.Day && *data.Campaign.EndDate >= data.updateCampaign.Day {
		if limit != *data.Campaign.ClicksLimit {
			transition.Text = "Нельзя изменять лимит на переходы после старта рекламы!\nПожалуйста введите лимит на показы для рекламы если реклама еще не началась, иначе введите старое значение"
			transition.ReplyMarkup = getBackKeybard()
			return transition, data
		}
	}
	if *data.updateCampaign.updated.ImpressionsLimit < limit {
		transition.Text = "Лимит на показы не может быть меньше лимита на переходы!\nПожалуйста введите лимит на переходы для рекламы если реклама еще не началась, иначе введите старое значение"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	data.updateCampaign.updated.ClicksLimit = &limit
	return fsm.StateTransition(UpdateCostPerImpressionState), data
}

type UpdateCostPerImpressionHandler struct {
}

func (h UpdateCostPerImpressionHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Введите цену за показ для рекламы"
	msg.ReplyMarkup = getBackKeybard()
	return msg
}

func (h UpdateCostPerImpressionHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста введите цену за показ для рекламы"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	msg := update.Message.Text
	if msg == Back {
		data.updateCampaign = nil
		return fsm.StateTransition(AdState), data
	}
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
	data.updateCampaign.updated.CostPerImpression = cost
	return fsm.StateTransition(UpdateCostPerClickState), data
}

type UpdateCostPerClickHandler struct {
}

func (h UpdateCostPerClickHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Введите цену за переход для рекламы"
	msg.ReplyMarkup = getBackKeybard()
	return msg
}

func (h UpdateCostPerClickHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста введите цену за переход для рекламы"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	msg := update.Message.Text
	if msg == Back {
		data.updateCampaign = nil
		return fsm.StateTransition(AdState), data
	}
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
	data.updateCampaign.updated.CostPerClick = cost
	return fsm.StateTransition(UpdateAdTitleState), data
}

type UpdateAdTitleHandler struct {
}

func (h UpdateAdTitleHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Введите название для рекламы"
	msg.ReplyMarkup = getBackKeybard()
	return msg
}

func (h UpdateAdTitleHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста введите название для рекламы"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	msg := update.Message.Text
	if msg == Back {
		data.updateCampaign = nil
		return fsm.StateTransition(AdState), data
	}
	title := update.Message.Text
	if len(title) > 300 {
		transition.Text = "Слишком длинное название!\n Пожалуйста введите название для рекламы"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	data.updateCampaign.updated.AdTitle = title
	return fsm.StateTransition(UpdateAdTextState), data
}

type UpdateAdTextHandler struct {
}

func (h UpdateAdTextHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Введите текст для рекламы"
	msg.ReplyMarkup = getBackKeybard()
	return msg
}

func (h UpdateAdTextHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста введите текст для рекламы"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	msg := update.Message.Text
	if msg == Back {
		data.updateCampaign = nil
		return fsm.StateTransition(AdState), data
	}
	title := update.Message.Text
	if len(title) > 300 {
		transition.Text = "Слишком длинный текст!\n Пожалуйста введите текст для рекламы"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	data.updateCampaign.updated.AdTitle = title
	return fsm.StateTransition(UpdateStartDateState), data
}

type UpdateStartDateHandler struct {
}

func (h UpdateStartDateHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Введите дату начала для рекламы если реклама еще не началась, иначе введите старое значение"
	msg.ReplyMarkup = getBackKeybard()
	return msg
}

func (h UpdateStartDateHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста введите текст для рекламы"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	msg := update.Message.Text
	if msg == Back {
		data.updateCampaign = nil
		return fsm.StateTransition(AdState), data
	}
	if update.Message == nil {
		transition.Text = "Пожалуйста введите дату начала для рекламы если реклама еще не началась, иначе введите старое значение"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	date, err := strconv.Atoi(update.Message.Text)
	if err != nil {
		transition.Text = "Дата должна быть целым числом!\nПожалуйста введите дату начала для рекламы если реклама еще не началась, иначе введите старое значение"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	if *data.Campaign.StartDate <= data.updateCampaign.Day && *data.Campaign.EndDate >= data.updateCampaign.Day {
		if date != *data.Campaign.StartDate {
			transition.Text = "Нельзя изменять дату начала рекламы после старта рекламы!\nПожалуйста введите дату начала для рекламы если реклама еще не началась, иначе введите старое значение"
			transition.ReplyMarkup = getBackKeybard()
			return transition, data
		}
	}

	data.updateCampaign.updated.StartDate = &date
	return fsm.StateTransition(UpdateEndDateState), data
}

type UpdateEndDateHandler struct {
}

func (h UpdateEndDateHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Введите дату окончания для рекламы если реклама еще не началась, иначе введите старое значение"
	msg.ReplyMarkup = getBackKeybard()
	return msg
}

func (h UpdateEndDateHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста введите дату окончания для рекламы если реклама еще не началась, иначе введите старое значение"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	msg := update.Message.Text
	if msg == Back {
		data.updateCampaign = nil
		return fsm.StateTransition(AdState), data
	}
	date, err := strconv.Atoi(update.Message.Text)
	if err != nil {
		transition.Text = "Дата должная быть целым числом!\nПожалуйста введите дату окончания для рекламы если реклама еще не началась, иначе введите старое значение"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	if *data.Campaign.StartDate <= data.updateCampaign.Day && *data.Campaign.EndDate >= data.updateCampaign.Day {
		if date != *data.Campaign.EndDate {
			transition.Text = "Нельзя изменять дату конца рекламы после старта рекламы!\nПожалуйста введите дату окончания для рекламы если реклама еще не началась, иначе введите старое значение"
			transition.ReplyMarkup = getBackKeybard()
			return transition, data
		}
	}
	if date < *data.updateCampaign.updated.StartDate {
		transition.Text = "Дата окончания не может быть меньше даты начала!\nПожалуйста введите дату окончания для рекламы если реклама еще не началась, иначе введите старое значение"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	data.updateCampaign.updated.EndDate = &date
	return fsm.StateTransition(UpdateGenderTargetingState), data
}

type UpdateGenderTargetingHandler struct {
}

func (h UpdateGenderTargetingHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Выберите таргетинг по гендеру"
	msg.ReplyMarkup = getGenderTargetingButton()
	return msg
}

func (h UpdateGenderTargetingHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста выберите таргетинг по гендеру"
		transition.ReplyMarkup = getGenderTargetingButton()
		return transition, data
	}
	gender := update.Message.Text
	switch gender {
	case MALEGender, FEMALEGender:
		data.updateCampaign.updated.TargetingGender = &gender
		return fsm.StateTransition(UpdateAgeFromState), data
	case SkipTargeting:
		return fsm.StateTransition(UpdateAgeFromState), data
	case Back:
		data.updateCampaign = nil
		return fsm.StateTransition(AdState), data
	default:
		transition.Text = "Пожалуйста выберите таргетинг по гендеру"
		transition.ReplyMarkup = getGenderTargetingButton()
		return transition, data
	}
}

type UpdateAgeFromHandler struct {
}

func (h UpdateAgeFromHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Введите нижнюю границу возраста для показа рекламы или пропустите этот этап"
	msg.ReplyMarkup = getSkipButton()
	return msg
}

func (h UpdateAgeFromHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста введите нижнюю границу возраста для показа рекламы или пропустите этот этап"
		transition.ReplyMarkup = getSkipButton()
		return transition, data
	}
	msg := update.Message.Text
	if msg == Back {
		data.updateCampaign = nil
		return fsm.StateTransition(AdState), data
	}
	if msg == SkipTargeting {
		return fsm.StateTransition(UpdateAgeToState), data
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
	data.updateCampaign.updated.TargetingAgeFrom = &age
	return fsm.StateTransition(UpdateAgeToState), data
}

type UpdateAgeToHandler struct {
}

func (h UpdateAgeToHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Введите верхнюю границу возраста для показа рекламы или пропустите этот этап"
	msg.ReplyMarkup = getSkipButton()
	return msg
}

func (h UpdateAgeToHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста введите верхнюю границу возраста для показа рекламы или пропустите этот этап"
		transition.ReplyMarkup = getSkipButton()
		return transition, data
	}
	msg := update.Message.Text
	if msg == SkipTargeting {
		return fsm.StateTransition(UpdateLocationTargetingState), data
	}
	if msg == Back {
		data.updateCampaign = nil
		return fsm.StateTransition(AdState), data
	}
	age, err := strconv.Atoi(msg)
	if err != nil {
		transition.Text = "Пожалуйста введите верхнюю границу возраста для показа рекламы или пропустите этот этап"
		transition.ReplyMarkup = getSkipButton()
		return transition, data
	}
	if data.updateCampaign.updated.TargetingAgeFrom != nil {
		if age < *data.updateCampaign.updated.TargetingAgeFrom {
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
	data.updateCampaign.updated.TargetingAgeTo = &age
	return fsm.StateTransition(UpdateLocationTargetingState), data
}

type UpdateLocationTargetingHandler struct {
	Handler *handler.TGHandler
}

func (h UpdateLocationTargetingHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Введите местоположение для показа рекламы или пропустите этот этап"
	msg.ReplyMarkup = getSkipButton()
	return msg
}

func (h UpdateLocationTargetingHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста введите местоположение для показа рекламы или пропустите этот этап"
		transition.ReplyMarkup = getSkipButton()
		return transition, data
	}
	msg := update.Message.Text
	if msg == Back {
		data.updateCampaign = nil
		return fsm.StateTransition(AdState), data
	}
	data.updateCampaign.updated.ImageUrl = data.Campaign.ImageUrl
	data.updateCampaign.updated.Description = data.Campaign.Description
	data.updateCampaign.updated.ID = data.Campaign.ID
	data.updateCampaign.updated.AdvertiserID = data.AdvertiserID
	if msg == SkipTargeting {
		_, cErr := h.Handler.CampaignService.UpdateCampaign(data.updateCampaign.updated)
		if cErr != nil {
			h.Handler.Log.Error(cErr.Error())
			if errors.Is(cErr.Err, service.ErrForbidden) {
				transition.Text = "Ошибка обновления рекламы, реклама не принадлежит рекламодателю!"
				transition.State = MenuState
				transition.ReplyMarkup = getMenuButtons()
				data.Campaign = nil
				data.updateCampaign = nil
				data.AdvertiserID = uuid.Nil
				return transition, data
			}
			transition.Text = "Ошибка обновления рекламы!"
			transition.ReplyMarkup = getAuthedMenuButton()
			transition.State = AuthedMenuState
			data.Campaign = nil
			data.updateCampaign = nil
			return transition, data
		}
		if data.updateCampaign.updated.ImageUrl != nil {
			err := data.SendImage(h.Handler, *data.updateCampaign.updated.ImageUrl)
			if err != nil {
				h.Handler.Log.Error("", zap.Error(err))

			}
		}
		transition.Text = "Реклама успешно обновлена!" + "\n" + buildAd(data.updateCampaign.updated)
		transition.State = AdState
		transition.ReplyMarkup = getAdButtons()
		data.Campaign = data.updateCampaign.updated
		data.updateCampaign = nil
		return transition, data
	}
	if len(msg) > 300 {
		transition.Text = "Слишком длинное местоположение!\nПожалуйста введите местоположение для показа рекламы или пропустите этот этап"
		transition.ReplyMarkup = getSkipButton()
		return transition, data
	}
	data.updateCampaign.updated.TargetingLocation = &msg
	_, cErr := h.Handler.CampaignService.UpdateCampaign(data.updateCampaign.updated)
	if cErr != nil {
		h.Handler.Log.Error(cErr.Error())
		if errors.Is(cErr.Err, service.ErrForbidden) {
			transition.Text = "Ошибка обновления рекламы, реклама не принадлежит рекламодателю!"
			transition.State = MenuState
			transition.ReplyMarkup = getMenuButtons()
			data.Campaign = nil
			data.updateCampaign = nil
			data.AdvertiserID = uuid.Nil
			return transition, data
		}
		transition.Text = "Ошибка обновления рекламы!"
		transition.ReplyMarkup = getAuthedMenuButton()
		transition.State = AuthedMenuState
		data.Campaign = nil
		data.updateCampaign = nil
		return transition, data
	}
	transition.Text = "Реклама успешно обновлена!" + "\n" + buildAd(data.updateCampaign.updated)
	if data.updateCampaign.updated.ImageUrl != nil {
		err := data.SendImage(h.Handler, *data.updateCampaign.updated.ImageUrl)
		if err != nil {
			h.Handler.Log.Error("", zap.Error(err))

		}
	}
	transition.State = AdState
	transition.ReplyMarkup = getAdButtons()
	data.Campaign = data.updateCampaign.updated
	data.updateCampaign = nil
	return transition, data
}
func (d Data) SendImage(Handler *handler.TGHandler, imageURL string) error {
	image, _, cErr := Handler.CampaignService.GetImage(imageURL)
	if cErr != nil {
		Handler.Log.Error("failed get image", zap.Error(cErr.Err))
		return cErr.Err
	}
	photoFileReader := tgbotapi.FileReader{
		Name:   imageURL,
		Reader: image,
	}
	_, err := Handler.Api.Send(tgbotapi.NewPhoto(d.ChatID, photoFileReader))
	if err != nil {
		Handler.Log.Error("failed send image", zap.Error(err))
		return err
	}
	return nil
}
