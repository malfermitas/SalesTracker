package domain

import "time"

type SortOrder string

const (
	SortOrderAsc  SortOrder = "asc"
	SortOrderDesc SortOrder = "desc"
)

type GroupBy string

const (
	GroupByDay      GroupBy = "day"
	GroupByWeek     GroupBy = "week"
	GroupByMonth    GroupBy = "month"
	GroupByCategory GroupBy = "category"
)

type ItemFilter struct {
	From      *time.Time
	To        *time.Time
	Type      *ItemType
	Category  *string
	MinAmount *float64
	MaxAmount *float64
	SortBy    string
	SortOrder SortOrder
	Limit     int
	Offset    int
}

type AnalyticsFilter struct {
	From     *time.Time
	To       *time.Time
	Type     *ItemType
	Category *string
}

type GroupedAnalyticsFilter struct {
	AnalyticsFilter
	GroupBy GroupBy
}

type AnalyticsSummary struct {
	Sum    float64
	Avg    float64
	Count  int64
	Median float64
	P90    float64
}

type GroupedAnalyticsPoint struct {
	Bucket time.Time
	Label  string
	Sum    float64
	Avg    float64
	Count  int64
}
