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

func (r *Router) CreateClients(c *gin.Context) {
	var reqData []createClient
	if err := c.ShouldBindJSON(&reqData); err != nil {
		r.Log.Error("client.CreateClients: error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, fmt.Errorf("client.CreateClients: %w, error: %w", httpErrors.ErrBadRequest, err)).SendError(c)
		c.Abort()
		return
	}
	if len(reqData) == 0 {
		r.Log.Error("client.CreateClients: empty body")
		customError.New(http.StatusBadRequest, fmt.Errorf("client.CreateClients: %w", httpErrors.ErrBadRequest)).SendError(c)
		c.Abort()
		return
	}
	clients := make([]*models.Client, len(reqData))
	for i, req := range reqData {
		if req.ClientID == "00000000-0000-0000-0000-000000000000" {
			r.Log.Error("client.CreateClients: empty id error: ", zap.Error(httpErrors.ErrBadRequest))
			customError.New(http.StatusBadRequest, fmt.Errorf("client.CreateClients: %w", httpErrors.ErrBadRequest)).SendError(c)
			c.Abort()
			return
		}
		clientID, err := uuid.Parse(req.ClientID)
		if err != nil {
			r.Log.Error("client.CreateClients: failed parse cliendID from uri, error: ", zap.Error(err))
			customError.New(http.StatusBadRequest, fmt.Errorf("client.CreateClients: %w, error: %w", httpErrors.ErrBadRequest, err)).SendError(c)
			c.Abort()
			return
		}
		if req.Gender != "MALE" && req.Gender != "FEMALE" {
			r.Log.Error("client.CreateClients: invalid gender, error: ", zap.Error(err))
			customError.New(http.StatusBadRequest, fmt.Errorf("client.CreateClient: %w, error: %w", httpErrors.ErrBadRequest, httpErrors.ErrInvalidGender)).SendError(c)
			c.Abort()
			return
		}
		client := &models.Client{
			ID:       clientID,
			Login:    req.Login,
			Age:      *req.Age,
			Location: req.Location,
			Gender:   req.Gender,
		}
		clients[i] = client
	}
	cErr := r.ClientService.CreateClients(clients)
	if cErr != nil {
		r.Log.Error("client.CreateClients: failed get client, error: ", zap.Error(cErr))
		cErr.SendError(c)
		c.Abort()
		return
	}
	resp := make([]*respClient, len(clients))
	for i, client := range clients {
		resp[i] = mapClient(client)
	}
	r.Log.Info("client.CreateClients: success create", zap.Any("clients", clients))
	c.JSON(http.StatusCreated, resp)
}
