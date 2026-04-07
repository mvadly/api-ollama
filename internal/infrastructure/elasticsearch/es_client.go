package elasticsearch

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/elastic/go-elasticsearch/v8"

	"github.com/mvadly/go-api-ollama/internal/config"
	"github.com/mvadly/go-api-ollama/internal/domain/entity"
	"github.com/mvadly/go-api-ollama/internal/domain/repository"
)

type ESRepositoryImpl struct {
	client *elasticsearch.Client
}

func NewESRepository(cfg config.ElasticsearchConfig) (repository.ESRepository, error) {
	cfgClient, err := elasticsearch.NewClient(elasticsearch.Config{
		Addresses: []string{cfg.URL},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create ES client: %w", err)
	}

	return &ESRepositoryImpl{client: cfgClient}, nil
}

func (r *ESRepositoryImpl) Search(req *entity.ESSearchRequest) (*entity.ESSearchResult, error) {
	var buf bytes.Buffer

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"match": map[string]interface{}{
				"_all": req.Query,
			},
		},
		"from": req.From,
		"size": req.Size,
	}

	if req.Sort != nil && len(req.Sort) > 0 {
		query["sort"] = req.Sort
	}

	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, fmt.Errorf("failed to encode query: %w", err)
	}

	res, err := r.client.Search(
		r.client.Search.WithIndex(req.Index),
		r.client.Search.WithBody(&buf),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to execute search: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("ES search error: %s", res.String())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	hitResult := result["hits"].(map[string]interface{})
	hits := hitResult["hits"].([]interface{})
	total := hitResult["total"].(map[string]interface{})

	var esHits []entity.ESHit
	for _, h := range hits {
		hit := h.(map[string]interface{})
		source := hit["_source"].(map[string]interface{})

		esHit := entity.ESHit{
			ID:        hit["_id"].(string),
			Index:     hit["_index"].(string),
			Score:     hit["_score"].(float64),
			Source:    source,
		}
		esHits = append(esHits, esHit)
	}

	totalValue := int64(total["value"].(float64))

	return &entity.ESSearchResult{
		Hits: entity.ESSearchHits{
			Total: entity.ESSearchTotal{
				Value:    totalValue,
				Relation: total["relation"].(string),
			},
			Hits: esHits,
		},
		Total: totalValue,
	}, nil
}

func (r *ESRepositoryImpl) Ping() (bool, error) {
	res, err := r.client.Ping()
	if err != nil {
		return false, err
	}
	defer res.Body.Close()

	return res.IsError() == false, nil
}

func (r *ESRepositoryImpl) Close() error {
	return nil
}