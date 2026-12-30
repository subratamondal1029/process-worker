package storage

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsConfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/subratamondal1029/process-worker/internal/config"
)

type S3Client struct {
	Client *s3.Client
}

func NewS3Client(ctx context.Context) (*S3Client, error) {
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

	return &S3Client{
		Client: client,
	}, nil
}
