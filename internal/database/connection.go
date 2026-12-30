package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/subratamondal1029/process-worker/internal/config"
)

// single connection fine for 1 concurrent processing
func ConnectDB() (DBTX, error) {
	cnf := config.Load()

	connectionString := cnf.DATABASE_URL

	if connectionString == "" {
		return nil, fmt.Errorf("DATABASE_URL is not Set")
	}

	ctx := context.Background()

	db, err := pgx.Connect(ctx, connectionString)

	if err != nil {
		return nil, fmt.Errorf("DB connection failed: %w\n", err)
	}

	defer db.Close(ctx)

	return db, nil
}
