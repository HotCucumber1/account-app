package integration_tests

import (
	"bytes"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"storage/internal/storage/config"
	"storage/internal/storage/infra/s3"
)

func TestFileStorage(t *testing.T) {
	ctx := t.Context()
	container, err := testEnv.startContainer(ctx, testcontainers.ContainerRequest{
		Image:        "ghcr.io/rustfs/rustfs:latest",
		ExposedPorts: []string{"9000/tcp"},
		Env: map[string]string{
			"RUSTFS_ACCESS_KEY": integrationUser,
			"RUSTFS_SECRET_KEY": integrationPassword,
		},
		WaitingFor: wait.ForHTTP("/minio/health/live").WithPort("9000/tcp").WithStartupTimeout(time.Minute),
	})
	require.NoError(t, err)

	endpoint, err := containerAddress(ctx, container, "9000/tcp")
	require.NoError(t, err)

	storage, err := s3.New(config.S3{
		Endpoint:       endpoint,
		AccessKey:      integrationUser,
		SecretKey:      integrationPassword,
		Bucket:         "storage-test",
		Region:         "us-east-1",
		ConnectTimeout: 5 * time.Second,
	})
	require.NoError(t, err)
	require.NoError(t, storage.EnsureBucket(ctx))

	t.Run("upload and download", func(t *testing.T) {
		content := []byte("file storage content")
		require.NoError(t, storage.Upload(ctx, "dir/file.txt", bytes.NewReader(content)))

		reader, err := storage.StartDownload(ctx, "dir/file.txt")
		require.NoError(t, err)
		defer func() {
			_ = reader.Close()
		}()
		downloaded, err := io.ReadAll(reader)
		require.NoError(t, err)
		require.Equal(t, content, downloaded)
	})

	t.Run("download missing file", func(t *testing.T) {
		_, err := storage.StartDownload(ctx, "missing/file.txt")
		require.Error(t, err)
	})

	t.Run("delete returns deleted files", func(t *testing.T) {
		require.NoError(t, storage.Upload(ctx, "a.txt", bytes.NewReader([]byte("a"))))
		require.NoError(t, storage.Upload(ctx, "b.txt", bytes.NewReader([]byte("b"))))

		deleted, err := storage.Delete(ctx, []string{"a.txt", "b.txt", "missing.txt"})
		require.NoError(t, err)
		require.ElementsMatch(t, []string{"a.txt", "b.txt", "missing.txt"}, deleted)

		_, err = storage.StartDownload(ctx, "a.txt")
		require.Error(t, err)
	})
}
