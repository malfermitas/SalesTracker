package postgres

import (
	"context"
	"fmt"

	"salestracker/internal/domain"
	"salestracker/internal/repository"

	"github.com/Masterminds/squirrel"
	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"
)

type itemRepository struct {
	db *pgxdriver.Postgres
}

func NewItemRepository(db *pgxdriver.Postgres) repository.ItemRepository {
	return &itemRepository{db: db}
}

func (r *itemRepository) Create(ctx context.Context, item *domain.Item) error {
	query, args, err := r.db.Insert("items").
		Columns("kind", "amount", "occurred_at", "category", "description").
		Values(item.Type, item.Amount, item.OccurredAt, item.Category, nullableString(item.Description)).
		Suffix("RETURNING id, created_at, updated_at").
		ToSql()
	if err != nil {
		return fmt.Errorf("build create item query: %w", err)
	}

	if err := getQueryExecuter(ctx, r.db).QueryRow(ctx, query, args...).Scan(&item.ID, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return fmt.Errorf("create item: %w", err)
	}

	return nil
}

func (r *itemRepository) GetByID(ctx context.Context, id int64) (*domain.Item, error) {
	query, args, err := r.baseSelect().Where("id = ?", id).ToSql()
	if err != nil {
		return nil, fmt.Errorf("build get item query: %w", err)
	}

	item, err := scanItem(getQueryExecuter(ctx, r.db).QueryRow(ctx, query, args...))
	if err != nil {
		return nil, fmt.Errorf("get item by id: %w", err)
	}

	return item, nil
}

func (r *itemRepository) List(ctx context.Context, filter domain.ItemFilter) ([]*domain.Item, error) {
	builder := r.baseSelect()
	builder = applyItemFilters(builder, filter)
	builder = builder.OrderBy(buildItemOrderBy(filter.SortBy, filter.SortOrder))

	if filter.Limit > 0 {
		builder = builder.Limit(uint64(filter.Limit))
	}
	if filter.Offset > 0 {
		builder = builder.Offset(uint64(filter.Offset))
	}

	query, args, err := builder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("build list items query: %w", err)
	}

	rows, err := getQueryExecuter(ctx, r.db).Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list items: %w", err)
	}
	defer rows.Close()

	items := make([]*domain.Item, 0)
	for rows.Next() {
		item, scanErr := scanItem(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scan listed item: %w", scanErr)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate listed items: %w", err)
	}

	return items, nil
}

func (r *itemRepository) Update(ctx context.Context, item *domain.Item) error {
	query, args, err := r.db.Update("items").
		Set("kind", item.Type).
		Set("amount", item.Amount).
		Set("occurred_at", item.OccurredAt).
		Set("category", item.Category).
		Set("description", nullableString(item.Description)).
		Set("updated_at", squirrel.Expr("now()")).
		Where("id = ?", item.ID).
		Suffix("RETURNING created_at, updated_at").
		ToSql()
	if err != nil {
		return fmt.Errorf("build update item query: %w", err)
	}

	if err := getQueryExecuter(ctx, r.db).QueryRow(ctx, query, args...).Scan(&item.CreatedAt, &item.UpdatedAt); err != nil {
		return fmt.Errorf("update item: %w", err)
	}

	return nil
}

func (r *itemRepository) Delete(ctx context.Context, id int64) error {
	query, args, err := r.db.Delete("items").Where("id = ?", id).ToSql()
	if err != nil {
		return fmt.Errorf("build delete item query: %w", err)
	}

	if _, err := getQueryExecuter(ctx, r.db).Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("delete item: %w", err)
	}

	return nil
}

func (r *itemRepository) baseSelect() squirrel.SelectBuilder {
	return r.db.Select(
		"id",
		"kind",
		"amount",
		"occurred_at",
		"category",
		"description",
		"created_at",
		"updated_at",
	).From("items")
}

func applyItemFilters(builder squirrel.SelectBuilder, filter domain.ItemFilter) squirrel.SelectBuilder {
	builder = applyFilter(builder, filter.From, "occurred_at >= ?")
	builder = applyFilter(builder, filter.To, "occurred_at <= ?")
	builder = applyFilter(builder, filter.Type, "kind = ?")
	builder = applyFilter(builder, filter.Category, "category = ?")
	builder = applyFilter(builder, filter.MinAmount, "amount >= ?")
	builder = applyFilter(builder, filter.MaxAmount, "amount <= ?")
	return builder
}

func applyFilter[T any](builder squirrel.SelectBuilder, value *T, predicate string) squirrel.SelectBuilder {
	if value == nil {
		return builder
	}

	return builder.Where(predicate, *value)
}

func buildItemOrderBy(sortBy string, sortOrder domain.SortOrder) string {
	column := map[string]string{
		"id":          "id",
		"occurred_at": "occurred_at",
		"amount":      "amount",
		"category":    "category",
		"kind":        "kind",
		"created_at":  "created_at",
		"updated_at":  "updated_at",
	}[sortBy]
	if column == "" {
		column = "occurred_at"
	}

	order := "DESC"
	if sortOrder == domain.SortOrderAsc {
		order = "ASC"
	}

	return column + " " + order + ", id " + order
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}

	return value
}
