package api

import (
	"fmt"
	"net/http"
	"sync"

	"admin-server/global"
	"admin-server/model"

	"github.com/gin-gonic/gin"
)

// SSE 客户端管理
var (
	sseClients  = make(map[uint][]chan string)
	sseMu       sync.RWMutex
)

// SSENotifications SSE 长连接端点，推送实时通知
func SSENotifications(c *gin.Context) {
	userID, _ := c.Get("userID")
	uid := userID.(uint)

	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "不支持 SSE"})
		return
	}

	ch := make(chan string, 16)

	sseMu.Lock()
	sseClients[uid] = append(sseClients[uid], ch)
	sseMu.Unlock()

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("Access-Control-Allow-Origin", "*")

	// 立即发送一次未读数
	var unread int64
	global.DB.Model(&model.Notification{}).Where("(receiver_id = ? OR receiver_id = 0) AND is_read = ?", uid, false).Count(&unread)
	fmt.Fprintf(c.Writer, "data: {\"unread\":%d}\n\n", unread)
	flusher.Flush()

	ctx := c.Request.Context()
	for {
		select {
		case msg := <-ch:
			fmt.Fprintf(c.Writer, "data: %s\n\n", msg)
			flusher.Flush()
		case <-ctx.Done():
			sseMu.Lock()
			clients := sseClients[uid]
			for i, cc := range clients {
				if cc == ch {
					sseClients[uid] = append(clients[:i], clients[i+1:]...)
					break
				}
			}
			sseMu.Unlock()
			close(ch)
			return
		}
	}
}

// PushToUser 向指定用户推送 SSE 消息
func PushToUser(uid uint, msg string) {
	sseMu.RLock()
	defer sseMu.RUnlock()
	for _, ch := range sseClients[uid] {
		select {
		case ch <- msg:
		default:
		}
	}
}

// PushToAll 向所有在线用户推送 SSE 消息
func PushToAll(msg string) {
	sseMu.RLock()
	defer sseMu.RUnlock()
	for _, chs := range sseClients {
		for _, ch := range chs {
			select {
			case ch <- msg:
			default:
			}
		}
	}
}
