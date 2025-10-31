package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"time"
)

const ClientsCount = 10
const AdvertisersCount = 10

const AdsCount = 30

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
type Campaign struct {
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
	CurrentDate int `json:"current_date,omitempty"`
}
type Click struct {
	ClientID string `json:"client_id"`
}
type GetAd struct {
	AdID         string `json:"ad_id"`
	AdvertiserID string `json:"advertiser_id"`
}

var Clients = make([]Client, 0, ClientsCount)
var Advertisers = make([]Advertiser, 0, AdvertisersCount)
var Campaigns = make([]Campaign, 0, AdvertisersCount*AdsCount)

func main() {
	clientsTime := time.Duration(0)
	advertisersTime := time.Duration(0)
	campaignsTime := time.Duration(0)

	for i := 0; i < ClientsCount; i++ {
		Clients = append(Clients, Client{
			ID:       uuid.New(),
			Login:    fmt.Sprintf("client_%d", i),
			Age:      18,
			Gender:   "MALE",
			Location: "New York",
		})
	}
	jsonData, err := json.Marshal(Clients)
	if err != nil {
		log.Fatal(err)
	}

	req, err := http.NewRequest(http.MethodPost, "http://"+os.Getenv("SERVER_HOST")+":"+os.Getenv("SERVER_PORT")+"/clients/bulk", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Fatal(err)
	}
	client := http.DefaultClient
	t1 := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	if resp.StatusCode != http.StatusCreated {
		log.Fatal(fmt.Errorf("Failec create clients"))
	}
	clientsTime += time.Since(t1)
	log.Println("Create clients successfully, time:", clientsTime.Milliseconds(), "мс")

	for i := 0; i < AdvertisersCount; i++ {
		Advertisers = append(Advertisers, Advertiser{
			ID:   uuid.New(),
			Name: fmt.Sprintf("advertiser_%d", i),
		})
	}
	jsonData, err = json.Marshal(Advertisers)
	if err != nil {
		log.Fatal(err)
	}

	req, err = http.NewRequest(http.MethodPost, "http://"+os.Getenv("SERVER_HOST")+":"+os.Getenv("SERVER_PORT")+"/advertisers/bulk", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Fatal(err)
	}
	t1 = time.Now()
	resp, err = client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	if resp.StatusCode != http.StatusCreated {
		log.Fatal(fmt.Errorf("Failec create advertisers"))
	}
	advertisersTime += time.Since(t1)
	log.Println("Create advertisers successfully, time:", advertisersTime.Milliseconds(), "мс")
	for i, ad := range Advertisers {
		for j := 0; j < AdsCount; j++ {
			Campaigns = append(Campaigns, Campaign{
				AdvertiserID:      ad.ID,
				ImpressionsLimit:  rand.Intn(ClientsCount * 10),
				CostPerImpression: rand.Float64() * 1000,
				CostPerClick:      rand.Float64() * 1000,
				AdTitle:           fmt.Sprintf("campaign_%d", i),
				AdText:            fmt.Sprintf("ad_%d", i),
				StartDate:         10,
				EndDate:           1000,
				Targeting:         Targeting{},
			})
			l := Campaigns[i*AdsCount+j].ImpressionsLimit
			if l == 0 {
				l++
			}
			Campaigns[i*AdsCount+j].ClicksLimit = rand.Intn(l)
			jsonData, err = json.Marshal(Campaigns[i*AdsCount+j])
			if err != nil {
				log.Fatal(err)
			}
			url := fmt.Sprintf("http://%s:%s/advertisers/%s/campaigns", os.Getenv("SERVER_HOST"), os.Getenv("SERVER_PORT"), ad.ID.String())
			req, err = http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonData))
			if err != nil {
				log.Fatal(err)
			}
			t1 = time.Now()
			resp, err = client.Do(req)
			if err != nil {
				log.Fatal(err)
			}
			if resp.StatusCode != http.StatusCreated {
				log.Fatal(fmt.Errorf("Failec create campaigns, advertiser id %s, campaign %#v", ad.ID.String(), Campaigns[i]))
			}
			campaignsTime += time.Since(t1)
			defer resp.Body.Close()
			data, err := io.ReadAll(resp.Body)
			if err != nil {
				log.Fatal(err)
			}
			cmpID := Campaign{}
			err = json.Unmarshal(data, &cmpID)
			if err != nil {
				log.Fatal(err)
			}
			Campaigns[i*AdsCount+j].ID = cmpID.ID
		}
	}
	log.Println("Create campaigns successfully, time:", campaignsTime.Milliseconds(), "мс, сред:", campaignsTime.Milliseconds()/(AdvertisersCount*AdsCount), "мс")
	impressTime := time.Duration(0)
	clickTime := time.Duration(0)
	for i := 0; i < AdsCount; i++ {
		day := Day{CurrentDate: i + 1}
		jsonData, err = json.Marshal(day)
		if err != nil {
			log.Fatal(err)
		}
		url := fmt.Sprintf("http://%s:%s/time/advance", os.Getenv("SERVER_HOST"), os.Getenv("SERVER_PORT"))
		req, err = http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonData))
		if err != nil {
			log.Fatal(err)
		}
		resp, err = client.Do(req)
		if err != nil {
			log.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			log.Fatal(fmt.Errorf("Failec set date to %d", i))
		}
		for j := 0; j < AdvertisersCount; j++ {
			for _, c := range Clients {
				url := fmt.Sprintf("http://%s:%s/ads?client_id=%s", os.Getenv("SERVER_HOST"), os.Getenv("SERVER_PORT"), c.ID.String())
				req, err = http.NewRequest(http.MethodGet, url, nil)
				if err != nil {
					log.Fatal(err)
				}
				t1 = time.Now()
				resp, err = client.Do(req)
				if err != nil {
					log.Fatal(err)
				}
				defer resp.Body.Close()
				getted := GetAd{}
				if resp.StatusCode != http.StatusOK {
					continue
				}
				data, err := io.ReadAll(resp.Body)
				if err != nil {
					log.Fatal(err)
				}
				err = json.Unmarshal(data, &getted)
				if err != nil {
					log.Fatal(err)
				}
				impressTime += time.Since(t1)
				click := Click{ClientID: c.ID.String()}
				jsonData, err := json.Marshal(click)
				if err != nil {
					log.Fatal(err)
				}
				url = fmt.Sprintf("http://%s:%s/ads/%s/click", os.Getenv("SERVER_HOST"), os.Getenv("SERVER_PORT"), getted.AdID)
				req, err = http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonData))
				if err != nil {
					log.Fatal(err)
				}
				t1 = time.Now()
				resp, err = client.Do(req)
				if err != nil {
					log.Fatal(err)
				}
				clickTime += time.Since(t1)
				if resp.StatusCode != http.StatusNoContent {
					continue
				}
			}
		}
	}
	log.Println("Get ads successfully, time:", impressTime.Milliseconds(), "мс, сред:", impressTime.Milliseconds()/(AdvertisersCount*AdsCount*ClientsCount), "мс")

}
