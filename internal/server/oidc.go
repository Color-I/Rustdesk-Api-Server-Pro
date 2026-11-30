package server

import (
	"github.com/gin-gonic/gin"

	"raspro/internal/config"
)

// OidcEnabled 判断是否配置了 OIDC 提供方。
func OidcEnabled(cfg *config.Config) bool {
	return len(cfg.Oidc.Providers) > 0
}

// RegisterOidcRoutes OIDC/OAuth 登录三段式：
//   POST /api/oidc/auth        客户端发起登录，返回授权 URL（弹窗/扫码）
//   GET  /api/oidc/auth-query  客户端轮询登录结果
//   GET  /api/oidc/callback    浏览器回调，完成授权码换取并绑定登录请求
// 说明：这是唯一在请求路径上会出站调用（token 端点）的功能，
// 其余接口全部本地闭环。未配置提供方时接口返回明确错误提示。
func RegisterOidcRoutes(frg *gin.RouterGroup, d Deps) {
	oc := &OidcController{Deps: d, Enabled: OidcEnabled(d.Cfg)}
	frg.POST("/oidc/auth", oc.Auth)
	frg.GET("/oidc/auth-query", oc.AuthQuery)
	frg.GET("/oidc/callback", oc.Callback)
	frg.GET("/oidc/msg", oc.Message)
}

// OidcController OIDC 控制器（完整实现在任务 17）。
type OidcController struct {
	Deps    Deps
	Enabled bool
}
