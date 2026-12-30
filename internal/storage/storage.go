package storage

import (
	"context"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type Storage interface {
	Upload(
		ctx context.Context,
		key string,
		body io.Reader,
		size int64,
		contentType string,
	) error

	Get(
		ctx context.Context,
		key string,
	) (io.Reader, error)

	Delete(
		ctx context.Context,
		key string,
	) error
}

// Upload a file stream into object storage
func (c *Client) Upload(ctx context.Context, key string, body io.Reader, size int64, contentType string) error {
	_, err := c.transfer.UploadObject(ctx, &transfermanager.UploadObjectInput{
		Bucket:        aws.String(c.bucket),
		Key:           aws.String(key),
		Body:          body,
		ContentLength: aws.Int64(size),
		ContentType:   aws.String(contentType),
	})

	return err
}

// Download a file from object storage
func (c *Client) Get(ctx context.Context, key string) (io.Reader, error) {
	result, err := c.transfer.GetObject(ctx, &transfermanager.GetObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(key),
	})

	if err != nil {
		return nil, err
	}

	return result.Body, nil
}

// delete a file from object storage
func (c *Client) Delete(ctx context.Context, key string) error {
	_, err := c.s3.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(key),
	})

	return err
}
