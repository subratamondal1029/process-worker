package storage

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsConfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/subratamondal1029/process-worker/internal/config"
)

type Client struct {
	s3       *s3.Client
	transfer *transfermanager.Client
	bucket   string
}

func NewClient(ctx context.Context) (*Client, error) {
	conf := config.Load()

	cfg, err := awsConfig.LoadDefaultConfig(
		ctx,
		awsConfig.WithRegion(conf.Storage.REGION),
	)
	if err != nil {
		return nil, err
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(conf.Storage.ENDPOINT)
		o.UsePathStyle = conf.Storage.USE_PATH
	})

	tm := transfermanager.New(client, func(o *transfermanager.Options) {
		o.PartSizeBytes = conf.Storage.BUFFER_SIZE
		o.Concurrency = conf.Storage.CONCURRENCY
		o.GetObjectBufferSize = conf.Storage.BUFFER_SIZE
	})

	return &Client{
		s3:       client,
		transfer: tm,
		bucket:   conf.Storage.BUCKET,
	}, nil
}
