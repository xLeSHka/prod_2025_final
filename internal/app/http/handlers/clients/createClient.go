package clients

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/xLeSHka/prod_2025_final/internal/app/http/httpErrors"
	"github.com/xLeSHka/prod_2025_final/internal/models"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/customError"
	"go.uber.org/zap"
	"net/http"
)

func (r *Router) CreateClient(c *gin.Context) {
	var reqData createClient
	if err := c.ShouldBindJSON(&reqData); err != nil {
		r.Log.Error("client.CreateClient: error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, fmt.Errorf("client.CreateClient: %w, error: %w", httpErrors.ErrBadRequest, err)).SendError(c)
		c.Abort()
		return
	}
	if reqData.ClientID == "00000000-0000-0000-0000-000000000000" {
		r.Log.Error("client.CreateClient: empty id error: ", zap.Error(httpErrors.ErrBadRequest))
		customError.New(http.StatusBadRequest, fmt.Errorf("client.CreateClient: %w", httpErrors.ErrBadRequest)).SendError(c)
		c.Abort()
		return
	}
	clientID, err := uuid.Parse(reqData.ClientID)
	if err != nil {
		r.Log.Error("client.CreateClient: failed parse cliendID from uri, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, fmt.Errorf("client.CreateClient: %w, error: %w", httpErrors.ErrBadRequest, err)).SendError(c)
		c.Abort()
		return
	}
	if reqData.Gender != "MALE" && reqData.Gender != "FEMALE" {
		r.Log.Error("client.CreateClient: invalid gender, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, fmt.Errorf("client.CreateClient: %w, error: %w", httpErrors.ErrBadRequest, httpErrors.ErrInvalidGender)).SendError(c)
		c.Abort()
		return
	}
	client := &models.Client{
		ID:       clientID,
		Login:    reqData.Login,
		Age:      *reqData.Age,
		Location: reqData.Location,
		Gender:   reqData.Gender,
	}
	cErr := r.ClientService.CreateClient(client)
	if cErr != nil {
		r.Log.Error("client.CreateClient: failed get client, error: ", zap.Error(cErr))
		cErr.SendError(c)
		c.Abort()
		return
	}

	r.Log.Info("client.CreateClient: success create", zap.Any("client", client))
	c.JSON(http.StatusCreated, mapClient(client))
	return
}
