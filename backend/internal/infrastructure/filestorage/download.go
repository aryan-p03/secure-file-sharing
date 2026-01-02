package filestorage

import (
	"context"
	"io"

	"github.com/minio/minio-go/v7"
)

// DownloadFile downloads a file from the specified bucket in MinIO
func (m *minioClient) DownloadFile(ctx context.Context, bucketName, objectName string) (io.ReadCloser, error) {
	return m.Client.GetObject(ctx, bucketName, objectName, minio.GetObjectOptions{})
}
