package campaigns

import "C"
import (
	"fmt"
	"github.com/bachvtuan/mime2extension"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/xLeSHka/prod_2025_final/internal/app/http/httpErrors"
	"github.com/xLeSHka/prod_2025_final/internal/models"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/customError"
	"go.uber.org/zap"
	"net/http"
	"path/filepath"
)

func (r *Router) UploadCampaignImage(c *gin.Context) {
	var uri campaignUri
	if err := c.ShouldBindUri(&uri); err != nil {
		r.Log.Error("campaign.UploadCampaignImage: error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	if uri.CampaignID == "00000000-0000-0000-0000-000000000000" {
		r.Log.Error("campaign.UploadCampaignImage: empty id error: ", zap.Error(httpErrors.ErrBadRequest))
		customError.New(http.StatusBadRequest, fmt.Errorf("campaign.UploadCampaignImage: %w", httpErrors.ErrBadRequest)).SendError(c)
		c.Abort()
		return
	}
	campaignID, err := uuid.Parse(uri.CampaignID)
	if err != nil {
		r.Log.Error("campaign.UploadCampaignImage: failed parse campaignID from uri, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	advertiserID, err := uuid.Parse(uri.AdvertiserID)
	if err != nil {
		r.Log.Error("campaign.UploadCampaignImage: failed parse advertiserID from uri, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	file, err := c.FormFile("image")
	if err != nil {
		r.Log.Error("campaign.UploadCampaignImage: failed get picture, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, fmt.Errorf("campaigns.UploadCampaignImage: %w, error: %w", httpErrors.ErrBadRequest, err)).SendError(c)
		c.Abort()
		return
	}
	temp, err := file.Open()
	if err != nil {
		r.Log.Error("campaign.UploadCampaignImage: failed open file, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, fmt.Errorf("campaigns.UploadCampaignImage: %w, error: %w", httpErrors.ErrBadRequest, err)).SendError(c)
		c.Abort()
		return
	}
	ext := filepath.Ext(file.Filename)
	imagename := fmt.Sprintf("%s%s", campaignID.String(), ext)

	err, mimetype := mime2extension.Lookup(imagename)
	if err != nil {
		r.Log.Error("campaign.UploadCampaignImage: failed look up mime type, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, fmt.Errorf("campaigns.UploadCampaignImage: %w, error: %w", httpErrors.ErrBadRequest, err)).SendError(c)
		c.Abort()
		return
	}

	f := &models.File{
		Filename: imagename,
		Size:     file.Size,
		File:     temp,
		Mimetype: mimetype,
	}
	imageURL, cErr := r.CampaignService.AddImage(f, campaignID, advertiserID)
	if cErr != nil {
		r.Log.Error("campaign.UploadCampaignImage: failed save picture, error: ", zap.Error(err))
		cErr.SendError(c)
		c.Abort()
		return
	}

	imagePath := filepath.Join("uploads", imageURL)
	err = c.SaveUploadedFile(file, imagePath)
	if err != nil {
		r.Log.Error("ads.impressAd: save image, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	r.Log.Info("ads.impressAd: save image", zap.String("image", imagePath))
	c.JSON(http.StatusOK, gin.H{
		"url": "/uploads/" + imageURL,
	})
}
