package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/subratamondal1029/process-worker/internal/database"
	"github.com/subratamondal1029/process-worker/internal/jobs"
	"github.com/subratamondal1029/process-worker/internal/logger"
	"github.com/subratamondal1029/process-worker/internal/storage"
)

func main() {
	logger.Info("Starting worker...")

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	db, err := database.ConnectDB(ctx)

	if err != nil {
		logger.Panic("Failed to connect to database: %v", err)
	}

	if db == nil {
		logger.Panic("Failed to create database connection")
	}

	storage, err := storage.NewClient(ctx)

	if err != nil {
		logger.Panic("Failed to create storage client: %v", err)
	}

	err = jobs.Start(ctx, db, storage)

	if err != nil {
		logger.Panic("Failed to start job manager: %v", err)
	}

	// Start small http server
}
