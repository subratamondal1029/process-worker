package jobs

import (
	"context"

	"github.com/subratamondal1029/process-worker/internal/database"
	"github.com/subratamondal1029/process-worker/internal/storage"
)

type JobManager interface {
	Claim() (*database.Job, error)
	HeartBeat(jobId int32, timestamp int64) error
	Success(jobId int32) error
	Failed(jobId int32, err error) error
}

type jobManager struct {
	ctx     context.Context
	db      *database.DB
	storage *storage.Client
}

var manager *jobManager

func Start(ctx context.Context, db *database.DB, storage *storage.Client) error {
	manager = &jobManager{
		ctx:     ctx,
		db:      db,
		storage: storage,
	}

	return nil
}
