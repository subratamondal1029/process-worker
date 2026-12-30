package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/subratamondal1029/process-worker/internal/config"
)

type DB struct {
	conn    *pgx.Conn
	queries *Queries
}

// single connection fine for 1 concurrent processing
func ConnectDB() (*DB, error) {
	cnf := config.Load()

	connectionString := cnf.Database.URL

	if connectionString == "" {
		return nil, fmt.Errorf("DATABASE_URL is not Set")
	}

	ctx := context.Background()

	db, err := pgx.Connect(ctx, connectionString)

	if err != nil {
		return nil, fmt.Errorf("DB connection failed: %w\n", err)
	}

	defer db.Close(ctx)

	queries := New(db)

	return &DB{
		conn:    db,
		queries: queries,
	}, nil
}
