package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type postgresDB struct {
	pool *pgxpool.Pool
}

// New creates a new postgresDB instance
func New(pool *pgxpool.Pool) *postgresDB {
	return &postgresDB{pool: pool}
}

// Ping checks the database connection
func (db *postgresDB) Ping(ctx context.Context) error {
	return db.pool.Ping(ctx)
}
