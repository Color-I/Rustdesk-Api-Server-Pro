package server

import "time"

// startTime 服务启动时间（/api/sysinfo_ver 附加，触发客户端重新上报）。
var startTime = time.Now().Format("2006-01-02 15:04:05")
