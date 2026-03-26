package model

import "time"

type DataAsset struct {
	Code             string   `yaml:"code"`
	Name             string   `yaml:"name"`
	Priority         string   `yaml:"priority"`
	UpdateFrequency  string   `yaml:"update_frequency"`
	Coverage         []string `yaml:"coverage"`
	StorageModel     string   `yaml:"storage_model"`
	Notes            string   `yaml:"notes"`
	EventType        string   `yaml:"event_type"`
	IndicatorCode    string   `yaml:"indicator_code"`
	SourceCategories []string `yaml:"source_categories"`
}

type AssetCatalog struct {
	Assets []DataAsset `yaml:"assets"`
}

type IntelligenceEvent struct {
	EventType    string
	IndustryCode string
	IndustryName string
	RegionCode   string
	RegionName   string
	CompanyID    string
	CompanyName  string
	Title        string
	Summary      string
	Content      string
	Importance   string
	Sentiment    string
	SourceName   string
	SourceURL    string
	SourceID     string
	DedupeKey    string
	PublishedAt  time.Time
	CollectedAt  time.Time
}

type IndicatorObservation struct {
	IndicatorCode string
	IndicatorName string
	IndustryCode  string
	IndustryName  string
	RegionCode    string
	RegionName    string
	PeriodType    string
	PeriodValue   string
	Value         float64
	Unit          string
	SourceName    string
	SourceURL     string
	CollectedAt   time.Time
}

type CrawlResult struct {
	AssetCode  string
	Events     []IntelligenceEvent
	Indicators []IndicatorObservation
}

type DashboardSummary struct {
	TotalAssets        int            `json:"totalAssets"`
	P0Assets           int            `json:"p0Assets"`
	P1Assets           int            `json:"p1Assets"`
	TotalEvents        int            `json:"totalEvents"`
	TotalIndicators    int            `json:"totalIndicators"`
	SuccessfulRuns     int            `json:"successfulRuns"`
	LatestRunAt        string         `json:"latestRunAt"`
	RegisteredSources  int            `json:"registeredSources"`
	EventTypeBreakdown map[string]int `json:"eventTypeBreakdown"`
	PriorityBreakdown  map[string]int `json:"priorityBreakdown"`
}

type AssetStatus struct {
	Code             string   `json:"code"`
	Name             string   `json:"name"`
	Priority         string   `json:"priority"`
	UpdateFrequency  string   `json:"updateFrequency"`
	StorageModel     string   `json:"storageModel"`
	Coverage         []string `json:"coverage"`
	SourceCategories []string `json:"sourceCategories"`
	Notes            string   `json:"notes"`
	LastStatus       string   `json:"lastStatus"`
	LastFinishedAt   string   `json:"lastFinishedAt"`
	LastRecordCount  int      `json:"lastRecordCount"`
}

type FeedItem struct {
	EventType    string `json:"eventType"`
	IndustryName string `json:"industryName"`
	RegionName   string `json:"regionName"`
	CompanyName  string `json:"companyName"`
	Title        string `json:"title"`
	Summary      string `json:"summary"`
	Content      string `json:"content"`
	SourceName   string `json:"sourceName"`
	SourceURL    string `json:"sourceUrl"`
	PublishedAt  string `json:"publishedAt"`
}

type PPIPoint struct {
	PeriodValue string  `json:"periodValue"`
	Value       float64 `json:"value"`
}

type PPISnapshot struct {
	PeriodValue string     `json:"periodValue"`
	PublishedAt string     `json:"publishedAt"`
	YoY         *float64   `json:"yoy"`
	MoM         *float64   `json:"mom"`
	PurchaseYoY *float64   `json:"purchaseYoy"`
	PurchaseMoM *float64   `json:"purchaseMom"`
	YoYSeries   []PPIPoint `json:"yoySeries"`
	MoMSeries   []PPIPoint `json:"momSeries"`
}

type TaskRunResponse struct {
	AssetCode string `json:"assetCode"`
	Status    string `json:"status"`
	Records   int    `json:"records"`
	Message   string `json:"message"`
}
