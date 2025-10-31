package repository

import (
	"errors"
	"github.com/google/uuid"
	"github.com/xLeSHka/prod_2025_final/internal/models"
	"gorm.io/gorm"
)

type ClientRepository struct {
	DB *gorm.DB
}

func NewClientRepository(db *gorm.DB) *ClientRepository {
	return &ClientRepository{
		DB: db,
	}
}
func (r *ClientRepository) GetByID(clientID uuid.UUID) (*models.Client, error) {
	var client models.Client
	result := r.DB.First(&client, "id = ?", clientID)
	if result.Error != nil {
		return nil, result.Error
	}
	return &client, nil
}
func (r *ClientRepository) Create(client *models.Client) error {
	result := r.DB.Save(client)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
func (r *ClientRepository) CreateMultiple(clients []*models.Client) error {
	result := r.DB.Save(clients)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
func (r *ClientRepository) ImpressAd(client *models.Client, date int) (*models.Campaign, error) {
	var campaign models.Campaign
	tx := r.DB.Begin()
	subQuery := tx.Table("campaigns").Select("*, CASE WHEN EXISTS (SELECT 1 FROM displays WHERE displays.client_id = ? AND displays.campaign_id = campaigns.id) THEN 0 ELSE 1 END AS imp", client.ID).
		Preload("Scored", "scores.client_id = ?", client.ID).
		Joins("LEFT JOIN scores USING (advertiser_id)").
		Where("(targeting_gender IS NULL OR targeting_gender = 'ALL' OR targeting_gender = ?)", client.Gender).
		Where("(targeting_location IS NULL OR targeting_location = ?)", client.Location).
		Where("(targeting_age_from IS NULL OR targeting_age_from  <= ?) AND(targeting_age_to IS NULL OR targeting_age_to  >= ?)", client.Age, client.Age).
		Where("NOT EXISTS (SELECT 1 FROM clicks WHERE clicks.client_id = ? AND clicks.campaign_id = campaigns.id)", client.ID)
	result := tx.Table("(?) AS campaigns", subQuery).
		Where("(impressions_count+imp <= impressions_limit) AND (clicks_count < clicks_limit) AND (start_date <= ?) AND (end_date >= ?)", date, date).
		Order("(cost_per_impression * imp + cost_per_click)*0.66+(COALESCE(score, 0.0)*0.33) DESC").
		Order("imp DESC").
		First(&campaign)
	if result.Error != nil {
		tx.Rollback()
		return nil, result.Error
	}
	result = tx.Model(&models.Display{}).Where("client_id = ? AND campaign_id = ?", client.ID, campaign.ID).First(&models.Display{})
	if result.Error == nil {
		tx.Commit()
		return &campaign, nil
	}
	result = tx.Create(&models.Display{
		AdvertiserID: campaign.AdvertiserID,
		ClientID:     client.ID,
		CampaignID:   campaign.ID,
		DisplayedAt:  date,
	})
	if result.Error != nil {
		tx.Rollback()
		return nil, result.Error
	}
	result = tx.Model(&models.Campaign{}).
		Where("id = ?", campaign.ID).
		Update("impressions_count", gorm.Expr("impressions_count + ?", 1))
	if result.Error != nil {
		tx.Rollback()
		return nil, result.Error
	}
	var prices models.Price
	result = tx.
		Model(&models.Price{}).
		Where("date = ? and campaign_id = ? and advertiser_id = ?", date, campaign.ID, campaign.AdvertiserID).
		First(&prices)

	if result.Error == nil {
		result = tx.Model(&prices).
			Where("advertiser_id = ? and campaign_id = ? and date = ?", campaign.AdvertiserID, campaign.ID, date).
			Update("impressions_count", gorm.Expr("impressions_count + ?", 1)).
			Update("spent_impressions", gorm.Expr("impressions_count * cost_per_impression"))
		if result.Error != nil {
			tx.Rollback()
			return nil, result.Error
		}
		tx.Commit()
		return &campaign, nil
	}
	if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		tx.Rollback()
		return nil, result.Error
	}
	result = tx.
		Create(&models.Price{AdvertiserID: campaign.AdvertiserID,
			Date:              date,
			CampaignID:        campaign.ID,
			CostPerImpression: campaign.CostPerImpression,
			CostPerClick:      campaign.CostPerClick,
			ImpressionsCount:  1,
			ClicksCount:       0,
			SpentImpressions:  campaign.CostPerImpression,
		})
	if result.Error != nil {
		tx.Rollback()
		return nil, result.Error
	}
	tx.Commit()
	return &campaign, nil
}
func (r *ClientRepository) ClickAd(clientID uuid.UUID, campaign *models.Campaign, date int) error {
	tx := r.DB.Begin()
	result := tx.Model(&models.Campaign{}).
		Where("id = ?", campaign.ID).
		Where("NOT EXISTS (SELECT 1 FROM clicks WHERE clicks.client_id = ? AND clicks.campaign_id = ?)", clientID, campaign.ID).
		Where("EXISTS(SELECT 1 FROM displays WHERE displays.client_id = ? AND displays.campaign_id = ? AND displayed_at <= ?)", clientID, campaign.ID, date).
		First(&models.Campaign{})
	if result.Error != nil {
		tx.Rollback()
		return result.Error
	}
	result = tx.Model(&models.Campaign{}).
		Where("id = ?", campaign.ID).
		Update("clicks_count", gorm.Expr("clicks_count + ?", 1))
	if result.Error != nil {
		tx.Rollback()
		return result.Error
	}

	result = tx.Create(&models.Click{
		AdvertiserID: campaign.AdvertiserID,
		ClientID:     clientID,
		CampaignID:   campaign.ID,
		ClickedAt:    date,
	})

	if result.Error != nil {
		tx.Rollback()
		return result.Error
	}
	var prices models.Price
	result = tx.
		Model(&models.Price{}).
		Where("date = ? and campaign_id = ? and advertiser_id = ?", date, campaign.ID, campaign.AdvertiserID).
		First(&prices)

	if result.Error == nil {
		result = tx.Model(&prices).
			Where("advertiser_id = ? and campaign_id = ? and date = ?", campaign.AdvertiserID, campaign.ID, date).
			Update("clicks_count", gorm.Expr("clicks_count + ?", 1)).
			Update("spent_clicks", gorm.Expr("clicks_count * cost_per_click"))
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
			ClicksCount:       1,
			SpentClicks:       campaign.CostPerClick,
		})
	if result.Error != nil {
		tx.Rollback()
		return result.Error
	}
	tx.Commit()
	return nil
}
