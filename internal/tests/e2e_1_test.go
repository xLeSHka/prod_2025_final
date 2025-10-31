// + build integration
package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/minio/minio-go/v7"
	"github.com/pressly/goose"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xLeSHka/prod_2025_final/app"
	"github.com/xLeSHka/prod_2025_final/internal/app/http/handlers/ads"
	"github.com/xLeSHka/prod_2025_final/internal/app/http/handlers/advertisers"
	"github.com/xLeSHka/prod_2025_final/internal/app/http/handlers/campaigns"
	"github.com/xLeSHka/prod_2025_final/internal/app/http/handlers/clients"
	"github.com/xLeSHka/prod_2025_final/internal/app/http/handlers/public"
	"github.com/xLeSHka/prod_2025_final/internal/app/http/handlers/statistics"
	routers2 "github.com/xLeSHka/prod_2025_final/internal/app/http/routers"
	"github.com/xLeSHka/prod_2025_final/internal/app/repository"
	"github.com/xLeSHka/prod_2025_final/internal/app/service"
	ai2 "github.com/xLeSHka/prod_2025_final/internal/pkg/ai"
	cache2 "github.com/xLeSHka/prod_2025_final/internal/pkg/cache"
	config2 "github.com/xLeSHka/prod_2025_final/internal/pkg/config"
	logger2 "github.com/xLeSHka/prod_2025_final/internal/pkg/logger"
	minio2 "github.com/xLeSHka/prod_2025_final/internal/pkg/minio"
	db2 "github.com/xLeSHka/prod_2025_final/internal/pkg/postres"
	http2 "github.com/xLeSHka/prod_2025_final/internal/pkg/server"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"golang.org/x/net/html"
	"gorm.io/gorm"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"
)

func TestValidateApp(t *testing.T) {
	err := fx.ValidateApp(app.App)
	require.NoError(t, err)
}

var quit = make(chan os.Signal, 1)
var config config2.Config
var logger *zap.Logger
var db *gorm.DB
var http3 *gin.Engine
var minioCient *minio.Client
var ai *ai2.AI
var cache *cache2.Cache
var AdvertiserRepository *repository.AdvertiserRepository
var ClientRepository *repository.ClientRepository
var CampaignRepository *repository.CampaignRepository
var MinioRepository *repository.MinioRepository

var AdvertiserService *service.AdvertiserService
var ClientService *service.ClientService
var CampaignService *service.CampaignService

var routers *routers2.Routers

func init() {
	gin.SetMode(gin.TestMode)
	var err error
	config, err = config2.New()
	if err != nil {
		logger.Fatal("", zap.Error(err))
	}
	logger, err = logger2.New()
	if err != nil {
		logger.Fatal("", zap.Error(err))
	}
	db, err = db2.New(config, logger)
	if err != nil {
		logger.Fatal("", zap.Error(err))
	}

	minioCient, err = minio2.New(config)
	if err != nil {
		logger.Fatal("", zap.Error(err))
	}
	http3 = gin.Default()
	http3.Use(gin.Recovery())
	http3.Use(http2.CORSMiddleware())
	err = db2.MigrationDb(db)
	if err != nil {
		logger.Fatal("", zap.Error(err))
	}
	cache = cache2.New()
	minioCient, err = minio2.New(config)
	if err != nil {
		logger.Fatal("", zap.Error(err))
	}
	AdvertiserRepository = repository.NewAdvertiserRepository(db)
	ClientRepository = repository.NewClientRepository(db)
	CampaignRepository = repository.NewCampaignRepository(db)
	MinioRepository = repository.NewMinioRepository(minioCient, config, logger)
	ai = ai2.NewAi(config, logger)

	AdvertiserService = service.NewAdvertiserService(db, AdvertiserRepository, CampaignRepository, ClientRepository, cache)
	ClientService = service.NewClientService(db, ClientRepository, CampaignRepository, cache)
	CampaignService = service.NewCampaignService(db, ai, logger, AdvertiserRepository, CampaignRepository, MinioRepository, cache)
	routers = routers2.CreateRoutes(http3)

	public.SetUpRoutes(routers, logger, cache, ai, db)
	ads.SetUpRoutes(db, ClientService, CampaignService, routers, logger)
	advertisers.SetUpRoutes(db, AdvertiserService, CampaignService, routers, logger)
	campaigns.SetUpRoutes(db, CampaignService, AdvertiserService, routers, logger)
	clients.SetUpRoutes(db, ClientService, CampaignService, routers, logger)
	statistics.SetUpRoutes(db, AdvertiserService, CampaignService, routers, logger)

}
func setUp() (func(), chan os.Signal, error) {
	logger.Info("starting server")
	if err := goose.SetDialect("postgres"); err != nil {
		return nil, nil, err
	}
	db3, err := db.DB()
	if err != nil {
		return nil, nil, err
	}

	if err := goose.Up(db3, "migrations"); err != nil {
		return nil, nil, err
	}
	db.Exec("DELETE FROM public.scores;")
	db.Exec("DELETE FROM public.displays;")
	db.Exec("DELETE FROM public.clicks;")
	db.Exec("DELETE FROM public.days;")
	db.Exec("DELETE FROM public.prices;")
	db.Exec("DELETE FROM public.campaigns;")
	db.Exec("DELETE FROM public.advertisers;")
	db.Exec("DELETE FROM public.clients;")
	err = cache.Restart(db)
	if err != nil {
		return nil, nil, err
	}
	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", config.ServerHost, config.ServerPort+1),
		Handler: http3,
	}
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal("listen:", zap.Error(err))
		}
	}()
	quit := make(chan os.Signal, 1)
	fn := func() {
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			logger.Fatal("Server shutdown:", zap.Error(err))
		}
		select {
		case <-ctx.Done():
			logger.Info("timeout of 1s")
		}
		logger.Info("server exiting")
	}
	logger.Info("server started")
	return fn, quit, nil
}

type Client struct {
	ID       uuid.UUID `json:"client_id"`
	Login    string    `json:"login"`
	Age      int       `json:"age"`
	Location string    `json:"location"`
	Gender   string    `json:"gender"`
}
type Advertiser struct {
	ID   uuid.UUID `json:"advertiser_id"`
	Name string    `json:"name"`
}
type Score struct {
	AdvertiserID uuid.UUID `json:"advertiser_id"`
	ClientID     uuid.UUID `json:"client_id"`
	Score        int       `json:"score"`
}
type Display struct {
	AdvertiserID uuid.UUID
	ClientID     uuid.UUID
	CampaignID   uuid.UUID
	DisplayedAt  int
}
type Campaign struct {
	ID                uuid.UUID
	AdvertiserID      uuid.UUID
	ImageURL          *string
	Description       *string
	ImpressionsLimit  int
	ClicksLimit       int
	CostPerImpression float64
	CostPerClick      float64
	ImpressionsCount  int
	ClicksCount       int
	AdTitle           string
	AdText            string
	StartDate         int
	EndDate           int
	TargetingAgeFrom  *int
	TargetingAgeTo    *int
	TargetingLocation *string
	TargetingGender   *string
}
type CampaignHttp struct {
	ID                *string   `json:"campaign_id,omitempty"`
	AdvertiserID      uuid.UUID `json:"advertiser_id"`
	ImpressionsLimit  int       `json:"impressions_limit"`
	ClicksLimit       int       `json:"clicks_limit"`
	CostPerImpression float64   `json:"cost_per_impression"`
	CostPerClick      float64   `json:"cost_per_click"`
	AdTitle           string    `json:"ad_title"`
	AdText            string    `json:"ad_text"`
	StartDate         int       `json:"start_date"`
	EndDate           int       `json:"end_date"`
	Targeting         Targeting `json:"targeting,omitempty"`
}
type Targeting struct {
	AgeFrom  int    `json:"age_from,omitempty"`
	AgeTo    int    `json:"age_to,omitempty"`
	Location string `json:"location,omitempty"`
	Gender   string `json:"gender,omitempty"`
}
type Day struct {
	ID          int  `gorm:"default:1;not null"`
	CurrentDate *int `json:"current_date,omitempty"`
}
type Click struct {
	AdvertiserID uuid.UUID `json:"advertiser_id"`
	CampaignID   uuid.UUID `json:"campaign_id"`
	ClientID     uuid.UUID `json:"client_id"`
	ClickedAt    int       `json:"clicked_at"`
}
type impress struct {
	AdID          string `json:"ad_id"`
	AdTitle       string `json:"ad_title"`
	AdText        string `json:"ad_text"`
	AdDescription string `json:"ad_description"`
	AdvertiserID  string `json:"advertiser_id"`
}
type Price struct {
	AdvertiserID      uuid.UUID `json:"advertiser_id"`
	CampaignID        uuid.UUID `json:"campaign_id"`
	CostPerImpression float64   `json:"cost_per_impression"`
	CostPerClick      float64   `json:"cost_per_click"`
	Date              int       `json:"date"`
	ImpressionsCount  int       `json:"impressions_count"`
	ClicksCount       int       `json:"clicks_count"`
	SpentImpressions  float64   `json:"spent_impressions"`
	SpentClicks       float64   `json:"spent_clicks"`
}
type TotalStat struct {
	ImpressionsCount int     `json:"impressions_count"`
	ClicksCount      int     `json:"clicks_count"`
	Conversion       float64 `json:"conversion"`
	SpentImpressions float64 `json:"spent_impressions"`
	SpentClicks      float64 `json:"spent_clicks"`
	SpentTotal       float64 `json:"spent_total"`
}
type DailyStat struct {
	ImpressionsCount int     `json:"impressions_count"`
	ClicksCount      int     `json:"clicks_count"`
	Conversion       float64 `json:"conversion"`
	SpentImpressions float64 `json:"spent_impressions"`
	SpentClicks      float64 `json:"spent_clicks"`
	SpentTotal       float64 `json:"spent_total"`
	Date             int     `json:"date"`
}

var (
	SanMale10 Client = Client{
		ID:       uuid.New(),
		Login:    "first user",
		Age:      10,
		Location: "San",
		Gender:   "MALE",
	}
	SanMale20 Client = Client{
		ID:       uuid.New(),
		Login:    "second user",
		Age:      20,
		Location: "San",
		Gender:   "MALE",
	}
	SanFemale20 Client = Client{
		ID:       uuid.New(),
		Login:    "third user",
		Age:      20,
		Location: "San",
		Gender:   "FEMALE",
	}
	SanFemale10 Client = Client{
		ID:       uuid.New(),
		Login:    "fourth user",
		Age:      10,
		Location: "San",
		Gender:   "FEMALE",
	}
	StringMale10 Client = Client{
		ID:       uuid.New(),
		Login:    "first user",
		Age:      10,
		Location: "String",
		Gender:   "MALE",
	}
	StringMale20 Client = Client{
		ID:       uuid.New(),
		Login:    "second user",
		Age:      20,
		Location: "String",
		Gender:   "MALE",
	}
	StringFemale20 Client = Client{
		ID:       uuid.New(),
		Login:    "third user",
		Age:      20,
		Location: "String",
		Gender:   "FEMALE",
	}
	StringFemale202 Client = Client{
		ID:       uuid.New(),
		Login:    "third user",
		Age:      20,
		Location: "String",
		Gender:   "FEMALE",
	}
	StringFemale10 Client = Client{
		ID:       uuid.New(),
		Login:    "fourth user",
		Age:      10,
		Location: "String",
		Gender:   "FEMALE",
	}
	AdvertiserGolang Advertiser = Advertiser{
		ID:   uuid.New(),
		Name: "Golang",
	}
	AdvertiserDurex Advertiser = Advertiser{
		ID:   uuid.New(),
		Name: "Durex",
	}
	AdvertiserGolangUpdated Advertiser = Advertiser{
		ID:   AdvertiserGolang.ID,
		Name: "New golang",
	}
	AdvertiserDurexUpdated Advertiser = Advertiser{
		ID:   AdvertiserDurex.ID,
		Name: "New Durex",
	}
	AdvertiserDrugStore Advertiser = Advertiser{
		ID:   uuid.New(),
		Name: "drug store",
	}
	AdvertiserTBank Advertiser = Advertiser{
		ID:   uuid.New(),
		Name: "T-Bank",
	}
	PriceDate0 = []Price{
		Durex1Date0, Durex2Date0, Durex3Date0, Drag1Date0, Drag2Date0, Drag3Date0,
	}
	PriceDate1 = []Price{
		Durex1Date1, Durex2Date1, Durex3Date1, Drag1Date1, Drag2Date1, Drag3Date1,
	}
	PriceDate2 = []Price{
		Durex1Date2, Durex2Date2, Durex3Date2, Drag1Date2, Drag2Date2, Drag3Date2,
	}
	Durex1Date0 Price = Price{
		AdvertiserID:      AdvertiserDurex.ID,
		CampaignID:        DurexCampagn1.ID,
		CostPerImpression: 1.5,
		CostPerClick:      3.0,
		Date:              0,
		ImpressionsCount:  3,
		ClicksCount:       2,
		SpentImpressions:  4.5,
		SpentClicks:       6.0,
	}
	Durex2Date0 Price = Price{
		AdvertiserID:      AdvertiserDurex.ID,
		CampaignID:        DurexCampagn2.ID,
		CostPerImpression: 1.8,
		CostPerClick:      3.4,
		Date:              0,
		ImpressionsCount:  4,
		ClicksCount:       1,
		SpentImpressions:  7.2,
		SpentClicks:       3.4,
	}
	Durex3Date0 Price = Price{
		AdvertiserID:      AdvertiserDurex.ID,
		CampaignID:        DurexCampagn3.ID,
		CostPerImpression: 0.8,
		CostPerClick:      1.5,
		Date:              0,
		ImpressionsCount:  7,
		ClicksCount:       3,
		SpentImpressions:  5.6,
		SpentClicks:       4.5,
	}
	Durex1Date1 Price = Price{
		AdvertiserID:      AdvertiserDurex.ID,
		CampaignID:        DurexCampagn1.ID,
		CostPerImpression: 1.7,
		CostPerClick:      3.3,
		Date:              1,
		ImpressionsCount:  2,
		ClicksCount:       0,
		SpentImpressions:  3.4,
		SpentClicks:       0.0,
	}
	Durex2Date1 Price = Price{
		AdvertiserID:      AdvertiserDurex.ID,
		CampaignID:        DurexCampagn2.ID,
		CostPerImpression: 1.9,
		CostPerClick:      3.7,
		Date:              1,
		ImpressionsCount:  7,
		ClicksCount:       4,
		SpentImpressions:  13.3,
		SpentClicks:       14.8,
	}
	Durex3Date1 Price = Price{
		AdvertiserID:      AdvertiserDurex.ID,
		CampaignID:        DurexCampagn3.ID,
		CostPerImpression: 0.3,
		CostPerClick:      1.0,
		Date:              1,
		ImpressionsCount:  15,
		ClicksCount:       4,
		SpentImpressions:  4.5,
		SpentClicks:       4.0,
	}
	Durex1Date2 Price = Price{
		AdvertiserID:      AdvertiserDurex.ID,
		CampaignID:        DurexCampagn1.ID,
		CostPerImpression: 1.9,
		CostPerClick:      3.1,
		Date:              2,
		ImpressionsCount:  6,
		ClicksCount:       4,
		SpentImpressions:  11.4,
		SpentClicks:       12.4,
	}
	Durex2Date2 Price = Price{
		AdvertiserID:      AdvertiserDurex.ID,
		CampaignID:        DurexCampagn2.ID,
		CostPerImpression: 1.3,
		CostPerClick:      3.44,
		Date:              2,
		ImpressionsCount:  4,
		ClicksCount:       3,
		SpentImpressions:  5.2,
		SpentClicks:       10.32,
	}
	Durex3Date2 Price = Price{
		AdvertiserID:      AdvertiserDurex.ID,
		CampaignID:        DurexCampagn3.ID,
		CostPerImpression: 0.75,
		CostPerClick:      1.55,
		Date:              2,
		ImpressionsCount:  5,
		ClicksCount:       2,
		SpentImpressions:  3.75,
		SpentClicks:       3.1,
	}
	Drag1Date0 Price = Price{
		AdvertiserID:      AdvertiserDrugStore.ID,
		CampaignID:        DrugCampaign1.ID,
		CostPerImpression: 1.77,
		CostPerClick:      3.13,
		Date:              0,
		ImpressionsCount:  3,
		ClicksCount:       1,
		SpentImpressions:  5.31,
		SpentClicks:       3.13,
	}
	Drag2Date0 Price = Price{
		AdvertiserID:      AdvertiserDrugStore.ID,
		CampaignID:        DrugCampaign2.ID,
		CostPerImpression: 1.53,
		CostPerClick:      3.21,
		Date:              0,
		ImpressionsCount:  5,
		ClicksCount:       2,
		SpentImpressions:  7.65,
		SpentClicks:       6.42,
	}
	Drag3Date0 Price = Price{
		AdvertiserID:      AdvertiserDrugStore.ID,
		CampaignID:        DragCampaign3.ID,
		CostPerImpression: 0.44,
		CostPerClick:      1.1,
		Date:              0,
		ImpressionsCount:  6,
		ClicksCount:       5,
		SpentImpressions:  2.64,
		SpentClicks:       5.5,
	}
	Drag1Date1 Price = Price{
		AdvertiserID:      AdvertiserDrugStore.ID,
		CampaignID:        DrugCampaign1.ID,
		CostPerImpression: 1.73,
		CostPerClick:      3.22,
		Date:              1,
		ImpressionsCount:  4,
		ClicksCount:       2,
		SpentImpressions:  6.92,
		SpentClicks:       6.44,
	}
	Drag2Date1 Price = Price{
		AdvertiserID:      AdvertiserDrugStore.ID,
		CampaignID:        DrugCampaign2.ID,
		CostPerImpression: 1.95,
		CostPerClick:      3.75,
		Date:              1,
		ImpressionsCount:  4,
		ClicksCount:       3,
		SpentImpressions:  7.8,
		SpentClicks:       11.25,
	}
	Drag3Date1 Price = Price{
		AdvertiserID:      AdvertiserDrugStore.ID,
		CampaignID:        DragCampaign3.ID,
		CostPerImpression: 0.34,
		CostPerClick:      1.4,
		Date:              1,
		ImpressionsCount:  9,
		ClicksCount:       8,
		SpentImpressions:  3.06,
		SpentClicks:       11.2,
	}
	Drag1Date2 Price = Price{
		AdvertiserID:      AdvertiserDrugStore.ID,
		CampaignID:        DrugCampaign1.ID,
		CostPerImpression: 2.1,
		CostPerClick:      4.12,
		Date:              2,
		ImpressionsCount:  4,
		ClicksCount:       0,
		SpentImpressions:  8.4,
		SpentClicks:       0.0,
	}
	Drag2Date2 Price = Price{
		AdvertiserID:      AdvertiserDrugStore.ID,
		CampaignID:        DrugCampaign2.ID,
		CostPerImpression: 1.4,
		CostPerClick:      2.8,
		Date:              2,
		ImpressionsCount:  6,
		ClicksCount:       2,
		SpentImpressions:  8.4,
		SpentClicks:       5.6,
	}
	Drag3Date2 Price = Price{
		AdvertiserID:      AdvertiserDrugStore.ID,
		CampaignID:        DragCampaign3.ID,
		CostPerImpression: 0.7,
		CostPerClick:      1.5,
		Date:              2,
		ImpressionsCount:  2,
		ClicksCount:       1,
		SpentImpressions:  1.4,
		SpentClicks:       1.5,
	}
	MLScoreSanFe20Durex Score = Score{
		AdvertiserID: AdvertiserDurex.ID,
		ClientID:     SanFemale20.ID,
		Score:        2,
	}
	MLScoreSanFe20Drug Score = Score{
		AdvertiserID: AdvertiserDrugStore.ID,
		ClientID:     SanFemale20.ID,
		Score:        3,
	}
	MLScoreSanMa20Durex Score = Score{
		AdvertiserID: AdvertiserDurex.ID,
		ClientID:     SanMale20.ID,
		Score:        1,
	}
	MLScoreStrFe20TBank Score = Score{
		AdvertiserID: AdvertiserTBank.ID,
		ClientID:     StringFemale20.ID,
		Score:        4,
	}
	MLScoreStrMa10Golang Score = Score{
		AdvertiserID: AdvertiserGolang.ID,
		ClientID:     StringMale10.ID,
		Score:        2,
	}
	MLScoreStrMa10Drug Score = Score{
		AdvertiserID: AdvertiserDrugStore.ID,
		ClientID:     StringMale10.ID,
		Score:        1,
	}
	AGE20                  = 20
	AGE18                  = 18
	AGE12                  = 12
	AGE10                  = 10
	SAN                    = "San"
	STR                    = "String"
	FE                     = "FEMALE"
	MA                     = "MALE"
	DurexCampagn1 Campaign = Campaign{
		ID:                uuid.New(),
		AdvertiserID:      AdvertiserDurex.ID,
		ImpressionsLimit:  2,
		ClicksLimit:       2,
		CostPerImpression: 1,
		CostPerClick:      2,
		AdTitle:           "Durex 001",
		AdText:            "New durex, new avaibles",
		StartDate:         2,
		EndDate:           4,
		TargetingAgeFrom:  &AGE18,
	}

	DurexCampagn3 Campaign = Campaign{
		ID:                uuid.New(),
		AdvertiserID:      AdvertiserDurex.ID,
		ImpressionsLimit:  2,
		ClicksLimit:       2,
		CostPerImpression: 2,
		CostPerClick:      2,
		AdTitle:           "Durex 10",
		AdText:            "New durex, new avaibles",
		StartDate:         0,
		EndDate:           1,
		TargetingGender:   &MA,
		TargetingLocation: &SAN,
		TargetingAgeFrom:  &AGE10,
	}
	DisplaySanMa10Durex3 = Display{
		AdvertiserID: AdvertiserDurex.ID,
		ClientID:     SanMale10.ID,
		CampaignID:   DurexCampagn3.ID,
		DisplayedAt:  1,
	}
	DisplayStrFe20Drag3 = Display{
		AdvertiserID: AdvertiserDurex.ID,
		ClientID:     StringFemale20.ID,
		CampaignID:   DragCampaign3.ID,
		DisplayedAt:  0,
	}
	DisplayStrFe202Drag3 = Display{
		AdvertiserID: AdvertiserDurex.ID,
		ClientID:     StringFemale202.ID,
		CampaignID:   DragCampaign3.ID,
		DisplayedAt:  0,
	}
	DurexCampagn4 Campaign = Campaign{
		ID:                uuid.New(),
		AdvertiserID:      AdvertiserDurex.ID,
		ImpressionsLimit:  1,
		ClicksLimit:       1,
		CostPerImpression: 1,
		CostPerClick:      1,
		AdTitle:           "Durex 10",
		AdText:            "New durex, new avaibles",
		StartDate:         1,
		EndDate:           1,
		TargetingGender:   &FE,
		TargetingLocation: &STR,
		TargetingAgeFrom:  &AGE20,
	}
	DragCampaign3 Campaign = Campaign{
		ID:                uuid.New(),
		AdvertiserID:      AdvertiserDrugStore.ID,
		ImpressionsLimit:  2,
		ClicksLimit:       2,
		CostPerImpression: 2,
		CostPerClick:      2,
		AdTitle:           "Durex 20",
		AdText:            "New durex, new avaibles",
		StartDate:         0,
		EndDate:           0,
		TargetingGender:   &FE,
		TargetingLocation: &STR,
		TargetingAgeFrom:  &AGE20,
	}
	DragCampaign4 Campaign = Campaign{
		ID:                uuid.New(),
		AdvertiserID:      AdvertiserDrugStore.ID,
		ImpressionsLimit:  2,
		ClicksLimit:       2,
		CostPerImpression: 1,
		CostPerClick:      1,
		AdTitle:           "Durex 20",
		AdText:            "New durex, new avaibles",
		StartDate:         0,
		EndDate:           0,
		TargetingGender:   &MA,
		TargetingLocation: &SAN,
		TargetingAgeFrom:  &AGE10,
	}
	DurexCampagn2 Campaign = Campaign{
		ID:                uuid.New(),
		AdvertiserID:      AdvertiserDurex.ID,
		ImpressionsLimit:  1,
		ClicksLimit:       1,
		CostPerImpression: 5,
		CostPerClick:      3,
		AdTitle:           "Durex 002",
		AdText:            "New durex, new avaibles 2",
		StartDate:         1,
		EndDate:           3,
		TargetingAgeFrom:  &AGE18,
		TargetingLocation: &SAN,
	}
	DrugCampaign1 Campaign = Campaign{
		ID:                uuid.New(),
		AdvertiserID:      AdvertiserDrugStore.ID,
		ImpressionsLimit:  3,
		ClicksLimit:       3,
		CostPerImpression: 2,
		CostPerClick:      2,
		AdTitle:           "New medicine tablet",
		AdText:            "Efficient and chip",
		StartDate:         0,
		EndDate:           2,
		TargetingAgeFrom:  &AGE12,
		TargetingLocation: &SAN,
	}
	DrugCampaign2 Campaign = Campaign{
		ID:                uuid.New(),
		AdvertiserID:      AdvertiserDrugStore.ID,
		ImpressionsLimit:  2,
		ClicksLimit:       2,
		CostPerImpression: 5,
		CostPerClick:      4,
		AdTitle:           "New medicine tablet 2 ",
		AdText:            "Efficient and chip 2",
		StartDate:         3,
		EndDate:           4,
		TargetingAgeFrom:  &AGE12,
		TargetingLocation: &STR,
	}
	GolangCampagn1 Campaign = Campaign{
		ID:                uuid.New(),
		AdvertiserID:      AdvertiserGolang.ID,
		ImpressionsLimit:  5,
		ClicksLimit:       5,
		CostPerImpression: 5,
		CostPerClick:      5,
		AdTitle:           "Golang",
		AdText:            "New version",
		StartDate:         0,
		EndDate:           3,
	}
	TBankCampaign1 Campaign = Campaign{
		ID:                uuid.New(),
		AdvertiserID:      AdvertiserTBank.ID,
		ImpressionsLimit:  2,
		ClicksLimit:       1,
		CostPerImpression: 1,
		CostPerClick:      1,
		AdTitle:           "Credit card",
		AdText:            "give moenys",
		StartDate:         1,
		EndDate:           2,
		TargetingAgeFrom:  &AGE12,
		TargetingGender:   &FE,
	}

	DurexCampagnHttp1 CampaignHttp = CampaignHttp{
		AdvertiserID:      AdvertiserDurex.ID,
		ImpressionsLimit:  2,
		ClicksLimit:       2,
		CostPerImpression: 1,
		CostPerClick:      2,
		AdTitle:           "Durex 001",
		AdText:            "New durex, new avaibles",
		StartDate:         2,
		EndDate:           4,
		Targeting: Targeting{
			AgeFrom: 18,
		},
	}
	DurexCampagnHttp2 CampaignHttp = CampaignHttp{
		AdvertiserID:      AdvertiserDurex.ID,
		ImpressionsLimit:  1,
		ClicksLimit:       1,
		CostPerImpression: 5,
		CostPerClick:      3,
		AdTitle:           "Durex 002",
		AdText:            "New durex, new avaibles 2",
		StartDate:         1,
		EndDate:           3,
		Targeting: Targeting{
			AgeFrom:  18,
			Location: "San",
		},
	}
	DrugCampaignHttp1 CampaignHttp = CampaignHttp{
		AdvertiserID:      AdvertiserDrugStore.ID,
		ImpressionsLimit:  3,
		ClicksLimit:       3,
		CostPerImpression: 2,
		CostPerClick:      2,
		AdTitle:           "New medicine tablet",
		AdText:            "Efficient and chip",
		StartDate:         0,
		EndDate:           2,
		Targeting: Targeting{
			AgeFrom:  12,
			Location: "San",
		},
	}
	DrugCampaignHttp2 CampaignHttp = CampaignHttp{
		AdvertiserID:      AdvertiserDrugStore.ID,
		ImpressionsLimit:  2,
		ClicksLimit:       2,
		CostPerImpression: 5,
		CostPerClick:      4,
		AdTitle:           "New medicine tablet 2 ",
		AdText:            "Efficient and chip 2",
		StartDate:         3,
		EndDate:           4,
		Targeting: Targeting{
			AgeFrom:  12,
			Location: "String",
		},
	}
	GolangCampagnHttp1 CampaignHttp = CampaignHttp{
		AdvertiserID:      AdvertiserGolang.ID,
		ImpressionsLimit:  5,
		ClicksLimit:       5,
		CostPerImpression: 5,
		CostPerClick:      5,
		AdTitle:           "Golang",
		AdText:            "New version",
		StartDate:         0,
		EndDate:           3,
	}
	GoLangCampaignHttp1Udated CampaignHttp = CampaignHttp{
		AdvertiserID:      AdvertiserGolang.ID,
		ImpressionsLimit:  4,
		ClicksLimit:       4,
		CostPerImpression: 1,
		CostPerClick:      1,
		AdTitle:           "Durex 001",
		AdText:            "New durex, new avaibles",
		StartDate:         0,
		EndDate:           3,
		Targeting: Targeting{
			AgeFrom: 1,
			AgeTo:   2,
		},
	}
	GoLangCampaignHttp2Udated CampaignHttp = CampaignHttp{
		AdvertiserID:      AdvertiserGolang.ID,
		ImpressionsLimit:  5,
		ClicksLimit:       5,
		CostPerImpression: 1,
		CostPerClick:      1,
		AdTitle:           "Durex 001",
		AdText:            "New durex, new avaibles",
		StartDate:         1,
		EndDate:           2,
		Targeting: Targeting{
			AgeFrom: 1,
			AgeTo:   2,
		},
	}
	GoLangCampaignHttp3Udated CampaignHttp = CampaignHttp{
		AdvertiserID:      AdvertiserGolang.ID,
		ImpressionsLimit:  5,
		ClicksLimit:       5,
		CostPerImpression: 1,
		CostPerClick:      1,
		AdTitle:           "Durex 001",
		AdText:            "New durex, new avaibles",
		StartDate:         0,
		EndDate:           3,
		Targeting: Targeting{
			AgeFrom: 1,
			AgeTo:   2,
		},
	}
	TBankCampaignHttp1 CampaignHttp = CampaignHttp{
		AdvertiserID:      AdvertiserTBank.ID,
		ImpressionsLimit:  2,
		ClicksLimit:       1,
		CostPerImpression: 1,
		CostPerClick:      1,
		AdTitle:           "Credit card",
		AdText:            "give moenys",
		StartDate:         1,
		EndDate:           2,
		Targeting: Targeting{
			AgeFrom: 12,
			Gender:  "FEMALE",
		},
	}
	DurexCampagnHttp1Updated CampaignHttp = CampaignHttp{
		AdvertiserID:      AdvertiserDurex.ID,
		ImpressionsLimit:  4,
		ClicksLimit:       4,
		CostPerImpression: 2,
		CostPerClick:      3,
		AdTitle:           "Durex 010",
		AdText:            "Buy no!",
		StartDate:         1,
		EndDate:           2,
		Targeting: Targeting{
			AgeFrom: 10,
		},
	}
	DurexCampagnHttp2Updated CampaignHttp = CampaignHttp{
		AdvertiserID:      AdvertiserDurex.ID,
		ImpressionsLimit:  3,
		ClicksLimit:       3,
		CostPerImpression: 4,
		CostPerClick:      2,
		AdTitle:           "Durex 122",
		AdText:            "Durex - winner",
		StartDate:         3,
		EndDate:           3,
		Targeting: Targeting{
			AgeFrom:  28,
			Location: "String",
		},
	}

	DrugCampaignHttp2Updated CampaignHttp = CampaignHttp{
		AdvertiserID:      AdvertiserDrugStore.ID,
		ImpressionsLimit:  3,
		ClicksLimit:       3,
		CostPerImpression: 3,
		CostPerClick:      2,
		AdTitle:           "Medicine is amaizing ",
		AdText:            "for free",
		StartDate:         2,
		EndDate:           4,
	}
	EmptyDate Day = Day{}
	DT1           = 1
	DT2           = 2
	Date1     Day = Day{
		ID:          1,
		CurrentDate: &DT1,
	}
	Date2 Day = Day{
		ID:          1,
		CurrentDate: &DT2,
	}
	SanMale10Updated Client = Client{
		ID:       SanMale10.ID,
		Login:    "new login",
		Location: "new location",
		Gender:   "FEMALE",
		Age:      50,
	}
	SanMale20Updated Client = Client{
		ID:       SanMale20.ID,
		Login:    "new login",
		Location: "new location",
		Gender:   "FEMALE",
		Age:      50,
	}
)

func campaignCompare(t *testing.T, cmpHttp CampaignHttp, cmpDB Campaign) {
	assert.Equal(t, cmpHttp.AdvertiserID, cmpDB.AdvertiserID)
	assert.Equal(t, cmpHttp.AdText, cmpDB.AdText)
	assert.Equal(t, cmpHttp.AdTitle, cmpDB.AdTitle)
	assert.Equal(t, cmpHttp.StartDate, cmpDB.StartDate)
	assert.Equal(t, cmpHttp.EndDate, cmpDB.EndDate)
	assert.Equal(t, cmpHttp.CostPerClick, cmpDB.CostPerClick)
	assert.Equal(t, cmpHttp.CostPerImpression, cmpDB.CostPerImpression)
	assert.Equal(t, cmpHttp.ClicksLimit, cmpDB.ClicksLimit)
	assert.Equal(t, cmpHttp.ImpressionsLimit, cmpDB.ImpressionsLimit)
	if cmpDB.TargetingAgeFrom != nil {
		assert.Equal(t, cmpHttp.Targeting.AgeFrom, *cmpDB.TargetingAgeFrom)
	}
	if cmpDB.TargetingAgeTo != nil {
		assert.Equal(t, cmpHttp.Targeting.AgeTo, *cmpDB.TargetingAgeTo)
	}
	if cmpDB.TargetingGender != nil {
		assert.Equal(t, cmpHttp.Targeting.Gender, *cmpDB.TargetingGender)
	}
	if cmpDB.TargetingLocation != nil {
		assert.Equal(t, cmpHttp.Targeting.Location, *cmpDB.TargetingLocation)
	}
}
func campaignsCompare(t *testing.T, cmpsHttp []CampaignHttp, cmpsDB []Campaign) {
	for i, _ := range cmpsHttp {
		campaignCompare(t, cmpsHttp[i], cmpsDB[i])
	}
}
func TestCreateClient(t *testing.T) {
	fn, quit, err := setUp()
	assert.Nil(t, err)
	defer func() {
		quit <- syscall.SIGTERM
		fn()
	}()

	type TestCreateClient struct {
		Clients      Client
		Expected     Client
		name         string
		expectedCode int
	}
	tests := []TestCreateClient{
		TestCreateClient{
			name:         "Create san users",
			Clients:      SanMale10,
			Expected:     SanMale10,
			expectedCode: http.StatusCreated,
		},
		TestCreateClient{
			name:         "Create string users",
			Clients:      StringFemale10,
			Expected:     StringFemale10,
			expectedCode: http.StatusCreated,
		},
		TestCreateClient{
			name:         "update",
			Clients:      SanMale10Updated,
			Expected:     SanMale10Updated,
			expectedCode: http.StatusCreated,
		},
		TestCreateClient{
			name: "neagtive age",
			Clients: Client{
				ID:       uuid.New(),
				Login:    "first user",
				Age:      -21,
				Location: "San Francisco",
				Gender:   "MALE",
			},
			expectedCode: http.StatusBadRequest,
		},
		TestCreateClient{
			name: "empty client_id users",
			Clients: Client{
				Login:    "first user",
				Age:      21,
				Location: "San Francisco",
				Gender:   "MALE",
			},

			expectedCode: http.StatusBadRequest,
		},
		TestCreateClient{
			name: "empty login users",
			Clients: Client{
				ID:       uuid.New(),
				Login:    "",
				Age:      21,
				Location: "San Francisco",
				Gender:   "MALE",
			},

			expectedCode: http.StatusBadRequest,
		},
		TestCreateClient{
			name: "empty location users",
			Clients: Client{
				ID:       uuid.New(),
				Login:    "first user",
				Age:      21,
				Location: "",
				Gender:   "MALE",
			},

			expectedCode: http.StatusBadRequest,
		},
		TestCreateClient{
			name: "bad gender users",
			Clients: Client{
				ID:       uuid.New(),
				Login:    "first user",
				Age:      21,
				Location: "San Francisco",
				Gender:   "M",
			},

			expectedCode: http.StatusBadRequest,
		},
		TestCreateClient{
			name:         "empty clients",
			expectedCode: http.StatusBadRequest,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			jsonData, _ := json.Marshal(test.Clients)
			req, _ := http.NewRequest(http.MethodPost, "/clients/", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			http3.ServeHTTP(w, req)
			defer func() {
				err := w.Result().Body.Close()
				assert.Nil(t, err)
			}()
			assert.Equal(t, test.expectedCode, w.Code)
			if test.expectedCode == http.StatusCreated {
				var client Client
				result := db.Model(&Client{}).Where("id = ?", test.Clients.ID).First(&client)
				assert.Nil(t, result.Error)
				assert.Equal(t, test.Expected, client)
			}
		})
	}

}
func TestCreateClientBulk(t *testing.T) {
	fn, quit, err := setUp()
	assert.Nil(t, err)
	defer func() {
		quit <- syscall.SIGTERM
		fn()
	}()

	type TestCreateClientBulk struct {
		Clients      []Client
		Expected     []Client
		name         string
		expectedCode int
	}
	tests := []TestCreateClientBulk{
		TestCreateClientBulk{
			name:         "Create 4 san users",
			Clients:      []Client{SanMale10, SanMale20, SanFemale20, SanFemale10},
			Expected:     []Client{SanMale10, SanMale20, SanFemale20, SanFemale10},
			expectedCode: http.StatusCreated,
		},
		TestCreateClientBulk{
			name:         "Create 4 string users",
			Clients:      []Client{StringFemale10, StringFemale20, StringMale10, StringMale20},
			Expected:     []Client{SanMale10, SanMale20, SanFemale20, SanFemale10, StringFemale10, StringFemale20, StringMale10, StringMale20},
			expectedCode: http.StatusCreated,
		},
		TestCreateClientBulk{
			name:         "update",
			Clients:      []Client{SanMale10Updated, SanMale20Updated},
			Expected:     []Client{SanFemale20, SanFemale10, StringFemale10, StringFemale20, StringMale10, StringMale20, SanMale10Updated, SanMale20Updated},
			expectedCode: http.StatusCreated,
		},
		TestCreateClientBulk{
			name: "neagtive age",
			Clients: []Client{
				Client{
					ID:       uuid.New(),
					Login:    "first user",
					Age:      -21,
					Location: "San Francisco",
					Gender:   "MALE",
				},
			},
			expectedCode: http.StatusBadRequest,
		},
		TestCreateClientBulk{
			name: "empty client_id users",
			Clients: []Client{
				Client{
					Login:    "first user",
					Age:      21,
					Location: "San Francisco",
					Gender:   "MALE",
				},
			},
			expectedCode: http.StatusBadRequest,
		},
		TestCreateClientBulk{
			name: "empty login users",
			Clients: []Client{
				Client{
					ID:       uuid.New(),
					Login:    "",
					Age:      21,
					Location: "San Francisco",
					Gender:   "MALE",
				},
			},
			expectedCode: http.StatusBadRequest,
		},
		TestCreateClientBulk{
			name: "empty location users",
			Clients: []Client{
				Client{
					ID:       uuid.New(),
					Login:    "first user",
					Age:      21,
					Location: "",
					Gender:   "MALE",
				},
			},
			expectedCode: http.StatusBadRequest,
		},
		TestCreateClientBulk{
			name: "bad gender users",
			Clients: []Client{
				Client{
					ID:       uuid.New(),
					Login:    "first user",
					Age:      21,
					Location: "San Francisco",
					Gender:   "M",
				},
			},
			expectedCode: http.StatusBadRequest,
		},
		TestCreateClientBulk{
			name:         "empty clients",
			expectedCode: http.StatusBadRequest,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			jsonData, _ := json.Marshal(test.Clients)
			req, _ := http.NewRequest(http.MethodPost, "/clients/bulk", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			http3.ServeHTTP(w, req)
			defer func() {
				err := w.Result().Body.Close()
				assert.Nil(t, err)
			}()
			assert.Equal(t, test.expectedCode, w.Code)
			if test.expectedCode == http.StatusCreated {
				var clients []Client
				result := db.Model(&Client{}).Find(&clients)
				assert.Nil(t, result.Error)
				assert.Equal(t, test.Expected, clients)
			}
		})
	}

}
func TestGetClient(t *testing.T) {
	fn, quit, err := setUp()
	assert.Nil(t, err)
	defer func() {
		quit <- syscall.SIGTERM
		fn()
	}()

	type TestGetClient struct {
		name         string
		id           uuid.UUID
		Client       Client
		expectedCode int
	}
	tests := []TestGetClient{
		TestGetClient{
			name:         "GetUser",
			id:           SanMale10.ID,
			Client:       SanMale10,
			expectedCode: http.StatusOK,
		},
		TestGetClient{
			name:         "GetUser2",
			id:           StringFemale20.ID,
			Client:       StringFemale20,
			expectedCode: http.StatusOK,
		},
		TestGetClient{
			name:         "not found",
			id:           SanFemale10.ID,
			expectedCode: http.StatusNotFound,
		},
		TestGetClient{
			name:         "empty client_id",
			expectedCode: http.StatusBadRequest,
		},
	}
	db.Create(SanMale10)
	db.Create(StringFemale20)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req, _ := http.NewRequest(http.MethodGet, "/clients/"+test.id.String(), nil)
			w := httptest.NewRecorder()
			http3.ServeHTTP(w, req)
			defer func() {
				err := w.Result().Body.Close()
				assert.Nil(t, err)
			}()
			assert.Equal(t, test.expectedCode, w.Code)
			if test.expectedCode == http.StatusOK {
				var getted Client
				err := json.Unmarshal(w.Body.Bytes(), &getted)
				assert.Nil(t, err)
				assert.Equal(t, test.Client, getted)
			}
		})
	}

}
func TestCreateAdvertiser(t *testing.T) {
	fn, quit, err := setUp()
	assert.Nil(t, err)
	defer func() {
		quit <- syscall.SIGTERM
		fn()
	}()

	type TestCreateAdvertiser struct {
		Advertisers  Advertiser
		Expected     Advertiser
		name         string
		expectedCode int
	}
	tests := []TestCreateAdvertiser{
		TestCreateAdvertiser{
			name:         "Create golang and durex advertisers",
			Advertisers:  AdvertiserGolang,
			Expected:     AdvertiserGolang,
			expectedCode: http.StatusCreated,
		},
		TestCreateAdvertiser{
			name:         "Create drug store and tbank advertisers",
			Advertisers:  AdvertiserDrugStore,
			Expected:     AdvertiserDrugStore,
			expectedCode: http.StatusCreated,
		},
		TestCreateAdvertiser{
			name:         "update",
			Advertisers:  AdvertiserGolangUpdated,
			Expected:     AdvertiserGolangUpdated,
			expectedCode: http.StatusCreated,
		},
		TestCreateAdvertiser{
			name: "empty advertiser_id advertiser",
			Advertisers: Advertiser{
				Name: "zero",
			},
			expectedCode: http.StatusBadRequest,
		},
		TestCreateAdvertiser{
			name: "empty name users",
			Advertisers: Advertiser{
				ID: uuid.New(),
			},
			expectedCode: http.StatusBadRequest,
		},
		TestCreateAdvertiser{
			name:         "empty advertisers",
			expectedCode: http.StatusBadRequest,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			jsonData, _ := json.Marshal(test.Advertisers)
			req, _ := http.NewRequest(http.MethodPost, "/advertisers/", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			http3.ServeHTTP(w, req)
			defer func() {
				err := w.Result().Body.Close()
				assert.Nil(t, err)
			}()
			assert.Equal(t, test.expectedCode, w.Code)
			if test.expectedCode == http.StatusCreated {
				var advertiser Advertiser
				result := db.Model(&Advertiser{}).Where("id = ?", test.Advertisers.ID).Find(&advertiser)
				assert.Nil(t, result.Error)
				assert.Equal(t, test.Expected, advertiser)
			}
		})
	}

}
func TestCreateAdvertiserBulk(t *testing.T) {
	fn, quit, err := setUp()
	assert.Nil(t, err)
	defer func() {
		quit <- syscall.SIGTERM
		fn()
	}()

	type TestCreateAdvertiserBulk struct {
		Advertisers  []Advertiser
		Expected     []Advertiser
		name         string
		expectedCode int
	}
	tests := []TestCreateAdvertiserBulk{
		TestCreateAdvertiserBulk{
			name:         "Create golang and durex advertisers",
			Advertisers:  []Advertiser{AdvertiserGolang, AdvertiserDurex},
			Expected:     []Advertiser{AdvertiserGolang, AdvertiserDurex},
			expectedCode: http.StatusCreated,
		},
		TestCreateAdvertiserBulk{
			name:         "Create drug store and tbank advertisers",
			Advertisers:  []Advertiser{AdvertiserDrugStore, AdvertiserTBank},
			Expected:     []Advertiser{AdvertiserGolang, AdvertiserDurex, AdvertiserDrugStore, AdvertiserTBank},
			expectedCode: http.StatusCreated,
		},
		TestCreateAdvertiserBulk{
			name:         "update",
			Advertisers:  []Advertiser{AdvertiserGolangUpdated, AdvertiserDurexUpdated},
			Expected:     []Advertiser{AdvertiserDrugStore, AdvertiserTBank, AdvertiserGolangUpdated, AdvertiserDurexUpdated},
			expectedCode: http.StatusCreated,
		},
		TestCreateAdvertiserBulk{
			name: "empty advertiser_id advertiser",
			Advertisers: []Advertiser{
				Advertiser{
					Name: "zero",
				},
			},
			expectedCode: http.StatusBadRequest,
		},
		TestCreateAdvertiserBulk{
			name: "empty name users",
			Advertisers: []Advertiser{
				Advertiser{
					ID: uuid.New(),
				},
			},
			expectedCode: http.StatusBadRequest,
		},
		TestCreateAdvertiserBulk{
			name:         "empty advertisers",
			expectedCode: http.StatusBadRequest,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			jsonData, _ := json.Marshal(test.Advertisers)
			req, _ := http.NewRequest(http.MethodPost, "/advertisers/bulk", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			http3.ServeHTTP(w, req)
			defer func() {
				err := w.Result().Body.Close()
				assert.Nil(t, err)
			}()
			assert.Equal(t, test.expectedCode, w.Code)
			if test.expectedCode == http.StatusCreated {
				var advertisers []Advertiser
				result := db.Model(&Advertiser{}).Find(&advertisers)
				assert.Nil(t, result.Error)
				assert.Equal(t, test.Expected, advertisers)
			}
		})
	}

}
func TestGetAdvertiser(t *testing.T) {
	fn, quit, err := setUp()
	assert.Nil(t, err)
	defer func() {
		quit <- syscall.SIGTERM
		fn()
	}()

	type TestGetAdvertiser struct {
		name         string
		id           uuid.UUID
		Advertiser   Advertiser
		expectedCode int
	}
	tests := []TestGetAdvertiser{
		TestGetAdvertiser{
			name:         "GetAdvertiser",
			id:           AdvertiserDurex.ID,
			Advertiser:   AdvertiserDurex,
			expectedCode: http.StatusOK,
		},
		TestGetAdvertiser{
			name:         "GetAdvertiser2",
			id:           AdvertiserTBank.ID,
			Advertiser:   AdvertiserTBank,
			expectedCode: http.StatusOK,
		},
		TestGetAdvertiser{
			name:         "not found",
			id:           AdvertiserDrugStore.ID,
			expectedCode: http.StatusNotFound,
		},
		TestGetAdvertiser{
			name:         "empty advertiser_id",
			expectedCode: http.StatusBadRequest,
		},
	}
	db.Create(AdvertiserDurex)
	db.Create(AdvertiserTBank)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req, _ := http.NewRequest(http.MethodGet, "/advertisers/"+test.id.String(), nil)
			w := httptest.NewRecorder()
			http3.ServeHTTP(w, req)
			defer func() {
				err := w.Result().Body.Close()
				assert.Nil(t, err)
			}()
			assert.Equal(t, test.expectedCode, w.Code)
			if test.expectedCode == http.StatusOK {
				var getted Advertiser
				err := json.Unmarshal(w.Body.Bytes(), &getted)
				assert.Nil(t, err)
				assert.Equal(t, test.Advertiser, getted)
			}
		})
	}

}
func TestSetUpMlScore(t *testing.T) {
	fn, quit, err := setUp()
	assert.Nil(t, err)
	defer func() {
		quit <- syscall.SIGTERM
		fn()
	}()

	type TestSetUpMLScore struct {
		name         string
		MLScore      Score
		Expected     Score
		expectedCode int
	}
	tests := []TestSetUpMLScore{
		TestSetUpMLScore{
			name:         "san female 20 durex",
			MLScore:      MLScoreSanFe20Durex,
			Expected:     MLScoreSanFe20Durex,
			expectedCode: http.StatusOK,
		},
		TestSetUpMLScore{
			name:         "san female 20 drug store",
			MLScore:      MLScoreSanFe20Drug,
			Expected:     MLScoreSanFe20Drug,
			expectedCode: http.StatusOK,
		},
		TestSetUpMLScore{
			name:         "san male 20 durex",
			MLScore:      MLScoreSanMa20Durex,
			Expected:     MLScoreSanMa20Durex,
			expectedCode: http.StatusOK,
		},
		TestSetUpMLScore{
			name:         "string female 20 tbank",
			MLScore:      MLScoreStrFe20TBank,
			Expected:     MLScoreStrFe20TBank,
			expectedCode: http.StatusOK,
		},
		TestSetUpMLScore{
			name:         "string male 10 golang",
			MLScore:      MLScoreStrMa10Golang,
			Expected:     MLScoreStrMa10Golang,
			expectedCode: http.StatusOK,
		},
		TestSetUpMLScore{
			name:         "string male 10 drug store",
			MLScore:      MLScoreStrMa10Drug,
			Expected:     MLScoreStrMa10Drug,
			expectedCode: http.StatusOK,
		},
		TestSetUpMLScore{
			name: "empty advertiser_id",
			MLScore: Score{
				ClientID: uuid.New(),
				Score:    0,
			},
			expectedCode: http.StatusBadRequest,
		},
		TestSetUpMLScore{
			name: "empty client_id",
			MLScore: Score{
				AdvertiserID: uuid.New(),
				Score:        0,
			},
			expectedCode: http.StatusBadRequest,
		},
		TestSetUpMLScore{
			name: "negative score",
			MLScore: Score{
				AdvertiserID: uuid.New(),
				ClientID:     uuid.New(),
				Score:        -1,
			},
			expectedCode: http.StatusBadRequest,
		},
	}
	db.Create(SanFemale20)
	db.Create(SanMale20)
	db.Create(StringMale10)
	db.Create(StringFemale20)
	db.Create(AdvertiserDrugStore)
	db.Create(AdvertiserTBank)
	db.Create(AdvertiserGolang)
	db.Create(AdvertiserDurex)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			jsonData, _ := json.Marshal(test.MLScore)
			req, _ := http.NewRequest(http.MethodPost, "/ml-scores", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			http3.ServeHTTP(w, req)
			defer func() {
				err := w.Result().Body.Close()
				assert.Nil(t, err)
			}()
			assert.Equal(t, test.expectedCode, w.Code)
			if test.expectedCode == http.StatusOK {
				var mlscore Score
				result := db.Model(&Score{}).Where("advertiser_id = ? and client_id = ?", test.MLScore.AdvertiserID, test.MLScore.ClientID).First(&mlscore)
				assert.Nil(t, result.Error)
				assert.Equal(t, test.Expected, mlscore)
			}
		})
	}

}
func TestCreateCampaign(t *testing.T) {
	fn, quit, err := setUp()
	assert.Nil(t, err)
	defer func() {
		quit <- syscall.SIGTERM
		fn()
	}()

	type TestCreateCampaign struct {
		Campaign     CampaignHttp
		name         string
		expectedCode int
	}
	tests := []TestCreateCampaign{
		TestCreateCampaign{
			name:         "Create drug campaign 1",
			Campaign:     DrugCampaignHttp1,
			expectedCode: http.StatusCreated,
		},
		TestCreateCampaign{
			name:         "Create drug campaign 2",
			Campaign:     DrugCampaignHttp2,
			expectedCode: http.StatusCreated,
		},
		TestCreateCampaign{
			name:         "durex campaign 1",
			Campaign:     DurexCampagnHttp1,
			expectedCode: http.StatusCreated,
		},
		TestCreateCampaign{
			name:         "durex campaign 2",
			Campaign:     DurexCampagnHttp2,
			expectedCode: http.StatusCreated,
		},
		TestCreateCampaign{
			name:         "golang campaign 1",
			Campaign:     GolangCampagnHttp1,
			expectedCode: http.StatusCreated,
		},
		TestCreateCampaign{
			name:         "tbank campaign 1",
			Campaign:     TBankCampaignHttp1,
			expectedCode: http.StatusCreated,
		},
		TestCreateCampaign{
			name: "empty advertiser id",
			Campaign: CampaignHttp{
				ImpressionsLimit:  2,
				ClicksLimit:       2,
				CostPerImpression: 1,
				CostPerClick:      2,
				AdTitle:           "Durex 001",
				AdText:            "New durex, new avaibles",
				StartDate:         2,
				EndDate:           4,
				Targeting: Targeting{
					AgeFrom: 18,
				},
			},
			expectedCode: http.StatusBadRequest,
		},
		TestCreateCampaign{
			name: "negative limits and costs",
			Campaign: CampaignHttp{
				AdvertiserID:      uuid.New(),
				ImpressionsLimit:  -1,
				ClicksLimit:       -1,
				CostPerImpression: -1,
				CostPerClick:      -1,
				AdTitle:           "Durex 001",
				AdText:            "New durex, new avaibles",
				StartDate:         2,
				EndDate:           4,
				Targeting: Targeting{
					AgeFrom: 18,
				},
			},
			expectedCode: http.StatusBadRequest,
		},
		TestCreateCampaign{
			name: "click limit larger then impressions limit",
			Campaign: CampaignHttp{
				AdvertiserID:      uuid.New(),
				ImpressionsLimit:  1,
				ClicksLimit:       3,
				CostPerImpression: 1,
				CostPerClick:      1,
				AdTitle:           "Durex 001",
				AdText:            "New durex, new avaibles",
				StartDate:         2,
				EndDate:           4,
				Targeting: Targeting{
					AgeFrom: 18,
				},
			},
			expectedCode: http.StatusBadRequest,
		},
		TestCreateCampaign{
			name: "empty title and text",
			Campaign: CampaignHttp{
				AdvertiserID:      uuid.New(),
				ImpressionsLimit:  3,
				ClicksLimit:       3,
				CostPerImpression: 1,
				CostPerClick:      1,
				StartDate:         2,
				EndDate:           4,
				Targeting: Targeting{
					AgeFrom: 18,
				},
			},
			expectedCode: http.StatusBadRequest,
		},
		TestCreateCampaign{
			name: "start date after end date",
			Campaign: CampaignHttp{
				AdvertiserID:      uuid.New(),
				ImpressionsLimit:  3,
				ClicksLimit:       3,
				CostPerImpression: 1,
				CostPerClick:      1,
				AdTitle:           "Durex 001",
				AdText:            "New durex, new avaibles",
				StartDate:         5,
				EndDate:           4,
				Targeting: Targeting{
					AgeFrom: 18,
				},
			},
			expectedCode: http.StatusBadRequest,
		},
		TestCreateCampaign{
			name: "negative dates",
			Campaign: CampaignHttp{
				AdvertiserID:      uuid.New(),
				ImpressionsLimit:  3,
				ClicksLimit:       3,
				CostPerImpression: 1,
				CostPerClick:      1,
				AdTitle:           "Durex 001",
				AdText:            "New durex, new avaibles",
				StartDate:         -5,
				EndDate:           -4,
			},
			expectedCode: http.StatusBadRequest,
		},
		TestCreateCampaign{
			name: "negative targeting ages",
			Campaign: CampaignHttp{
				AdvertiserID:      uuid.New(),
				ImpressionsLimit:  3,
				ClicksLimit:       3,
				CostPerImpression: 1,
				CostPerClick:      1,
				AdTitle:           "Durex 001",
				AdText:            "New durex, new avaibles",
				StartDate:         -5,
				EndDate:           -4,
				Targeting: Targeting{
					AgeFrom: -1,
					AgeTo:   -1,
				},
			},
			expectedCode: http.StatusBadRequest,
		},
		TestCreateCampaign{
			name: "age from larger then age to",
			Campaign: CampaignHttp{
				AdvertiserID:      uuid.New(),
				ImpressionsLimit:  3,
				ClicksLimit:       3,
				CostPerImpression: 1,
				CostPerClick:      1,
				AdTitle:           "Durex 001",
				AdText:            "New durex, new avaibles",
				StartDate:         -5,
				EndDate:           -4,
				Targeting: Targeting{
					AgeFrom: 18,
					AgeTo:   10,
				},
			},
			expectedCode: http.StatusBadRequest,
		},
		TestCreateCampaign{
			name: "invalid gender",
			Campaign: CampaignHttp{
				AdvertiserID:      uuid.New(),
				ImpressionsLimit:  3,
				ClicksLimit:       3,
				CostPerImpression: 1,
				CostPerClick:      1,
				AdTitle:           "Durex 001",
				AdText:            "New durex, new avaibles",
				StartDate:         -5,
				EndDate:           -4,
				Targeting: Targeting{
					AgeFrom: 18,
					AgeTo:   20,
					Gender:  "M",
				},
			},
			expectedCode: http.StatusBadRequest,
		},
	}
	db.Create(AdvertiserDurex)
	db.Create(AdvertiserDrugStore)
	db.Create(AdvertiserGolang)
	db.Create(AdvertiserTBank)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			jsonData, _ := json.Marshal(test.Campaign)
			req, _ := http.NewRequest(http.MethodPost, "/advertisers/"+test.Campaign.AdvertiserID.String()+"/campaigns", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			http3.ServeHTTP(w, req)
			defer func() {
				err := w.Result().Body.Close()
				assert.Nil(t, err)
			}()
			assert.Equal(t, test.expectedCode, w.Code)
			if test.expectedCode == http.StatusCreated {
				var campaign Campaign
				result := db.Model(&Campaign{}).Where("advertiser_id = ? and ad_title = ?", test.Campaign.AdvertiserID, test.Campaign.AdTitle).First(&campaign)
				assert.Nil(t, result.Error)
				campaignCompare(t, test.Campaign, campaign)
			}
		})
	}
}

func TestGetCampaigns(t *testing.T) {
	fn, quit, err := setUp()
	assert.Nil(t, err)
	defer func() {
		quit <- syscall.SIGTERM
		fn()
	}()

	NFID := uuid.New()
	type TestGetCampaigns struct {
		AdvertiserID uuid.UUID
		Size         int
		Page         int
		name         string
		expectedCode int
	}
	testsGetCampaigns := []TestGetCampaigns{
		TestGetCampaigns{
			name:         "get drug first campaign",
			AdvertiserID: AdvertiserDrugStore.ID,
			Size:         1,
			Page:         0,
			expectedCode: http.StatusOK,
		},
		TestGetCampaigns{
			name:         "get drug second campaign",
			AdvertiserID: AdvertiserDrugStore.ID,
			Size:         1,
			Page:         1,
			expectedCode: http.StatusOK,
		},
		TestGetCampaigns{
			name:         "get drugs campaigns",
			AdvertiserID: AdvertiserDrugStore.ID,
			expectedCode: http.StatusOK,
		},
		TestGetCampaigns{
			name:         "get durex fisrt campaign",
			AdvertiserID: AdvertiserDurex.ID,
			Size:         1,
			Page:         0,
			expectedCode: http.StatusOK,
		},
		TestGetCampaigns{
			name:         "get durex second campaign",
			AdvertiserID: AdvertiserDurex.ID,
			Size:         1,
			Page:         1,
			expectedCode: http.StatusOK,
		},
		TestGetCampaigns{
			name:         "get durexs campaigns",
			AdvertiserID: AdvertiserDurex.ID,
			expectedCode: http.StatusOK,
		},
		TestGetCampaigns{
			name:         "get golang campaign",
			AdvertiserID: AdvertiserGolang.ID,
			expectedCode: http.StatusOK,
		},
		TestGetCampaigns{
			name:         "get tbank campaign",
			AdvertiserID: AdvertiserTBank.ID,
			expectedCode: http.StatusOK,
		},
		TestGetCampaigns{
			name:         "empty advertiser id",
			expectedCode: http.StatusBadRequest,
		},
		TestGetCampaigns{
			name:         "not exists advertiser",
			AdvertiserID: uuid.New(),
			expectedCode: http.StatusNotFound,
		},
		TestGetCampaigns{
			name:         "not found campaigns",
			AdvertiserID: NFID,
			expectedCode: http.StatusNotFound,
		},
	}
	db.Create(AdvertiserDurex)
	db.Create(AdvertiserDrugStore)
	db.Create(AdvertiserGolang)
	db.Create(AdvertiserTBank)
	db.Create(Advertiser{ID: NFID, Name: SAN})

	db.Create(DrugCampaign2)
	db.Create(DrugCampaign1)
	db.Create(DurexCampagn1)
	db.Create(DurexCampagn2)
	db.Create(GolangCampagn1)
	db.Create(TBankCampaign1)
	for _, test := range testsGetCampaigns {
		t.Run(test.name, func(t *testing.T) {

			req, _ := http.NewRequest(http.MethodGet, "/advertisers/"+test.AdvertiserID.String()+"/campaigns", nil)
			req.Header.Set("Content-Type", "application/json")
			q := req.URL.Query()
			q.Add("size", strconv.Itoa(test.Size))
			q.Add("page", strconv.Itoa(test.Page))
			req.URL.RawQuery = q.Encode()

			w := httptest.NewRecorder()
			http3.ServeHTTP(w, req)
			defer func() {
				err := w.Result().Body.Close()
				assert.Nil(t, err)
			}()

			assert.Equal(t, test.expectedCode, w.Code)
			if test.expectedCode == http.StatusOK {

				var campaigns []CampaignHttp
				err := json.Unmarshal(w.Body.Bytes(), &campaigns)
				assert.Nil(t, err)
				var expecteds []Campaign
				if test.Size == 0 {
					test.Size = 10
				}
				result := db.Model(&Campaign{}).
					Limit(test.Size).
					Offset(test.Size*test.Page).
					Order("i DESC").
					Where("advertiser_id = ?", test.AdvertiserID).
					Find(&expecteds)
				assert.Nil(t, result.Error)
				var count int64
				result = db.Model(&Campaign{}).Where("advertiser_id = ?", test.AdvertiserID).Count(&count)
				assert.Equal(t, w.Header().Get("X-Total-Count"), fmt.Sprintf("%d", count))
				assert.Equal(t, len(expecteds), len(campaigns))
				campaignsCompare(t, campaigns, expecteds)
			}
		})
	}
}

func TestGetSingleCampaign(t *testing.T) {
	fn, quit, err := setUp()
	assert.Nil(t, err)
	defer func() {
		quit <- syscall.SIGTERM
		fn()
	}()

	NFID := uuid.New()
	type TestGetCampaign struct {
		AdvertiserID uuid.UUID
		CampaignID   uuid.UUID
		name         string
		expectedCode int
	}
	testsGetCampaign := []TestGetCampaign{
		TestGetCampaign{
			name:         "get drug first campaign",
			AdvertiserID: AdvertiserDrugStore.ID,
			CampaignID:   DrugCampaign1.ID,
			expectedCode: http.StatusOK,
		},
		TestGetCampaign{
			name:         "get drug second campaign",
			AdvertiserID: AdvertiserDrugStore.ID,
			CampaignID:   DrugCampaign2.ID,
			expectedCode: http.StatusOK,
		},
		TestGetCampaign{
			name:         "get durex fisrt campaign",
			AdvertiserID: AdvertiserDurex.ID,
			CampaignID:   DurexCampagn1.ID,
			expectedCode: http.StatusOK,
		},
		TestGetCampaign{
			name:         "get durex second campaign",
			AdvertiserID: AdvertiserDurex.ID,
			CampaignID:   DurexCampagn2.ID,
			expectedCode: http.StatusOK,
		},
		TestGetCampaign{
			name:         "get golang campaign",
			AdvertiserID: AdvertiserGolang.ID,
			CampaignID:   GolangCampagn1.ID,
			expectedCode: http.StatusOK,
		},
		TestGetCampaign{
			name:         "get tbank campaign",
			AdvertiserID: AdvertiserTBank.ID,
			CampaignID:   TBankCampaign1.ID,
			expectedCode: http.StatusOK,
		},
		TestGetCampaign{
			name:         "empty advertiser id",
			CampaignID:   uuid.New(),
			expectedCode: http.StatusBadRequest,
		},
		TestGetCampaign{
			name:         "empty campaign id",
			AdvertiserID: NFID,
			expectedCode: http.StatusBadRequest,
		},
		TestGetCampaign{
			name:         "not exists advertiser",
			AdvertiserID: uuid.New(),
			CampaignID:   uuid.New(),
			expectedCode: http.StatusNotFound,
		},
		TestGetCampaign{
			name:         "not exists campaign",
			AdvertiserID: NFID,
			CampaignID:   uuid.New(),
			expectedCode: http.StatusNotFound,
		},
	}
	db.Create(AdvertiserDurex)
	db.Create(AdvertiserDrugStore)
	db.Create(AdvertiserGolang)
	db.Create(AdvertiserTBank)
	db.Create(Advertiser{ID: NFID, Name: SAN})

	db.Create(DrugCampaign2)
	db.Create(DrugCampaign1)
	db.Create(DurexCampagn1)
	db.Create(DurexCampagn2)
	db.Create(GolangCampagn1)
	db.Create(TBankCampaign1)

	for _, test := range testsGetCampaign {
		t.Run(test.name, func(t *testing.T) {
			req, _ := http.NewRequest(http.MethodGet, "/advertisers/"+test.AdvertiserID.String()+"/campaigns/"+test.CampaignID.String(), nil)
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			http3.ServeHTTP(w, req)
			defer func() {
				err := w.Result().Body.Close()
				assert.Nil(t, err)
			}()
			assert.Equal(t, test.expectedCode, w.Code)
			if test.expectedCode == http.StatusOK {
				var recieved CampaignHttp
				err := json.Unmarshal(w.Body.Bytes(), &recieved)
				assert.Nil(t, err)
				var expected Campaign
				result := db.Model(&Campaign{}).
					Where("advertiser_id = ? and id = ?", test.AdvertiserID, test.CampaignID).
					First(&expected)
				assert.Nil(t, result.Error)
				campaignCompare(t, recieved, expected)
			}
		})
	}
}
func TestSetDate(t *testing.T) {
	fn, quit, err := setUp()
	assert.Nil(t, err)
	defer func() {
		quit <- syscall.SIGTERM
		fn()
	}()

	type TestChangeDate struct {
		name         string
		Date         Day
		expectedCode int
	}
	tests := []TestChangeDate{
		TestChangeDate{
			name:         "empty date",
			Date:         EmptyDate,
			expectedCode: http.StatusOK,
		},
		TestChangeDate{
			name:         "set date 1",
			Date:         Date1,
			expectedCode: http.StatusOK,
		},
		TestChangeDate{
			name:         "set date 2",
			Date:         Date2,
			expectedCode: http.StatusOK,
		},
		TestChangeDate{
			name: "set new date < cur date",
			Date: Day{
				CurrentDate: &DT1,
			},
			expectedCode: http.StatusBadRequest,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			jsonData, _ := json.Marshal(test.Date)
			req, _ := http.NewRequest(http.MethodPost, "/time/advance", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			http3.ServeHTTP(w, req)
			defer func() {
				err := w.Result().Body.Close()
				assert.Nil(t, err)
			}()
			assert.Equal(t, test.expectedCode, w.Code)
			if test.expectedCode == http.StatusOK {
				var day Day
				result := db.Model(&Day{ID: 1}).First(&day)
				assert.Nil(t, result.Error)
				if test.Date.CurrentDate != nil {
					assert.Equal(t, *test.Date.CurrentDate, *day.CurrentDate)
				} else {
					assert.Equal(t, 1, *day.CurrentDate)
				}
			}
		})
	}
}
func TestUpdateCampaign(t *testing.T) {
	fn, quit, err := setUp()
	assert.Nil(t, err)
	defer func() {
		quit <- syscall.SIGTERM
		fn()
	}()
	NFID := uuid.New()

	type TestUpdateCampaign struct {
		AdvertiserID    uuid.UUID
		CampaignID      uuid.UUID
		UpdatedCampaign CampaignHttp
		name            string
		expectedCode    int
		changeDate      bool
	}
	tests := []TestUpdateCampaign{
		TestUpdateCampaign{
			name:            "update  drug campaign 2",
			AdvertiserID:    DrugCampaign2.AdvertiserID,
			CampaignID:      DrugCampaign2.ID,
			UpdatedCampaign: DrugCampaignHttp2Updated,
			expectedCode:    http.StatusOK,
			changeDate:      false,
		},
		TestUpdateCampaign{
			name:            "update durex campaign 2",
			AdvertiserID:    DurexCampagn2.AdvertiserID,
			CampaignID:      DurexCampagn2.ID,
			UpdatedCampaign: DurexCampagnHttp2Updated,
			expectedCode:    http.StatusOK,
			changeDate:      false,
		},
		TestUpdateCampaign{
			name:            "update durex campaign 1",
			AdvertiserID:    DurexCampagn1.AdvertiserID,
			CampaignID:      DurexCampagn1.ID,
			UpdatedCampaign: DurexCampagnHttp1Updated,
			expectedCode:    http.StatusOK,
			changeDate:      false,
		},
		TestUpdateCampaign{
			name:            "succes update after start",
			AdvertiserID:    GolangCampagn1.AdvertiserID,
			CampaignID:      GolangCampagn1.ID,
			UpdatedCampaign: GoLangCampaignHttp3Udated,
			expectedCode:    http.StatusOK,
			changeDate:      false,
		},
		TestUpdateCampaign{
			name:            "succes update 2 after start",
			AdvertiserID:    GolangCampagn1.AdvertiserID,
			CampaignID:      GolangCampagn1.ID,
			UpdatedCampaign: GoLangCampaignHttp3Udated,
			expectedCode:    http.StatusOK,
			changeDate:      false,
		},
		TestUpdateCampaign{
			name:            "change limits  after start",
			AdvertiserID:    GolangCampagn1.AdvertiserID,
			CampaignID:      GolangCampagn1.ID,
			UpdatedCampaign: GoLangCampaignHttp1Udated,
			expectedCode:    http.StatusBadRequest,
			changeDate:      false,
		},
		TestUpdateCampaign{
			name:            "change dates  after start",
			AdvertiserID:    GolangCampagn1.AdvertiserID,
			CampaignID:      GolangCampagn1.ID,
			UpdatedCampaign: GoLangCampaignHttp2Udated,
			expectedCode:    http.StatusBadRequest,
			changeDate:      false,
		},
		TestUpdateCampaign{
			name:            "empty  ids",
			UpdatedCampaign: DurexCampagnHttp2Updated,
			expectedCode:    http.StatusBadRequest,
			changeDate:      false,
		},
		TestUpdateCampaign{
			name:         "empty  update campaign",
			AdvertiserID: GolangCampagn1.AdvertiserID,
			CampaignID:   GolangCampagn1.ID,
			expectedCode: http.StatusBadRequest,
			changeDate:   false,
		},
		TestUpdateCampaign{
			name:         "empty required fields",
			AdvertiserID: DurexCampagn1.AdvertiserID,
			CampaignID:   DurexCampagn1.ID,
			UpdatedCampaign: CampaignHttp{
				Targeting: Targeting{
					AgeFrom: 18,
					AgeTo:   10,
				},
			},
			expectedCode: http.StatusBadRequest,
			changeDate:   false,
		},
		TestUpdateCampaign{
			name:         "age from > age to",
			AdvertiserID: DurexCampagn1.AdvertiserID,
			CampaignID:   DurexCampagn1.ID,
			UpdatedCampaign: CampaignHttp{
				ImpressionsLimit:  1,
				ClicksLimit:       1,
				CostPerImpression: 1,
				CostPerClick:      1,
				AdTitle:           "Durex 001",
				AdText:            "New durex, new avaibles",
				StartDate:         2,
				EndDate:           4,
				Targeting: Targeting{
					AgeFrom: 18,
					AgeTo:   10,
				},
			},
			expectedCode: http.StatusBadRequest,
			changeDate:   false,
		},
		TestUpdateCampaign{
			name:         "bad gender",
			AdvertiserID: DurexCampagn1.AdvertiserID,
			CampaignID:   DurexCampagn1.ID,
			UpdatedCampaign: CampaignHttp{
				ImpressionsLimit:  1,
				ClicksLimit:       3,
				CostPerImpression: 1,
				CostPerClick:      1,
				AdTitle:           "Durex 001",
				AdText:            "New durex, new avaibles",
				StartDate:         2,
				EndDate:           4,
				Targeting: Targeting{
					Gender: "SOME ANOTHER GENDER",
				},
			},
			expectedCode: http.StatusBadRequest,
			changeDate:   false,
		},
		TestUpdateCampaign{
			name:         "advertiser not found",
			AdvertiserID: uuid.New(),
			CampaignID:   uuid.New(),
			UpdatedCampaign: CampaignHttp{
				ImpressionsLimit:  3,
				ClicksLimit:       3,
				CostPerImpression: 1,
				CostPerClick:      1,
				AdTitle:           "Durex 001",
				AdText:            "New durex, new avaibles",
				StartDate:         2,
				EndDate:           4,
				Targeting: Targeting{
					AgeFrom: 18,
				},
			},
			expectedCode: http.StatusNotFound,
			changeDate:   false,
		},
		TestUpdateCampaign{
			name:         "camapign not found",
			AdvertiserID: AdvertiserDrugStore.ID,
			CampaignID:   uuid.New(),
			UpdatedCampaign: CampaignHttp{
				ImpressionsLimit:  3,
				ClicksLimit:       3,
				CostPerImpression: 1,
				CostPerClick:      1,
				AdTitle:           "Durex 001",
				AdText:            "New durex, new avaibles",
				StartDate:         3,
				EndDate:           4,
				Targeting: Targeting{
					AgeFrom: 18,
				},
			},
			expectedCode: http.StatusNotFound,
			changeDate:   false,
		},
		TestUpdateCampaign{
			name:         "campaign not own by specified advertiser",
			AdvertiserID: AdvertiserDrugStore.ID,
			CampaignID:   GolangCampagn1.ID,
			UpdatedCampaign: CampaignHttp{
				ImpressionsLimit:  3,
				ClicksLimit:       3,
				CostPerImpression: 1,
				CostPerClick:      1,
				AdTitle:           "Durex 001",
				AdText:            "New durex, new avaibles",
				StartDate:         4,
				EndDate:           5,
			},
			expectedCode: http.StatusForbidden,
			changeDate:   false,
		},
		TestUpdateCampaign{
			name:         "start date > end date",
			AdvertiserID: DurexCampagn2.AdvertiserID,
			CampaignID:   DurexCampagn2.ID,
			UpdatedCampaign: CampaignHttp{
				ImpressionsLimit:  3,
				ClicksLimit:       3,
				CostPerImpression: 1,
				CostPerClick:      1,
				AdTitle:           "Durex 001",
				AdText:            "New durex, new avaibles",
				StartDate:         5,
				EndDate:           4,
			},
			expectedCode: http.StatusBadRequest,
			changeDate:   false,
		},
		TestUpdateCampaign{
			name:         "clicks limit > impressions limit",
			AdvertiserID: DurexCampagn2.AdvertiserID,
			CampaignID:   DurexCampagn2.ID,
			UpdatedCampaign: CampaignHttp{
				ImpressionsLimit:  3,
				ClicksLimit:       4,
				CostPerImpression: 1,
				CostPerClick:      1,
				AdTitle:           "Durex 001",
				AdText:            "New durex, new avaibles",
				StartDate:         1,
				EndDate:           4,
			},
			expectedCode: http.StatusBadRequest,
			changeDate:   false,
		},
		TestUpdateCampaign{
			name:         "start date < cur date",
			AdvertiserID: DrugCampaign2.AdvertiserID,
			CampaignID:   DrugCampaign2.ID,
			UpdatedCampaign: CampaignHttp{
				ImpressionsLimit:  3,
				ClicksLimit:       4,
				CostPerImpression: 1,
				CostPerClick:      1,
				AdTitle:           "Durex 001",
				AdText:            "New durex, new avaibles",
				StartDate:         0,
				EndDate:           4,
			},
			expectedCode: http.StatusBadRequest,
			changeDate:   true,
		},
	}
	db.Create(AdvertiserDurex)
	db.Create(AdvertiserDrugStore)
	db.Create(AdvertiserGolang)
	db.Create(AdvertiserTBank)
	db.Create(Advertiser{ID: NFID, Name: SAN})

	db.Create(DrugCampaign2)
	db.Create(DrugCampaign1)
	db.Create(DurexCampagn1)
	db.Create(DurexCampagn2)
	db.Create(GolangCampagn1)
	db.Create(TBankCampaign1)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.changeDate {
				data, _ := json.Marshal(&Date2)
				r, _ := http.NewRequest(http.MethodPost, "/time/advance", bytes.NewBuffer(data))
				r.Header.Set("Content-Type", "application/json")

				wr := httptest.NewRecorder()
				http3.ServeHTTP(wr, r)
				defer func() {
					err := wr.Result().Body.Close()
					assert.Nil(t, err)
				}()
				assert.Equal(t, http.StatusOK, wr.Code)
			}
			jsonData, _ := json.Marshal(test.UpdatedCampaign)
			req, _ := http.NewRequest(http.MethodPut, "/advertisers/"+test.AdvertiserID.String()+"/campaigns/"+test.CampaignID.String(), bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			http3.ServeHTTP(w, req)
			defer func() {
				err := w.Result().Body.Close()
				assert.Nil(t, err)
			}()
			assert.Equal(t, test.expectedCode, w.Code)
			if test.expectedCode == http.StatusOK {
				var campaign Campaign
				result := db.Model(&Campaign{}).Where("advertiser_id = ? and id = ?", test.AdvertiserID, test.CampaignID).First(&campaign)
				assert.Nil(t, result.Error)
				campaignCompare(t, test.UpdatedCampaign, campaign)
			}
		})
	}
}
func TestDeleteCampaign(t *testing.T) {
	fn, quit, err := setUp()
	assert.Nil(t, err)
	defer func() {
		quit <- syscall.SIGTERM
		fn()
	}()
	NFID := uuid.New()

	type TestDeleteCampaign struct {
		AdvertiserID uuid.UUID
		CampaignID   uuid.UUID
		name         string
		expectedCode int
	}
	tests := []TestDeleteCampaign{
		TestDeleteCampaign{
			name:         "delete drug campaign 2",
			AdvertiserID: DrugCampaign2.AdvertiserID,
			CampaignID:   DrugCampaign2.ID,
			expectedCode: http.StatusNoContent,
		},
		TestDeleteCampaign{
			name:         "delete durex campaign 1",
			AdvertiserID: DurexCampagn1.AdvertiserID,
			CampaignID:   DurexCampagn1.ID,
			expectedCode: http.StatusNoContent,
		},
		TestDeleteCampaign{
			name:         "delete golang campaign 1",
			AdvertiserID: GolangCampagn1.AdvertiserID,
			CampaignID:   GolangCampagn1.ID,
			expectedCode: http.StatusNoContent,
		},
		TestDeleteCampaign{
			name:         "empty ids",
			expectedCode: http.StatusBadRequest,
		},
		TestDeleteCampaign{
			name:         "advertiser not found",
			AdvertiserID: uuid.New(),
			CampaignID:   uuid.New(),
			expectedCode: http.StatusNotFound,
		},
		TestDeleteCampaign{
			name:         "camapign not found",
			AdvertiserID: GolangCampagn1.AdvertiserID,
			CampaignID:   uuid.New(),
			expectedCode: http.StatusNotFound,
		},
		TestDeleteCampaign{
			name:         "campaign not own by specified advertiser",
			AdvertiserID: AdvertiserDrugStore.ID,
			CampaignID:   DurexCampagn2.ID,
			expectedCode: http.StatusForbidden,
		},
	}
	db.Create(AdvertiserDurex)
	db.Create(AdvertiserDrugStore)
	db.Create(AdvertiserGolang)
	db.Create(AdvertiserTBank)
	db.Create(Advertiser{ID: NFID, Name: SAN})

	db.Create(DrugCampaign2)
	db.Create(DrugCampaign1)
	db.Create(DurexCampagn1)
	db.Create(DurexCampagn2)
	db.Create(GolangCampagn1)
	db.Create(TBankCampaign1)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req, _ := http.NewRequest(http.MethodDelete, "/advertisers/"+test.AdvertiserID.String()+"/campaigns/"+test.CampaignID.String(), nil)

			w := httptest.NewRecorder()
			http3.ServeHTTP(w, req)
			defer func() {
				err := w.Result().Body.Close()
				assert.Nil(t, err)
			}()
			assert.Equal(t, test.expectedCode, w.Code)
			if test.expectedCode == http.StatusNoContent {
				var campaign Campaign
				result := db.Model(&Campaign{}).Where("advertiser_id = ? and id = ?", test.AdvertiserID, test.CampaignID).First(&campaign)
				assert.Equal(t, result.Error, gorm.ErrRecordNotFound)
			}
		})
	}
}
func TestAddImage(t *testing.T) {
	fn, quit, err := setUp()
	assert.Nil(t, err)
	defer func() {
		quit <- syscall.SIGTERM
		fn()
	}()

	type TestUpdateCampaign struct {
		AdvertiserID uuid.UUID
		CampaignID   uuid.UUID
		Imagename    string
		name         string
		expectedCode int
		Formfile     string
	}
	tests := []TestUpdateCampaign{
		TestUpdateCampaign{
			name:         "add image to drug campaign 2",
			AdvertiserID: AdvertiserDrugStore.ID,
			CampaignID:   DrugCampaign2.ID,
			Imagename:    "go.jpg",
			expectedCode: http.StatusOK,
			Formfile:     "image",
		},
		TestUpdateCampaign{
			name:         "failed upload gif",
			AdvertiserID: AdvertiserDrugStore.ID,
			CampaignID:   DrugCampaign2.ID,
			Imagename:    "go.gif",
			Formfile:     "image",
			expectedCode: http.StatusBadRequest,
		},
		TestUpdateCampaign{
			name:         "advertiser not found",
			AdvertiserID: uuid.New(),
			CampaignID:   uuid.New(),
			Imagename:    "go.jpg",
			Formfile:     "image",
			expectedCode: http.StatusNotFound,
		},
		TestUpdateCampaign{
			name:         "campaign not found",
			AdvertiserID: AdvertiserDrugStore.ID,
			CampaignID:   uuid.New(),
			Imagename:    "go.jpg",
			Formfile:     "image",
			expectedCode: http.StatusNotFound,
		},
		TestUpdateCampaign{
			name:         "empty id",
			Imagename:    "go.jpg",
			Formfile:     "image",
			expectedCode: http.StatusBadRequest,
		},
	}
	db.Create(AdvertiserDrugStore)

	db.Create(DrugCampaign2)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			image, err := os.Open("./image/" + test.Imagename)
			assert.Nil(t, err)
			defer image.Close()

			buff := &bytes.Buffer{}
			buffWriter := io.Writer(buff)

			ext := filepath.Ext(test.Imagename)
			imageURL := test.CampaignID.String() + ext

			formWriter := multipart.NewWriter(buffWriter)

			formPart, err := formWriter.CreateFormFile(test.Formfile, imageURL)
			assert.Nil(t, err)
			_, err = io.Copy(formPart, image)
			assert.Nil(t, err)
			formWriter.Close()

			req, _ := http.NewRequest(http.MethodPost, "/advertisers/"+test.AdvertiserID.String()+"/campaigns/"+test.CampaignID.String()+"/addimage", buff)
			req.Header.Set("Content-Type", formWriter.FormDataContentType())

			w := httptest.NewRecorder()
			http3.ServeHTTP(w, req)
			defer func() {
				err := w.Result().Body.Close()
				assert.Nil(t, err)
			}()
			assert.Equal(t, test.expectedCode, w.Code)
			if test.expectedCode == http.StatusOK {
				obj, _, err := MinioRepository.GetImage(imageURL)
				assert.Nil(t, err)
				assert.NotNil(t, obj)
				_, err = obj.Stat()
				assert.Nil(t, err)
				MinioRepository.DeleteImage(imageURL)
			}
		})
	}
}
func TestGetAds(t *testing.T) {
	fn, quit, err := setUp()
	assert.Nil(t, err)
	defer func() {
		quit <- syscall.SIGTERM
		fn()
	}()
	type TestImpressAd struct {
		ClientID     uuid.UUID
		CampaignID   uuid.UUID
		name         string
		expectedCode int
		changeDate   bool
		uploadimage  bool
	}
	tests := []TestImpressAd{
		TestImpressAd{
			name:         "san male 10 get durex 3",
			ClientID:     SanMale10.ID,
			CampaignID:   DurexCampagn3.ID,
			expectedCode: http.StatusOK,
			changeDate:   false,
			uploadimage:  false,
		},
		TestImpressAd{
			name:         "san male 10 get drag 4",
			ClientID:     SanMale10.ID,
			CampaignID:   DragCampaign4.ID,
			expectedCode: http.StatusOK,
			changeDate:   false,
			uploadimage:  true,
		},
		TestImpressAd{
			name:         "san male 10 not found",
			ClientID:     SanMale10.ID,
			CampaignID:   DurexCampagn3.ID,
			expectedCode: http.StatusOK,
			changeDate:   false,
			uploadimage:  false,
		},
		TestImpressAd{
			name:         "str female 20 get drag 3",
			ClientID:     StringFemale20.ID,
			CampaignID:   DragCampaign3.ID,
			expectedCode: http.StatusOK,
			changeDate:   false,
			uploadimage:  false,
		},
		TestImpressAd{
			name:         "str female 20 2 get drag 3",
			ClientID:     StringFemale202.ID,
			CampaignID:   DragCampaign3.ID,
			expectedCode: http.StatusOK,
			changeDate:   false,
			uploadimage:  false,
		},
		TestImpressAd{
			name:         "str female 20 ",
			ClientID:     StringFemale20.ID,
			CampaignID:   DragCampaign3.ID,
			expectedCode: http.StatusOK, //
			changeDate:   false,
			uploadimage:  false,
		},
		TestImpressAd{
			name:         "str female 20 get durex 4",
			ClientID:     StringFemale20.ID,
			CampaignID:   DurexCampagn4.ID,
			expectedCode: http.StatusOK,
			changeDate:   true,
			uploadimage:  false,
		},
		TestImpressAd{
			name:         "str female 20 not found",
			ClientID:     StringFemale20.ID,
			CampaignID:   DurexCampagn4.ID,
			expectedCode: http.StatusOK, //
			changeDate:   false,
			uploadimage:  false,
		},
		TestImpressAd{
			name:         "empty id",
			expectedCode: http.StatusBadRequest,
			changeDate:   false,
			uploadimage:  false,
		},
		TestImpressAd{
			name:         "client not found",
			ClientID:     uuid.New(),
			expectedCode: http.StatusNotFound,
			changeDate:   false,
			uploadimage:  false,
		},
	}
	db.Create(SanMale10)
	db.Create(StringFemale20)
	db.Create(StringFemale202)
	db.Create(AdvertiserDrugStore)
	db.Create(AdvertiserDurex)
	db.Create(DragCampaign3)
	db.Create(DragCampaign4)
	db.Create(DurexCampagn4)
	db.Create(DurexCampagn3)

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.uploadimage {
				image, err := os.Open("./image/go.jpg")
				assert.Nil(t, err)
				defer image.Close()

				buff := &bytes.Buffer{}
				buffWriter := io.Writer(buff)

				ext := filepath.Ext("go.jpg")
				imageURL := test.CampaignID.String() + ext

				formWriter := multipart.NewWriter(buffWriter)

				formPart, err := formWriter.CreateFormFile("image", imageURL)
				assert.Nil(t, err)
				_, err = io.Copy(formPart, image)
				assert.Nil(t, err)
				formWriter.Close()

				req, _ := http.NewRequest(http.MethodPost, "/advertisers/"+DragCampaign4.AdvertiserID.String()+"/campaigns/"+test.CampaignID.String()+"/addimage", buff)
				req.Header.Set("Content-Type", formWriter.FormDataContentType())

				w := httptest.NewRecorder()
				http3.ServeHTTP(w, req)
				defer func() {
					err := w.Result().Body.Close()
					assert.Nil(t, err)
				}()
				assert.Equal(t, test.expectedCode, w.Code)
				if test.expectedCode == http.StatusOK {
					obj, _, err := MinioRepository.GetImage(imageURL)
					assert.Nil(t, err)
					assert.NotNil(t, obj)
					_, err = obj.Stat()
					assert.Nil(t, err)
				}
			}
			if test.changeDate {
				data, _ := json.Marshal(&Date1)
				r, _ := http.NewRequest(http.MethodPost, "/time/advance", bytes.NewBuffer(data))
				r.Header.Set("Content-Type", "application/json")

				wr := httptest.NewRecorder()
				http3.ServeHTTP(wr, r)
				defer func() {
					err := wr.Result().Body.Close()
					assert.Nil(t, err)
				}()
				assert.Equal(t, http.StatusOK, wr.Code)
			}

			req, _ := http.NewRequest(http.MethodGet, "/ads", nil)
			q := req.URL.Query()
			q.Add("client_id", test.ClientID.String())
			req.URL.RawQuery = q.Encode()

			w := httptest.NewRecorder()
			http3.ServeHTTP(w, req)
			defer func() {
				err := w.Result().Body.Close()
				assert.Nil(t, err)
			}()
			assert.Equal(t, test.expectedCode, w.Code)
			if test.expectedCode == http.StatusOK {
				var campaign Campaign
				result := db.First(&campaign, "id = ?", test.CampaignID)
				assert.Nil(t, result.Error)
				if campaign.ImageURL != nil {
					doc, err := html.Parse(w.Result().Body)
					assert.Nil(t, err)
					processNode(t, doc, campaign)
				} else {
					data, err := io.ReadAll(w.Result().Body)
					assert.Nil(t, err)
					var ad impress
					err = json.Unmarshal([]byte(data), &ad)
					assert.Nil(t, err)
					assert.Equal(t, ad.AdID, campaign.ID.String())
					assert.Equal(t, ad.AdTitle, campaign.AdTitle)
					assert.Equal(t, ad.AdText, campaign.AdText)
					assert.Equal(t, ad.AdvertiserID, campaign.AdvertiserID.String())
					if campaign.Description != nil {
						assert.Equal(t, ad.AdDescription, *campaign.Description)
					}
				}
			}
		})
	}
}

func TestClickAd(t *testing.T) {
	fn, quit, err := setUp()
	assert.Nil(t, err)
	defer func() {
		quit <- syscall.SIGTERM
		fn()
	}()
	type TestClickAd struct {
		ClientID     uuid.UUID
		Campaign     Campaign
		name         string
		expectedCode int
		changeDate   bool
	}
	tests := []TestClickAd{
		TestClickAd{
			name:         "san male 10 faied click durx 3",
			ClientID:     SanMale10.ID,
			Campaign:     DurexCampagn3,
			expectedCode: http.StatusBadRequest,
			changeDate:   false,
		},
		TestClickAd{
			name:         "str female 20 click drag 3",
			ClientID:     StringFemale20.ID,
			Campaign:     DragCampaign3,
			expectedCode: http.StatusNoContent,
			changeDate:   false,
		},
		TestClickAd{
			name:         "str female 20 2 click drag 3",
			ClientID:     StringFemale202.ID,
			Campaign:     DragCampaign3,
			expectedCode: http.StatusNoContent,
			changeDate:   false,
		},
		TestClickAd{
			name:         "str female 20 failed click drag 3",
			ClientID:     StringFemale20.ID,
			Campaign:     DragCampaign3,
			expectedCode: http.StatusBadRequest,
			changeDate:   false,
		},
		TestClickAd{
			name:         "str female 20 2 failed click drag 3",
			ClientID:     StringFemale202.ID,
			Campaign:     DragCampaign3,
			expectedCode: http.StatusBadRequest,
			changeDate:   false,
		},
		TestClickAd{
			name:         "san male 10 click durex 3",
			ClientID:     SanMale10.ID,
			Campaign:     DurexCampagn3,
			expectedCode: http.StatusNoContent,
			changeDate:   true,
		},
		TestClickAd{
			name:         "san male 10 failed click durex 3",
			ClientID:     SanMale10.ID,
			Campaign:     DurexCampagn3,
			expectedCode: http.StatusBadRequest,
			changeDate:   true,
		},
		TestClickAd{
			name:         "empty id",
			expectedCode: http.StatusBadRequest,
			changeDate:   false,
		},
		TestClickAd{
			name:         "client not found",
			ClientID:     uuid.New(),
			Campaign:     DurexCampagn3,
			expectedCode: http.StatusNotFound,
			changeDate:   false,
		},
		TestClickAd{
			name:         "campaign not found",
			ClientID:     SanMale10.ID,
			Campaign:     Campaign{ID: uuid.New()},
			expectedCode: http.StatusNotFound,
			changeDate:   false,
		},
	}
	db.Create(SanMale10)
	db.Create(StringFemale20)
	db.Create(StringFemale202)
	db.Create(AdvertiserDrugStore)
	db.Create(AdvertiserDurex)
	db.Create(DragCampaign3)
	db.Create(DurexCampagn3)
	db.Create(DisplayStrFe20Drag3)
	db.Create(DisplayStrFe202Drag3)
	db.Create(DisplaySanMa10Durex3)
	date := 0
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.changeDate {
				data, _ := json.Marshal(&Date1)
				r, _ := http.NewRequest(http.MethodPost, "/time/advance", bytes.NewBuffer(data))
				r.Header.Set("Content-Type", "application/json")

				wr := httptest.NewRecorder()
				http3.ServeHTTP(wr, r)
				defer func() {
					err := wr.Result().Body.Close()
					assert.Nil(t, err)
				}()
				assert.Equal(t, http.StatusOK, wr.Code)
				date++
			}
			type clk struct {
				ClientID uuid.UUID `json:"client_id"`
			}
			jsonData, err := json.Marshal(clk{ClientID: test.ClientID})
			assert.Nil(t, err)
			req, _ := http.NewRequest(http.MethodPost, "/ads/"+test.Campaign.ID.String()+"/click", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			http3.ServeHTTP(w, req)
			defer func() {
				err := w.Result().Body.Close()
				assert.Nil(t, err)
			}()
			assert.Equal(t, test.expectedCode, w.Code)
			if test.expectedCode == http.StatusOK {
				var click Click
				result := db.First(&click, "campaign_id = ? AND client_id = ?", test.Campaign.ID, test.ClientID)
				assert.Nil(t, result.Error)
			}
		})
	}
}
func TestCampStat(t *testing.T) {
	fn, quit, err := setUp()
	assert.Nil(t, err)
	defer func() {
		quit <- syscall.SIGTERM
		fn()
	}()
	type TestCampStat struct {
		CampaignID   uuid.UUID
		name         string
		Prices       []Price
		expectedCode int
		changeDate   bool
	}
	tests := []TestCampStat{
		TestCampStat{
			name:       "prices not found",
			CampaignID: GolangCampagn1.ID,
			Prices: []Price{{
				Date:             0,
				ImpressionsCount: 0,
				ClicksCount:      0,
				SpentImpressions: 0.0,
				SpentClicks:      0.0,
			}},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestCampStat{
			name:         "durex 1 date 0",
			CampaignID:   DurexCampagn1.ID,
			Prices:       []Price{Durex1Date0},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestCampStat{
			name:         "durex 2 date 0",
			CampaignID:   DurexCampagn2.ID,
			Prices:       []Price{Durex2Date0},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestCampStat{
			name:         "durex 3 date 0",
			CampaignID:   DurexCampagn3.ID,
			Prices:       []Price{Durex3Date0},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestCampStat{
			name:         "drug 1 date 0",
			CampaignID:   DrugCampaign1.ID,
			Prices:       []Price{Drag1Date0},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestCampStat{
			name:         "drug 2 date 0",
			CampaignID:   DrugCampaign2.ID,
			Prices:       []Price{Drag2Date0},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestCampStat{
			name:         "drug 3 date 0",
			CampaignID:   DragCampaign3.ID,
			Prices:       []Price{Drag3Date0},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestCampStat{
			name:         "durex 1 date 1",
			CampaignID:   DurexCampagn1.ID,
			Prices:       []Price{Durex1Date0, Durex1Date1},
			expectedCode: http.StatusOK,
			changeDate:   true,
		},
		TestCampStat{
			name:         "durex 2 date 1",
			CampaignID:   DurexCampagn2.ID,
			Prices:       []Price{Durex2Date0, Durex2Date1},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestCampStat{
			name:         "durex 3 date 1",
			CampaignID:   DurexCampagn3.ID,
			Prices:       []Price{Durex3Date0, Durex3Date1},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestCampStat{
			name:         "drug 1 date 1",
			CampaignID:   DrugCampaign1.ID,
			Prices:       []Price{Drag1Date0, Drag1Date1},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestCampStat{
			name:         "drug 2 date 1",
			CampaignID:   DrugCampaign2.ID,
			Prices:       []Price{Drag2Date0, Drag2Date1},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestCampStat{
			name:         "drug 3 date 1",
			CampaignID:   DragCampaign3.ID,
			Prices:       []Price{Drag3Date0, Drag3Date1},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestCampStat{
			name:         "durex 1 date 2",
			CampaignID:   DurexCampagn1.ID,
			Prices:       []Price{Durex1Date0, Durex1Date1, Durex1Date2},
			expectedCode: http.StatusOK,
			changeDate:   true,
		},
		TestCampStat{
			name:         "durex 2 date 2",
			CampaignID:   DurexCampagn2.ID,
			Prices:       []Price{Durex2Date0, Durex2Date1, Durex2Date2},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestCampStat{
			name:         "durex 3 date 2",
			CampaignID:   DurexCampagn3.ID,
			Prices:       []Price{Durex3Date0, Durex3Date1, Durex3Date2},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestCampStat{
			name:         "drug 1 date 2",
			CampaignID:   DrugCampaign1.ID,
			Prices:       []Price{Drag1Date0, Drag1Date1, Drag1Date2},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestCampStat{
			name:         "drug 2 date 2",
			CampaignID:   DrugCampaign2.ID,
			Prices:       []Price{Drag2Date0, Drag2Date1, Drag2Date2},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestCampStat{
			name:         "drug 3 date 2",
			CampaignID:   DragCampaign3.ID,
			Prices:       []Price{Drag3Date0, Drag3Date1, Drag3Date2},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestCampStat{
			name:         "empty id",
			expectedCode: http.StatusBadRequest,
			changeDate:   true,
		},
		TestCampStat{
			name:         "campaign not found",
			CampaignID:   uuid.New(),
			expectedCode: http.StatusNotFound,
			changeDate:   false,
		},
	}
	db.Create([]Advertiser{AdvertiserGolang, AdvertiserDurex, AdvertiserDrugStore})
	db.Create([]Campaign{GolangCampagn1, DurexCampagn1, DurexCampagn2, DurexCampagn3, DrugCampaign1, DrugCampaign2, DragCampaign3})
	db.Create(PriceDate0)
	db.Create(PriceDate1)
	db.Create(PriceDate2)
	date := 1
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.changeDate {
				data, _ := json.Marshal(&Day{ID: 1, CurrentDate: &date})
				r, _ := http.NewRequest(http.MethodPost, "/time/advance", bytes.NewBuffer(data))
				r.Header.Set("Content-Type", "application/json")

				wr := httptest.NewRecorder()
				http3.ServeHTTP(wr, r)
				defer func() {
					err := wr.Result().Body.Close()
					assert.Nil(t, err)
				}()
				assert.Equal(t, http.StatusOK, wr.Code)
				date++
			}

			req, _ := http.NewRequest(http.MethodGet, "/stats/campaigns/"+test.CampaignID.String(), nil)

			w := httptest.NewRecorder()
			http3.ServeHTTP(w, req)
			defer func() {
				err := w.Result().Body.Close()
				assert.Nil(t, err)
			}()
			assert.Equal(t, test.expectedCode, w.Code)
			if test.expectedCode == http.StatusOK {
				var stat TotalStat
				body, err := io.ReadAll(w.Result().Body)
				assert.Nil(t, err)
				err = json.Unmarshal(body, &stat)
				assert.Nil(t, err)
				compairStat(t, stat, test.Prices)
			}
		})
	}
}
func TestAdvertiserStat(t *testing.T) {
	fn, quit, err := setUp()
	assert.Nil(t, err)
	defer func() {
		quit <- syscall.SIGTERM
		fn()
	}()
	type TestAdvertiserStat struct {
		AdvertiserID uuid.UUID
		name         string
		Prices       []Price
		expectedCode int
		changeDate   bool
	}
	tests := []TestAdvertiserStat{
		TestAdvertiserStat{
			name:         "prices not found",
			AdvertiserID: AdvertiserGolang.ID,
			Prices: []Price{{
				Date:             0,
				ImpressionsCount: 0,
				ClicksCount:      0,
				SpentImpressions: 0.0,
				SpentClicks:      0.0,
			}},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestAdvertiserStat{
			name:         "durex advertiser date 0",
			AdvertiserID: AdvertiserDurex.ID,
			Prices:       []Price{Durex1Date0, Durex2Date0, Durex3Date0},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestAdvertiserStat{
			name:         "drug advertiser date 0",
			AdvertiserID: AdvertiserDrugStore.ID,
			Prices:       []Price{Drag1Date0, Drag2Date0, Drag3Date0},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestAdvertiserStat{
			name:         "durex advertiser date 1",
			AdvertiserID: AdvertiserDurex.ID,
			Prices:       []Price{Durex1Date0, Durex2Date0, Durex3Date0, Durex1Date1, Durex2Date1, Durex3Date1},
			expectedCode: http.StatusOK,
			changeDate:   true,
		},
		TestAdvertiserStat{
			name:         "drug advertiser date 1",
			AdvertiserID: AdvertiserDrugStore.ID,
			Prices:       []Price{Drag1Date0, Drag2Date0, Drag3Date0, Drag1Date1, Drag2Date1, Drag3Date1},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestAdvertiserStat{
			name:         "durex advertiser date 2",
			AdvertiserID: AdvertiserDurex.ID,
			Prices:       []Price{Durex1Date0, Durex2Date0, Durex3Date0, Durex1Date1, Durex2Date1, Durex3Date1, Durex1Date2, Durex2Date2, Durex3Date2},
			expectedCode: http.StatusOK,
			changeDate:   true,
		},
		TestAdvertiserStat{
			name:         "drug advertiser date 2",
			AdvertiserID: AdvertiserDrugStore.ID,
			Prices:       []Price{Drag1Date0, Drag2Date0, Drag3Date0, Drag1Date1, Drag2Date1, Drag3Date1, Drag1Date2, Drag2Date2, Drag3Date2},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestAdvertiserStat{
			name:         "empty id",
			expectedCode: http.StatusBadRequest,
			changeDate:   false,
		},
		TestAdvertiserStat{
			name:         "advertiser not found",
			AdvertiserID: uuid.New(),
			expectedCode: http.StatusNotFound,
			changeDate:   false,
		},
	}
	db.Create([]Advertiser{AdvertiserGolang, AdvertiserDurex, AdvertiserDrugStore})
	db.Create([]Campaign{GolangCampagn1, DurexCampagn1, DurexCampagn2, DurexCampagn3, DrugCampaign1, DrugCampaign2, DragCampaign3})
	db.Create(PriceDate0)
	db.Create(PriceDate1)
	db.Create(PriceDate2)
	date := 1
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.changeDate {
				data, _ := json.Marshal(&Day{ID: 1, CurrentDate: &date})
				r, _ := http.NewRequest(http.MethodPost, "/time/advance", bytes.NewBuffer(data))
				r.Header.Set("Content-Type", "application/json")

				wr := httptest.NewRecorder()
				http3.ServeHTTP(wr, r)
				defer func() {
					err := wr.Result().Body.Close()
					assert.Nil(t, err)
				}()
				assert.Equal(t, http.StatusOK, wr.Code)
				date++
			}

			req, _ := http.NewRequest(http.MethodGet, "/stats/advertisers/"+test.AdvertiserID.String()+"/campaigns", nil)

			w := httptest.NewRecorder()
			http3.ServeHTTP(w, req)
			defer func() {
				err := w.Result().Body.Close()
				assert.Nil(t, err)
			}()
			assert.Equal(t, test.expectedCode, w.Code)
			if test.expectedCode == http.StatusOK {
				var stat TotalStat
				body, err := io.ReadAll(w.Result().Body)
				assert.Nil(t, err)
				err = json.Unmarshal(body, &stat)
				assert.Nil(t, err)
				compairStat(t, stat, test.Prices)
			}
		})
	}
}
func TestCampDailyStat(t *testing.T) {
	fn, quit, err := setUp()
	assert.Nil(t, err)
	defer func() {
		quit <- syscall.SIGTERM
		fn()
	}()
	type TestDailyCampStat struct {
		CampaignID   uuid.UUID
		name         string
		Prices       [][]Price
		expectedCode int
		changeDate   bool
	}
	tests := []TestDailyCampStat{
		TestDailyCampStat{
			name:         "prices not found",
			CampaignID:   GolangCampagn1.ID,
			Prices:       [][]Price{[]Price{}},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestDailyCampStat{
			name:         "durex 1 daily date 0",
			CampaignID:   DurexCampagn1.ID,
			Prices:       [][]Price{[]Price{Durex1Date0}},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestDailyCampStat{
			name:         "durex 2 daily date 0",
			CampaignID:   DurexCampagn2.ID,
			Prices:       [][]Price{[]Price{Durex2Date0}},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestDailyCampStat{
			name:         "durex 3 daily date 0",
			CampaignID:   DurexCampagn3.ID,
			Prices:       [][]Price{[]Price{Durex3Date0}},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestDailyCampStat{
			name:         "drug 1 daily date 0",
			CampaignID:   DrugCampaign1.ID,
			Prices:       [][]Price{[]Price{Drag1Date0}},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestDailyCampStat{
			name:         "drug 2 daily date 0",
			CampaignID:   DrugCampaign2.ID,
			Prices:       [][]Price{[]Price{Drag2Date0}},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestDailyCampStat{
			name:         "drug 3 daily date 0",
			CampaignID:   DragCampaign3.ID,
			Prices:       [][]Price{[]Price{Drag3Date0}},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestDailyCampStat{
			name:         "durex 1 daily date 1",
			CampaignID:   DurexCampagn1.ID,
			Prices:       [][]Price{[]Price{Durex1Date0}, []Price{Durex1Date1}},
			expectedCode: http.StatusOK,
			changeDate:   true,
		},
		TestDailyCampStat{
			name:         "durex 2 daily date 1",
			CampaignID:   DurexCampagn2.ID,
			Prices:       [][]Price{[]Price{Durex2Date0}, []Price{Durex2Date1}},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestDailyCampStat{
			name:         "durex 3 daily date 1",
			CampaignID:   DurexCampagn3.ID,
			Prices:       [][]Price{[]Price{Durex3Date0}, []Price{Durex3Date1}},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestDailyCampStat{
			name:         "drug 1 daily date 1",
			CampaignID:   DrugCampaign1.ID,
			Prices:       [][]Price{[]Price{Drag1Date0}, []Price{Drag1Date1}},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestDailyCampStat{
			name:         "drug 2 daily date 1",
			CampaignID:   DrugCampaign2.ID,
			Prices:       [][]Price{[]Price{Drag2Date0}, []Price{Drag2Date1}},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestDailyCampStat{
			name:         "drug 3 daily date 1",
			CampaignID:   DragCampaign3.ID,
			Prices:       [][]Price{[]Price{Drag3Date0}, []Price{Drag3Date1}},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestDailyCampStat{
			name:         "durex 1 daily date 2",
			CampaignID:   DurexCampagn1.ID,
			Prices:       [][]Price{[]Price{Durex1Date0}, []Price{Durex1Date1}, []Price{Durex1Date2}},
			expectedCode: http.StatusOK,
			changeDate:   true,
		},
		TestDailyCampStat{
			name:         "durex 2 daily date 2",
			CampaignID:   DurexCampagn2.ID,
			Prices:       [][]Price{[]Price{Durex2Date0}, []Price{Durex2Date1}, []Price{Durex2Date2}},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestDailyCampStat{
			name:         "durex 3 daily date 2",
			CampaignID:   DurexCampagn3.ID,
			Prices:       [][]Price{[]Price{Durex3Date0}, []Price{Durex3Date1}, []Price{Durex3Date2}},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestDailyCampStat{
			name:         "drug 1 daily date 2",
			CampaignID:   DrugCampaign1.ID,
			Prices:       [][]Price{[]Price{Drag1Date0}, []Price{Drag1Date1}, []Price{Drag1Date2}},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestDailyCampStat{
			name:         "drug 2 daily date 2",
			CampaignID:   DrugCampaign2.ID,
			Prices:       [][]Price{[]Price{Drag2Date0}, []Price{Drag2Date1}, []Price{Drag2Date2}},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestDailyCampStat{
			name:         "drug 3 daily date 2",
			CampaignID:   DragCampaign3.ID,
			Prices:       [][]Price{[]Price{Drag3Date0}, []Price{Drag3Date1}, []Price{Drag3Date2}},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestDailyCampStat{
			name:         "empty id",
			expectedCode: http.StatusBadRequest,
			changeDate:   true,
		},
		TestDailyCampStat{
			name:         "campaign not found",
			CampaignID:   uuid.New(),
			expectedCode: http.StatusNotFound,
			changeDate:   false,
		},
	}
	db.Create([]Advertiser{AdvertiserGolang, AdvertiserDurex, AdvertiserDrugStore})
	db.Create([]Campaign{GolangCampagn1, DurexCampagn1, DurexCampagn2, DurexCampagn3, DrugCampaign1, DrugCampaign2, DragCampaign3})
	db.Create(PriceDate0)
	db.Create(PriceDate1)
	db.Create(PriceDate2)
	date := 1
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.changeDate {
				data, _ := json.Marshal(&Day{ID: 1, CurrentDate: &date})
				r, _ := http.NewRequest(http.MethodPost, "/time/advance", bytes.NewBuffer(data))
				r.Header.Set("Content-Type", "application/json")

				wr := httptest.NewRecorder()
				http3.ServeHTTP(wr, r)
				defer func() {
					err := wr.Result().Body.Close()
					assert.Nil(t, err)
				}()
				assert.Equal(t, http.StatusOK, wr.Code)
				date++
			}

			req, _ := http.NewRequest(http.MethodGet, "/stats/campaigns/"+test.CampaignID.String()+"/daily", nil)

			w := httptest.NewRecorder()
			http3.ServeHTTP(w, req)
			defer func() {
				err := w.Result().Body.Close()
				assert.Nil(t, err)
			}()
			assert.Equal(t, test.expectedCode, w.Code)
			if test.expectedCode == http.StatusOK {
				var stat []DailyStat
				body, err := io.ReadAll(w.Result().Body)
				assert.Nil(t, err)
				err = json.Unmarshal(body, &stat)
				assert.Nil(t, err)
				CompairDailyStat(t, stat, test.Prices)
			}
		})
	}
}
func TestAdvertiserDailyStat(t *testing.T) {
	fn, quit, err := setUp()
	assert.Nil(t, err)
	defer func() {
		quit <- syscall.SIGTERM
		fn()
	}()
	type TestDailyAdvertiserStat struct {
		AdvertiserID uuid.UUID
		name         string
		Prices       [][]Price
		expectedCode int
		changeDate   bool
	}
	tests := []TestDailyAdvertiserStat{
		TestDailyAdvertiserStat{
			name:         "prices not found",
			AdvertiserID: AdvertiserGolang.ID,
			Prices:       [][]Price{[]Price{}},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestDailyAdvertiserStat{
			name:         "durex advertiser daily date 0",
			AdvertiserID: AdvertiserDurex.ID,
			Prices:       [][]Price{[]Price{Durex1Date0, Durex2Date0, Durex3Date0}},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestDailyAdvertiserStat{
			name:         "drug advertiser daily date 0",
			AdvertiserID: AdvertiserDrugStore.ID,
			Prices:       [][]Price{[]Price{Drag1Date0, Drag2Date0, Drag3Date0}},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestDailyAdvertiserStat{
			name:         "durex advertiser daily date 1",
			AdvertiserID: AdvertiserDurex.ID,
			Prices:       [][]Price{[]Price{Durex1Date0, Durex2Date0, Durex3Date0}, []Price{Durex1Date1, Durex2Date1, Durex3Date1}},
			expectedCode: http.StatusOK,
			changeDate:   true,
		},
		TestDailyAdvertiserStat{
			name:         "drug 2 daily date 1",
			AdvertiserID: AdvertiserDrugStore.ID,
			Prices:       [][]Price{[]Price{Drag1Date0, Drag2Date0, Drag3Date0}, []Price{Drag1Date1, Drag2Date1, Drag3Date1}},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestDailyAdvertiserStat{
			name:         "durex advertiser daily date 1",
			AdvertiserID: AdvertiserDurex.ID,
			Prices:       [][]Price{[]Price{Durex1Date0, Durex2Date0, Durex3Date0}, []Price{Durex1Date1, Durex2Date1, Durex3Date1}, []Price{Durex1Date2, Durex2Date2, Durex3Date2}},
			expectedCode: http.StatusOK,
			changeDate:   true,
		},
		TestDailyAdvertiserStat{
			name:         "drug 2 daily date 1",
			AdvertiserID: AdvertiserDrugStore.ID,
			Prices:       [][]Price{[]Price{Drag1Date0, Drag2Date0, Drag3Date0}, []Price{Drag1Date1, Drag2Date1, Drag3Date1}, []Price{Drag1Date2, Drag2Date2, Drag3Date2}},
			expectedCode: http.StatusOK,
			changeDate:   false,
		},
		TestDailyAdvertiserStat{
			name:         "empty id",
			expectedCode: http.StatusBadRequest,
			changeDate:   true,
		},
		TestDailyAdvertiserStat{
			name:         "advertiser not found",
			AdvertiserID: uuid.New(),
			expectedCode: http.StatusNotFound,
			changeDate:   false,
		},
	}
	db.Create([]Advertiser{AdvertiserGolang, AdvertiserDurex, AdvertiserDrugStore})
	db.Create([]Campaign{GolangCampagn1, DurexCampagn1, DurexCampagn2, DurexCampagn3, DrugCampaign1, DrugCampaign2, DragCampaign3})
	db.Create(PriceDate0)
	db.Create(PriceDate1)
	db.Create(PriceDate2)
	date := 1
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.changeDate {
				data, _ := json.Marshal(&Day{ID: 1, CurrentDate: &date})
				r, _ := http.NewRequest(http.MethodPost, "/time/advance", bytes.NewBuffer(data))
				r.Header.Set("Content-Type", "application/json")

				wr := httptest.NewRecorder()
				http3.ServeHTTP(wr, r)
				defer func() {
					err := wr.Result().Body.Close()
					assert.Nil(t, err)
				}()
				assert.Equal(t, http.StatusOK, wr.Code)
				date++
			}

			req, _ := http.NewRequest(http.MethodGet, "/stats/advertisers/"+test.AdvertiserID.String()+"/campaigns/daily", nil)

			w := httptest.NewRecorder()
			http3.ServeHTTP(w, req)
			defer func() {
				err := w.Result().Body.Close()
				assert.Nil(t, err)
			}()
			assert.Equal(t, test.expectedCode, w.Code)
			if test.expectedCode == http.StatusOK {
				var stat []DailyStat
				body, err := io.ReadAll(w.Result().Body)
				assert.Nil(t, err)
				err = json.Unmarshal(body, &stat)
				assert.Nil(t, err)
				CompairDailyStat(t, stat, test.Prices)
			}
		})
	}
}
func CompairDailyStat(t *testing.T, stat []DailyStat, prices [][]Price) {
	for i, _ := range stat {
		st := TotalStat{SpentClicks: stat[i].SpentClicks, ImpressionsCount: stat[i].ImpressionsCount, ClicksCount: stat[i].ClicksCount, SpentImpressions: stat[i].SpentImpressions, SpentTotal: stat[i].SpentTotal, Conversion: stat[i].Conversion}
		compairStat(t, st, prices[i])
	}
}
func compairStat(t *testing.T, stat TotalStat, prices []Price) {
	var check TotalStat
	for _, price := range prices {
		check.ImpressionsCount += price.ImpressionsCount
		check.ClicksCount += price.ClicksCount
		check.SpentClicks += float64(price.ClicksCount) * price.CostPerClick
		check.SpentImpressions += float64(price.ImpressionsCount) * price.CostPerImpression
	}
	check.SpentTotal += check.SpentClicks + check.SpentImpressions
	if check.ImpressionsCount == 0 {
		check.Conversion = 0
	} else {
		check.Conversion = float64(check.ClicksCount) / float64(check.ImpressionsCount) * 100.0
	}
	assert.Equal(t, stat.ClicksCount, check.ClicksCount)
	assert.Equal(t, stat.ImpressionsCount, check.ImpressionsCount)
	assert.Less(t, math.Abs(stat.Conversion-check.Conversion), 0.03)
	assert.Less(t, math.Abs(stat.SpentClicks-check.SpentClicks), 0.03)
	assert.Less(t, math.Abs(stat.SpentTotal-check.SpentTotal), 0.03)
	assert.Less(t, math.Abs(stat.SpentImpressions-check.SpentImpressions), 0.03)
}
func processNode(t *testing.T, n *html.Node, campaign Campaign) {
	switch n.Data {
	case "h1":
		if n.FirstChild != nil && n.FirstChild.Type == html.TextNode {
			data := n.FirstChild.Data
			var ad impress
			err := json.Unmarshal([]byte(data), &ad)
			assert.Nil(t, err)
			assert.Equal(t, ad.AdID, campaign.ID)
			assert.Equal(t, ad.AdTitle, campaign.AdTitle)
			assert.Equal(t, ad.AdText, campaign.AdText)
			assert.Equal(t, ad.AdvertiserID, campaign.AdvertiserID)
			if campaign.Description != nil {
				assert.Equal(t, ad.AdDescription, *campaign.Description)
			}
		}
	case "img":
		for _, a := range n.Attr {
			if a.Key == "src" {
				assert.Equal(t, a.Val, "/uploads"+*campaign.ImageURL)
			}
		}
	}
}
