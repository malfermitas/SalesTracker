package http

import (
	"time"

	"github.com/wb-go/wbf/ginext"
)

type HealthHandler interface {
	Index(ctx *ginext.Context)
	Healthz(ctx *ginext.Context)
	Readyz(ctx *ginext.Context)
}

type ItemsHandler interface {
	CreateItem(ctx *ginext.Context)
	ListItems(ctx *ginext.Context)
	UpdateItem(ctx *ginext.Context)
	DeleteItem(ctx *ginext.Context)
	ExportItemsCSV(ctx *ginext.Context)
}

type AnalyticsHandler interface {
	GetAnalytics(ctx *ginext.Context)
	GetGroupedAnalytics(ctx *ginext.Context)
}

type CreateItemRequest struct {
	Type        string    `json:"type"`
	Amount      float64   `json:"amount"`
	OccurredAt  time.Time `json:"occurred_at"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
}

type UpdateItemRequest struct {
	Type        string    `json:"type"`
	Amount      float64   `json:"amount"`
	OccurredAt  time.Time `json:"occurred_at"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
}

type ItemResponse struct {
	ID          int64     `json:"id"`
	Type        string    `json:"type"`
	Amount      float64   `json:"amount"`
	OccurredAt  time.Time `json:"occurred_at"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ListItemsResponse struct {
	Items []ItemResponse `json:"items"`
}

type AnalyticsSummaryResponse struct {
	Sum    float64 `json:"sum"`
	Avg    float64 `json:"avg"`
	Count  int64   `json:"count"`
	Median float64 `json:"median"`
	P90    float64 `json:"p90"`
}

type GroupedAnalyticsPointResponse struct {
	Bucket string  `json:"bucket"`
	Label  string  `json:"label"`
	Sum    float64 `json:"sum"`
	Avg    float64 `json:"avg"`
	Count  int64   `json:"count"`
}
