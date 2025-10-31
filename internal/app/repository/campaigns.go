package repository

import (
	"errors"
	"github.com/google/uuid"
	"github.com/xLeSHka/prod_2025_final/internal/models"
	"gorm.io/gorm"
)

type CampaignRepository struct {
	DB *gorm.DB
}

func NewCampaignRepository(db *gorm.DB) *CampaignRepository {
	return &CampaignRepository{
		DB: db,
	}
}
func (r *CampaignRepository) CreateCampaign(campaign *models.Campaign) error {
	result := r.DB.Create(&campaign)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
func (r *CampaignRepository) DeleteCampaign(advertiserID, campaignID uuid.UUID) error {
	tx := r.DB.Begin()
	result := tx.Where("campaign_id = ? and advertiser_id = ?", campaignID, advertiserID).Delete(&models.Click{})
	if result.Error != nil {
		tx.Rollback()
		return result.Error
	}

	result = tx.Where("campaign_id = ? and advertiser_id = ?", campaignID, advertiserID).Delete(&models.Display{})
	if result.Error != nil {
		tx.Rollback()
		return result.Error
	}

	result = tx.Where("campaign_id = ? and advertiser_id = ?", campaignID, advertiserID).Delete(&models.Price{})
	if result.Error != nil {
		tx.Rollback()
		return result.Error
	}

	result = tx.Where("id = ? and advertiser_id = ?", campaignID, advertiserID).Delete(&models.Campaign{})
	if result.Error != nil {
		tx.Rollback()
		return result.Error
	}
	tx.Commit()
	return nil

}
func (r *CampaignRepository) GetCampaignByID(campaignID uuid.UUID) (*models.Campaign, error) {
	var campaign models.Campaign
	result := r.DB.First(&campaign, "id = ?", campaignID)
	if result.Error != nil {
		return nil, result.Error
	}
	return &campaign, nil
}
func (r *CampaignRepository) GetCampaigns(advertiserID uuid.UUID, size, page int) ([]*models.Campaign, int64, error) {
	var campaigns []*models.Campaign
	tx := r.DB.Begin()
	result := tx.
		Model(&models.Campaign{}).
		Limit(size).
		Offset(page*size).
		Order("i DESC").
		Where("advertiser_id = ?", advertiserID).Find(&campaigns)
	if result.Error != nil {
		tx.Rollback()
		return nil, 0, result.Error
	}
	var count int64
	result = tx.Model(&models.Campaign{}).Where("advertiser_id = ?", advertiserID).Count(&count)
	if result.Error != nil {
		tx.Rollback()
		return nil, 0, result.Error
	}
	return campaigns, count, nil
}
func (r *CampaignRepository) UpdateCampaign(campaign *models.Campaign, date int) error {
	tx := r.DB.Begin()
	result := tx.Save(&campaign)
	if result.Error != nil {
		tx.Rollback()
		return result.Error
	}

	var prices models.Price
	result = tx.
		Model(&models.Price{}).
		Where("date = ? and campaign_id = ? and advertiser_id = ?",
			date, campaign.ID, campaign.AdvertiserID).
		First(&prices)
	if result.Error == nil {
		prices.CostPerImpression = campaign.CostPerImpression
		prices.CostPerClick = campaign.CostPerClick
		result = r.DB.Model(&prices).
			Where("advertiser_id = ? and campaign_id = ? and date = ?", campaign.AdvertiserID, campaign.ID, date).
			Updates(models.Price{CostPerClick: campaign.CostPerClick,
				CostPerImpression: campaign.CostPerImpression,
				SpentImpressions:  campaign.CostPerImpression * float64(prices.ImpressionsCount),
				SpentClicks:       campaign.CostPerClick * float64(prices.ClicksCount),
			})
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
	result = tx.
		Create(&models.Price{AdvertiserID: campaign.AdvertiserID,
			Date:              date,
			CampaignID:        campaign.ID,
			CostPerImpression: campaign.CostPerImpression,
			CostPerClick:      campaign.CostPerClick,
			ImpressionsCount:  0,
			ClicksCount:       0,
			SpentImpressions:  0,
			SpentClicks:       0,
		})
	if result.Error != nil {
		tx.Rollback()
		return result.Error
	}
	tx.Commit()
	return nil
}
func (r *CampaignRepository) AddImageURL(imageURL string, campaignID uuid.UUID) error {
	result := r.DB.Model(&models.Campaign{}).
		Where("id = ?", campaignID).
		Update("image_url", imageURL)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
func (r *CampaignRepository) AddDescription(description string, campaignID uuid.UUID) error {
	result := r.DB.Model(&models.Campaign{}).
		Where("id = ?", campaignID).
		Update("description", description)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
