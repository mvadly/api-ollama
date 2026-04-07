package repository

import (
	"github.com/elastic/go-elasticsearch/v8"

	"github.com/mvadly/go-api-ollama/internal/domain/entity"
)

type ESRepository interface {
	Search(req *entity.ESSearchRequest) (*entity.ESSearchResult, error)
	Ping() (bool, error)
	Close() error
}

type ESClient struct {
	Client *elasticsearch.Client
}

func NewESClient(client *elasticsearch.Client) *ESClient {
	return &ESClient{Client: client}
}