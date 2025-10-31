package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/xLeSHka/prod_2025_final/internal/app/http/httpErrors"
	config2 "github.com/xLeSHka/prod_2025_final/internal/pkg/config"
	"go.uber.org/zap"
	"io"
	"net/http"
	"strings"
	"sync"
)

type AI struct {
	api_key    string
	Log        *zap.Logger
	Moderation bool
	Generation bool
	Counter    int
	mu         *sync.RWMutex
}

func NewAi(
	config config2.Config,
	log *zap.Logger,
) *AI {
	return &AI{
		api_key:    config.API_KEY,
		Log:        log,
		Moderation: false,
		Generation: false,
		Counter:    0,
		mu:         &sync.RWMutex{},
	}
}

type Openai struct {
	NSFW          int    `json:"nsfw_likelihood,omitempty"`
	GeneratedText string `json:"generated_text,omitempty"`
}
type Google struct {
	NSFW          int    `json:"nsfw_likelihood,omitempty"`
	GeneratedText string `json:"generated_text,omitempty"`
}
type ModerationResp struct {
	Openai Openai `json:"openai,omitempty"`
	Google Google `json:"google,omitempty"`
}

func (ai *AI) SetModeration(moderation bool) {
	ai.mu.Lock()
	defer ai.mu.Unlock()
	ai.Moderation = moderation
	ai.Log.Info("SetModeration", zap.Bool("moderation", moderation))
}
func (ai *AI) SetGeneration(generation bool) {
	ai.mu.Lock()
	defer ai.mu.Unlock()
	ai.Generation = generation
	ai.Log.Info("SetGeneration", zap.Bool("generation", generation))
}
func (ai *AI) DoModeration(adTitle, adText string, cancel context.CancelFunc, modCh chan struct{}) {
	ai.mu.RLock()
	if !ai.Moderation {
		close(modCh)
		ai.mu.RUnlock()
		return
	}
	ai.mu.RUnlock()
	url := "https://api.edenai.run/v2/text/moderation"
	str := fmt.Sprintf("{\"fallback_providers\":[\"google\"],\"response_as_dict\":true,\"attributes_as_list\":false,\"show_base_64\":true,\"show_original_response\":false,\"providers\":[\"openai\"],\"language\":\"ru\",\"text\":\"%s %s\"}", adTitle, adText)
	payload := strings.NewReader(str)
	request, _ := http.NewRequest("POST", url, payload)

	request.Header.Add("accept", "application/json")
	request.Header.Add("content-type", "application/json")
	request.Header.Add("authorization", fmt.Sprintf("Bearer %s", ai.api_key))

	res, err := http.DefaultClient.Do(request)
	if err != nil {
		ai.Log.Error("failed do req to moderation", zap.Error(err))
		close(modCh)
		return
	}
	var resp ModerationResp
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		ai.Log.Error("failed read response body", zap.Error(err))
		close(modCh)
		return
	}
	err = json.Unmarshal(body, &resp)
	if err != nil {
		ai.Log.Error("failed unmarshal moderation", zap.Error(err))
		close(modCh)
		return
	}
	nsfw := max(resp.Openai.NSFW, resp.Google.NSFW)

	if nsfw > 1 {
		ai.Log.Error("not passed moderation", zap.Error(httpErrors.ErrBadRequest))
		cancel()
		return
	}
	adTitle = ""
	adText = ""
	close(modCh)
	return
}

type GenDiscriptionResp struct {
	Openai Openai `json:"openai/gpt-4o-mini,omitempty"`
	Google Google `json:"google/gemini-2.0-flash,omitempty"`
}

func (ai *AI) GenerateDescription(adTitle, adText, advertiserName string, descCh chan string, ctx context.Context) {
	ai.mu.RLock()
	if !ai.Generation {
		close(descCh)
		ai.mu.RUnlock()
		return
	}
	ai.mu.RUnlock()
	url := "https://api.edenai.run/v2/multimodal/chat"
	str := fmt.Sprintf("{\n    \"fallback_providers\": [\n        \"google/gemini-2.0-flash\"\n    ],\n    \"response_as_dict\": true,\n    \"attributes_as_list\": false,\n    \"show_base_64\": true,\n    \"show_original_response\": false,\n    \"temperature\": 1,\n    \"max_tokens\": 450,\n    \"providers\": [\n        \"openai/gpt-4o-mini\"\n    ],\n    \"messages\": [\n        {\n            \"role\": \"user\",\n            \"content\": [\n                {\n                    \"type\": \"text\",\n                    \"content\": {\n                        \"text\": \"Придумай привлекательный рекламный слоган для рекламы на основе имени рекламодателя, названии рекламы и ее содержания. Важно чтобы ты вернул чистовой варинат описания, без заметок и подобного, учитывая что я не смогу потом никак изменить описание. Так что без конструкций типо [Имя рекламодателя]\"\n                    }\n                },\n                {\n                    \"type\": \"text\",\n                    \"content\": {\n                        \"text\": \"Имя рекламодателя: %s, название рекламы: %s, содержание рекламы:%s\"\n                    }\n                }\n            ]\n        }\n    ]\n}", advertiserName, adTitle, adText)
	payload := strings.NewReader(str)
	req, _ := http.NewRequest("POST", url, payload)

	req.Header.Add("accept", "application/json")
	req.Header.Add("content-type", "application/json")
	req.Header.Add("authorization", "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiYmE2ODFlYzYtMzFhYi00N2U5LWI3NmMtM2U3MWM1MDFiODVjIiwidHlwZSI6ImFwaV90b2tlbiJ9.-bxjfz_pB8Y3ZnNOnyoAdLEbOiRm1gbJXBxJzOYuHxE")
	type Resp struct {
		body []byte
		err  error
	}
	resCh := make(chan []byte)
	go func() {
		res, err := http.DefaultClient.Do(req)
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if res.StatusCode != 200 {
			ai.Log.Error("bad response code", zap.String("body", string(body)), zap.Int("status", res.StatusCode))
			close(descCh)
			return
		}
		if err != nil {
			ai.Log.Error("failed to read response body", zap.Error(err))
			close(descCh)
			return
		}

		resCh <- body
	}()
	select {
	case <-ctx.Done():
		ai.Log.Error("ctx done", zap.Error(ctx.Err()))
		return
	case res := <-resCh:
		var resp GenDiscriptionResp
		err := json.Unmarshal(res, &resp)
		if err != nil {
			ai.Log.Error("failed unmarshal ai response", zap.Error(err))
			close(descCh)
			return
		}
		descCh <- resp.Openai.GeneratedText + resp.Google.GeneratedText
		return
	}
}
