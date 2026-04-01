package postgres

import (
	"context"

	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"
	"github.com/wb-go/wbf/logger"
)

func NewPool(ctx context.Context, dsn string) (*pgxdriver.Postgres, error) {
	db, err := pgxdriver.New(
		dsn,
		logger.NewSlogAdapter("salestracker", "dev"),
	)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(ctx); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
