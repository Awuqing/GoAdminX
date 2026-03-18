package storage

import (
	"fmt"

	"admin-server/config"
)

// NewStorage 根据配置创建存储实例
func NewStorage(cfg config.StorageConfig) (Storage, error) {
	switch cfg.Type {
	case "s3":
		return NewS3Storage(
			cfg.S3.Endpoint,
			cfg.S3.Bucket,
			cfg.S3.Region,
			cfg.S3.AccessKey,
			cfg.S3.SecretKey,
			cfg.S3.UseSSL,
		)
	case "oss":
		return NewAliyunOSSStorage(
			cfg.OSS.Endpoint,
			cfg.OSS.Bucket,
			cfg.OSS.AccessKey,
			cfg.OSS.SecretKey,
		)
	case "cos":
		return NewTencentCOSStorage(
			cfg.COS.BucketURL,
			cfg.COS.Region,
			cfg.COS.SecretID,
			cfg.COS.SecretKey,
		)
	case "qiniu":
		return NewQiniuStorage(
			cfg.Qiniu.AccessKey,
			cfg.Qiniu.SecretKey,
			cfg.Qiniu.Bucket,
			cfg.Qiniu.Domain,
			cfg.Qiniu.Zone,
		), nil
	case "webdav":
		return NewWebDAVStorage(
			cfg.WebDAV.URL,
			cfg.WebDAV.Username,
			cfg.WebDAV.Password,
			cfg.WebDAV.BasePath,
		), nil
	case "local":
		return NewLocalStorage(cfg.Local.BasePath, cfg.Local.BaseURL), nil
	default:
		return nil, fmt.Errorf("unsupported storage type: %s (supported: local, s3, oss, cos, qiniu, webdav)", cfg.Type)
	}
}
