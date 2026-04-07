package http

import (
	"github.com/gin-gonic/gin"

	"github.com/mvadly/go-api-ollama/internal/domain/entity"
	"github.com/mvadly/go-api-ollama/internal/handler/response"
	"github.com/mvadly/go-api-ollama/internal/usecase"
)

// @Summary Analyze with Ollama
// @Description Convert natural language to SQL, execute, and analyze result using Ollama
// @Tags Analyze
// @Accept json
// @Produce json
// @Param request body entity.AnalyzeRequest true "Analyze request"
// @Success 200 {object} response.Response
// @Router /api/v1/analyze [post]
type AnalyzeHandler struct {
	usecase *usecase.AnalyzeUsecase
}

func NewAnalyzeHandler(uc *usecase.AnalyzeUsecase) *AnalyzeHandler {
	return &AnalyzeHandler{usecase: uc}
}

func (h *AnalyzeHandler) Analyze(c *gin.Context) {
	var req entity.AnalyzeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	result, err := h.usecase.Analyze(req)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, result)
}