package filestorage

import (
	"context"
	"io"

	"github.com/minio/minio-go/v7"
)

// UploadFile uploads a file to the specified bucket in MinIO
func (m *MinioClient) UploadFile(ctx context.Context, bucketName, objectName string, reader io.Reader, fileSize int64) error {
	options := minio.PutObjectOptions{
		ContentType: "application/octet-stream",
	}

	_, err := m.Client.PutObject(ctx, bucketName, objectName, reader, fileSize, options)
	return err
}
