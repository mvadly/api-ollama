package http

import (
	"github.com/gin-gonic/gin"

	"github.com/mvadly/go-api-ollama/internal/domain/entity"
	"github.com/mvadly/go-api-ollama/internal/handler/response"
	"github.com/mvadly/go-api-ollama/internal/usecase"
)

type MySQLHandler struct {
	usecase *usecase.MySQLUsecase
}

func NewMySQLHandler(uc *usecase.MySQLUsecase) *MySQLHandler {
	return &MySQLHandler{usecase: uc}
}

// @Summary List databases
// @Description Get all available databases from MySQL
// @Tags MySQL
// @Accept json
// @Produce json
// @Success 200 {object} response.Response
// @Router /api/v1/databases [get]
func (h *MySQLHandler) ListDatabases(c *gin.Context) {
	databases, err := h.usecase.ListDatabases()
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, databases)
}

// @Summary List tables in database
// @Description Get all tables from a specific database
// @Tags MySQL
// @Accept json
// @Produce json
// @Param name path string true "Database name"
// @Success 200 {object} response.Response
// @Router /api/v1/databases/{name}/tables [get]
func (h *MySQLHandler) ListTables(c *gin.Context) {
	database := c.Param("name")
	if database == "" {
		response.BadRequest(c, "database name is required")
		return
	}

	tables, err := h.usecase.ListTables(database)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, tables)
}

// @Summary Execute SQL query
// @Description Execute a raw SQL query on a specific database
// @Tags MySQL
// @Accept json
// @Produce json
// @Param request body entity.QueryRequest true "Query request"
// @Success 200 {object} response.Response
// @Router /api/v1/mysql/query [post]
func (h *MySQLHandler) ExecuteQuery(c *gin.Context) {
	var req entity.QueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	result, err := h.usecase.ExecuteQuery(req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}

	response.Success(c, result)
}