package ads

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/xLeSHka/prod_2025_final/internal/app/http/httpErrors"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/customError"
	"go.uber.org/zap"
	"net/http"
)

func (r *Router) ClickAd(c *gin.Context) {
	var req clientBody
	if err := c.ShouldBindJSON(&req); err != nil {
		r.Log.Error("ads.ClickAd: error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, fmt.Errorf("ads.ClickAd: failed bind request body, error: %w", err)).SendError(c)
		c.Abort()
		return
	}
	var uri getAd
	if err := c.ShouldBindUri(&uri); err != nil {
		r.Log.Error("ads.ClickAd: error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, fmt.Errorf("ads.ClickAd: failed bind request uri, error: %w", err)).SendError(c)
		c.Abort()
		return
	}
	if uri.AdID == "00000000-0000-0000-0000-000000000000" || req.ClientID == "00000000-0000-0000-0000-000000000000" {
		r.Log.Error("ads.adUri: empty id error: ", zap.Error(httpErrors.ErrBadRequest))
		customError.New(http.StatusBadRequest, fmt.Errorf("client.createClient: empty uri params, %w", httpErrors.ErrBadRequest)).SendError(c)
		c.Abort()
		return
	}
	clientID, err := uuid.Parse(req.ClientID)
	if err != nil {
		r.Log.Error("ads.ClickAd: failed parse clientID from req, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	adId, err := uuid.Parse(uri.AdID)
	if err != nil {
		r.Log.Error("ads.ClickAd: failed parse adID from req, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, err).SendError(c)
		c.Abort()
		return
	}
	cErr := r.ClientService.ClickAd(clientID, adId)
	if cErr != nil {
		r.Log.Error("ads.ClickAd: failed click to ad, error: ", zap.Error(err))
		cErr.SendError(c)
		c.Abort()
		return
	}
	r.Log.Info("succes click ad: ", zap.Any("ad", adId))
	c.Writer.WriteHeader(http.StatusNoContent)
	return

}
