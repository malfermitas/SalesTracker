package postgres

import (
	"salestracker/internal/domain"

	"github.com/jackc/pgx/v5"
)

func scanItem(row pgx.Row) (*domain.Item, error) {
	item := &domain.Item{}
	if err := row.Scan(
		&item.ID,
		&item.Type,
		&item.Amount,
		&item.OccurredAt,
		&item.Category,
		&item.Description,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		return nil, err
	}

	return item, nil
}
