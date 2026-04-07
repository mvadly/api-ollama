package main

// @title API Ollama Documentation
// @version 1.0
// @description REST API untuk integrasi Ollama (LLM) dengan MySQL dan Elasticsearch
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@example.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/mvadly/go-api-ollama/docs"
	"github.com/mvadly/go-api-ollama/internal/config"
	http2 "github.com/mvadly/go-api-ollama/internal/handler/http"
	elasticsearch2 "github.com/mvadly/go-api-ollama/internal/infrastructure/elasticsearch"
	mysql2 "github.com/mvadly/go-api-ollama/internal/infrastructure/mysql"
	ollama2 "github.com/mvadly/go-api-ollama/internal/infrastructure/ollama"
	"github.com/mvadly/go-api-ollama/internal/usecase"
)

func main() {
	// Load configuration
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize MySQL
	mysqlRepo, err := mysql2.NewMySQLRepository(cfg.MySQL)
	if err != nil {
		log.Fatalf("Failed to initialize MySQL: %v", err)
	}
	log.Println("Connected to MySQL")

	// Initialize Elasticsearch
	esRepo, err := elasticsearch2.NewESRepository(cfg.Elasticsearch)
	if err != nil {
		log.Printf("Warning: Failed to initialize Elasticsearch: %v", err)
	} else {
		log.Println("Connected to Elasticsearch")
	}

	// Initialize Ollama
	ollamaRepo, err := ollama2.NewOllamaRepository(cfg.Ollama)
	if err != nil {
		log.Printf("Warning: Failed to initialize Ollama: %v", err)
	} else {
		log.Println("Connected to Ollama")
	}

	// Initialize Usecases
	mysqlUsecase := usecase.NewMySQLUsecase(mysqlRepo)
	esUsecase := usecase.NewESUsecase(esRepo)
	analyzeUsecase := usecase.NewAnalyzeUsecase(mysqlRepo, ollamaRepo)

	// Initialize Handlers
	mysqlHandler := http2.NewMySQLHandler(mysqlUsecase)
	esHandler := http2.NewESHandler(esUsecase)
	analyzeHandler := http2.NewAnalyzeHandler(analyzeUsecase)

	// Setup Gin router
	r := gin.Default()

	// Health check
	r.GET("/health", http2.HealthCheck)

	// Swagger documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API v1 routes
	v1 := r.Group("/api/v1")
	{
		// MySQL routes
		v1.GET("/databases", mysqlHandler.ListDatabases)
		v1.GET("/databases/:name/tables", mysqlHandler.ListTables)
		v1.POST("/mysql/query", mysqlHandler.ExecuteQuery)

		// Elasticsearch routes
		v1.POST("/es/search", esHandler.Search)

		// Analyze route (Ollama + MySQL)
		v1.POST("/analyze", analyzeHandler.Analyze)
	}

	// Start server
	addr := cfg.Server.Address()
	log.Printf("Starting server on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	fmt.Println("Server running on:", addr)
}
