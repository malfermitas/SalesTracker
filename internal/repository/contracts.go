package repository

import (
	"context"

	"salestracker/internal/domain"
)

type Pinger interface {
	Ping(ctx context.Context) error
}

type ItemRepository interface {
	Create(ctx context.Context, item *domain.Item) error
	GetByID(ctx context.Context, id int64) (*domain.Item, error)
	List(ctx context.Context, filter domain.ItemFilter) ([]*domain.Item, error)
	Update(ctx context.Context, item *domain.Item) error
	Delete(ctx context.Context, id int64) error
}

type AnalyticsRepository interface {
	GetSummary(ctx context.Context, filter domain.AnalyticsFilter) (*domain.AnalyticsSummary, error)
	GetGrouped(ctx context.Context, filter domain.GroupedAnalyticsFilter) ([]*domain.GroupedAnalyticsPoint, error)
}
