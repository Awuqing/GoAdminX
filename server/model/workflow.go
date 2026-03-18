package model

import "time"

// Workflow 流程定义
type Workflow struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" gorm:"size:128;not null"`
	Description string    `json:"description" gorm:"size:500"`
	StepsJSON   string    `json:"stepsJson" gorm:"type:text;comment:流程步骤定义JSON"`
	Status      int       `json:"status" gorm:"default:1;comment:1=启用,2=停用"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func (Workflow) TableName() string {
	return "sys_workflows"
}

// WorkflowInstance 流程实例
type WorkflowInstance struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	WorkflowID  uint      `json:"workflowId" gorm:"index"`
	Title       string    `json:"title" gorm:"size:255;not null"`
	InitiatorID uint      `json:"initiatorId" gorm:"index"`
	CurrentStep int       `json:"currentStep" gorm:"default:0"`
	Status      string    `json:"status" gorm:"size:32;default:pending;comment:pending/approved/rejected/cancelled"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func (WorkflowInstance) TableName() string {
	return "sys_workflow_instances"
}

// WorkflowRecord 审批记录
type WorkflowRecord struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	InstanceID uint      `json:"instanceId" gorm:"index"`
	Step       int       `json:"step"`
	ApproverID uint      `json:"approverId"`
	Action     string    `json:"action" gorm:"size:32;comment:approve/reject"`
	Comment    string    `json:"comment" gorm:"type:text"`
	CreatedAt  time.Time `json:"createdAt"`
}

func (WorkflowRecord) TableName() string {
	return "sys_workflow_records"
}
