package repository

import (
	"database/sql"

	"github.com/mvadly/go-api-ollama/internal/domain/entity"
)

type MySQLRepository interface {
	ListDatabases() ([]entity.Database, error)
	ListTables(database string) ([]entity.TableInfo, error)
	GetColumns(database, table string) ([]string, error)
	GetTableStats(database, table string) (*entity.TableStats, error)
	ExecuteQuery(database string, query string) (*entity.QueryResult, error)
	Ping() error
	Close() error
}

type MySQLClient struct {
	DB *sql.DB
}

func NewMySQLClient(db *sql.DB) *MySQLClient {
	return &MySQLClient{DB: db}
}
