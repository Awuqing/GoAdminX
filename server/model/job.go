package model

import "time"

// Job 定时任务
type Job struct {
	ID             uint       `json:"id" gorm:"primaryKey"`
	Name           string     `json:"name" gorm:"size:128;not null"`
	CronExpression string     `json:"cronExpression" gorm:"size:64;not null"`
	Handler        string     `json:"handler" gorm:"size:128;not null;comment:任务处理器标识"`
	Params         string     `json:"params" gorm:"type:text;comment:任务参数JSON"`
	Status         int        `json:"status" gorm:"default:1;comment:1=运行中,2=已暂停"`
	Remark         string     `json:"remark" gorm:"size:500"`
	LastRunAt      *time.Time `json:"lastRunAt"`
	NextRunAt      *time.Time `json:"nextRunAt"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
}

func (Job) TableName() string {
	return "sys_jobs"
}

// JobLog 任务执行日志
type JobLog struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	JobID     uint      `json:"jobId" gorm:"index"`
	JobName   string    `json:"jobName" gorm:"size:128"`
	Status    string    `json:"status" gorm:"size:16;comment:success/error"`
	Message   string    `json:"message" gorm:"type:text"`
	Duration  int64     `json:"duration" gorm:"comment:耗时ms"`
	CreatedAt time.Time `json:"createdAt"`
}

func (JobLog) TableName() string {
	return "sys_job_logs"
}
