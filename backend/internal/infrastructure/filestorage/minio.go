package filestorage

import (
	"context"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinioClient struct {
	Client *minio.Client
}

// New creates a new MinioClient instance
func New(endpoint, accessKeyID, secretAccessKey string, useSSL bool) (*MinioClient, error) {
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, err
	}
	return &MinioClient{Client: client}, nil
}

// HealthCheck checks if the MinIO client can connect by calling ListBuckets
func (m *MinioClient) HealthCheck(ctx context.Context) error {
	_, err := m.Client.ListBuckets(ctx)
	return err
}

// EnsureBucketExists checks if a bucket exists, and creates it if it does not
func (m *MinioClient) EnsureBucketExists(ctx context.Context, bucketName string) error {
	exists, err := m.Client.BucketExists(ctx, bucketName)
	if err != nil {
		return err
	}
	if !exists {
		return m.Client.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{})
	}
	return nil
}
