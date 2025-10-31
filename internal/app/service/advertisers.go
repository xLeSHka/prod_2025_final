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

type AdvertiserRepo interface {
	GetByID(advertiserID uuid.UUID) (*models.Advertiser, error)
	Create(advertiser *models.Advertiser) error
	CreateMultiple(advertisers []*models.Advertiser) error
	SetMlScore(score *models.Score) error
	GetCampStat(campaignID uuid.UUID, date int) (*models.Price, error)
	GetAdvertiserStat(advertiserID uuid.UUID, date int) (*models.Price, error)
	GetDailyCampStat(campaignID uuid.UUID, date int) ([]*models.Price, error)
	GetDailyAdvertiserStat(advertiserID uuid.UUID, date int) ([]*models.Price, error)
}
type AdvertiserService struct {
	DB *gorm.DB
	//RDB                  *redis.Client
	CampaignRepository   CampaignRepo
	AdvertiserRepository AdvertiserRepo
	ClientRepository     ClientRepo
	Cache                *cache.Cache
}

func NewAdvertiserService(
	db *gorm.DB,
//rdb *redis.Client,
	advertiserRepository AdvertiserRepo,
	campaignRepository CampaignRepo,
	clientRepository ClientRepo,
	Cacher *cache.Cache,
) *AdvertiserService {
	return &AdvertiserService{
		DB: db,
		//RDB:                  rdb,
		CampaignRepository:   campaignRepository,
		AdvertiserRepository: advertiserRepository,
		ClientRepository:     clientRepository,
		Cache:                Cacher,
	}
}
func (s *AdvertiserService) GetByID(advertiserID uuid.UUID) (*models.Advertiser, *customError.CustomError) {
	advertiser, err := s.AdvertiserRepository.GetByID(advertiserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, customError.New(http.StatusNotFound, fmt.Errorf("AdvertiserService.GetByID: advertiser %w, error message: %w", ErrNotFound, err))
		}
		return nil, customError.New(http.StatusInternalServerError, fmt.Errorf("AdvertiserService.GetByID: %w error message: %w", ErrUnknownError, err))
	}
	return advertiser, nil
}
func (s *AdvertiserService) CreateAdvertiser(advertiser *models.Advertiser) *customError.CustomError {
	err := s.AdvertiserRepository.Create(advertiser)
	if err != nil {
		return customError.New(http.StatusInternalServerError, fmt.Errorf("AdvertiserService.CreateAdvertiser: %w error message: %w", ErrUnknownError, err))
	}
	return nil
}
func (s *AdvertiserService) CreateAdvertisers(advertisers []*models.Advertiser) *customError.CustomError {
	err := s.AdvertiserRepository.CreateMultiple(advertisers)
	if err != nil {
		return customError.New(http.StatusInternalServerError, fmt.Errorf("AdvertiserService.CreateAdvertiser: %w error message: %w", ErrUnknownError, err))
	}
	return nil
}
func (s *AdvertiserService) SetMlScore(score *models.Score) *customError.CustomError {
	_, err := s.ClientRepository.GetByID(score.ClientID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return customError.New(http.StatusNotFound, fmt.Errorf("AdvertiserService.SetMlScore: client %w, error message: %w", ErrNotFound, err))
		}
		return customError.New(http.StatusInternalServerError, fmt.Errorf("AdvertiserService.SetMlScore: %w error message: %w", ErrUnknownError, err))
	}
	_, err = s.AdvertiserRepository.GetByID(score.AdvertiserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return customError.New(http.StatusNotFound, fmt.Errorf("AdvertiserService.SetMlScore: advertiser %w, error message: %w", ErrNotFound, err))
		}
		return customError.New(http.StatusInternalServerError, fmt.Errorf("AdvertiserService.SetMlScore: %w error message: %w", ErrUnknownError, err))
	}
	err = s.AdvertiserRepository.SetMlScore(score)
	if err != nil {
		return customError.New(http.StatusInternalServerError, fmt.Errorf("AdvertiserService.SetMlScore: %w error message: %w", ErrUnknownError, err))
	}
	return nil
}
func (s *AdvertiserService) GetCampStat(campaignID uuid.UUID) (*models.Price, *customError.CustomError) {
	_, err := s.CampaignRepository.GetCampaignByID(campaignID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, customError.New(http.StatusNotFound, fmt.Errorf("AdvertiserService.GetCampStat: campaign %w, error message: %w", ErrNotFound, err))
		}
		return nil, customError.New(http.StatusInternalServerError, fmt.Errorf("AdvertiserService.GetCampStat: %w error message: %w", ErrUnknownError, err))
	}
	date := s.Cache.Get()
	price, err := s.AdvertiserRepository.GetCampStat(campaignID, date)
	if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, customError.New(http.StatusInternalServerError, fmt.Errorf("AdvertiserService.GetCampStat: %w error message: %w", ErrUnknownError, err))
	}
	return price, nil
}
func (s *AdvertiserService) GetAdvertiserStat(advertiserID uuid.UUID) (*models.Price, *customError.CustomError) {
	_, err := s.AdvertiserRepository.GetByID(advertiserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, customError.New(http.StatusNotFound, fmt.Errorf("AdvertiserService.GetAdvertiserStat: advertiser %w, error message: %w", ErrNotFound, err))
		}
		return nil, customError.New(http.StatusInternalServerError, fmt.Errorf("AdvertiserService.GetAdvertiserStat: %w error message: %w", ErrUnknownError, err))
	}
	date := s.Cache.Get()
	price, err := s.AdvertiserRepository.GetAdvertiserStat(advertiserID, date)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {

		return nil, customError.New(http.StatusInternalServerError, fmt.Errorf("AdvertiserService.GetAdvertiserStat: %w error message: %w", ErrUnknownError, err))
	}
	return price, nil
}
func (s *AdvertiserService) GetDailyCampStat(campaignID uuid.UUID) ([]*models.Price, *customError.CustomError) {
	_, err := s.CampaignRepository.GetCampaignByID(campaignID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, customError.New(http.StatusNotFound, fmt.Errorf("AdvertiserService.GetDailyCampStat: campaign %w, error message: %w", ErrNotFound, err))
		}
		return nil, customError.New(http.StatusInternalServerError, fmt.Errorf("AdvertiserService.GetDailyCampStat: %w error message: %w", ErrUnknownError, err))
	}
	date := s.Cache.Get()
	price, err := s.AdvertiserRepository.GetDailyCampStat(campaignID, date)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, customError.New(http.StatusInternalServerError, fmt.Errorf("AdvertiserService.GetDailyCampStat: %w error message: %w", ErrUnknownError, err))
	}
	return price, nil
}

func (s *AdvertiserService) GetDailyAdvertiserStat(advertiserID uuid.UUID) ([]*models.Price, *customError.CustomError) {
	_, err := s.AdvertiserRepository.GetByID(advertiserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, customError.New(http.StatusNotFound, fmt.Errorf("AdvertiserService.GetDailyAdvertiserStat: advertiser %w, error message: %w", ErrNotFound, err))
		}
		return nil, customError.New(http.StatusInternalServerError, fmt.Errorf("AdvertiserService.GetDailyAdvertiserStat: %w error message: %w", ErrUnknownError, err))
	}
	date := s.Cache.Get()
	price, err := s.AdvertiserRepository.GetDailyAdvertiserStat(advertiserID, date)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, customError.New(http.StatusInternalServerError, fmt.Errorf("AdvertiserService.GetDailyAdvertiserStat: %w error message: %w", ErrUnknownError, err))
	}
	return price, nil
}
