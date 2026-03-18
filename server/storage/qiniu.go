package storage

import (
	"context"
	"fmt"
	"io"

	"github.com/qiniu/go-sdk/v7/auth/qbox"
	"github.com/qiniu/go-sdk/v7/storage"
)

// QiniuStorage 七牛云存储
type QiniuStorage struct {
	mac       *qbox.Mac
	bucket    string
	domain    string
	region    *storage.Region
}

func NewQiniuStorage(accessKey, secretKey, bucket, domain, zone string) *QiniuStorage {
	mac := qbox.NewMac(accessKey, secretKey)

	var region *storage.Region
	switch zone {
	case "huadong":
		r := storage.ZoneHuadong
		region = &r
	case "huabei":
		r := storage.ZoneHuabei
		region = &r
	case "huanan":
		r := storage.ZoneHuanan
		region = &r
	case "beimei":
		r := storage.ZoneBeimei
		region = &r
	case "xinjiapo":
		r := storage.ZoneXinjiapo
		region = &r
	default:
		r := storage.ZoneHuadong
		region = &r
	}

	return &QiniuStorage{
		mac:    mac,
		bucket: bucket,
		domain: domain,
		region: region,
	}
}

func (s *QiniuStorage) Upload(ctx context.Context, key string, reader io.Reader, size int64) (string, error) {
	putPolicy := storage.PutPolicy{
		Scope: fmt.Sprintf("%s:%s", s.bucket, key),
	}
	upToken := putPolicy.UploadToken(s.mac)

	cfg := storage.Config{
		Region: s.region,
		UseHTTPS: true,
	}

	formUploader := storage.NewFormUploader(&cfg)
	ret := storage.PutRet{}

	err := formUploader.Put(ctx, &ret, upToken, key, reader, size, nil)
	if err != nil {
		return "", fmt.Errorf("failed to upload to Qiniu: %w", err)
	}

	return s.GetURL(ctx, key)
}

func (s *QiniuStorage) Delete(ctx context.Context, key string) error {
	cfg := storage.Config{
		Region: s.region,
	}
	bucketManager := storage.NewBucketManager(s.mac, &cfg)
	return bucketManager.Delete(s.bucket, key)
}

func (s *QiniuStorage) GetURL(ctx context.Context, key string) (string, error) {
	return fmt.Sprintf("https://%s/%s", s.domain, key), nil
}
