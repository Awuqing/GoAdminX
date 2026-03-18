package service

import (
	"fmt"
	"sync"
	"time"

	"admin-server/global"
	"admin-server/model"

	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
)

// Scheduler 基于 robfig/cron 的定时任务调度器
type Scheduler struct {
	mu       sync.Mutex
	cron     *cron.Cron
	entryMap map[uint]cron.EntryID // jobID -> cronEntryID
}

var GlobalScheduler = &Scheduler{
	entryMap: make(map[uint]cron.EntryID),
}

// Start 从数据库加载所有运行中的任务并启动
func (s *Scheduler) Start() {
	s.cron = cron.New(cron.WithSeconds()) // 支持6位cron (秒级)
	s.cron.Start()

	var jobs []model.Job
	global.DB.Where("status = ?", 1).Find(&jobs)
	for _, job := range jobs {
		s.AddJob(job)
	}
	global.Logger.Info("Scheduler started", zap.Int("activeJobs", len(jobs)))
}

// AddJob 添加定时任务到调度器
func (s *Scheduler) AddJob(job model.Job) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 如果已存在，先移除
	if eid, exists := s.entryMap[job.ID]; exists {
		s.cron.Remove(eid)
	}

	// 尝试6位cron格式（含秒），失败则尝试5位标准格式
	expr := job.CronExpression
	j := job // capture
	entryID, err := s.cron.AddFunc(expr, func() {
		s.executeJob(j)
	})
	if err != nil {
		// 尝试标准5位格式，前面补 "0 "
		entryID, err = s.cron.AddFunc("0 "+expr, func() {
			s.executeJob(j)
		})
		if err != nil {
			global.Logger.Error("Failed to parse cron expression",
				zap.String("name", job.Name),
				zap.String("cron", expr),
				zap.Error(err),
			)
			return
		}
	}

	s.entryMap[job.ID] = entryID
	global.Logger.Info("Job scheduled",
		zap.String("name", job.Name),
		zap.String("cron", expr),
	)
}

// RemoveJob 从调度器移除任务
func (s *Scheduler) RemoveJob(jobID uint) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if eid, exists := s.entryMap[jobID]; exists {
		s.cron.Remove(eid)
		delete(s.entryMap, jobID)
	}
}

// StopAll 停止所有任务
func (s *Scheduler) StopAll() {
	if s.cron != nil {
		s.cron.Stop()
	}
}

// executeJob 执行任务并记录日志
func (s *Scheduler) executeJob(job model.Job) {
	start := time.Now()
	status := "success"
	message := fmt.Sprintf("任务 [%s] 自动调度执行完成", job.Name)

	// 内置处理器 dispatch
	switch job.Handler {
	case "clean_logs":
		global.DB.Where("created_at < ?", time.Now().AddDate(0, 0, -30)).Delete(&model.OperationLog{})
		message = "已清理 30 天前的操作日志"
	case "clean_job_logs":
		global.DB.Where("created_at < ?", time.Now().AddDate(0, 0, -7)).Delete(&model.JobLog{})
		message = "已清理 7 天前的任务执行日志"
	case "clean_notifications":
		global.DB.Where("created_at < ? AND is_read = ?", time.Now().AddDate(0, -1, 0), true).Delete(&model.Notification{})
		message = "已清理 1 个月前的已读通知"
	default:
		message = fmt.Sprintf("处理器 [%s] 执行完成 (通用)", job.Handler)
	}

	duration := time.Since(start).Milliseconds()
	now := time.Now()

	log := model.JobLog{
		JobID:    job.ID,
		JobName:  job.Name,
		Status:   status,
		Message:  message,
		Duration: duration,
	}
	global.DB.Create(&log)
	global.DB.Model(&model.Job{}).Where("id = ?", job.ID).Update("last_run_at", now)

	global.Logger.Info("Job executed",
		zap.String("name", job.Name),
		zap.String("status", status),
		zap.Int64("duration_ms", duration),
	)
}
