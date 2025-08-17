package postgres

import (
	"context"
	"secure-file-sharing/backend/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

func GetDB(ctx context.Context, cfg *config.Config) (*pgxpool.Pool, error) {
	connString := "postgres://" + cfg.PostgresUser + ":" + cfg.PostgresPassword + "@" +
		cfg.PostgresHost + ":" + cfg.PostgresPort + "/" + cfg.PostgresDB

	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, err
	}

	return pool, nil
}
