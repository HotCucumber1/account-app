package s3

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"storage/internal/storage/config"
)

type FileStorage struct {
	client *minio.Client
	bucket string
}

func New(cfg config.S3) (*FileStorage, error) {
	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout: cfg.ConnectTimeout,
		}).DialContext,
		TLSHandshakeTimeout: cfg.ConnectTimeout,
	}
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:     credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure:    cfg.Secure,
		Region:    cfg.Region,
		Transport: transport,
	})
	if err != nil {
		return nil, fmt.Errorf("create S3 client: %w", err)
	}
	return &FileStorage{
		client: client,
		bucket: cfg.Bucket,
	}, nil
}

func (s *FileStorage) EnsureBucket(ctx context.Context) error {
	exists, err := s.client.BucketExists(ctx, s.bucket)
	if err != nil {
		return fmt.Errorf("check bucket %s: %w", s.bucket, err)
	}
	if exists {
		return nil
	}
	err = s.client.MakeBucket(ctx, s.bucket, minio.MakeBucketOptions{})
	if err != nil {
		return fmt.Errorf("create bucket %s: %w", s.bucket, err)
	}
	return nil
}

func (s *FileStorage) StartDownload(ctx context.Context, filePath string) (io.ReadCloser, error) {
	object, err := s.client.GetObject(ctx, s.bucket, filePath, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("start download %s: %w", filePath, err)
	}
	if _, err = object.Stat(); err != nil {
		_ = object.Close()
		return nil, fmt.Errorf("start download %s: %w", filePath, err)
	}
	return object, nil
}

func (s *FileStorage) Upload(ctx context.Context, filePath string, reader io.Reader) error {
	_, err := s.client.PutObject(ctx, s.bucket, filePath, reader, -1, minio.PutObjectOptions{})
	if err != nil {
		return fmt.Errorf("upload %s: %w", filePath, err)
	}
	return nil
}

func (s *FileStorage) Delete(ctx context.Context, filePaths []string) ([]string, error) {
	objects := make(chan minio.ObjectInfo)
	go func() {
		defer close(objects)
		for _, filePath := range filePaths {
			objects <- minio.ObjectInfo{Key: filePath}
		}
	}()

	failed := make(map[string]error)
	for result := range s.client.RemoveObjects(ctx, s.bucket, objects, minio.RemoveObjectsOptions{}) {
		if result.Err != nil {
			failed[result.ObjectName] = result.Err
		}
	}

	deleted := make([]string, 0, len(filePaths))
	errs := make([]error, 0, len(failed))
	for _, filePath := range filePaths {
		err, ok := failed[filePath]
		if !ok {
			deleted = append(deleted, filePath)
			continue
		}
		errs = append(errs, fmt.Errorf("delete %s: %w", filePath, err))
	}
	return deleted, errors.Join(errs...)
}
