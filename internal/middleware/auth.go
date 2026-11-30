// Package middleware 提供 Bearer token 鉴权、CORS 与登录限流。
package middleware

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"raspro/internal/config"
	"raspro/internal/database"
	"raspro/internal/model"
	"raspro/internal/store"
)

func unauthorized(c *gin.Context) {
	c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
	c.Abort()
}

// RustAuth Bearer 鉴权：校验 user_tokens 表中的 token，
// 将 *model.User 与 token 注入上下文（key: curUser / token）。
// 滑动续期每 60 秒最多回写一次，且写操作走异步队列，不阻塞请求。
type RustAuth struct {
	DB    *database.DB
	Cfg   *config.Config
	Async *store.AsyncWriter
}

// lastTouch 记录 token 上次续期时间，避免每个请求都写库。
type tokenTouch struct {
	mu sync.Mutex
	m  map[string]int64
}

var touches = &tokenTouch{m: map[string]int64{}}

func (a *RustAuth) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if len(token) <= 7 || !strings.EqualFold(token[:7], "Bearer ") {
			unauthorized(c)
			return
		}
		token = token[7:]

		ut, err := a.DB.GetToken(token)
		if err != nil || ut == nil {
			unauthorized(c)
			return
		}
		u, err := a.DB.GetUserByID(ut.UserID)
		if err != nil || u == nil || u.Status != 1 {
			unauthorized(c)
			return
		}

		// 滑动续期：距上次回写超过 60s 才写库（异步）
		now := time.Now().Unix()
		touches.mu.Lock()
		last := touches.m[token]
		needTouch := now-last > 60
		if needTouch {
			touches.m[token] = now
		}
		// 防止 map 无限增长：超过 4096 条时清理 1 小时未活跃的记录
		if len(touches.m) > 4096 {
			for k, ts := range touches.m {
				if now-ts > 3600 {
					delete(touches.m, k)
				}
			}
		}
		touches.mu.Unlock()
		if needTouch {
			newExp := now + int64(a.Cfg.Security.TokenDays)*86400
			tk := token
			a.Async.Submit(func() { _ = a.DB.TouchToken(tk, now, newExp) })
		}

		c.Set("curUser", u)
		c.Set("token", token)
		c.Next()
	}
}

// AdminAuth 在 RustAuth 之上要求管理员身份。
func AdminAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		u, ok := c.MustGet("curUser").(*model.User)
		if !ok || u.IsAdmin != 1 {
			c.JSON(http.StatusForbidden, gin.H{"error": "Permission denied"})
			c.Abort()
			return
		}
		c.Next()
	}
}

// ---- 登录限流（内存实现，单实例部署足够） ----

// Limiter 登录限流（内存实现，单实例部署足够）。
type Limiter struct {
	mu       sync.Mutex
	attempts map[string]*attempt
	window   time.Duration
	lock     time.Duration
	max      int
}

type attempt struct {
	count    int
	windowAt time.Time
	lockedAt time.Time
}

func NewLoginLimiter(cfg *config.Security) *Limiter {
	return &Limiter{
		attempts: map[string]*attempt{},
		window:   time.Duration(cfg.LoginWindowSec) * time.Second,
		lock:     time.Duration(cfg.LoginLockSec) * time.Second,
		max:      cfg.LoginMaxAttempts,
	}
}

// Allow 返回当前 IP 是否允许尝试登录。
func (l *Limiter) Allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	a, ok := l.attempts[ip]
	if !ok {
		return true
	}
	now := time.Now()
	if a.lockedAt.Add(l.lock).After(now) {
		return false
	}
	if !a.windowAt.Add(l.window).After(now) {
		delete(l.attempts, ip)
	}
	return true
}

// RecordFail 记录一次失败，超限后锁定。
func (l *Limiter) RecordFail(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	a, ok := l.attempts[ip]
	if !ok || !a.windowAt.Add(l.window).After(now) {
		a = &attempt{count: 0, windowAt: now}
		l.attempts[ip] = a
	}
	a.count++
	if a.count >= l.max {
		a.lockedAt = now
	}
}

// ClearFail 登录成功后清零。
func (l *Limiter) ClearFail(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, ip)
}

// CORS 允许跨域（管理台与客户端都可能跨域访问）。
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
