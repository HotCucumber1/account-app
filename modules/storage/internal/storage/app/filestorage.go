package app

import (
	"context"
	"io"
)

type FileStorage interface {
	StartDownload(ctx context.Context, filePath string) (io.ReadCloser, error)
	Upload(ctx context.Context, filePath string, reader io.Reader) error
	Delete(ctx context.Context, filePaths []string) ([]string, error)
}
