package ollama

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/mvadly/go-api-ollama/internal/config"
	"github.com/mvadly/go-api-ollama/internal/domain/entity"
	"github.com/mvadly/go-api-ollama/internal/domain/repository"
)

type OllamaRepositoryImpl struct {
	url    string
	model  string
	client *http.Client
}

func NewOllamaRepository(cfg config.OllamaConfig) (repository.OllamaRepository, error) {
	client := &http.Client{
		Timeout: time.Duration(cfg.Timeout) * time.Second,
	}

	return &OllamaRepositoryImpl{
		url:    cfg.URL,
		model:  cfg.Model,
		client: client,
	}, nil
}

func (r *OllamaRepositoryImpl) Generate(prompt string) (*entity.OllamaResponse, error) {
	reqBody := entity.OllamaRequest{
		Model:  r.model,
		Prompt: prompt,
		Stream: false,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", r.url+"/api/generate", bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ollama returned status: %d", resp.StatusCode)
	}

	var result entity.OllamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

func (r *OllamaRepositoryImpl) Ping() (bool, error) {
	req, err := http.NewRequest("GET", r.url+"/api/tags", nil)
	if err != nil {
		return false, err
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK, nil
}