package clients

import "github.com/google/uuid"

type createClient struct {
	ClientID string `json:"client_id" binding:"required,uuid"`
	Login    string `json:"login" binding:"required,gte=1"`
	Location string `json:"location" binding:"required,gte=1"`
	Gender   string `json:"gender" binding:"required,gte=1"`
	Age      *int   `json:"age" binding:"required,gte=0,lte=100"`
}
type getClient struct {
	ClientID string `uri:"clientId" binding:"required,uuid"`
}
type respClient struct {
	ID       uuid.UUID `json:"client_id"`
	Login    string    `json:"login"`
	Age      int       `json:"age"`
	Location string    `json:"location"`
	Gender   string    `json:"gender"`
}
