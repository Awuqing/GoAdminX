package storage

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/tencentyun/cos-go-sdk-v5"
)

// TencentCOSStorage 腾讯云 COS 存储
type TencentCOSStorage struct {
	client *cos.Client
	bucketURL string
}

func NewTencentCOSStorage(bucketURL, region, secretID, secretKey string) (*TencentCOSStorage, error) {
	u, err := url.Parse(bucketURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse bucket URL: %w", err)
	}

	serviceURL, _ := url.Parse(fmt.Sprintf("https://cos.%s.myqcloud.com", region))

	client := cos.NewClient(&cos.BaseURL{
		BucketURL:  u,
		ServiceURL: serviceURL,
	}, &http.Client{
		Transport: &cos.AuthorizationTransport{
			SecretID:  secretID,
			SecretKey: secretKey,
		},
	})

	return &TencentCOSStorage{
		client:    client,
		bucketURL: bucketURL,
	}, nil
}

func (s *TencentCOSStorage) Upload(ctx context.Context, key string, reader io.Reader, size int64) (string, error) {
	_, err := s.client.Object.Put(ctx, key, reader, nil)
	if err != nil {
		return "", fmt.Errorf("failed to upload to Tencent COS: %w", err)
	}
	return s.GetURL(ctx, key)
}

func (s *TencentCOSStorage) Delete(ctx context.Context, key string) error {
	_, err := s.client.Object.Delete(ctx, key)
	return err
}

func (s *TencentCOSStorage) GetURL(ctx context.Context, key string) (string, error) {
	return fmt.Sprintf("%s/%s", s.bucketURL, key), nil
}
