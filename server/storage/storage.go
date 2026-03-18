package storage

import (
	"context"
	"io"
)

// Storage 统一存储接口
type Storage interface {
	// Upload 上传文件，返回可访问的 URL
	Upload(ctx context.Context, key string, reader io.Reader, size int64) (string, error)
	// Delete 删除文件
	Delete(ctx context.Context, key string) error
	// GetURL 获取文件访问 URL
	GetURL(ctx context.Context, key string) (string, error)
}
