package model

import "time"

// Notification 系统通知/消息
type Notification struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	Title      string    `json:"title" gorm:"size:255;not null"`
	Content    string    `json:"content" gorm:"type:text"`
	Type       string    `json:"type" gorm:"size:32;default:system;comment:system/personal/todo"` // system=公告, personal=私信, todo=待办
	SenderID   uint      `json:"senderId" gorm:"default:0;comment:0=系统发送"`
	ReceiverID uint      `json:"receiverId" gorm:"index;comment:0=全体广播"`
	IsRead     bool      `json:"isRead" gorm:"default:false"`
	CreatedAt  time.Time `json:"createdAt"`
}

func (Notification) TableName() string {
	return "sys_notifications"
}
