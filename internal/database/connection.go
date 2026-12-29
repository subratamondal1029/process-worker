package database

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
)

// single connection fine for 1 concurrent processing
func ConnectDB() (DBTX, error) {
	connectionString := os.Getenv("DATABASE_URL")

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
