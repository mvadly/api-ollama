package entity

type QueryRequest struct {
	Database string `json:"database" binding:"required"`
	Query    string `json:"query" binding:"required"`
}

type QueryResult struct {
	Columns      []string        `json:"columns"`
	Rows         [][]interface{} `json:"rows"`
	RowsAffected int64           `json:"rows_affected"`
	LastInsertID int64           `json:"last_insert_id,omitempty"`
}

type Database struct {
	Name       string   `json:"name"`
	Tables     []string `json:"tables,omitempty"`
	TableCount int      `json:"table_count,omitempty"`
}

type TableInfo struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type TableStats struct {
	RowCount int64
	Columns  []string
	Sample   []map[string]interface{}
}
