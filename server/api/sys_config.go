package api

import (
	"net/http"

	"admin-server/global"
	"admin-server/model"

	"github.com/gin-gonic/gin"
)

// GetSysConfigs 获取所有系统配置，以 Map<string, string> 形式返回
func GetSysConfigs(c *gin.Context) {
	var configs []model.SysConfig
	if err := global.DB.Find(&configs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "获取配置失败"})
		return
	}

	configMap := make(map[string]string)
	for _, cfg := range configs {
		configMap[cfg.ConfigKey] = cfg.ConfigValue
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": configMap})
}

// SaveSysConfigs 批量保存系统配置 (upsert)
func SaveSysConfigs(c *gin.Context) {
	var req map[string]string
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数格式错误"})
		return
	}

	tx := global.DB.Begin()
	for key, value := range req {
		var existing model.SysConfig
		result := tx.Where("config_key = ?", key).First(&existing)
		if result.Error != nil {
			// 新配置项
			newCfg := model.SysConfig{
				ConfigKey:   key,
				ConfigValue: value,
				ConfigName:  key,
			}
			if err := tx.Create(&newCfg).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "保存配置失败"})
				return
			}
		} else {
			// 更新已有配置
			existing.ConfigValue = value
			if err := tx.Save(&existing).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "保存配置失败"})
				return
			}
		}
	}
	tx.Commit()

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "配置已保存"})
}
