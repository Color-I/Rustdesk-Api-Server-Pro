// Package server 组装路由：客户端 API + 管理后台 + 静态前端。
package server

import (
	"io/fs"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"raspro/internal/admin"
	"raspro/internal/api"
	"raspro/internal/config"
	"raspro/internal/database"
	"raspro/internal/middleware"
	"raspro/internal/store"
	"raspro/web"
)

// Deps 路由依赖集合。
type Deps struct {
	DB      *database.DB
	Cfg     *config.Config
	Async   *store.AsyncWriter
	Version string
	// OidcProviders OIDC 提供方名称（任务 17 填充）
	OidcProviders []string
}

// New 构建 gin engine。
func New(d Deps) *gin.Engine {
	if d.Cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}
	g := gin.New()
	g.Use(gin.Logger(), gin.Recovery(), middleware.CORS())

	db, cfg := d.DB, d.Cfg
	limiter := middleware.NewLoginLimiter(&cfg.Security)
	auth := &middleware.RustAuth{DB: db, Cfg: cfg, Async: d.Async}

	// ===== 客户端 API =====
	frg := g.Group("/api")
	idx := &api.Index{DB: db, Async: d.Async, AppVersion: d.Version, StartTime: startTimeStr}
	{
		frg.GET("/", idx.Handler)
		frg.GET("/version", idx.Version)
		frg.POST("/heartbeat", idx.Heartbeat)
	}
	lg := &api.Login{DB: db, Async: d.Async, Limiter: limiter, TokenDays: cfg.Security.TokenDays, OidcProviders: d.OidcProviders}
	{
		frg.GET("/login-options", lg.LoginOptions)
		frg.POST("/login-options", lg.LoginOptions) // 兼容新版客户端 POST 请求
		frg.POST("/login", lg.Handler)
	}
	RegisterOidcRoutes(frg, d)
	pe := &api.Peer{DB: db, Async: d.Async, Version: d.Version, StartTime: startTimeStr}
	{
		frg.POST("/sysinfo", pe.SysInfo)
		frg.POST("/sysinfo_ver", pe.SysInfoVer)
	}
	au := &api.Audit{DB: db, Async: d.Async}
	{
		frg.POST("/audit/conn", au.AuditConn)
		frg.POST("/audit/file", au.AuditFile)
	}

	// 以下路由需要 Bearer token
	sec := frg.Group("", auth.Handler())
	{
		ur := &api.User{DB: db}
		sec.GET("/user/info", ur.Info)
		sec.POST("/currentUser", ur.Info)
		sec.POST("/logout", lg.Logout)
		sec.GET("/users", ur.Users)
		sec.GET("/peers", ur.Peers)
		sec.GET("/device-group/accessible", ur.DeviceGroups)
	}
	wc := &api.WebClient{DB: db, Cfg: cfg, WebClientDir: "data/webclient"}
	sec2 := frg.Group("", auth.Handler())
	{
		sec2.POST("/server-config", wc.ServerConfig)
		sec2.POST("/server-config-v2", wc.ServerConfigV2)
	}
	wc.StaticMount(g)
	// 自建 web client 启动前的默认连接信息注入（路径放在 /webclient 之外，
	// 避免与 g.Static 的 catch-all 路由冲突）
	g.GET("/webclient-config.js", wc.ConfigScript)

	ab := &api.Ab{DB: db}
	{
		sec.GET("/ab", ab.List)
		sec.POST("/ab", ab.Sync)
		sec.POST("/ab/personal", ab.Personal)
		sec.POST("/ab/settings", ab.Settings)
		sec.POST("/ab/shared/profiles", ab.SharedProfiles)
		sec.POST("/ab/peers", ab.PeersList)
		sec.POST("/ab/tags/:guid", ab.Tags)
		sec.POST("/ab/peer/add/:guid", ab.PeerAdd)
		sec.DELETE("/ab/peer/:guid", ab.PeerDel)
		sec.PUT("/ab/peer/update/:guid", ab.PeerUpdate)
		sec.POST("/ab/tag/add/:guid", ab.TagAdd)
		sec.PUT("/ab/tag/rename/:guid", ab.TagRename)
		sec.PUT("/ab/tag/update/:guid", ab.TagUpdate)
		sec.DELETE("/ab/tag/:guid", ab.TagDel)
	}

	// ===== 管理后台 API =====
	adm := &admin.Admin{DB: db, Cfg: cfg, Async: d.Async, Limiter: limiter, Version: d.Version}
	g.GET("/admin/api/setup/status", adm.SetupStatus)
	g.POST("/api/forgot-password", adm.ForgotPassword)
	g.POST("/api/reset-password", adm.ResetPassword)
	g.POST("/api/register/send-code", adm.SendRegisterCode)
	g.POST("/api/register", adm.Register)
	g.POST("/admin/api/setup", adm.Setup)
	g.POST("/admin/api/login", adm.Login)
	as := g.Group("/admin/api", auth.Handler())
	{
		as.GET("/me", adm.Me)
		as.POST("/logout", adm.Logout)
		as.GET("/dashboard", adm.Dashboard)
		as.GET("/users", middleware.AdminAuth(), adm.Users)
		as.POST("/users", middleware.AdminAuth(), adm.CreateUser)
		as.PUT("/users/:id", middleware.AdminAuth(), adm.UpdateUser)
		as.DELETE("/users/:id", middleware.AdminAuth(), adm.DeleteUser)
		as.GET("/users/:id/peers", middleware.AdminAuth(), adm.UserPeers)
		as.GET("/peers", adm.Peers)
		as.PUT("/peers/:id/note", adm.UpdatePeerNote)
		as.PUT("/peers/:id/owner", middleware.AdminAuth(), adm.UpdatePeerOwner)
		as.PUT("/peers/:id/color", middleware.AdminAuth(), adm.SetPeerColor)
		as.DELETE("/peers/:id", middleware.AdminAuth(), adm.DeletePeer)
		as.POST("/users/batch", middleware.AdminAuth(), adm.BatchUsers)
		as.POST("/peers/batch", middleware.AdminAuth(), adm.BatchPeers)
		as.GET("/audit/conn", adm.AuditConns)
		as.GET("/audit/file", adm.AuditFiles)
		as.GET("/login-logs", adm.LoginLogs)
		as.GET("/settings", middleware.AdminAuth(), adm.GetSettings)
		as.PUT("/settings", middleware.AdminAuth(), adm.PutSettings)
		as.POST("/maintenance/clear-logs", middleware.AdminAuth(), adm.ClearLogs)
		as.POST("/maintenance/health-check", middleware.AdminAuth(), adm.HealthCheck)
		as.POST("/mail/test", middleware.AdminAuth(), adm.SendTestMail)
		as.GET("/stats/trend", adm.StatsTrend)
		as.GET("/stats/os-dist", adm.StatsOsDist)
		as.GET("/stats/conn-summary", adm.StatsConnSummary)
		as.GET("/stats/file-top", adm.StatsFileTop)
		as.GET("/stats/login-dist", adm.StatsLoginDist)
		as.GET("/stats/activities", adm.StatsActivities)
		as.GET("/stats/suspicious", adm.StatsSuspicious)
		as.GET("/stats/runtime", adm.ServerRuntime)
		as.GET("/ab/collections", middleware.AdminAuth(), adm.ListAbCollections)
		as.POST("/ab/collections", middleware.AdminAuth(), adm.CreateAbCollection)
		as.DELETE("/ab/collections/:id", middleware.AdminAuth(), adm.DeleteAbCollection)
		as.GET("/collections/:id/devices", middleware.AdminAuth(), adm.CollectionDevices)
		as.GET("/ab/collections/:id/rules", middleware.AdminAuth(), adm.ListAbRules)
		as.POST("/ab/collections/:id/rules", middleware.AdminAuth(), adm.CreateAbRule)
		as.DELETE("/ab/share-rules/:id", middleware.AdminAuth(), adm.DeleteAbRule)
		as.GET("/device-groups", middleware.AdminAuth(), adm.ListDeviceGroups)
		as.POST("/device-groups", middleware.AdminAuth(), adm.CreateDeviceGroup)
		as.PUT("/device-groups/:id", middleware.AdminAuth(), adm.RenameDeviceGroup)
		as.DELETE("/device-groups/:id", middleware.AdminAuth(), adm.DeleteDeviceGroup)
		as.PUT("/peers/:id/group", middleware.AdminAuth(), adm.SetPeerGroup)
	}

	// ===== 内嵌前端（全资源本地化，无任何 CDN） =====
	static(g)

	return g
}

// static 挂载内嵌前端；SPA history 路由回退到 index.html。
func static(g *gin.Engine) {
	sub, err := fs.Sub(web.Dist, "dist")
	if err != nil {
		return
	}
	fileServer := http.StripPrefix("/", http.FileServer(http.FS(sub)))
	g.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		// API 路径一律 JSON 404
		if strings.HasPrefix(path, "/api/") || strings.HasPrefix(path, "/admin/api/") {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		f, err := sub.Open(path[1:])
		if err == nil {
			f.Close()
			fileServer.ServeHTTP(c.Writer, c.Request)
			return
		}
		// SPA 回退
		index, err2 := fs.ReadFile(sub, "index.html")
		if err2 != nil {
			c.String(200, "Rustdesk Api Server Pro\n前端资源未构建：web/dist/index.html 缺失")
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", index)
	})
}

// startTimeStr 服务启动时间字符串。
var startTimeStr = initStartTimeStr()

func initStartTimeStr() string {
	return time.Now().Format("2006-01-02 15:04:05")
}
