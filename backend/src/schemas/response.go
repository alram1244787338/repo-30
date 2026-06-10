package schemas

import "time"

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Message string      `json:"message,omitempty"`
}

type PaginatedResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Total   int64       `json:"total"`
	Page    int         `json:"page"`
	PerPage int         `json:"per_page"`
}

type DashboardStats struct {
	ReplacementTimeliness float64                `json:"replacement_timeliness"`
	ReviewReturnRate      float64                `json:"review_return_rate"`
	ProductCoverage       float64                `json:"product_coverage"`
	PendingItems         int                    `json:"pending_items"`
	ReturnRateBreakdown  ReturnRateBreakdown    `json:"return_rate_breakdown"`
	RiskOverview         []RiskItem             `json:"risk_overview"`
}

type ReturnRateBreakdown struct {
	Normal     float64 `json:"normal"`
	Anomaly    float64 `json:"anomaly"`
	Timeout    float64 `json:"timeout"`
	ManualAdj  float64 `json:"manual_adjustment"`
}

type RiskItem struct {
	LabelVersionID uint    `json:"label_version_id"`
	Code           string  `json:"code"`
	Name           string  `json:"name"`
	RiskScore      float64 `json:"risk_score"`
	RiskLevel      string  `json:"risk_level"`
}

type RiskCalculateResult struct {
	LabelVersionID uint              `json:"label_version_id"`
	RiskScore      float64           `json:"risk_score"`
	RiskLevel      string            `json:"risk_level"`
	Explanations   []RiskExplanation `json:"explanations"`
}

type RiskExplanation struct {
	Factor    string  `json:"factor"`
	Score     float64 `json:"score"`
	Weight    float64 `json:"weight"`
	Weighted  float64 `json:"weighted"`
	Detail    string  `json:"detail"`
}

type TimelineEvent struct {
	ID          uint      `json:"id"`
	EntityType  string    `json:"entity_type"`
	EntityID    uint      `json:"entity_id"`
	Action      string    `json:"action"`
	Description string    `json:"description"`
	Operator    string    `json:"operator"`
	CreatedAt   time.Time `json:"created_at"`
}

type ReportData struct {
	TrendData       []TrendItem       `json:"trend_data"`
	RankingData     []RankingItem     `json:"ranking_data"`
	ClosureRateData []ClosureRateItem `json:"closure_rate_data"`
}

type TrendItem struct {
	Period string  `json:"period"`
	Value  float64 `json:"value"`
}

type RankingItem struct {
	Name  string  `json:"name"`
	Score float64 `json:"score"`
}

type ClosureRateItem struct {
	Category    string  `json:"category"`
	Total       int     `json:"total"`
	Closed      int     `json:"closed"`
	ClosureRate float64 `json:"closure_rate"`
}
