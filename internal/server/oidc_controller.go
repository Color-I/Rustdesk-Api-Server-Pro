package server

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"raspro/internal/api"
	"raspro/internal/config"
	"raspro/internal/database"
	"raspro/internal/model"
)

// ---- 登录请求登记表（内存，5 分钟过期） ----

type loginRequest struct {
	Code      string // state 参数，客户端轮询凭据
	Provider  string
	DeviceID  string
	UUID      string
	Status    string // pending / success / failed
	Message   string
	Token     string
	UserID    uint
	CreatedAt time.Time
}

// oidcLoginRes 与 /api/login 响应结构对齐。
type oidcLoginRes struct {
	Type        string      `json:"type"`
	AccessToken string      `json:"access_token"`
	User        interface{} `json:"user"`
}

var (
	lrMu       sync.Mutex
	loginReqs  = map[string]*loginRequest{}
)

func newLoginRequest(provider, deviceID, uuid string) *loginRequest {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	lr := &loginRequest{
		Code:      hex.EncodeToString(b),
		Provider:  provider,
		DeviceID:  deviceID,
		UUID:      uuid,
		Status:    "pending",
		CreatedAt: time.Now(),
	}
	lrMu.Lock()
	loginReqs[lr.Code] = lr
	// 顺手清理 10 分钟前的过期项
	for k, v := range loginReqs {
		if time.Since(v.CreatedAt) > 10*time.Minute {
			delete(loginReqs, k)
		}
	}
	lrMu.Unlock()
	return lr
}

func getLoginRequest(code string) *loginRequest {
	lrMu.Lock()
	defer lrMu.Unlock()
	return loginReqs[code]
}

// ---- OIDC 发现与协议 ----

type oidcDiscovery struct {
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	TokenEndpoint         string `json:"token_endpoint"`
	UserinfoEndpoint      string `json:"userinfo_endpoint"`
}

// discoverOIDC 拉取 provider 的 discovery 文档（OIDC 是唯一允许出站的路径）。
func discoverOIDC(ctx context.Context, issuer string) (*oidcDiscovery, error) {
	u := strings.TrimRight(issuer, "/") + "/.well-known/openid-configuration"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	d := &oidcDiscovery{}
	if err := json.NewDecoder(resp.Body).Decode(d); err != nil {
		return nil, err
	}
	if d.AuthorizationEndpoint == "" || d.TokenEndpoint == "" {
		return nil, fmt.Errorf("discovery 缺少 endpoint")
	}
	return d, nil
}

type oidcTokenResp struct {
	AccessToken string `json:"access_token"`
	IDToken     string `json:"id_token"`
}

type oidcUserinfo struct {
	Sub               string `json:"sub"`
	PreferredUsername string `json:"preferred_username"`
	Email             string `json:"email"`
	Name              string `json:"name"`
}

func providerByName(d Deps, name string) *config.OidcProvider {
	for i := range d.Cfg.Oidc.Providers {
		if d.Cfg.Oidc.Providers[i].Name == name {
			return &d.Cfg.Oidc.Providers[i]
		}
	}
	return nil
}

// ---- HTTP handlers ----

// Auth POST /api/oidc/auth —— 客户端发起：{id, uuid, name}
// 返回 {url: 授权页地址}，客户端弹窗/打开浏览器。
func (oc *OidcController) Auth(c *gin.Context) {
	if !oc.Enabled {
		c.JSON(http.StatusOK, gin.H{"error": "OIDC provider not configured"})
		return
	}
	f := &struct {
		ID   string `json:"id"`
		Uuid string `json:"uuid"`
		Name string `json:"name"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil || f.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "params error"})
		return
	}
	p := providerByName(oc.Deps, f.Name)
	if p == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unknown provider"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	disc, err := discoverOIDC(ctx, p.Issuer)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"error": "provider unavailable: " + err.Error()})
		return
	}
	lr := newLoginRequest(p.Name, f.ID, f.Uuid)
	callback := oc.apiBase(c) + "/api/oidc/callback"
	q := url.Values{}
	q.Set("response_type", "code")
	q.Set("client_id", p.ClientID)
	q.Set("redirect_uri", callback)
	scope := p.Scopes
	if scope == "" {
		scope = "openid profile email"
	}
	q.Set("scope", scope)
	q.Set("state", lr.Code)
	authURL := disc.AuthorizationEndpoint + "?" + q.Encode()
	c.JSON(http.StatusOK, gin.H{"url": authURL, "code": lr.Code})
}

// AuthQuery GET /api/oidc/auth-query?code=xxx —— 客户端轮询登录结果。
// 成功返回与 /api/login 相同结构；未完成返回 401 error（客户端继续轮询）。
func (oc *OidcController) AuthQuery(c *gin.Context) {
	if !oc.Enabled {
		c.JSON(http.StatusOK, gin.H{"error": "OIDC provider not configured"})
		return
	}
	lr := getLoginRequest(c.Query("code"))
	if lr == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unknown login request"})
		return
	}
	switch lr.Status {
	case "success":
		u, err := oc.Deps.DB.GetUserByID(lr.UserID)
		if err != nil || u == nil {
			c.JSON(http.StatusOK, gin.H{"error": "user missing"})
			return
		}
		c.JSON(http.StatusOK, oidcLoginRes{Type: "access_token", AccessToken: lr.Token, User: api.ToPayload(u)})
	case "failed":
		c.JSON(http.StatusOK, gin.H{"error": lr.Message})
	default:
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization is not completed"})
	}
}

// Callback GET /api/oidc/callback?code=&state= —— 浏览器授权回调：
// 换 token → 拉 userinfo → 按 email 匹配或自动建号 → 签发本系统 token。
func (oc *OidcController) Callback(c *gin.Context) {
	if !oc.Enabled {
		oidcMsgPage(c, "OIDC provider not configured")
		return
	}
	state := c.Query("state")
	authCode := c.Query("code")
	lr := getLoginRequest(state)
	if lr == nil {
		oidcMsgPage(c, "登录请求无效或已过期，请重新发起登录。")
		return
	}
	p := providerByName(oc.Deps, lr.Provider)
	if p == nil {
		oidcMsgPage(c, "提供方配置缺失。")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	disc, err := discoverOIDC(ctx, p.Issuer)
	if err != nil {
		lr.Status, lr.Message = "failed", "discovery failed"
		oidcMsgPage(c, "获取提供方配置失败："+err.Error())
		return
	}
	token, err := exchangeOIDCToken(ctx, disc.TokenEndpoint, p, authCode, oc.apiBase(c)+"/api/oidc/callback")
	if err != nil {
		lr.Status, lr.Message = "failed", "token exchange failed"
		oidcMsgPage(c, "换取令牌失败："+err.Error())
		return
	}
	ui, err := fetchOIDCUserinfo(ctx, disc.UserinfoEndpoint, token.AccessToken)
	if err != nil {
		lr.Status, lr.Message = "failed", "userinfo failed"
		oidcMsgPage(c, "获取用户信息失败："+err.Error())
		return
	}
	// email 优先匹配，其次 preferred_username；都没有则拒绝
	u, err := oc.Deps.DB.GetUserByName(ui.PreferredUsername)
	if err != nil || u == nil {
		if ui.Email != "" {
			u, _ = oc.Deps.DB.GetUserByName(ui.Email)
		}
	}
	if u == nil {
		uname := ui.Email
		if uname == "" {
			uname = ui.PreferredUsername
		}
		if uname == "" {
			lr.Status, lr.Message = "failed", "no identity"
			oidcMsgPage(c, "OIDC 账户缺少可用的用户名/邮箱标识，无法绑定。")
			return
		}
		// 自动建号：随机密码（本系统侧不可密码登录），邮箱取 OIDC email
		rnd := make([]byte, 24)
		_, _ = rand.Read(rnd)
		hash, _ := database.HashPassword(hex.EncodeToString(rnd))
		u = &model.User{Username: uname, Email: ui.Email, Status: 1}
		if err := oc.Deps.DB.CreateUser(u, hash); err != nil {
			lr.Status, lr.Message = "failed", "create user failed"
			oidcMsgPage(c, "自动创建账号失败："+err.Error())
			return
		}
	}
	if u.Status != 1 {
		lr.Status, lr.Message = "failed", "user disabled"
		oidcMsgPage(c, "账号已被禁用。")
		return
	}
	tokenStr := database.NewToken()
	if err := oc.Deps.DB.CreateToken(tokenStr, u.ID, c.ClientIP(), 2, oc.Deps.Cfg.Security.TokenDays); err != nil {
		lr.Status, lr.Message = "failed", "issue token failed"
		oidcMsgPage(c, "签发令牌失败。")
		return
	}
	// 登录日志
	ip := c.ClientIP()
	uid, devID := u.ID, lr.DeviceID
	ll := &model.LoginLog{UserID: uid, IP: ip, Client: 2, DeviceID: devID, UUID: lr.UUID, Type: 2}
	oc.Deps.Async.Submit(func() { _ = oc.Deps.DB.InsertLoginLog(ll) })

	lr.Status, lr.Token, lr.UserID = "success", tokenStr, u.ID
	oidcMsgPage(c, "登录成功，请返回客户端查看。")
}

// Message GET /api/oidc/msg —— 客户端内嵌展示页。
func (oc *OidcController) Message(c *gin.Context) {
	oidcMsgPage(c, "Rustdesk Api Server Pro · OIDC 登录")
}

// apiBase 回调基址：优先取配置的 api_server；未配置时按当前请求推导
// （否则 redirect_uri 会是相对路径，授权服务器无法回跳）。
func (oc *OidcController) apiBase(c *gin.Context) string {
	if s := oc.Deps.Cfg.RustDesk.APIServer; s != "" {
		return strings.TrimRight(s, "/")
	}
	scheme := "http"
	if c.Request.TLS != nil || strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	return scheme + "://" + c.Request.Host
}

func exchangeOIDCToken(ctx context.Context, endpoint string, p *config.OidcProvider, code, redirect string) (*oidcTokenResp, error) {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", redirect)
	form.Set("client_id", p.ClientID)
	form.Set("client_secret", p.ClientSecret)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewBufferString(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token endpoint status %d", resp.StatusCode)
	}
	tr := &oidcTokenResp{}
	if err := json.NewDecoder(resp.Body).Decode(tr); err != nil {
		return nil, err
	}
	if tr.AccessToken == "" {
		return nil, fmt.Errorf("empty access_token")
	}
	return tr, nil
}

func fetchOIDCUserinfo(ctx context.Context, endpoint, accessToken string) (*oidcUserinfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("userinfo status %d", resp.StatusCode)
	}
	ui := &oidcUserinfo{}
	if err := json.NewDecoder(resp.Body).Decode(ui); err != nil {
		return nil, err
	}
	return ui, nil
}

func oidcMsgPage(c *gin.Context, msg string) {
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(fmt.Sprintf(
		`<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><title>Rustdesk Api Server Pro</title>`+
			`<style>body{font-family:system-ui,'PingFang SC','Microsoft YaHei';display:flex;align-items:center;`+
			`justify-content:center;height:100vh;background:#f4f6fa}.card{background:#fff;padding:36px 44px;`+
			`border-radius:12px;box-shadow:0 4px 20px rgba(0,0,0,.08);font-size:16px;color:#111827}</style></head>`+
			`<body><div class="card">%s</div></body></html>`, msg)))
}
