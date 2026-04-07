package http

import (
	"github.com/gin-gonic/gin"

	"github.com/mvadly/go-api-ollama/internal/domain/entity"
	"github.com/mvadly/go-api-ollama/internal/handler/response"
	"github.com/mvadly/go-api-ollama/internal/usecase"
)

// @Summary Search Elasticsearch
// @Description Search documents in Elasticsearch index
// @Tags Elasticsearch
// @Accept json
// @Produce json
// @Param request body entity.ESSearchRequest true "Search request"
// @Success 200 {object} response.Response
// @Router /api/v1/es/search [post]
type ESHandler struct {
	usecase *usecase.ESUsecase
}

func NewESHandler(uc *usecase.ESUsecase) *ESHandler {
	return &ESHandler{usecase: uc}
}

func (h *ESHandler) Search(c *gin.Context) {
	var req entity.ESSearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	result, err := h.usecase.Search(req)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, result)
}