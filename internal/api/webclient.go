package api

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"

	"raspro/internal/config"
	"raspro/internal/database"
	"raspro/internal/model"
)

func jsonUnmarshal(b []byte, v interface{}) { _ = json.Unmarshal(b, v) }

// WebClient Web 客户端支持：
// server-config 向官方 Web 客户端提供连接信息；静态托管 data/webclient/ 目录。
// 注意：这里只服务 Web 客户端，桌面/手机客户端不调用本接口。
type WebClient struct {
	DB    *database.DB
	Cfg   *config.Config
	// WebClientDir webclient 静态资源目录（默认 ./data/webclient）
	WebClientDir string
}

// deliveredKey 返回给 Web 客户端的公钥。
// DeliverKey 关闭时返回空串：Web 客户端拿不到 key，登录后不会触发 secure_tcp
// 安全握手，规避开源版 hbbs 上的「Failed to secure tcp」。
func (w *WebClient) deliveredKey() string {
	if !w.Cfg.RustDesk.DeliverKey {
		return ""
	}
	return w.Cfg.RustDesk.Key
}

// ServerConfig v1：连接信息 + 个人地址簿 peers。
func (w *WebClient) ServerConfig(c *gin.Context) {
	u := c.MustGet("curUser").(*model.User)
	abs, _ := w.DB.ListAddressBooks(u.ID, 0)
	peers := map[string]gin.H{}
	for _, ab := range abs {
		var tags []interface{}
		jsonUnmarshal([]byte(ab.Tags), &tags)
		peers[ab.PeerID] = gin.H{
			"username": ab.Username, "hostname": ab.Hostname, "platform": ab.Platform,
			"alias": ab.Alias, "tags": tags, "password": ab.Password,
		}
	}
	okJSON(c, gin.H{
		"id_server": w.Cfg.RustDesk.IDServer,
		"key":       w.deliveredKey(),
		"peers":     peers,
	})
}

// ServerConfigV2 v2：仅连接信息。
func (w *WebClient) ServerConfigV2(c *gin.Context) {
	okJSON(c, gin.H{
		"id_server": w.Cfg.RustDesk.IDServer,
		"key":       w.deliveredKey(),
	})
}

// DirExists 判断 webclient 目录是否存在资源。
func (w *WebClient) DirExists() bool {
	if w.WebClientDir == "" {
		return false
	}
	st, err := os.Stat(w.WebClientDir)
	return err == nil && st.IsDir()
}

// StaticMount 把 data/webclient 挂载到 /webclient/（存在才挂）。
func (w *WebClient) StaticMount(g *gin.Engine) {
	if !w.DirExists() {
		return
	}
	dir := filepath.Clean(w.WebClientDir)
	g.Static("/webclient", dir)
}
