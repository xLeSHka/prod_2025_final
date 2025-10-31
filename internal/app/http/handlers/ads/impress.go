package ads

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/xLeSHka/prod_2025_final/internal/app/http/httpErrors"
	"github.com/xLeSHka/prod_2025_final/internal/models"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/customError"
	"go.uber.org/zap"
	"html/template"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
)

func (r *Router) ImpressAd(c *gin.Context) {
	var query clientQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		r.Log.Error("ads.ImpressAd: error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, fmt.Errorf("ads.ImpressAd: failed bind request query, error: %w", err)).SendError(c)
		c.Abort()
		return
	}
	if query.ClientID == "00000000-0000-0000-0000-000000000000" {
		r.Log.Error("ads.ImpressAd: empty id error: ", zap.Error(httpErrors.ErrBadRequest))
		customError.New(http.StatusBadRequest, fmt.Errorf("ads.ImpressAd: %w", httpErrors.ErrBadRequest)).SendError(c)
		c.Abort()
		return
	}
	clientID, err := uuid.Parse(query.ClientID)
	if err != nil {
		r.Log.Error("ads.ImpressAd: failed parse clientID from query, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	campaign, cErr := r.ClientService.ImpressAd(clientID)
	if cErr != nil {
		r.Log.Error("ads.ImpressAd: failed impress ad to client, error: ", zap.Error(cErr.Err))
		cErr.SendError(c)
		c.Abort()
		return
	}
	imageURL := ""
	if campaign.ImageUrl == nil {
		r.Log.Info("ads.ImpressAd: success impress ad")
		c.JSON(http.StatusOK, mapAd(campaign))
		return
	}
	imageURL = *campaign.ImageUrl
	image, _, cErr := r.CampaignService.GetImage(imageURL)
	if cErr != nil {
		r.Log.Error("ads.ImpressAd: fail get image, error: ", zap.Error(cErr.Err))
		cErr.SendError(c)
		c.Abort()
		return
	}
	defer image.Close()
	buff := &bytes.Buffer{}
	buffWriter := io.Writer(buff)

	formWriter := multipart.NewWriter(buffWriter)
	formPart, err := formWriter.CreateFormFile("file", imageURL)
	if err != nil {
		r.Log.Error("ads.ImpressAd: create form image, error: ", zap.Error(err))
		customError.New(http.StatusInternalServerError, err).SendError(c)
		c.Abort()
		return
	}
	if _, err := io.Copy(formPart, image); err != nil {
		r.Log.Error("ads.ImpressAd: copy image, error: ", zap.Error(err))
		customError.New(http.StatusInternalServerError, err).SendError(c)
		c.Abort()
		return
	}
	formWriter.Close()

	buffReader := bytes.NewReader(buff.Bytes())
	formReader := multipart.NewReader(buffReader, formWriter.Boundary())

	multipartForm, err := formReader.ReadForm(1 << 19)
	if err != nil {
		r.Log.Error("ads.ImpressAd: read form, error: ", zap.Error(err))
		customError.New(http.StatusInternalServerError, err).SendError(c)
		c.Abort()
		return
	}
	images, exists := multipartForm.File["file"]
	if !exists || len(images) == 0 {
		r.Log.Error("ads.ImpressAd: multipart file not exists")
		customError.New(http.StatusInternalServerError, errors.New("multipart file not exists")).SendError(c)
		c.Abort()
		return
	}
	imagePath := filepath.Join("uploads", imageURL)
	err = c.SaveUploadedFile(images[0], imagePath)
	if err != nil {
		r.Log.Error("ads.ImpressAd: save image, error: ", zap.Error(err))
		customError.New(http.StatusInternalServerError, err).SendError(c)
		c.Abort()
		return
	}
	imageURL = "/uploads/" + *campaign.ImageUrl

	const tpl = `<!DOCTYPE html>
<html lang="en">
  <head>
    <style>
      img {
        width: 50%;
        height: 50%;
      }
      h1 {
        font-size: 40px;
        line-height: 50px;
      }
    </style>
  </head>
<body>
    <h1>{ "ad_id":"{{.AdID}}, "ad_title":"{{.AdTitle}}", "ad_text":"{{.AdText}}","ad_description":"{{.Description}}", "advertiser_id":"{{.AdvertiserID}}""}</h1>
    
    <img src={{.Image}} alt="Ad image">
</body>
</html>`

	t, err := template.New("ad").Parse(tpl)
	if err != nil {
		r.Log.Error("ads.ImpressAd: template parse error", zap.Error(err))
		customError.New(http.StatusInternalServerError, err).SendError(c)
		c.Abort()
		return
	}
	mapped := mapAd(campaign)
	data := struct {
		AdID         uuid.UUID
		AdTitle      string
		AdText       string
		Description  *string
		AdvertiserID uuid.UUID
		Image        string
	}{
		AdID:         mapped.AdID,
		AdTitle:      mapped.AdTitle,
		AdText:       mapped.AdText,
		Description:  mapped.Description,
		AdvertiserID: mapped.AdvertiserID,
		Image:        imageURL,
	}
	err = t.Execute(c.Writer, data)
	if err != nil {
		r.Log.Error("ads.ImpressAd: execute template error", zap.Error(err))
		customError.New(http.StatusInternalServerError, err).SendError(c)
		c.Abort()
		return
	}
	r.Log.Info("ads.ImpressAd: execute template success", zap.Any("data", data))
	c.Writer.WriteHeader(http.StatusOK)
	return
}
func mapAd(campaign *models.Campaign) *impressAd {
	return &impressAd{
		AdID:         campaign.ID,
		AdvertiserID: campaign.AdvertiserID,
		AdTitle:      campaign.AdTitle,
		Description:  campaign.Description,
		AdText:       campaign.AdText,
	}
}
