package usecase

import (
	"fmt"
	"strings"

	"github.com/mvadly/go-api-ollama/internal/domain/entity"
	"github.com/mvadly/go-api-ollama/internal/domain/repository"
)

type AnalyzeUsecase struct {
	mysqlRepo  repository.MySQLRepository
	ollamaRepo repository.OllamaRepository
}

func NewAnalyzeUsecase(mysqlRepo repository.MySQLRepository, ollamaRepo repository.OllamaRepository) *AnalyzeUsecase {
	return &AnalyzeUsecase{
		mysqlRepo:  mysqlRepo,
		ollamaRepo: ollamaRepo,
	}
}

func (u *AnalyzeUsecase) Analyze(req entity.AnalyzeRequest) (*entity.AnalyzeResult, error) {
	// Fixed tables that Ollama should know
	knownTables := []string{"users_external", "assets", "user_activity", "categories"}

	// Generate SQL using Ollama with full knowledge
	sqlPrompt := fmt.Sprintf(`Given database "infolelang" with tables: %s

Example: Request "show 5 users" -> Response: SELECT * FROM assets LIMIT 5
Example: Request "count all" -> Response: SELECT COUNT(*) FROM user_activity

User request: %s

Response:`,
		strings.Join(knownTables, ", "), req.Prompt)
	fmt.Println("prompt:",req.Prompt)
	ollamaResp, err := u.ollamaRepo.Generate(sqlPrompt)
	if err != nil {
		return nil, fmt.Errorf("failed to generate SQL: %w", err)
	}

	sqlGenerated := strings.TrimSpace(ollamaResp.Response)

	// Clean up SQL - remove markdown code blocks and formatting
	sqlGenerated = cleanSQL(sqlGenerated)

	// Handle if Ollama says cannot convert
	if sqlGenerated == "CANNOT_SQL" || strings.Contains(sqlGenerated, "CANNOT_SQL") {
		return &entity.AnalyzeResult{
			SQLGenerated: "",
			Result:       nil,
			Analysis:     "Request cannot be converted to SQL query",
		}, nil
	}

	// Step 4: Execute the generated SQL
	queryResult, err := u.mysqlRepo.ExecuteQuery(req.Database, sqlGenerated)
	if err != nil {
		return &entity.AnalyzeResult{
			SQLGenerated: sqlGenerated,
			Result:       nil,
			Analysis:     fmt.Sprintf("SQL generated but failed to execute: %v", err),
		}, nil
	}

	// Step 5: Ask Ollama to analyze the result
	analysisPrompt := fmt.Sprintf(`You are a data analyst. Based on this MySQL query and its result:

Query: %s
Columns: %s
Result: %v

Provide a brief analysis of the data in natural language. Max 2 sentences.`,
		sqlGenerated, strings.Join(queryResult.Columns, ", "), queryResult.Rows)

	analysisResp, err := u.ollamaRepo.Generate(analysisPrompt)
	if err != nil {
		return &entity.AnalyzeResult{
			SQLGenerated: sqlGenerated,
			Result:       queryResult,
			Analysis:     "Could not generate analysis",
		}, nil
	}

	return &entity.AnalyzeResult{
		SQLGenerated: sqlGenerated,
		Result:       queryResult,
		Analysis:     analysisResp.Response,
	}, nil
}

func cleanSQL(sql string) string {
	// Remove markdown code blocks
	sql = strings.Replace(sql, "```sql", "", -1)
	sql = strings.Replace(sql, "```", "", -1)

	// Remove newlines and normalize
	sql = strings.Replace(sql, "\n", " ", -1)
	sql = strings.Replace(sql, "\r", "", -1)
	sql = strings.Replace(sql, "  ", " ", -1)

	// Find query start - look for SELECT/INSERT/UPDATE/DELETE
	lowerSQL := strings.ToLower(sql)
	queryStart := -1

	keywords := []string{"select ", "insert ", "update ", "delete "}
	for _, kw := range keywords {
		idx := strings.Index(lowerSQL, kw)
		if idx >= 0 && (queryStart == -1 || idx < queryStart) {
			queryStart = idx
		}
	}

	// If found, extract from there
	if queryStart >= 0 {
		sql = sql[queryStart:]
	}

	// Find query end - stop at semicolon, question, or common text patterns
	semicolonIdx := strings.Index(sql, ";")
	questionIdx := strings.Index(sql, "?")

	endIdx := -1
	if semicolonIdx > 0 && (questionIdx < 0 || semicolonIdx < questionIdx) {
		endIdx = semicolonIdx
	} else if questionIdx > 10 {
		endIdx = questionIdx
	}

	// Check for trailing explanations - expanded patterns
	explainPatterns := []string{
		" this query", " will ", " can ", " you ", " the query", " query will",
		" statement will", " you can", " to use", " is to", " for ", " with ",
		" and ", " in ", " using ", " that ", " this will", " it will",
	}
	for _, pattern := range explainPatterns {
		idx := strings.Index(sql, pattern)
		if idx > 5 && (endIdx < 0 || idx < endIdx) {
			endIdx = idx
			break
		}
	}

	if endIdx > 0 {
		sql = sql[:endIdx]
	}

	// Fix case issues
	sql = fixCaseIssues(sql)

	// Final trim
	sql = strings.TrimSpace(sql)

	return sql
}

func fixCaseIssues(sql string) string {
	// First remove newlines and normalize whitespace
	sql = strings.Replace(sql, "\n", " ", -1)
	sql = strings.Replace(sql, "\r", "", -1)
	sql = strings.Replace(sql, "  ", " ", -1)

	// Map of common wrong -> correct replacements
	patterns := []struct{ wrong, correct string }{
		// Table names
		{"users_external", "users_external"},
		{"UserExternal", "users_external"},
		{"User_External", "users_external"},
		{"assets", "assets"},
		{"Assets", "assets"},
		{"user_activity", "user_activity"},
		{"UserActivity", "user_activity"},
		{"User_Activity", "user_activity"},
		{"categories", "categories"},
		{"Categories", "categories"},
		// Column names
		{"createdAt", "created_at"},
		{"updatedAt", "updated_at"},
		{"userId", "user_id"},
		{"UserId", "user_id"},
		{"categoryId", "category_id"},
		{"CategoryId", "category_id"},
		{"assetId", "asset_id"},
		{"AssetId", "asset_id"},
		// SQL keywords
		{"OrderBy", "ORDER BY"},
		{"GroupBy", "GROUP BY"},
		{"Limit", "LIMIT"},
		{"Where", "WHERE"},
		{"From", "FROM"},
		{"Select", "SELECT"},
	}

	for _, p := range patterns {
		sql = strings.Replace(sql, p.wrong, p.correct, -1)
	}

	// Fix spacing issues
	sql = strings.Replace(sql, "SELECT *FROM", "SELECT * FROM", -1)
	sql = strings.Replace(sql, "SELECT *  FROM", "SELECT * FROM", -1)
	sql = strings.Replace(sql, "FROM  ", "FROM ", -1)
	sql = strings.Replace(sql, "WHERE  ", "WHERE ", -1)
	sql = strings.Replace(sql, "ORDER BY  ", "ORDER BY ", -1)
	sql = strings.Replace(sql, "LIMIT  ", "LIMIT ", -1)

	return sql
}
