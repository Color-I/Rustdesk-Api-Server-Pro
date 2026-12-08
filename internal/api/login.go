package api

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"raspro/internal/database"
	"raspro/internal/middleware"
	"raspro/internal/model"
	"raspro/internal/store"
)

// Login 客户端登录（账号密码）。
type Login struct {
	DB      *database.DB
	Async   *store.AsyncWriter
	Limiter *middleware.Limiter
	// TokenDays 客户端 token 有效期（天），来自配置 security.token_days。
	TokenDays int
	// OidcProviders 已启用的 OIDC/OAuth 提供方名称（任务：OIDC 登录）
	OidcProviders []string
}

type loginForm struct {
	Username   string `json:"username"`
	Password   string `json:"password"`
	ID         string `json:"id"`
	UUID       string `json:"uuid"`
	DeviceInfo struct {
		Type int    `json:"type"`
		Os   string `json:"os"`
	} `json:"device_info"`
}

// loginRes 与官方客户端 HttpService 解析逻辑对齐。
type loginRes struct {
	Type        string      `json:"type"`
	AccessToken string      `json:"access_token"`
	User        UserPayload `json:"user"`
}

func ToPayload(u *model.User) UserPayload {
	return UserPayload{
		Name:    u.Username,
		Email:   u.Email,
		Note:    u.Note,
		IsAdmin: u.IsAdmin == 1,
		Status:  u.Status,
		Info:    map[string]interface{}{},
	}
}

func (l *Login) Handler(c *gin.Context) {
	ip := c.ClientIP()
	f := &loginForm{}
	if err := c.ShouldBindJSON(f); err != nil || f.Username == "" || f.Password == "" {
		l.Limiter.RecordFail(ip)
		badReq(c, "Username or password is incorrect")
		return
	}
	if !l.Limiter.Allow(ip) {
		badReq(c, "Too many attempts, try again later")
		return
	}
	u, err := l.DB.GetUserByName(f.Username)
	if err != nil {
		badReq(c, "System error")
		return
	}
	if u == nil || !database.CheckPassword(u.Password, f.Password) {
		l.Limiter.RecordFail(ip)
		badReq(c, "Username or password is incorrect")
		return
	}
	if u.Status != 1 {
		badReq(c, "User is disabled")
		return
	}

	token := database.NewToken()
	tokenDays := l.TokenDays
	if tokenDays <= 0 {
		tokenDays = 30 // 兜底默认值
	}
	if err := l.DB.CreateToken(token, u.ID, ip, 2, tokenDays); err != nil {
		badReq(c, "System error")
		return
	}
	l.Limiter.ClearFail(ip)

	clientType := 2 // app
	if c.GetHeader("referer") != "" {
		clientType = 1 // web
	}
	// 登录成功即把本机设备归属到该用户：不能依赖 sysinfo 反查登录日志，
	// 两者是异步并发的，经常出现日志还没落库 sysinfo 就已经上报完，
	// 结果设备永远停在「未分配」，用户下面的设备数一直是 0。
	if f.ID != "" {
		devID, devUUID, devOS, uid := f.ID, f.UUID, f.DeviceInfo.Os, u.ID
		l.Async.Submit(func() { _ = l.DB.BindPeerToUser(devID, devUUID, devOS, uid) })
	}
	// 登录日志走异步队列
	ll := &model.LoginLog{UserID: u.ID, IP: ip, Client: clientType,
		DeviceID: f.ID, UUID: f.UUID, Platform: f.DeviceInfo.Os, Type: 1}
	l.Async.Submit(func() { _ = l.DB.InsertLoginLog(ll) })

	c.JSON(http.StatusOK, loginRes{Type: "access_token", AccessToken: token, User: ToPayload(u)})
}

// Logout 注销当前 token。
func (l *Login) Logout(c *gin.Context) {
	if token, ok := c.Get("token"); ok {
		if s, ok2 := token.(string); ok2 {
			if err := l.DB.DeleteToken(s); err != nil {
				log.Printf("logout: %v", err)
			}
		}
	}
	c.JSON(http.StatusOK, nil)
}

// LoginOptions 登录方式列表：客户端据此渲染登录界面。
// 返回 ["common-oidc/[...]","oidc/<provider>"...]；未配置 OIDC 时返回空数组（密码登录）。
func (l *Login) LoginOptions(c *gin.Context) {
	res := []string{}
	if len(l.OidcProviders) > 0 {
		items := make([]map[string]string, 0, len(l.OidcProviders))
		for _, p := range l.OidcProviders {
			items = append(items, map[string]string{"name": p})
		}
		if b, err := json.Marshal(items); err == nil {
			res = append(res, "common-oidc/"+string(b))
			for _, p := range l.OidcProviders {
				res = append(res, "oidc/"+p)
			}
		}
	}
	c.JSON(http.StatusOK, res)
}
