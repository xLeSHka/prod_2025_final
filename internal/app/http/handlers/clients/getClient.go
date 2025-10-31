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

func (r *Router) GetClient(c *gin.Context) {
	var reqData getClient
	if err := c.ShouldBindUri(&reqData); err != nil {
		r.Log.Error("client.GetClient: error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, fmt.Errorf("client.GetClient: %w, error: %w", httpErrors.ErrBadRequest, err)).SendError(c)
		c.Abort()
		return
	}
	if reqData.ClientID == "00000000-0000-0000-0000-000000000000" {
		r.Log.Error("client.GetClient: empty id error: ", zap.Error(httpErrors.ErrBadRequest))
		customError.New(http.StatusBadRequest, fmt.Errorf("client.GetClient: %w", httpErrors.ErrBadRequest)).SendError(c)
		c.Abort()
		return
	}
	clientID, err := uuid.Parse(reqData.ClientID)
	if err != nil {
		r.Log.Error("client.GetClient: failed parse cliendID from uri, error: ", zap.Error(err))
		customError.New(http.StatusBadRequest, fmt.Errorf("client.GetClient: %w, error: %w", httpErrors.ErrBadRequest, err)).SendError(c)
		c.Abort()
		return
	}
	client, cErr := r.ClientService.GetByID(clientID)
	if cErr != nil {
		r.Log.Error("client.GetClient: failed get client, error: ", zap.Error(cErr))
		cErr.SendError(c)
		c.Abort()
		return
	}

	r.Log.Info("client.GetClient:  success get client: ", zap.Any("client", client))
	c.JSON(http.StatusOK, mapClient(client))
	return
}
func mapClient(client *models.Client) *respClient {
	return &respClient{
		ID:       client.ID,
		Login:    client.Login,
		Age:      client.Age,
		Location: client.Location,
		Gender:   client.Gender,
	}
}
