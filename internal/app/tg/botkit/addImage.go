package botkit

import (
	"bytes"
	"fmt"
	fsm "github.com/Feolius/telegram-bot-fsm"
	"github.com/bachvtuan/mime2extension"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/xLeSHka/prod_2025_final/internal/app/tg/handler"
	"github.com/xLeSHka/prod_2025_final/internal/models"
	"go.uber.org/zap"
	"golang.org/x/net/context"
	"net/http"
)

type AddImageHandler struct {
	Handler *handler.TGHandler
}

func (h AddImageHandler) MessageFn(ctx context.Context, data Data) fsm.MessageConfig {
	msg := fsm.MessageConfig{}
	msg.Text = "Отправьте изображение в чат!"
	msg.ReplyMarkup = getBackKeybard()
	return msg
}
func (h AddImageHandler) TransitionFn(ctx context.Context, update *tgbotapi.Update, data Data) (fsm.Transition, Data) {
	transition := fsm.Transition{}
	if update.Message == nil {
		transition.Text = "Пожалуйста отправьте изображение в чат!"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	text := update.Message.Text
	if text != "" {
		if text == Back {
			return fsm.StateTransition(AdState), data
		} else {
			transition.Text = "Пожалуйста отправьте изображение в чат или нажмите кнопку!"
			transition.ReplyMarkup = getBackKeybard()
			return transition, data
		}
	}
	if update.Message.Photo == nil {
		transition.Text = "Пожалуйста отправьте изображение в чат!"
		transition.ReplyMarkup = getBackKeybard()
		return transition, data
	}
	photos := update.Message.Photo
	toSave, err := h.Handler.Api.GetFile(tgbotapi.FileConfig{FileID: photos[0].FileID})
	if err != nil {
		h.Handler.Log.Error(err.Error())
		transition.Text = "Не получилось поулчить ссылку на изображение!\n" + buildAd(data.Campaign)
		transition.ReplyMarkup = getAdButtons()
		transition.State = AdState
		return transition, data
	}
	url := fmt.Sprintf("https://api.telegram.org/file/bot%s/%s", h.Handler.Api.Token, toSave.FilePath)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		h.Handler.Log.Error(err.Error())
		transition.Text = "Не получилось создать запрос на получение файла!\n" + buildAd(data.Campaign)
		transition.ReplyMarkup = getAdButtons()
		transition.State = AdState
		return transition, data
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		h.Handler.Log.Error(err.Error())
		transition.Text = "Не получилось отправить запрос на получение файла!\n" + buildAd(data.Campaign)
		transition.ReplyMarkup = getAdButtons()
		transition.State = AdState
		return transition, data
	}
	if resp.StatusCode != http.StatusOK {
		transition.Text = "Не удалось получить файл!\n" + buildAd(data.Campaign)
		transition.ReplyMarkup = getAdButtons()
		transition.State = AdState
		return transition, data
	}
	defer resp.Body.Close()
	buff := &bytes.Buffer{}
	_, err = buff.ReadFrom(resp.Body)
	if err != nil {
		h.Handler.Log.Error(err.Error())
		transition.Text = "Не получилось прочитать файл в буфер!\n" + buildAd(data.Campaign)
		transition.ReplyMarkup = getAdButtons()
		transition.State = AdState
		return transition, data
	}
	mime := http.DetectContentType(buff.Bytes())
	h.Handler.Log.Info("mimetype", zap.String("type", mime))
	_, ext := mime2extension.Extension(mime)
	f := &models.File{
		Filename: data.Campaign.ID.String() + "." + ext,
		File:     buff,
		Size:     int64(toSave.FileSize),
		Mimetype: mime,
	}
	imageURL, cErr := h.Handler.CampaignService.AddImage(f, data.Campaign.ID, data.AdvertiserID)
	if cErr != nil {
		h.Handler.Log.Error("failed add image", zap.Error(cErr.Err))
		transition.Text = "Не получилось загрузить изображение!\n" + buildAd(data.Campaign)
		transition.ReplyMarkup = getAdButtons()
		transition.State = AdState
		return transition, data
	}
	data.Campaign.ImageUrl = &imageURL
	err = data.SendImage(h.Handler, imageURL)
	if err != nil {
		h.Handler.Log.Error("failed send image", zap.Error(cErr.Err))
		transition.Text = "Не получилось отправить изображение!\n" + buildAd(data.Campaign)
		transition.ReplyMarkup = getAdButtons()
		transition.State = AdState
		return transition, data
	}
	transition.Text = "изображение успешно загружено!\n" + buildAd(data.Campaign)
	transition.ReplyMarkup = getAdButtons()
	transition.State = AdState
	return transition, data
}
