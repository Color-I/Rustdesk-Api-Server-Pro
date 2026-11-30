// Package api 实现面向 RustDesk 客户端的 /api/* 接口，
// 请求/响应结构与官方客户端 1.5.x 完全对齐。
package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// resp 统一包裹 {code,message,data}，用于心跳/审计等接口。
type resp struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func okJSON(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, resp{0, "success", data})
}

func errMsg(c *gin.Context, code int, message string) {
	c.JSON(http.StatusOK, resp{code, message, nil})
}

func badReq(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, gin.H{"error": message})
}

// UserPayload 客户端 /api/user/info 返回结构（字段与官方客户端对齐）。
type UserPayload struct {
	Name    string                 `json:"name"`
	Email   string                 `json:"email"`
	Note    string                 `json:"note"`
	IsAdmin bool                   `json:"is_admin"`
	Status  int                    `json:"status"`
	Info    map[string]interface{} `json:"info"`
}
