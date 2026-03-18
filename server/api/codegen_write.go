package api

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"admin-server/global"
	"admin-server/model"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// CodegenWrite 将生成的代码写入项目文件
func CodegenWrite(c *gin.Context) {
	var req struct {
		Files []struct {
			Path    string `json:"path"`
			Content string `json:"content"`
		} `json:"files"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}

	written := 0
	for _, f := range req.Files {
		if f.Path == "" || f.Content == "" {
			continue
		}
		dir := filepath.Dir(f.Path)
		os.MkdirAll(dir, 0755)
		if err := os.WriteFile(f.Path, []byte(f.Content), 0644); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": fmt.Sprintf("写入 %s 失败: %v", f.Path, err)})
			return
		}
		written++
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": fmt.Sprintf("已写入 %d 个文件", written)})
}

// ImportUsers 从 CSV 导入用户
func ImportUsers(c *gin.Context) {
	file, _, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请上传文件"})
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "CSV 解析失败"})
		return
	}

	if len(records) < 2 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "CSV 至少需要表头行+1行数据"})
		return
	}

	imported := 0
	defaultPwd, _ := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)

	for i, row := range records[1:] { // skip header
		if len(row) < 3 {
			continue
		}
		username := row[0]
		nickname := row[1]
		email := row[2]

		// 跳过已存在的用户
		var count int64
		global.DB.Model(&model.User{}).Where("username = ?", username).Count(&count)
		if count > 0 {
			continue
		}

		user := model.User{
			Username: username,
			Nickname: nickname,
			Email:    email,
			Password: string(defaultPwd),
			Status:   1,
		}
		if err := global.DB.Create(&user).Error; err != nil {
			global.Logger.Warn(fmt.Sprintf("导入第 %d 行失败: %v", i+2, err))
			continue
		}
		imported++
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": fmt.Sprintf("成功导入 %d 个用户 (默认密码: 123456)", imported)})
}
