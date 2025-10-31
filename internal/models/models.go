package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"io"
)

type Client struct {
	ID       uuid.UUID `gorm:"type:uuid;primaryKey"`
	Login    string    `gorm:"not null"`
	Age      int       `gorm:"not null"`
	Location string    `gorm:"not null"`
	Gender   string    `gorm:"not null"`
}

func (_ *Client) TableName() string {
	return "clients"
}

type Advertiser struct {
	ID   uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name string    `gorm:"not null"`
}

func (_ *Advertiser) TableName() string {
	return "advertisers"
}

type Campaign struct {
	ID                uuid.UUID `gorm:"type:uuid;primaryKey"`
	AdvertiserID      uuid.UUID `gorm:"type:uuid;not null"`
	ImageUrl          *string
	Description       *string
	ImpressionsLimit  *int    `gorm:"default:0;not null"`
	ClicksLimit       *int    `gorm:"default:0;not null"`
	CostPerImpression float64 `gorm:"default:0;not null"`
	CostPerClick      float64 `gorm:"default:0;not null"`
	ImpressionsCount  int     `gorm:"default:0;not null"`
	ClicksCount       int     `gorm:"default:0;not null"`
	AdTitle           string  `gorm:"not null"`
	AdText            string  `gorm:"not null"`
	StartDate         *int    `gorm:"default:0;not null"`
	EndDate           *int    `gorm:"default:0;not null"`
	TargetingAgeFrom  *int
	TargetingAgeTo    *int
	TargetingLocation *string
	TargetingGender   *string
	Scored            *Score   `gorm:"foreignKey:advertiser_id"`
	Displayed         *Display `gorm:"foreignKey:campaign_id"`
}

func (_ *Campaign) TableName() string {
	return "campaigns"
}

type Display struct {
	AdvertiserID uuid.UUID `gorm:"type:uuid;not null"`
	ClientID     uuid.UUID `gorm:"type:uuid;not null"`
	CampaignID   uuid.UUID `gorm:"type:uuid;not null"`
	DisplayedAt  int       `gorm:"default:0;not null"`
}

func (_ *Display) TableName() string {
	return "displays"
}
func (_ *Display) BeforeCreate(tx *gorm.DB) (err error) {
	tx.Statement.AddClause(clause.OnConflict{DoNothing: true})
	return
}

type Click struct {
	AdvertiserID uuid.UUID `gorm:"type:uuid;not null"`
	ClientID     uuid.UUID `gorm:"type:uuid;not null"`
	CampaignID   uuid.UUID `gorm:"type:uuid;not null"`
	ClickedAt    int       `gorm:"default:0;not null"`
}

func (_ *Click) TableName() string {
	return "clicks"
}
func (_ *Click) BeforeCreate(tx *gorm.DB) (err error) {
	tx.Statement.AddClause(clause.OnConflict{DoNothing: true})
	return
}

type Score struct {
	AdvertiserID uuid.UUID `gorm:"type:uuid;not null"`
	ClientID     uuid.UUID `gorm:"type:uuid;not null"`
	Score        int       `gorm:"not null"`
}

func (_ *Score) TableName() string {
	return "scores"
}

//	func (_ *Score) BeforeCreate(tx *gorm.DB) (err error) {
//		tx.Statement.AddClause(clause.OnConflict{DoNothing: true})
//		return
//	}
type File struct {
	Filename string
	Size     int64
	File     io.Reader
	Mimetype string
}
type Price struct {
	AdvertiserID      uuid.UUID `gorm:"type:uuid;not null"`
	CampaignID        uuid.UUID `gorm:"type:uuid;not null"`
	CostPerImpression float64   `gorm:"default:0;not null"`
	CostPerClick      float64   `gorm:"default:0;not null"`
	Date              int       `gorm:"default:0;not null"`
	ImpressionsCount  int       `gorm:"default:0;not null"`
	ClicksCount       int       `gorm:"default:0;not null"`
	SpentImpressions  float64   `gorm:"default:0;not null"`
	SpentClicks       float64   `gorm:"default:0;not null"`
}

func (_ *Price) TableName() string {
	return "prices"
}

type Day struct {
	ID          int `gorm:"default:1;not null"`
	CurrentDate int `gorm:"default:0;not null"`
}

func (_ *Day) TableName() string {
	return "days"
}
