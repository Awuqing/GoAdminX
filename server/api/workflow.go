package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"admin-server/global"
	"admin-server/model"

	"github.com/gin-gonic/gin"
)

// ListWorkflows 获取流程定义列表
func ListWorkflows(c *gin.Context) {
	var list []model.Workflow
	global.DB.Order("id ASC").Find(&list)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
}

// CreateWorkflow 创建流程定义
func CreateWorkflow(c *gin.Context) {
	var req model.Workflow
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	if err := global.DB.Create(&req).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "创建失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": req})
}

// UpdateWorkflow 更新流程定义
func UpdateWorkflow(c *gin.Context) {
	id := c.Param("id")
	var req model.Workflow
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	global.DB.Model(&model.Workflow{}).Where("id = ?", id).Updates(map[string]interface{}{
		"name": req.Name, "description": req.Description, "steps_json": req.StepsJSON, "status": req.Status,
	})
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "更新成功"})
}

// DeleteWorkflow 删除流程定义
func DeleteWorkflow(c *gin.Context) {
	id := c.Param("id")
	global.DB.Delete(&model.Workflow{}, id)
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "已删除"})
}

// ListWorkflowInstances 流程实例列表
func ListWorkflowInstances(c *gin.Context) {
	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))

	var total int64
	var list []model.WorkflowInstance
	query := global.DB.Model(&model.WorkflowInstance{})
	if status != "" {
		query = query.Where("status = ?", status)
	}
	query.Count(&total)
	query.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"list": list, "total": total}})
}

// StartWorkflow 发起审批流程
func StartWorkflow(c *gin.Context) {
	var req struct {
		WorkflowID uint   `json:"workflowId"`
		Title      string `json:"title"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	userID, _ := c.Get("userID")
	instance := model.WorkflowInstance{
		WorkflowID:  req.WorkflowID,
		Title:       req.Title,
		InitiatorID: userID.(uint),
		CurrentStep: 1,
		Status:      "pending",
	}
	if err := global.DB.Create(&instance).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "发起失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": instance})
}

// ApproveInstance 审批通过/驳回
func ApproveInstance(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Action  string `json:"action"` // approve / reject
		Comment string `json:"comment"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	userID, _ := c.Get("userID")

	var instance model.WorkflowInstance
	if err := global.DB.First(&instance, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "实例不存在"})
		return
	}

	// 记录审批
	record := model.WorkflowRecord{
		InstanceID: instance.ID,
		Step:       instance.CurrentStep,
		ApproverID: userID.(uint),
		Action:     req.Action,
		Comment:    req.Comment,
	}
	global.DB.Create(&record)

	// 计算总步骤数
	var workflow model.Workflow
	global.DB.First(&workflow, instance.WorkflowID)
	var steps []interface{}
	json.Unmarshal([]byte(workflow.StepsJSON), &steps)
	totalSteps := len(steps)

	if req.Action == "reject" {
		global.DB.Model(&instance).Update("status", "rejected")
	} else if instance.CurrentStep >= totalSteps {
		global.DB.Model(&instance).Update("status", "approved")
	} else {
		global.DB.Model(&instance).Update("current_step", instance.CurrentStep+1)
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "审批操作完成"})
}

// GetInstanceRecords 获取审批记录
func GetInstanceRecords(c *gin.Context) {
	id := c.Param("id")
	var records []model.WorkflowRecord
	global.DB.Where("instance_id = ?", id).Order("created_at ASC").Find(&records)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": records})
}

// GetMyTodos 获取我的待办
func GetMyTodos(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))

	var total int64
	var list []model.WorkflowInstance
	query := global.DB.Where("status = ?", "pending")
	query.Model(&model.WorkflowInstance{}).Count(&total)
	query.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"list": list, "total": total}})
}
