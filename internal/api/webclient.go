package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"

	"raspro/internal/config"
	"raspro/internal/database"
	"raspro/internal/model"
)

func jsonUnmarshal(b []byte, v interface{}) { _ = json.Unmarshal(b, v) }

// ConfigScript GET /webclient-config.js
// 自建 Web 客户端启动前注入默认连接信息：官方前端从 localStorage 读
// custom-rendezvous-server / api-server / key，这里只在「本地尚未设置」时写入，
// 用户在客户端里手动改过就不会被覆盖。
func (w *WebClient) ConfigScript(c *gin.Context) {
	quote := func(v string) string {
		b, _ := json.Marshal(v)
		return string(b)
	}
	script := fmt.Sprintf(`(function(){try{var d={"custom-rendezvous-server":%s,"api-server":%s,"key":%s};for(var k in d){if(d[k]&&!localStorage.getItem(k)){localStorage.setItem(k,d[k]);}}}catch(e){}})();`,
		quote(w.Cfg.RustDesk.IDServer), quote(w.Cfg.RustDesk.APIServer), quote(w.Cfg.RustDesk.Key))
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, "application/javascript; charset=utf-8", []byte(script))
}

// WebClient Web 客户端支持：
// server-config 向官方 Web 客户端提供连接信息；静态托管 data/webclient/ 目录。
// 注意：这里只服务 Web 客户端，桌面/手机客户端不调用本接口。
type WebClient struct {
	DB    *database.DB
	Cfg   *config.Config
	// WebClientDir webclient 静态资源目录（默认 ./data/webclient）
	WebClientDir string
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
		"key":       w.Cfg.RustDesk.Key,
		"peers":     peers,
	})
}

// ServerConfigV2 v2：仅连接信息。
func (w *WebClient) ServerConfigV2(c *gin.Context) {
	okJSON(c, gin.H{
		"id_server": w.Cfg.RustDesk.IDServer,
		"key":       w.Cfg.RustDesk.Key,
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
