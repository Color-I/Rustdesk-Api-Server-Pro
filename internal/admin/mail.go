package admin

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"raspro/internal/config"
	"raspro/internal/database"
	"raspro/internal/mail"
	"raspro/internal/model"
)

// ---- SMTP 助手 ----

func (a *Admin) smtpConfig() mail.Config {
	get := func(k string) string {
		v, _ := a.DB.GetSetting(k)
		return v
	}
	port := 0
	if v := get("smtp_port"); v != "" {
		n := 0
		for _, c := range v {
			if c < '0' || c > '9' {
				n = 0
				break
			}
			n = n*10 + int(c-'0')
		}
		port = n
	}
	return mail.Config{
		Host: get("smtp_host"),
		Port: port,
		User: get("smtp_user"),
		Pass: get("smtp_pass"),
		From: get("smtp_from"),
	}
}

// SendTestMail POST /admin/api/mail/test {to}
func (a *Admin) SendTestMail(c *gin.Context) {
	f := &struct {
		To string `json:"to"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil || f.To == "" {
		errJSON(c, 400, "需要 to")
		return
	}
	err := mail.Send(a.smtpConfig(), f.To, "Rustdesk Api Server Pro 测试邮件",
		"这是一封测试邮件，说明 SMTP 配置可用。\r\nThis is a test email from Rustdesk Api Server Pro.")
	if err != nil {
		errJSON(c, 500, "发送失败: "+err.Error())
		return
	}
	okData(c, nil)
}

// ---- 忘记密码（Web） ----

// ForgotPassword POST /api/forgot-password {email}
// 无论邮箱是否存在都返回成功（防枚举）；存在则发重置链接。
func (a *Admin) ForgotPassword(c *gin.Context) {
	f := &struct {
		Email string `json:"email"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil || f.Email == "" {
		errJSON(c, 400, "需要 email")
		return
	}
	u, _ := a.DB.GetUserByName(f.Email)
	if u == nil {
		okData(c, nil) // 防枚举
		return
	}
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	token := hex.EncodeToString(b)
	if err := a.DB.CreatePasswordReset(token, u.ID, 30*60); err != nil {
		errJSON(c, 500, "system error")
		return
	}
	link := fmt.Sprintf("%s/reset-password?token=%s", webBase(a.Cfg, c.Request.Host), token)
	_ = mail.Send(a.smtpConfig(), u.Email, "重置密码 - Rustdesk Api Server Pro",
		"您（或他人）请求重置账号 "+u.Username+" 的密码。\r\n\r\n请在 30 分钟内打开以下链接完成重置：\r\n"+link+
			"\r\n\r\n如非本人操作请忽略本邮件。")
	okData(c, nil)
}

// ResetPassword POST /api/reset-password {token, password}
func (a *Admin) ResetPassword(c *gin.Context) {
	f := &struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil || f.Token == "" || len(f.Password) < 6 {
		errJSON(c, 400, "参数无效（密码至少 6 位）")
		return
	}
	uid, err := a.DB.GetPasswordReset(f.Token)
	if err != nil || uid == 0 {
		errJSON(c, 400, "重置链接无效或已过期")
		return
	}
	hash, err := database.HashPassword(f.Password)
	if err != nil {
		errJSON(c, 500, "system error")
		return
	}
	if err := a.DB.UpdateUserPassword(uid, hash); err != nil {
		errJSON(c, 500, "reset failed")
		return
	}
	_ = a.DB.DeletePasswordReset(f.Token)
	_ = a.DB.DeleteTokensByUser(uid) // 踢掉所有旧会话
	okData(c, nil)
}

// ---- 注册（可选开启） ----

// SendRegisterCode POST /api/register/send-code {email}
func (a *Admin) SendRegisterCode(c *gin.Context) {
	enabled, _ := a.DB.GetSetting("enable_registration")
	if enabled != "1" {
		errJSON(c, 403, "未开放注册")
		return
	}
	f := &struct {
		Email string `json:"email"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil || f.Email == "" {
		errJSON(c, 400, "需要 email")
		return
	}
	if u, _ := a.DB.GetUserByName(f.Email); u != nil {
		errJSON(c, 400, "该邮箱已被注册")
		return
	}
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	code := hex.EncodeToString(b)
	if err := a.DB.SaveRegisterCode(f.Email, code, 10*60); err != nil {
		errJSON(c, 500, "system error")
		return
	}
	_ = mail.Send(a.smtpConfig(), f.Email, "注册验证码 - Rustdesk Api Server Pro",
		"您的注册验证码："+code+"，10 分钟内有效。")
	okData(c, nil)
}

// Register POST /api/register {username, email, code, password}
func (a *Admin) Register(c *gin.Context) {
	enabled, _ := a.DB.GetSetting("enable_registration")
	if enabled != "1" {
		errJSON(c, 403, "未开放注册")
		return
	}
	f := &struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Code     string `json:"code"`
		Password string `json:"password"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil || f.Username == "" || f.Email == "" || len(f.Password) < 6 {
		errJSON(c, 400, "参数无效")
		return
	}
	if !a.DB.CheckRegisterCode(f.Email, f.Code) {
		errJSON(c, 400, "验证码错误或已过期")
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
	u := &model.User{Username: f.Username, Email: f.Email, Status: 1}
	if err := a.DB.CreateUser(u, hash); err != nil {
		errJSON(c, 500, "create failed")
		return
	}
	_ = a.DB.ClearRegisterCodes(f.Email)
	okData(c, gin.H{"id": u.ID})
}

// webBase 前端地址：优先 api_server，否则请求 Host。
func webBase(cfg *config.Config, host string) string {
	if s := cfg.RustDesk.APIServer; s != "" {
		return trimSlash(s)
	}
	return "http://" + host
}

func trimSlash(s string) string {
	for len(s) > 0 && s[len(s)-1] == '/' {
		s = s[:len(s)-1]
	}
	return s
}

var _ = http.StatusOK
