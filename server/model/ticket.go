package model

import (
	"time"

	"gorm.io/gorm"
)

// Ticket 工单
type Ticket struct {
	ID         uint           `json:"id" gorm:"primaryKey"`
	Title      string         `json:"title" gorm:"size:255;not null"`
	Content    string         `json:"content" gorm:"type:text"`
	Category   string         `json:"category" gorm:"size:64;comment:bug/feature/support"`
	Priority   string         `json:"priority" gorm:"size:16;default:medium;comment:low/medium/high/urgent"`
	Status     string         `json:"status" gorm:"size:32;default:open;comment:open/in_progress/resolved/closed"`
	CreatorID  uint           `json:"creatorId" gorm:"index"`
	AssigneeID uint           `json:"assigneeId" gorm:"index;default:0"`
	CreatedAt  time.Time      `json:"createdAt"`
	UpdatedAt  time.Time      `json:"updatedAt"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`
}

func (Ticket) TableName() string {
	return "biz_tickets"
}

// TicketComment 工单评论
type TicketComment struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	TicketID  uint      `json:"ticketId" gorm:"index"`
	UserID    uint      `json:"userId"`
	Username  string    `json:"username" gorm:"size:64"`
	Content   string    `json:"content" gorm:"type:text;not null"`
	CreatedAt time.Time `json:"createdAt"`
}

func (TicketComment) TableName() string {
	return "biz_ticket_comments"
}
