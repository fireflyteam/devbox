package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"

	"devbox/backend/internal/config"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Service abstracts S3-compatible object storage.
type Service struct {
	client *minio.Client
	bucket string
}

// NewService initializes a MinIO/S3 client.
func NewService(cfg *config.Config) (*Service, error) {
	client, err := minio.New(cfg.S3Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.S3AccessKey, cfg.S3SecretKey, ""),
		Secure: cfg.S3UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize s3 client: %w", err)
	}

	ctx := context.Background()
	exists, err := client.BucketExists(ctx, cfg.S3Bucket)
	if err != nil {
		return nil, fmt.Errorf("failed to check bucket: %w", err)
	}
	if !exists {
		if err := client.MakeBucket(ctx, cfg.S3Bucket, minio.MakeBucketOptions{}); err != nil {
			return nil, fmt.Errorf("failed to create bucket: %w", err)
		}
	}

	return &Service{client: client, bucket: cfg.S3Bucket}, nil
}

// PutObject uploads an object and returns its storage key.
func (s *Service) PutObject(ctx context.Context, key string, reader io.Reader, size int64, contentType string) error {
	_, err := s.client.PutObject(ctx, s.bucket, key, reader, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	return err
}

// PutChunk uploads a chunk with the given hash as its key.
func (s *Service) PutChunk(ctx context.Context, hash string, data []byte) error {
	_, err := s.client.PutObject(ctx, s.bucket, "chunks/"+hash, bytes.NewReader(data), int64(len(data)), minio.PutObjectOptions{})
	return err
}

// GetChunk returns a chunk reader by hash.
func (s *Service) GetChunk(ctx context.Context, hash string) (io.ReadCloser, error) {
	return s.client.GetObject(ctx, s.bucket, "chunks/"+hash, minio.GetObjectOptions{})
}

// GetObject returns an object reader.
func (s *Service) GetObject(ctx context.Context, key string) (io.ReadCloser, error) {
	return s.client.GetObject(ctx, s.bucket, key, minio.GetObjectOptions{})
}

// PresignedGetURL returns a temporary URL to download an object.
func (s *Service) PresignedGetURL(ctx context.Context, key string, expirySeconds int) (string, error) {
	u, err := s.client.PresignedGetObject(ctx, s.bucket, key, 0, nil)
	if err != nil {
		return "", err
	}
	return u.String(), nil
}

// DeleteObject removes an object.
func (s *Service) DeleteObject(ctx context.Context, key string) error {
	return s.client.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{})
}
