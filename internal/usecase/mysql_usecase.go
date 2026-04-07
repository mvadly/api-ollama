package usecase

import (
	"github.com/mvadly/go-api-ollama/internal/domain/entity"
	"github.com/mvadly/go-api-ollama/internal/domain/repository"
)

type MySQLUsecase struct {
	repo repository.MySQLRepository
}

func NewMySQLUsecase(repo repository.MySQLRepository) *MySQLUsecase {
	return &MySQLUsecase{repo: repo}
}

func (u *MySQLUsecase) ListDatabases() ([]entity.Database, error) {
	return u.repo.ListDatabases()
}

func (u *MySQLUsecase) ListTables(database string) ([]entity.TableInfo, error) {
	return u.repo.ListTables(database)
}

func (u *MySQLUsecase) ExecuteQuery(req entity.QueryRequest) (*entity.QueryResult, error) {
	if req.Database == "" {
		return nil, ErrDatabaseRequired
	}
	if req.Query == "" {
		return nil, ErrQueryRequired
	}

	return u.repo.ExecuteQuery(req.Database, req.Query)
}

var (
	ErrDatabaseRequired = &ValidationError{Field: "database", Message: "database is required"}
	ErrQueryRequired    = &ValidationError{Field: "query", Message: "query is required"}
)

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}