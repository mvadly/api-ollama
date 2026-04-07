package usecase

import (
	"github.com/mvadly/go-api-ollama/internal/domain/entity"
	"github.com/mvadly/go-api-ollama/internal/domain/repository"
)

type ESUsecase struct {
	repo repository.ESRepository
}

func NewESUsecase(repo repository.ESRepository) *ESUsecase {
	return &ESUsecase{repo: repo}
}

func (u *ESUsecase) Search(req entity.ESSearchRequest) (*entity.ESSearchResult, error) {
	if req.Index == "" {
		return nil, ErrIndexRequired
	}

	if req.Size == 0 {
		req.Size = 10
	}

	return u.repo.Search(&req)
}

var ErrIndexRequired = &ValidationError{Field: "index", Message: "index is required"}