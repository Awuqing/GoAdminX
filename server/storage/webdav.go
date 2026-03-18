package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"path"
)

// WebDAVStorage WebDAV 存储实现
type WebDAVStorage struct {
	url      string
	username string
	password string
	basePath string
}

func NewWebDAVStorage(url, username, password, basePath string) *WebDAVStorage {
	return &WebDAVStorage{
		url:      url,
		username: username,
		password: password,
		basePath: basePath,
	}
}

func (s *WebDAVStorage) Upload(ctx context.Context, key string, reader io.Reader, size int64) (string, error) {
	fullURL := s.url + path.Join(s.basePath, key)

	data, err := io.ReadAll(reader)
	if err != nil {
		return "", fmt.Errorf("failed to read data: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, fullURL, bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.SetBasicAuth(s.username, s.password)
	req.ContentLength = int64(len(data))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to upload to WebDAV: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("WebDAV upload failed with status %d", resp.StatusCode)
	}

	return fullURL, nil
}

func (s *WebDAVStorage) Delete(ctx context.Context, key string) error {
	fullURL := s.url + path.Join(s.basePath, key)

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, fullURL, nil)
	if err != nil {
		return err
	}
	req.SetBasicAuth(s.username, s.password)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}

func (s *WebDAVStorage) GetURL(ctx context.Context, key string) (string, error) {
	return s.url + path.Join(s.basePath, key), nil
}
