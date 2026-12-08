// Package admin 实现管理后台 REST API（供内嵌 Vue 前端调用）。
// 首次使用走安装向导：users 表为空时允许创建管理员。
package admin

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"raspro/internal/config"
	"raspro/internal/database"
	"raspro/internal/middleware"
	"raspro/internal/model"
	"raspro/internal/store"
)

type Admin struct {
	DB      *database.DB
	Cfg     *config.Config
	Async   *store.AsyncWriter
	Limiter *middleware.Limiter
	Version  string
}

func errJSON(c *gin.Context, code int, msg string) {
	c.JSON(code, gin.H{"error": msg})
}

func okData(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, gin.H{"data": data})
}

// ---- 安装向导 ----

// SetupStatus GET /admin/api/setup/status
func (a *Admin) SetupStatus(c *gin.Context) {
	n, err := a.DB.CountUsers()
	if err != nil {
		errJSON(c, 500, "system error")
		return
	}
	okData(c, gin.H{"initialized": n > 0})
}

// Setup POST /admin/api/setup —— 仅空库可调用，创建第一个管理员。
func (a *Admin) Setup(c *gin.Context) {
	n, err := a.DB.CountUsers()
	if err != nil {
		errJSON(c, 500, "system error")
		return
	}
	if n > 0 {
		errJSON(c, http.StatusForbidden, "already initialized")
		return
	}
	f := &struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil || len(f.Username) < 2 || len(f.Password) < 6 {
		errJSON(c, 400, "username >= 2 chars, password >= 6 chars")
		return
	}
	hash, err := database.HashPassword(f.Password)
	if err != nil {
		errJSON(c, 500, "system error")
		return
	}
	u := &model.User{Username: f.Username, Status: 1, IsAdmin: 1}
	if err := a.DB.CreateUser(u, hash); err != nil {
		errJSON(c, 500, "create admin failed: "+err.Error())
		return
	}
	token := database.NewToken()
	_ = a.DB.CreateToken(token, u.ID, c.ClientIP(), 3, a.Cfg.Security.TokenDays)
	okData(c, gin.H{"token": token, "user": gin.H{"id": u.ID, "username": u.Username, "is_admin": true}})
}

// ---- 登录 ----

// Login POST /admin/api/login
func (a *Admin) Login(c *gin.Context) {
	ip := c.ClientIP()
	f := &struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil {
		errJSON(c, 400, "params error")
		return
	}
	if !a.Limiter.Allow(ip) {
		errJSON(c, 429, "too many attempts, try later")
		return
	}
	u, err := a.DB.GetUserByName(f.Username)
	if err != nil {
		errJSON(c, 500, "system error")
		return
	}
	if u == nil || !database.CheckPassword(u.Password, f.Password) {
		a.Limiter.RecordFail(ip)
		errJSON(c, 400, "用户名或密码错误")
		return
	}
	if u.Status != 1 {
		errJSON(c, 403, "账号已被禁用")
		return
	}
	a.Limiter.ClearFail(ip)
	token := database.NewToken()
	if err := a.DB.CreateToken(token, u.ID, ip, 3, a.Cfg.Security.TokenDays); err != nil {
		errJSON(c, 500, "system error")
		return
	}
	okData(c, gin.H{
		"token": token,
		"user":  gin.H{"id": u.ID, "username": u.Username, "email": u.Email, "is_admin": u.IsAdmin == 1},
	})
}

// Me GET /admin/api/me
func (a *Admin) Me(c *gin.Context) {
	u := c.MustGet("curUser").(*model.User)
	okData(c, gin.H{"id": u.ID, "username": u.Username, "email": u.Email,
		"is_admin": u.IsAdmin == 1, "created_at": u.CreatedAt})
}

// Logout POST /admin/api/logout
func (a *Admin) Logout(c *gin.Context) {
	if token, ok := c.Get("token"); ok {
		if s, ok2 := token.(string); ok2 {
			_ = a.DB.DeleteToken(s)
		}
	}
	okData(c, nil)
}

// ---- 仪表盘 ----

// Dashboard GET /admin/api/dashboard
func (a *Admin) Dashboard(c *gin.Context) {
	nUsers, _ := a.DB.CountUsers()
	nPeers, _ := a.DB.CountPeers()
	nOnline, _ := a.DB.CountOnlinePeers()
	nConn, _ := a.DB.CountTodayAuditConns()
	nTodayLogin, _ := a.DB.CountTodayLogins()
	okData(c, gin.H{
		"users":       nUsers,
		"peers":       nPeers,
		"online":      nOnline,
		"today_conns": nConn,
		"today_logins": nTodayLogin,
		"version":     a.CfgVersion(),
		"server":      a.Cfg.RustDesk,
	})
}

// ---- 用户管理 ----

// Users GET /admin/api/users
func (a *Admin) Users(c *gin.Context) {
	page := atoiOr(c.DefaultQuery("page", "1"), 1)
	size := atoiOr(c.DefaultQuery("page_size", "20"), 20)
	keyword := c.Query("keyword")
	users, total, err := a.DB.SearchUsers(page, size, keyword)
	if err != nil {
		errJSON(c, 500, "system error")
		return
	}
	counts, _ := a.DB.CountPeersByUserIDs()
	type row struct {
		ID        uint   `json:"id"`
		Username  string `json:"username"`
		Email     string `json:"email"`
		Note      string `json:"note"`
		Status    int    `json:"status"`
		IsAdmin   bool   `json:"is_admin"`
		PeerCount int    `json:"peer_count"`
		CreatedAt int64  `json:"created_at"`
	}
	data := make([]row, 0, len(users))
	for _, u := range users {
		data = append(data, row{u.ID, u.Username, u.Email, u.Note, u.Status, u.IsAdmin == 1, counts[u.ID], u.CreatedAt})
	}
	okData(c, gin.H{"total": total, "list": data})
}

// CreateUser POST /admin/api/users
func (a *Admin) CreateUser(c *gin.Context) {
	f := &struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Email    string `json:"email"`
		Note     string `json:"note"`
		IsAdmin  bool   `json:"is_admin"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil || len(f.Username) < 2 || len(f.Password) < 6 {
		errJSON(c, 400, "用户名≥2字符，密码≥6字符")
		return
	}
	if u, _ := a.DB.GetUserByName(f.Username); u != nil {
		errJSON(c, 400, "用户名已存在")
		return
	}
	hash, err := database.HashPassword(f.Password)
	if err != nil {
		errJSON(c, 500, "system error")
		return
	}
	ai := 0
	if f.IsAdmin {
		ai = 1
	}
	u := &model.User{Username: f.Username, Email: f.Email, Note: f.Note, Status: 1, IsAdmin: ai}
	if err := a.DB.CreateUser(u, hash); err != nil {
		errJSON(c, 500, "create failed: "+err.Error())
		return
	}
	okData(c, gin.H{"id": u.ID})
}

// UpdateUser PUT /admin/api/users/:id —— 支持改资料/启停/重置密码。
func (a *Admin) UpdateUser(c *gin.Context) {
	id := uint(atoiOr(c.Param("id"), 0))
	u, err := a.DB.GetUserByID(id)
	if err != nil || u == nil {
		errJSON(c, 404, "user not found")
		return
	}
	f := &struct {
		Email    *string `json:"email"`
		Note     *string `json:"note"`
		Status   *int    `json:"status"`
		Password *string `json:"password"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil {
		errJSON(c, 400, "params error")
		return
	}
	if f.Email != nil {
		u.Email = *f.Email
	}
	if f.Note != nil {
		u.Note = *f.Note
	}
	if f.Status != nil {
		u.Status = *f.Status
	}
	if err := a.DB.UpdateUserProfile(u); err != nil {
		errJSON(c, 500, "update failed")
		return
	}
	if f.Password != nil && *f.Password != "" {
		if len(*f.Password) < 6 {
			errJSON(c, 400, "密码≥6字符")
			return
		}
		hash, err := database.HashPassword(*f.Password)
		if err != nil {
			errJSON(c, 500, "system error")
			return
		}
		if err := a.DB.UpdateUserPassword(id, hash); err != nil {
			errJSON(c, 500, "update failed")
			return
		}
		// 改密后撤销全部旧 token
		_ = a.DB.DeleteTokensByUser(id)
	}
	okData(c, nil)
}

// DeleteUser DELETE /admin/api/users/:id
func (a *Admin) DeleteUser(c *gin.Context) {
	cur := c.MustGet("curUser").(*model.User)
	id := uint(atoiOr(c.Param("id"), 0))
	if cur.ID == id {
		errJSON(c, 400, "不能删除自己")
		return
	}
	if err := a.DB.DeleteUser(id); err != nil {
		errJSON(c, 500, "delete failed")
		return
	}
	okData(c, nil)
}

// ---- 设备管理 ----

// Peers GET /admin/api/peers
func (a *Admin) Peers(c *gin.Context) {
	page := atoiOr(c.DefaultQuery("page", "1"), 1)
	size := atoiOr(c.DefaultQuery("page_size", "20"), 20)
	keyword := c.Query("keyword")
	filterUser := uint(atoiOr(c.Query("user_id"), 0))
	filterGroup := uint(atoiOr(c.Query("group_id"), 0))
	var filterOnline *int
	if s := c.Query("online"); s == "1" || s == "0" {
		v := atoiOr(s, 0)
		filterOnline = &v
	}
	peers, total, err := a.DB.SearchPeers(page, size, keyword, filterUser, filterGroup, filterOnline)
	if err != nil {
		errJSON(c, 500, "system error")
		return
	}
	okData(c, gin.H{"total": total, "list": peers})
}

// UpdatePeerNote PUT /admin/api/peers/:id/note（:id 为 RustDesk 设备 ID 字符串）
func (a *Admin) UpdatePeerNote(c *gin.Context) {
	f := &struct {
		Note string `json:"note"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil {
		errJSON(c, 400, "params error")
		return
	}
	if err := a.DB.UpdatePeerNote(c.Param("id"), f.Note); err != nil {
		errJSON(c, 500, "update failed")
		return
	}
	okData(c, nil)
}

// DeletePeer DELETE /admin/api/peers/:id（:id 为 RustDesk 设备 ID 字符串）
func (a *Admin) DeletePeer(c *gin.Context) {
	if err := a.DB.DeletePeer(c.Param("id")); err != nil {
		errJSON(c, 500, "delete failed")
		return
	}
	okData(c, nil)
}

// UserPeers GET /admin/api/users/:id/peers —— 列出指定用户名下的设备。
func (a *Admin) UserPeers(c *gin.Context) {
	uid := uint(atoiOr(c.Param("id"), 0))
	list, err := a.DB.ListPeersByOwner(uid)
	if err != nil {
		errJSON(c, 500, "system error")
		return
	}
	okData(c, gin.H{"list": list})
}

// UpdatePeerOwner PUT /admin/api/peers/:id/owner {user_id}（:id 为设备 ID 字符串，user_id=0 解绑）
func (a *Admin) UpdatePeerOwner(c *gin.Context) {
	f := &struct {
		UserID uint `json:"user_id"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil {
		errJSON(c, 400, "params error")
		return
	}
	if f.UserID != 0 {
		u, err := a.DB.GetUserByID(f.UserID)
		if err != nil || u == nil {
			errJSON(c, 400, "用户不存在")
			return
		}
	}
	if err := a.DB.UpdatePeerOwner(c.Param("id"), f.UserID); err != nil {
		errJSON(c, 500, "update failed")
		return
	}
	okData(c, nil)
}

// ---- 审计与日志 ----

// AuditConns GET /admin/api/audit/conn
func (a *Admin) AuditConns(c *gin.Context) {
	page := atoiOr(c.DefaultQuery("page", "1"), 1)
	size := atoiOr(c.DefaultQuery("page_size", "20"), 20)
	keyword := c.Query("keyword")
	dateFrom := int64(atoiOr(c.Query("date_from"), 0))
	dateTo := int64(atoiOr(c.Query("date_to"), 0))
	list, total, err := a.DB.SearchAuditConns(page, size, keyword, dateFrom, dateTo)
	if err != nil {
		errJSON(c, 500, "system error")
		return
	}
	okData(c, gin.H{"total": total, "list": list})
}

// AuditFiles GET /admin/api/audit/file
func (a *Admin) AuditFiles(c *gin.Context) {
	page := atoiOr(c.DefaultQuery("page", "1"), 1)
	size := atoiOr(c.DefaultQuery("page_size", "20"), 20)
	keyword := c.Query("keyword")
	dateFrom := int64(atoiOr(c.Query("date_from"), 0))
	dateTo := int64(atoiOr(c.Query("date_to"), 0))
	list, total, err := a.DB.SearchAuditFiles(page, size, keyword, dateFrom, dateTo)
	if err != nil {
		errJSON(c, 500, "system error")
		return
	}
	okData(c, gin.H{"total": total, "list": list})
}

// LoginLogs GET /admin/api/login-logs
func (a *Admin) LoginLogs(c *gin.Context) {
	page := atoiOr(c.DefaultQuery("page", "1"), 1)
	size := atoiOr(c.DefaultQuery("page_size", "20"), 20)
	keyword := c.Query("keyword")
	userID := uint(atoiOr(c.Query("user_id"), 0))
	dateFrom := int64(atoiOr(c.Query("date_from"), 0))
	dateTo := int64(atoiOr(c.Query("date_to"), 0))
	list, total, err := a.DB.ListLoginLogs(page, size, keyword, userID, dateFrom, dateTo)
	if err != nil {
		errJSON(c, 500, "system error")
		return
	}
	okData(c, gin.H{"total": total, "list": list})
}

// ---- 服务器配置 ----

// passMask smtp_pass 已设置时的掩码回显值；提交该值视为「不修改」。
const passMask = "********"

// GetSettings GET /admin/api/settings
func (a *Admin) GetSettings(c *gin.Context) {
	ret, _ := a.DB.GetSetting("retention_days")
	reg, _ := a.DB.GetSetting("enable_registration")
	smtp := map[string]string{}
	for _, k := range []string{"smtp_host", "smtp_port", "smtp_user", "smtp_from", "smtp_ssl"} {
		v, _ := a.DB.GetSetting(k)
		smtp[k] = v
	}
	// 密码不回传明文：已设置时回掩码，前端提交掩码值视为不修改
	if p, _ := a.DB.GetSetting("smtp_pass"); p != "" {
		smtp["smtp_pass"] = passMask
	}
	okData(c, gin.H{
		"rustdesk":           a.Cfg.RustDesk,
		"retention_days":     ret,
		"enable_registration": reg == "1",
		"smtp":               smtp,
	})
}

// PutSettings PUT /admin/api/settings —— 写入 settings 表并热更新内存。
func (a *Admin) PutSettings(c *gin.Context) {
	f := &struct {
		IDServer           string            `json:"id_server"`
		RelayServer        string            `json:"relay_server"`
		APIServer          string            `json:"api_server"`
		Key                string            `json:"key"`
		RetentionDays      string            `json:"retention_days"`
		EnableRegistration bool              `json:"enable_registration"`
		SMTP               map[string]string `json:"smtp"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil {
		errJSON(c, 400, "params error")
		return
	}
	pairs := map[string]string{
		"id_server": f.IDServer, "relay_server": f.RelayServer,
		"api_server": f.APIServer, "key": f.Key,
		"retention_days": f.RetentionDays,
	}
	for k, v := range pairs {
		if err := a.DB.SetSetting(k, v); err != nil {
			errJSON(c, 500, "save failed")
			return
		}
	}
	a.Cfg.RustDesk.IDServer = f.IDServer
	a.Cfg.RustDesk.RelayServer = f.RelayServer
	a.Cfg.RustDesk.APIServer = f.APIServer
	a.Cfg.RustDesk.Key = f.Key
	if f.EnableRegistration {
		_ = a.DB.SetSetting("enable_registration", "1")
	} else {
		_ = a.DB.SetSetting("enable_registration", "0")
	}
	for _, k := range []string{"smtp_host", "smtp_port", "smtp_user", "smtp_from"} {
		_ = a.DB.SetSetting(k, f.SMTP[k])
	}
	// ssl 开关仅在前端明确携带时才覆盖（避免旧值被清空）
	if v, ok := f.SMTP["smtp_ssl"]; ok && v != "" {
		_ = a.DB.SetSetting("smtp_ssl", v)
	}
	// 密码：掩码值或空 = 保持不变
	if v, ok := f.SMTP["smtp_pass"]; ok && v != "" && v != passMask {
		_ = a.DB.SetSetting("smtp_pass", v)
	}
	okData(c, gin.H{"rustdesk": a.Cfg.RustDesk})
}

func atoiOr(s string, def int) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return v
}

// ClearLogs POST /admin/api/maintenance/clear-logs {scope: conn|file|logins}
func (a *Admin) ClearLogs(c *gin.Context) {
	f := &struct {
		Scope string `json:"scope"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil {
		errJSON(c, 400, "params error")
		return
	}
	if err := a.DB.ClearLogs(f.Scope); err != nil {
		errJSON(c, 500, "clear failed")
		return
	}
	okData(c, nil)
}
