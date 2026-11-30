package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"raspro/internal/database"
	"raspro/internal/model"
	"raspro/internal/store"
)

// Peer 系统信息上报。
type Peer struct {
	DB        *database.DB
	Async     *store.AsyncWriter
	Version   string
	StartTime string
}

type peerForm struct {
	Cpu      string `json:"cpu"`
	Hostname string `json:"hostname"`
	ID       string `json:"id"`
	Memory   string `json:"memory"`
	Os       string `json:"os"`
	Username string `json:"username"`
	Uuid     string `json:"uuid"`
	Version  string `json:"version"`
}

func toModelPeer(f *peerForm, uid uint) *model.Peer {
	return &model.Peer{
		PeerID:   f.ID,
		UUID:     f.Uuid,
		CPU:      f.Cpu,
		Hostname: f.Hostname,
		Memory:   f.Memory,
		Os:       f.Os,
		Username: f.Username,
		Version:  f.Version,
		UserID:   uid,
	}
}

// SysInfo 客户端提交系统信息：建档或更新。
// 逻辑全部投递异步队列，立即返回文本 "SYSINFO_UPDATED"（客户端约定响应）。
func (p *Peer) SysInfo(c *gin.Context) {
	f := &peerForm{}
	if err := c.ShouldBindJSON(f); err != nil || f.ID == "" {
		c.String(http.StatusOK, "SYSINFO_UPDATED")
		return
	}
	db := p.DB
	uuid, devID := f.Uuid, f.ID
	p.Async.Submit(func() {
		existing, err := db.GetPeerByIDStr(devID)
		uid := uint(0)
		if err == nil && existing != nil {
			uid = existing.UserID
		}
		if uid == 0 {
			uid = db.FindLatestUserIDByUuid(uuid, devID)
		}
		_ = db.UpsertPeer(toModelPeer(f, uid))
	})
	c.String(http.StatusOK, "SYSINFO_UPDATED")
}

// SysInfoVer 版本+启动时间，客户端据此决定是否重新上报系统信息。
func (p *Peer) SysInfoVer(c *gin.Context) {
	c.String(http.StatusOK, fmt.Sprintf("%s\n%s", p.Version, p.StartTime))
}
