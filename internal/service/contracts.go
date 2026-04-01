package service

import (
	"context"
	"io"
	"time"

	"salestracker/internal/domain"
)

type CreateItemInput struct {
	Type        domain.ItemType `validate:"required,oneof=income expense"`
	Amount      float64         `validate:"gte=0"`
	OccurredAt  time.Time       `validate:"required"`
	Category    string          `validate:"required,min=1,max=100"`
	Description string          `validate:"max=500"`
}

type UpdateItemInput struct {
	ID          int64           `validate:"required,gt=0"`
	Type        domain.ItemType `validate:"required,oneof=income expense"`
	Amount      float64         `validate:"gte=0"`
	OccurredAt  time.Time       `validate:"required"`
	Category    string          `validate:"required,min=1,max=100"`
	Description string          `validate:"max=500"`
}

type ListItemsInput struct {
	From      *time.Time
	To        *time.Time
	Type      *domain.ItemType `validate:"omitempty,oneof=income expense"`
	Category  *string
	MinAmount *float64
	MaxAmount *float64
	SortBy    string
	SortOrder domain.SortOrder `validate:"omitempty,oneof=asc desc"`
	Limit     int              `validate:"gte=0,lte=1000"`
	Offset    int              `validate:"gte=0"`
}

type GetAnalyticsInput struct {
	From     *time.Time
	To       *time.Time
	Type     *domain.ItemType `validate:"omitempty,oneof=income expense"`
	Category *string
}

type GetGroupedAnalyticsInput struct {
	GetAnalyticsInput
	GroupBy domain.GroupBy `validate:"omitempty,oneof=day week month category"`
}

type ItemService interface {
	Create(ctx context.Context, input CreateItemInput) (*domain.Item, error)
	GetByID(ctx context.Context, id int64) (*domain.Item, error)
	List(ctx context.Context, input ListItemsInput) ([]*domain.Item, error)
	Update(ctx context.Context, input UpdateItemInput) (*domain.Item, error)
	Delete(ctx context.Context, id int64) error
}

type AnalyticsService interface {
	GetSummary(ctx context.Context, input GetAnalyticsInput) (*domain.AnalyticsSummary, error)
	GetGrouped(ctx context.Context, input GetGroupedAnalyticsInput) ([]*domain.GroupedAnalyticsPoint, error)
}

type ExportService interface {
	ExportItemsCSV(ctx context.Context, dst io.Writer, input ListItemsInput) error
}
