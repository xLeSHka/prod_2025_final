package service

import (
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/xLeSHka/prod_2025_final/internal/app/http/httpErrors"
	"github.com/xLeSHka/prod_2025_final/internal/models"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/ai"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/cache"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/customError"
	"go.uber.org/zap"
	"golang.org/x/net/context"
	"gorm.io/gorm"
	"net/http"
)

type MinioRepo interface {
	UploadImage(file *models.File, campaignID uuid.UUID) (string, error)
	GetImage(imageURL string) (*minio.Object, int64, error)
	DeleteImage(imageURL string) error
}
type CampaignRepo interface {
	CreateCampaign(campaign *models.Campaign) error
	DeleteCampaign(advertiserID, campaignID uuid.UUID) error
	GetCampaignByID(campaignID uuid.UUID) (*models.Campaign, error)
	GetCampaigns(advertiserID uuid.UUID, size, page int) ([]*models.Campaign, int64, error)
	UpdateCampaign(campaign *models.Campaign, date int) error
	AddImageURL(imageURL string, campaignID uuid.UUID) error
	AddDescription(description string, campaignID uuid.UUID) error
}
type CampaignService struct {
	DB  *gorm.DB
	AI  *ai.AI
	Log *zap.Logger
	//RDB                  *redis.Client
	AdvertiserRepository AdvertiserRepo
	CampaignRepository   CampaignRepo
	MinioRepository      MinioRepo
	Cache                *cache.Cache
}

func NewCampaignService(
	db *gorm.DB,
	ad *ai.AI,
	log *zap.Logger,
//rdb *redis.Client,
	advertiserRepository AdvertiserRepo,
	campaignRepository CampaignRepo,
	minioRepository MinioRepo,
	cache *cache.Cache,
) *CampaignService {
	return &CampaignService{
		DB:  db,
		AI:  ad,
		Log: log,
		//RDB:                  rdb,
		AdvertiserRepository: advertiserRepository,
		CampaignRepository:   campaignRepository,
		MinioRepository:      minioRepository,
		Cache:                cache,
	}
}
func (s *CampaignService) CreateCampaign(campaign *models.Campaign) *customError.CustomError {
	date := s.Cache.Get()
	if *campaign.StartDate < date {
		return customError.New(http.StatusBadRequest, fmt.Errorf("CampaignService.CreateCampaign: start date can not be less than current date, %w", ErrBadRequest))
	}
	_, err := s.AdvertiserRepository.GetByID(campaign.AdvertiserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return customError.New(http.StatusNotFound, fmt.Errorf("CampaignService.CreateCampaign: advertiser %w, error message: %w", ErrNotFound, err))
		}
		return customError.New(http.StatusInternalServerError, fmt.Errorf("CampaignService.CreateCampaign: %w error message: %w", ErrUnknownError, err))
	}

	go s.SendToAi(campaign.AdTitle, campaign.AdText, campaign.ID, campaign.AdvertiserID)
	err = s.CampaignRepository.CreateCampaign(campaign)
	if err != nil {
		return customError.New(http.StatusInternalServerError, fmt.Errorf("CampaignService.CreateCampaign: %w error message: %w", ErrUnknownError, err))
	}
	return nil
}
func (s *CampaignService) DeleteCampaign(advertiserID, campaignID uuid.UUID) *customError.CustomError {
	advertiser, err := s.AdvertiserRepository.GetByID(advertiserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return customError.New(http.StatusNotFound, fmt.Errorf("CampaignService.DeleteCampaign: advertiser %w, error message: %w", ErrNotFound, err))
		}
		return customError.New(http.StatusInternalServerError, fmt.Errorf("CampaignService.DeleteCampaign: %w error message: %w", ErrUnknownError, err))
	}
	campaign, err := s.CampaignRepository.GetCampaignByID(campaignID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return customError.New(http.StatusNotFound, fmt.Errorf("CampaignService.DeleteCampaign: campaign %w, error message: %w", ErrNotFound, err))
		}
		return customError.New(http.StatusInternalServerError, fmt.Errorf("CampaignService.DeleteCampaign: %w error message: %w", ErrUnknownError, err))
	}
	if campaign.AdvertiserID != advertiser.ID {
		return customError.New(http.StatusForbidden, fmt.Errorf("CampaignService.DeleteCampaign: campaign owned another advartiser %w", ErrForbidden))
	}

	if campaign.ImageUrl != nil {
		err = s.MinioRepository.DeleteImage(*campaign.ImageUrl)
		if err != nil {
			return customError.New(http.StatusInternalServerError, fmt.Errorf("CampaignService.DeleteCampaign: error message: %w", err))
		}
	}
	err = s.CampaignRepository.DeleteCampaign(advertiserID, campaignID)
	if err != nil {
		return customError.New(http.StatusInternalServerError, fmt.Errorf("CampaignService.DeleteCampaign: %w, error: %w", ErrUnknownError, err))
	}
	return nil
}
func (s *CampaignService) GetByID(advertiserID, campaignID uuid.UUID) (*models.Campaign, *customError.CustomError) {
	advertiser, err := s.AdvertiserRepository.GetByID(advertiserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, customError.New(http.StatusNotFound, fmt.Errorf("CampaignService.GetByID: advertiser %w, error message: %w", ErrNotFound, err))
		}
		return nil, customError.New(http.StatusInternalServerError, fmt.Errorf("CampaignService.GetByID: %w error message: %w", ErrUnknownError, err))
	}
	campaign, err := s.CampaignRepository.GetCampaignByID(campaignID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, customError.New(http.StatusNotFound, fmt.Errorf("CampaignService.GetByID: campaign %w, error message: %w", ErrNotFound, err))
		}
		return nil, customError.New(http.StatusInternalServerError, fmt.Errorf("CampaignService.GetByID: %w error message: %w", ErrUnknownError, err))
	}
	if campaign.AdvertiserID != advertiser.ID {
		return nil, customError.New(http.StatusForbidden, fmt.Errorf("CampaignService.GetByID: campaign owned another advartiser %w", ErrForbidden))
	}
	return campaign, nil
}
func (s *CampaignService) GetCampaigns(advertiserID uuid.UUID, size, page int) ([]*models.Campaign, int64, *customError.CustomError) {
	_, err := s.AdvertiserRepository.GetByID(advertiserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, 0, customError.New(http.StatusNotFound, fmt.Errorf("CampaignService.GetByID: advertiser %w, error message: %w", ErrNotFound, err))
		}
		return nil, 0, customError.New(http.StatusInternalServerError, fmt.Errorf("CampaignService.GetByID: %w error message: %w", ErrUnknownError, err))
	}
	campaigns, totalCount, err := s.CampaignRepository.GetCampaigns(advertiserID, size, page)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return []*models.Campaign{}, 0, nil
		}
		return nil, 0, customError.New(http.StatusInternalServerError, fmt.Errorf("CampaignService.GetByID: %w error message: %w", ErrUnknownError, err))
	}
	return campaigns, totalCount, nil
}
func (s *CampaignService) UpdateCampaign(campaign *models.Campaign) (*models.Campaign, *customError.CustomError) {
	advertiser, err := s.AdvertiserRepository.GetByID(campaign.AdvertiserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, customError.New(http.StatusNotFound, fmt.Errorf("CampaignService.UpdateCampaign: advertiser %w, error message: %w", ErrNotFound, err))
		}
		return nil, customError.New(http.StatusInternalServerError, fmt.Errorf("CampaignService.UpdateCampaign: %w error message: %w", ErrUnknownError, err))
	}
	cmp, err := s.CampaignRepository.GetCampaignByID(campaign.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, customError.New(http.StatusNotFound, fmt.Errorf("CampaignService.UpdateCampaign: campaigns %w, error message: %w", ErrNotFound, err))
		}
		return nil, customError.New(http.StatusInternalServerError, fmt.Errorf("CampaignService.UpdateCampaign: %w error message: %w", ErrUnknownError, err))
	}
	if cmp.AdvertiserID != advertiser.ID {
		return nil, customError.New(http.StatusForbidden, fmt.Errorf("CampaignService.DeleteCampaign: campaign owned another advartiser %w", ErrForbidden))
	}
	date := s.Cache.Get()
	if *cmp.StartDate <= date && *cmp.EndDate >= date {
		if *cmp.ImpressionsLimit != *campaign.ImpressionsLimit || *cmp.ClicksLimit != *campaign.ClicksLimit {
			return nil, customError.New(http.StatusBadRequest, fmt.Errorf("CampaignService.UpdateCampaign: can not change impressions and clicks limit after start: %w", ErrBadRequest))
		}
		if *campaign.StartDate != *cmp.StartDate || *campaign.EndDate != *cmp.EndDate {
			return nil, customError.New(http.StatusBadRequest, fmt.Errorf("CampaignService.UpdateCampaign: can not change start and end date after start: %w", ErrBadRequest))
		}
	} else if *cmp.EndDate < date {
		return nil, customError.New(http.StatusBadRequest, fmt.Errorf("CampaignService.UpdateCampaign: can not change campaign after end: %w", ErrBadRequest))
	} else {
		if *campaign.StartDate < date {
			return nil, customError.New(http.StatusBadRequest, fmt.Errorf("CampaignService.UpdateCampaign: start date can not be before current day: %w", ErrBadRequest))
		}
	}
	go s.SendToAi(campaign.AdTitle, campaign.AdText, campaign.ID, advertiser.ID)
	campaign.ImageUrl = cmp.ImageUrl
	campaign.Description = cmp.Description
	err = s.CampaignRepository.UpdateCampaign(campaign, date)
	if err != nil {
		return nil, customError.New(http.StatusInternalServerError, fmt.Errorf("CampaignService.UpdateCampaign: %w", err))
	}

	return campaign, nil
}

func (s *CampaignService) AddImage(file *models.File, campaignID, advertiserID uuid.UUID) (string, *customError.CustomError) {
	if file.Mimetype != "image/jpeg" && file.Mimetype != "image/png" && file.Mimetype != "image/jpg" && file.Mimetype != "image/webp" {
		return "", customError.New(http.StatusBadRequest, fmt.Errorf("CampaignService.AddImage: bad file type, need jpeg/png/jpg/webp, got %s, error %w", file.Mimetype, httpErrors.ErrBadRequest))
	}
	_, err := s.AdvertiserRepository.GetByID(advertiserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", customError.New(http.StatusNotFound, fmt.Errorf("CampaignService.AddImage: advertiser %w, error message: %w", ErrNotFound, err))
		}
		return "", customError.New(http.StatusInternalServerError, fmt.Errorf("CampaignService.AddImage: %w error message: %w", ErrUnknownError, err))
	}
	_, err = s.CampaignRepository.GetCampaignByID(campaignID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", customError.New(http.StatusNotFound, fmt.Errorf("CampaignService.AddImage: campaigns %w, error message: %w", ErrNotFound, err))
		}
		return "", customError.New(http.StatusInternalServerError, fmt.Errorf("CampaignService.AddImage: %w error message: %w", ErrUnknownError, err))
	}
	imageURL, err := s.MinioRepository.UploadImage(file, campaignID)
	if err != nil {
		return "", customError.New(http.StatusBadRequest, fmt.Errorf("CampaignService.AddImage: %w", err))
	}
	err = s.CampaignRepository.AddImageURL(imageURL, campaignID)
	if err != nil {
		return "", customError.New(http.StatusInternalServerError, fmt.Errorf("CampaignService.AddImage: %w error message: %w", ErrUnknownError, err))
	}
	return imageURL, nil
}
func (s *CampaignService) GetImage(imageURL string) (*minio.Object, int64, *customError.CustomError) {
	image, size, err := s.MinioRepository.GetImage(imageURL)
	if err != nil {
		return nil, 0, customError.New(http.StatusBadRequest, fmt.Errorf("CampaignService.GetImage: %w", err))
	}
	return image, size, nil
}
func (s *CampaignService) AddDescription(description string, campaignID uuid.UUID) error {
	_, err := s.CampaignRepository.GetCampaignByID(campaignID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("CampaignService.AddDescription: campaign %w, error message: %w", ErrNotFound, err)
		}
		return fmt.Errorf("CampaignService.AddDescription: %w error message: %w", ErrUnknownError, err)
	}
	err = s.CampaignRepository.AddDescription(description, campaignID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("CampaignService.AddDescription: campaigns %w, error message: %w", ErrNotFound, err)
		}
		return fmt.Errorf("CampaignService.AddDescription: %w error message: %w", ErrUnknownError, err)
	}
	return nil
}
func (s *CampaignService) SendToAi(adtitle, adtext string, campaignid, advertiserid uuid.UUID) {
	adTitle, adText, campaignID, advertiserID := adtitle, adtext, campaignid, advertiserid
	modCh := make(chan struct{})
	descCh := make(chan string)
	modCtx, modCancel := context.WithCancel(context.Background())
	defer modCancel()
	advertsiser, _ := s.AdvertiserRepository.GetByID(advertiserID)
	s.Log.Info("", zap.String("advertsiser name", advertsiser.Name))
	go s.AI.DoModeration(adTitle, adText, modCancel, modCh)

	go s.AI.GenerateDescription(adTitle, adText, advertsiser.Name, descCh, modCtx)
	for range 2 {
		select {
		case <-modCtx.Done():
			s.Log.Error("campaigns.CreateCampaign: modCtx done, moderation not passed", zap.Error(modCtx.Err()))
			cErr := s.DeleteCampaign(advertiserID, campaignID)
			if cErr != nil {
				s.Log.Error("campaigns.CreateCampaign: error deleting campaign", zap.Error(cErr.Err))
			}
			return
		case <-modCh:
			s.Log.Info("moderation passed")
			modCh = nil
			break
		case res, ok := <-descCh:
			if !ok {
				s.Log.Error("failed generate desc,descCh closed")
				descCh = nil
				break
			}
			err := s.AddDescription(res, campaignID)
			if err != nil {
				s.Log.Error("campaigns.CreateCampaign: failed add description,error ", zap.Error(err))
				break
			}
			s.Log.Info("campaigns.CreateCampaign: added description", zap.String("description", res))
		}
	}
}
