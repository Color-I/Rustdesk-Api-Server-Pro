package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"raspro/internal/database"
	"raspro/internal/store"
)

// Index 首页信息、心跳、版本查询。
type Index struct {
	DB      *database.DB
	Async   *store.AsyncWriter
	AppVersion string
	// StartTime 用于 /api/sysinfo_ver 附加启动时间，触发客户端重新上报。
	StartTime string
}

// Handler 服务信息（客户端连通性探测）。
func (i *Index) Handler(c *gin.Context) {
	okJSON(c, "Rustdesk Api Server Pro")
}

// Version 返回服务版本号。
func (i *Index) Version(c *gin.Context) {
	okJSON(c, i.AppVersion)
}

type heartbeatForm struct {
	ID   string `json:"id"`
	UUID string `json:"uuid"`
	Ver  int    `json:"ver"`
}

// Heartbeat 设备心跳：更新在线时间。
// 30 秒内重复心跳直接返回，写库走异步队列，整体零阻塞。
func (i *Index) Heartbeat(c *gin.Context) {
	h := &heartbeatForm{}
	_ = c.ShouldBindJSON(h)
	if h.ID == "" {
		c.JSON(http.StatusOK, gin.H{})
		return
	}
	peer, err := i.DB.GetPeerByIDStr(h.ID)
	if err != nil || peer == nil {
		// 未知设备：响应携带 sysinfo 字段，客户端会强制重新上报系统信息（sync.rs:251），
		// 下一次循环即自动建档——服务器换库/清库后可自愈。
		c.JSON(http.StatusOK, gin.H{"sysinfo": gin.H{}})
		return
	}
	now := timeNow()
	if now-peer.LastOnline >= 30 {
		id := h.ID
		i.Async.Submit(func() { _ = i.DB.TouchPeerOnline(id, c.ClientIP(), now) })
	}
	c.JSON(http.StatusOK, gin.H{})
}
