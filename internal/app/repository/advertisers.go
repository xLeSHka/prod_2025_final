package repository

import (
	"errors"
	"github.com/google/uuid"
	"github.com/xLeSHka/prod_2025_final/internal/models"
	"gorm.io/gorm"
)

type AdvertiserRepository struct {
	DB *gorm.DB
}

func NewAdvertiserRepository(db *gorm.DB) *AdvertiserRepository {
	return &AdvertiserRepository{DB: db}
}
func (r *AdvertiserRepository) GetByID(advertiserID uuid.UUID) (*models.Advertiser, error) {
	var advertiser models.Advertiser
	result := r.DB.First(&advertiser, "id = ?", advertiserID)
	if result.Error != nil {
		return nil, result.Error
	}
	return &advertiser, nil
}
func (r *AdvertiserRepository) Create(advertiser *models.Advertiser) error {
	result := r.DB.Save(advertiser)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
func (r *AdvertiserRepository) CreateMultiple(advertisers []*models.Advertiser) error {
	result := r.DB.Save(advertisers)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
func (r *AdvertiserRepository) SetMlScore(score *models.Score) error {
	var check models.Score
	tx := r.DB.Begin()
	result := tx.First(&check, "advertiser_id = ? and client_id = ?", score.AdvertiserID, score.ClientID)
	if result.Error == nil {
		result = tx.Model(&models.Score{}).Where("advertiser_id = ? and client_id = ?", score.AdvertiserID, score.ClientID).Updates(score)
		if result.Error != nil {
			tx.Rollback()
			return result.Error
		}
		tx.Commit()
		return nil
	}
	if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		tx.Rollback()
		return result.Error
	}
	result = tx.Create(score)
	if result.Error != nil {
		tx.Callback()
		return result.Error
	}
	tx.Commit()
	return nil
}
func (r *AdvertiserRepository) GetCampStat(campaignID uuid.UUID, date int) (*models.Price, error) {
	var price models.Price
	result := r.DB.Table("prices").
		Where("campaign_id = ? AND date <= ? ", campaignID, date).
		Select("sum(spent_impressions) as spent_impressions, sum(spent_clicks) as spent_clicks, sum(clicks_count) as clicks_count, sum(impressions_count) as impressions_count").
		Scan(&price)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return &models.Price{
				Date:             0,
				ImpressionsCount: 0,
				ClicksCount:      0,
				SpentImpressions: 0.0,
				SpentClicks:      0.0,
			}, nil
		}
		return nil, result.Error
	}
	return &price, nil
}
func (r *AdvertiserRepository) GetAdvertiserStat(advertiserID uuid.UUID, date int) (*models.Price, error) {

	var price models.Price
	result := r.DB.Table("prices").
		Where("advertiser_id = ? AND date <= ? ", advertiserID, date).
		Select("sum(spent_impressions) as spent_impressions, sum(spent_clicks) as spent_clicks, sum(clicks_count) as clicks_count, sum(impressions_count) as impressions_count").
		Scan(&price)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return &models.Price{
				Date:             0,
				ImpressionsCount: 0,
				ClicksCount:      0,
				SpentImpressions: 0.0,
				SpentClicks:      0.0,
			}, nil
		}
		return nil, result.Error
	}
	return &price, nil
}
func (r *AdvertiserRepository) GetDailyCampStat(campaignID uuid.UUID, date int) ([]*models.Price, error) {
	var prices []*models.Price
	//result := r.DB.Model(&models.Price{}).
	//	Where("campaign_id = ? AND date <= ? ", campaignID, date).
	//	Order("date DESC").
	//	Find(&prices)
	result := r.DB.Table("prices").
		Where("campaign_id = ? AND date <= ? ", campaignID, date).
		Order("date").
		Select("sum(spent_impressions) as spent_impressions, sum(spent_clicks) as spent_clicks, sum(clicks_count) as clicks_count, sum(impressions_count) as impressions_count, date").
		Group("date").
		Find(&prices)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			res := make([]*models.Price, 0)
			return res, nil
		}
		return nil, result.Error
	}
	return prices, nil
}
func (r *AdvertiserRepository) GetDailyAdvertiserStat(advertiserID uuid.UUID, date int) ([]*models.Price, error) {
	var prices []*models.Price
	result := r.DB.Table("prices").
		Where("advertiser_id = ? AND date <= ? ", advertiserID, date).
		Order("date").
		Select("sum(spent_impressions) as spent_impressions, sum(spent_clicks) as spent_clicks, sum(clicks_count) as clicks_count, sum(impressions_count) as impressions_count, date").
		Group("date").
		Find(&prices)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			res := make([]*models.Price, 0)
			return res, nil

		}
		return nil, result.Error
	}
	return prices, nil
}
