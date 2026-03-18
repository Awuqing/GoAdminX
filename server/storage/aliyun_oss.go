package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

// AliyunOSSStorage 阿里云 OSS 存储
type AliyunOSSStorage struct {
	client   *oss.Client
	bucket   *oss.Bucket
	endpoint string
	bucketName string
}

func NewAliyunOSSStorage(endpoint, bucket, accessKey, secretKey string) (*AliyunOSSStorage, error) {
	client, err := oss.New(endpoint, accessKey, secretKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create Aliyun OSS client: %w", err)
	}

	bkt, err := client.Bucket(bucket)
	if err != nil {
		return nil, fmt.Errorf("failed to get bucket: %w", err)
	}

	return &AliyunOSSStorage{
		client:     client,
		bucket:     bkt,
		endpoint:   endpoint,
		bucketName: bucket,
	}, nil
}

func (s *AliyunOSSStorage) Upload(ctx context.Context, key string, reader io.Reader, size int64) (string, error) {
	if err := s.bucket.PutObject(key, reader); err != nil {
		return "", fmt.Errorf("failed to upload to Aliyun OSS: %w", err)
	}
	return s.GetURL(ctx, key)
}

func (s *AliyunOSSStorage) Delete(ctx context.Context, key string) error {
	return s.bucket.DeleteObject(key)
}

func (s *AliyunOSSStorage) GetURL(ctx context.Context, key string) (string, error) {
	return fmt.Sprintf("https://%s.%s/%s", s.bucketName, s.endpoint, key), nil
}

// AliyunOSSStorageFromBytes 从 bytes 上传（工具方法）
func (s *AliyunOSSStorage) UploadBytes(ctx context.Context, key string, data []byte) (string, error) {
	return s.Upload(ctx, key, bytes.NewReader(data), int64(len(data)))
}
