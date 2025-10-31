package service

import (
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/xLeSHka/prod_2025_final/internal/models"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/cache"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/customError"
	"gorm.io/gorm"
	"net/http"
)

type ClientRepo interface {
	GetByID(clientID uuid.UUID) (*models.Client, error)
	Create(client *models.Client) error
	CreateMultiple(clients []*models.Client) error
	ImpressAd(client *models.Client, date int) (*models.Campaign, error)
	ClickAd(clientID uuid.UUID, campaign *models.Campaign, date int) error
}
type ClientService struct {
	DB *gorm.DB
	//RDB                *redis.Client
	ClientRepository   ClientRepo
	CampaignRepository CampaignRepo
	Cache              *cache.Cache
}

func NewClientService(
	db *gorm.DB,
//rdb *redis.Client,
	clientRepository ClientRepo,
	campaignRepository CampaignRepo,
	cache *cache.Cache,
) *ClientService {
	return &ClientService{
		DB: db,
		//RDB:                rdb,
		ClientRepository:   clientRepository,
		CampaignRepository: campaignRepository,
		Cache:              cache,
	}
}
func (s *ClientService) GetByID(clientID uuid.UUID) (*models.Client, *customError.CustomError) {
	client, err := s.ClientRepository.GetByID(clientID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, customError.New(http.StatusNotFound, fmt.Errorf("ClientService.GetByID: client %w, error message: %w", ErrNotFound, err))
		}
		return nil, customError.New(http.StatusInternalServerError, fmt.Errorf("ClientService.GetByID: %w error message: %w", ErrUnknownError, err))
	}
	return client, nil
}
func (s *ClientService) CreateClient(client *models.Client) *customError.CustomError {
	err := s.ClientRepository.Create(client)
	if err != nil {
		return customError.New(http.StatusInternalServerError, fmt.Errorf("ClientService.CreateClient: %w error message: %w", ErrUnknownError, err))
	}
	return nil
}
func (s *ClientService) CreateClients(clients []*models.Client) *customError.CustomError {
	err := s.ClientRepository.CreateMultiple(clients)
	if err != nil {
		return customError.New(http.StatusInternalServerError, fmt.Errorf("ClientService.CreateClient: %w error message: %w", ErrUnknownError, err))
	}
	return nil
}
func (s *ClientService) ImpressAd(clientID uuid.UUID) (*models.Campaign, *customError.CustomError) {
	client, err := s.ClientRepository.GetByID(clientID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, customError.New(http.StatusNotFound, fmt.Errorf("ClientService.ImpressAd: client %w, error message: %w", ErrNotFound, err))
		}
		return nil, customError.New(http.StatusInternalServerError, fmt.Errorf("ClientService.ImpressAd: %w error message: %w", ErrUnknownError, err))
	}

	date := s.Cache.Get()
	campaign, err := s.ClientRepository.ImpressAd(client, date)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, customError.New(http.StatusNotFound, fmt.Errorf("ClientService.ImpressAd: campaign %w, error message: %w", ErrNotFound, err))
		}
		return nil, customError.New(http.StatusInternalServerError, fmt.Errorf("ClientService.ImpressAd: %w error message: %w", ErrUnknownError, err))
	}
	return campaign, nil
}
func (s *ClientService) ClickAd(clientID, campaignID uuid.UUID) *customError.CustomError {
	_, err := s.ClientRepository.GetByID(clientID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return customError.New(http.StatusNotFound, fmt.Errorf("ClientService.ClickAd: client %w, error message: %w", ErrNotFound, err))
		}
		return customError.New(http.StatusInternalServerError, fmt.Errorf("ClientService.ClickAd: %w error message: %w", ErrUnknownError, err))
	}
	campaign, err := s.CampaignRepository.GetCampaignByID(campaignID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return customError.New(http.StatusNotFound, fmt.Errorf("ClientService.ClickAd: campaign %w, error message: %w", ErrNotFound, err))
		}
		return customError.New(http.StatusInternalServerError, fmt.Errorf("ClientService.ClickAd: %w error message: %w", ErrUnknownError, err))
	}

	date := s.Cache.Get()
	err = s.ClientRepository.ClickAd(clientID, campaign, date)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return customError.New(http.StatusBadRequest, fmt.Errorf("ClientService.ClickAd: %w, error message: %w", ErrNotFound, err))
		}
		return customError.New(http.StatusInternalServerError, fmt.Errorf("ClientService.ClickAd: %w error message: %w", ErrUnknownError, err))
	}
	return nil
}
