package mysql

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"

	"github.com/mvadly/go-api-ollama/internal/config"
	"github.com/mvadly/go-api-ollama/internal/domain/entity"
	"github.com/mvadly/go-api-ollama/internal/domain/repository"
)

type MySQLRepositoryImpl struct {
	db *sql.DB
}

func NewMySQLRepository(cfg config.MySQLConfig) (repository.MySQLRepository, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/",
		cfg.Username,
		cfg.Password,
		cfg.Host,
		cfg.Port,
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MySQL: %w", err)
	}

	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping MySQL: %w", err)
	}

	return &MySQLRepositoryImpl{db: db}, nil
}

func (r *MySQLRepositoryImpl) ListDatabases() ([]entity.Database, error) {
	rows, err := r.db.Query("SHOW DATABASES")
	if err != nil {
		return nil, fmt.Errorf("failed to list databases: %w", err)
	}
	defer rows.Close()

	var databases []entity.Database
	for rows.Next() {
		var dbName string
		if err := rows.Scan(&dbName); err != nil {
			continue
		}
		// Skip system databases
		if dbName == "information_schema" || dbName == "performance_schema" ||
			dbName == "mysql" || dbName == "sys" {
			continue
		}
		databases = append(databases, entity.Database{Name: dbName})
	}

	return databases, nil
}

func (r *MySQLRepositoryImpl) ListTables(database string) ([]entity.TableInfo, error) {
	_, err := r.db.Exec(fmt.Sprintf("USE `%s`", database))
	if err != nil {
		return nil, fmt.Errorf("failed to use database %s: %w", database, err)
	}

	rows, err := r.db.Query("SHOW TABLE STATUS")
	if err != nil {
		return nil, fmt.Errorf("failed to list tables: %w", err)
	}
	defer rows.Close()

	var tables []entity.TableInfo
	for rows.Next() {
		var info entity.TableInfo
		if err := rows.Scan(&info.Name, &info.Type); err != nil {
			continue
		}
		tables = append(tables, info)
	}

	return tables, nil
}

func (r *MySQLRepositoryImpl) GetColumns(database, table string) ([]string, error) {
	_, err := r.db.Exec(fmt.Sprintf("USE `%s`", database))
	if err != nil {
		return nil, fmt.Errorf("failed to use database %s: %w", database, err)
	}

	rows, err := r.db.Query(fmt.Sprintf("SHOW COLUMNS FROM `%s`", table))
	if err != nil {
		return nil, fmt.Errorf("failed to get columns from %s: %w", table, err)
	}
	defer rows.Close()

	var columns []string
	for rows.Next() {
		var field, colType, null, key, defaultVal, extra string
		if err := rows.Scan(&field, &colType, &null, &key, &defaultVal, &extra); err != nil {
			continue
		}
		columns = append(columns, field)
	}

	return columns, nil
}

func (r *MySQLRepositoryImpl) GetTableStats(database, table string) (*entity.TableStats, error) {
	_, err := r.db.Exec(fmt.Sprintf("USE `%s`", database))
	if err != nil {
		return nil, fmt.Errorf("failed to use database %s: %w", database, err)
	}

	// Get row count
	var count int64
	err = r.db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM `%s`", table)).Scan(&count)
	if err != nil {
		return nil, fmt.Errorf("failed to get row count: %w", err)
	}

	// Get columns
	columns, err := r.GetColumns(database, table)
	if err != nil {
		return nil, err
	}

	// Get sample data (3 rows)
	rows, err := r.db.Query(fmt.Sprintf("SELECT * FROM `%s` LIMIT 3", table))
	if err != nil {
		return nil, fmt.Errorf("failed to get sample data: %w", err)
	}
	defer rows.Close()

	colTypes, _ := rows.Columns()
	var sample []map[string]interface{}

	for rows.Next() {
		values := make([]interface{}, len(colTypes))
		valuePtrs := make([]interface{}, len(colTypes))
		for i := range values {
			valuePtrs[i] = &values[i]
		}
		if err := rows.Scan(valuePtrs...); err != nil {
			continue
		}

		rowMap := make(map[string]interface{})
		for i, col := range colTypes {
			if values[i] != nil {
				rowMap[col] = values[i]
			}
		}
		sample = append(sample, rowMap)
	}

	return &entity.TableStats{
		RowCount: count,
		Columns:  columns,
		Sample:   sample,
	}, nil
}

func (r *MySQLRepositoryImpl) ExecuteQuery(database string, query string) (*entity.QueryResult, error) {
	_, err := r.db.Exec(fmt.Sprintf("USE `%s`", database))
	if err != nil {
		return nil, fmt.Errorf("failed to use database %s: %w", database, err)
	}

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("failed to get columns: %w", err)
	}

	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, fmt.Errorf("failed to get column types: %w", err)
	}

	var resultRows [][]interface{}
	for rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))

		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			continue
		}

		row := make([]interface{}, len(columns))
		for i, _ := range columnTypes {
			if values[i] == nil {
				row[i] = nil
				continue
			}
			row[i] = values[i]
		}
		resultRows = append(resultRows, row)
	}

	return &entity.QueryResult{
		Columns:      columns,
		Rows:         resultRows,
		RowsAffected: int64(len(resultRows)),
	}, nil
}

func (r *MySQLRepositoryImpl) Ping() error {
	return r.db.Ping()
}

func (r *MySQLRepositoryImpl) Close() error {
	return r.db.Close()
}
