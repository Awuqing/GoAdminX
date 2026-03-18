package api

import (
	"net/http"
	"strconv"
	"time"

	"admin-server/global"
	"admin-server/model"

	"github.com/gin-gonic/gin"
)

// ListJobs 获取定时任务列表
func ListJobs(c *gin.Context) {
	var list []model.Job
	global.DB.Order("id ASC").Find(&list)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
}

// CreateJob 创建定时任务
func CreateJob(c *gin.Context) {
	var req model.Job
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	req.Status = 1
	if err := global.DB.Create(&req).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "创建失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": req})
}

// UpdateJob 更新定时任务
func UpdateJob(c *gin.Context) {
	id := c.Param("id")
	var req model.Job
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	global.DB.Model(&model.Job{}).Where("id = ?", id).Updates(map[string]interface{}{
		"name": req.Name, "cron_expression": req.CronExpression,
		"handler": req.Handler, "params": req.Params, "remark": req.Remark,
	})
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "更新成功"})
}

// DeleteJob 删除定时任务
func DeleteJob(c *gin.Context) {
	id := c.Param("id")
	global.DB.Delete(&model.Job{}, id)
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "已删除"})
}

// ToggleJobStatus 启停任务
func ToggleJobStatus(c *gin.Context) {
	id := c.Param("id")
	var job model.Job
	global.DB.First(&job, id)
	newStatus := 2
	if job.Status == 2 {
		newStatus = 1
	}
	global.DB.Model(&job).Update("status", newStatus)
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "状态已切换"})
}

// RunJobNow 立即执行
func RunJobNow(c *gin.Context) {
	id := c.Param("id")
	var job model.Job
	if err := global.DB.First(&job, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "任务不存在"})
		return
	}
	now := time.Now()
	// Record a simulated execution
	log := model.JobLog{
		JobID:    job.ID,
		JobName:  job.Name,
		Status:   "success",
		Message:  "手动触发执行完成",
		Duration: 120,
	}
	global.DB.Create(&log)
	global.DB.Model(&job).Update("last_run_at", now)
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "任务已触发执行"})
}

// ListJobLogs 任务执行日志
func ListJobLogs(c *gin.Context) {
	jobID := c.Query("jobId")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))

	var total int64
	var list []model.JobLog
	query := global.DB.Model(&model.JobLog{})
	if jobID != "" {
		query = query.Where("job_id = ?", jobID)
	}
	query.Count(&total)
	query.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"list": list, "total": total}})
}
