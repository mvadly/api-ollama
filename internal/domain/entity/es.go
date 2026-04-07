package entity

type ESSearchRequest struct {
	Index   string                 `json:"index" binding:"required"`
	Query   string                 `json:"query"`
	From    int                    `json:"from"`
	Size    int                    `json:"size"`
	Sort    []string               `json:"sort"`
	Source  []string               `json:"source"`
	Aggregations map[string]interface{} `json:"aggregations"`
}

type ESSearchResult struct {
	Hits     ESSearchHits `json:"hits"`
	Total    int64        `json:"total"`
	took     int          `json:"took"`
}

type ESSearchHits struct {
	Total    ESSearchTotal `json:"total"`
	Hits     []ESHit      `json:"hits"`
}

type ESSearchTotal struct {
	Value    int64   `json:"value"`
	Relation string  `json:"relation"`
}

type ESHit struct {
	ID        string                 `json:"_id"`
	Index     string                 `json:"_index"`
	Score     float64                `json:"_score"`
	Source    map[string]interface{} `json:"_source"`
}