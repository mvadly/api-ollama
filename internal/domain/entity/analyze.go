package entity

type AnalyzeRequest struct {
	Database string `json:"database" binding:"required"`
	Prompt   string `json:"prompt" binding:"required"`
}

type AnalyzeResult struct {
	SQLGenerated string      `json:"sql_generated"`
	Result       interface{} `json:"result"`
	Analysis     string      `json:"analysis"`
}

type OllamaRequest struct {
	Model   string   `json:"model"`
	Prompt  string   `json:"prompt"`
	Stream  bool     `json:"stream"`
}

type OllamaResponse struct {
	Model     string      `json:"model"`
	Response  string      `json:"response"`
	Done      bool        `json:"done"`
	Context   interface{} `json:"context"`
	Total     int         `json:"total_duration"`
	Load      int         `json:"load_duration"`
	Prompt    int         `json:"prompt_eval_duration"`
	Generate  int         `json:"eval_duration"`
}