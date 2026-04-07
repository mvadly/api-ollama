package repository

import (
	"github.com/mvadly/go-api-ollama/internal/domain/entity"
)

type OllamaRepository interface {
	Generate(prompt string) (*entity.OllamaResponse, error)
	Ping() (bool, error)
}

type OllamaClient struct{}

func NewOllamaClient() *OllamaClient {
	return &OllamaClient{}
}