package api

import (
	"fmt"
	"net/http"
	"path/filepath"
	"time"

	"admin-server/common"
	"admin-server/global"
	"admin-server/storage"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UploadAPI struct {
	store storage.Storage
}

func NewUploadAPI() *UploadAPI {
	store, err := storage.NewStorage(global.Config.Storage)
	if err != nil {
		global.Logger.Sugar().Warnf("Failed to init storage, using local: %v", err)
		store = storage.NewLocalStorage("uploads", "/uploads")
	}
	return &UploadAPI{store: store}
}

// Upload 文件上传
func (a *UploadAPI) Upload(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		common.Fail(c, common.CodeInvalidParam, "请选择文件")
		return
	}
	defer file.Close()

	// 限制文件大小 10MB
	if header.Size > 10<<20 {
		common.Fail(c, common.CodeInvalidParam, "文件大小不能超过10MB")
		return
	}

	// 生成唯一文件名
	ext := filepath.Ext(header.Filename)
	key := fmt.Sprintf("%s/%s%s", time.Now().Format("2006/01/02"), uuid.New().String(), ext)

	url, err := a.store.Upload(c.Request.Context(), key, file, header.Size)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "文件上传失败")
		return
	}

	common.OkWithData(c, gin.H{
		"url":      url,
		"filename": header.Filename,
		"size":     header.Size,
	})
}
