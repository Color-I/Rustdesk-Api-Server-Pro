// Package web 通过 go:embed 把前端构建产物（web/dist）整体嵌入二进制。
// 前端所有依赖（JS/CSS/字体/图标）全部本地打包，无任何 CDN 引用，
// 部署后完全离线可用。
package web

import "embed"

//go:embed all:dist
var Dist embed.FS
