package postgres

import (
	"context"
	"fmt"

	"salestracker/internal/domain"
	"salestracker/internal/repository"

	"github.com/Masterminds/squirrel"
	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"
)

type analyticsRepository struct {
	db *pgxdriver.Postgres
}

func NewAnalyticsRepository(db *pgxdriver.Postgres) repository.AnalyticsRepository {
	return &analyticsRepository{db: db}
}

func (r *analyticsRepository) GetSummary(ctx context.Context, filter domain.AnalyticsFilter) (*domain.AnalyticsSummary, error) {
	whereSQL, args, err := buildAnalyticsWhere(filter)
	if err != nil {
		return nil, err
	}

	query := `
		SELECT
			COALESCE(SUM(amount), 0) AS sum,
			COALESCE(AVG(amount), 0) AS avg,
			COUNT(*) AS count,
			COALESCE(percentile_cont(0.5) WITHIN GROUP (ORDER BY amount), 0) AS median,
			COALESCE(percentile_cont(0.9) WITHIN GROUP (ORDER BY amount), 0) AS p90
		FROM items
	` + whereSQL

	summary := &domain.AnalyticsSummary{}
	if err := getQueryExecuter(ctx, r.db).QueryRow(ctx, query, args...).Scan(
		&summary.Sum,
		&summary.Avg,
		&summary.Count,
		&summary.Median,
		&summary.P90,
	); err != nil {
		return nil, fmt.Errorf("get analytics summary: %w", err)
	}

	return summary, nil
}

func (r *analyticsRepository) GetGrouped(ctx context.Context, filter domain.GroupedAnalyticsFilter) ([]*domain.GroupedAnalyticsPoint, error) {
	whereSQL, args, err := buildAnalyticsWhere(filter.AnalyticsFilter)
	if err != nil {
		return nil, err
	}

	bucketExpr, labelExpr, orderExpr := groupedExpressions(filter.GroupBy)
	query := fmt.Sprintf(`
		SELECT
			%s AS bucket,
			%s AS label,
			COALESCE(SUM(amount), 0) AS sum,
			COALESCE(AVG(amount), 0) AS avg,
			COUNT(*) AS count
		FROM items
		%s
		GROUP BY bucket, label
		ORDER BY %s
	`, bucketExpr, labelExpr, whereSQL, orderExpr)

	rows, err := getQueryExecuter(ctx, r.db).Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get grouped analytics: %w", err)
	}
	defer rows.Close()

	points := make([]*domain.GroupedAnalyticsPoint, 0)
	for rows.Next() {
		point := &domain.GroupedAnalyticsPoint{}
		if err := rows.Scan(&point.Bucket, &point.Label, &point.Sum, &point.Avg, &point.Count); err != nil {
			return nil, fmt.Errorf("scan grouped analytics point: %w", err)
		}
		points = append(points, point)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate grouped analytics rows: %w", err)
	}

	return points, nil
}

func buildAnalyticsWhere(filter domain.AnalyticsFilter) (string, []any, error) {
	builder := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar).Select("1").From("items")
	builder = applyAnalyticsFilter(builder, filter.From, "occurred_at >= ?")
	builder = applyAnalyticsFilter(builder, filter.To, "occurred_at <= ?")
	builder = applyAnalyticsFilter(builder, filter.Type, "kind = ?")
	builder = applyAnalyticsFilter(builder, filter.Category, "category = ?")

	query, args, err := builder.ToSql()
	if err != nil {
		return "", nil, fmt.Errorf("build analytics where: %w", err)
	}

	const prefix = "SELECT 1 FROM items"
	if len(query) <= len(prefix) {
		return "", args, nil
	}

	return query[len(prefix):], args, nil
}

func applyAnalyticsFilter[T any](builder squirrel.SelectBuilder, value *T, predicate string) squirrel.SelectBuilder {
	if value == nil {
		return builder
	}

	return builder.Where(predicate, *value)
}

func groupedExpressions(groupBy domain.GroupBy) (bucketExpr, labelExpr, orderExpr string) {
	switch groupBy {
	case domain.GroupByWeek:
		return "date_trunc('week', occurred_at)", "to_char(date_trunc('week', occurred_at), 'YYYY-MM-DD')", "bucket ASC"
	case domain.GroupByMonth:
		return "date_trunc('month', occurred_at)", "to_char(date_trunc('month', occurred_at), 'YYYY-MM')", "bucket ASC"
	case domain.GroupByCategory:
		return "MIN(occurred_at)", "category", "label ASC"
	case domain.GroupByDay:
		fallthrough
	default:
		return "date_trunc('day', occurred_at)", "to_char(date_trunc('day', occurred_at), 'YYYY-MM-DD')", "bucket ASC"
	}
}
