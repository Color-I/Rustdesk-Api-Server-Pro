package database

import (
	"log"
	"time"
)

// RunLogCleaner 后台日志清理协程：每小时按 settings 中的 retention_days 清理。
// retention_days <= 0 表示关闭自动清理。
func RunLogCleaner(db *DB, stop <-chan struct{}) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	clean := func() {
		// 过期临时数据（重置令牌/注册验证码/过期 token）与保留策略无关，每次都清
		if n, err := db.PurgeExpiredAuthData(); err == nil && n > 0 {
			log.Printf("[maintenance] 已清理 %d 条过期临时数据", n)
		}
		v, err := db.GetSetting("retention_days")
		if err != nil || v == "" {
			return
		}
		days := parsePositiveInt(v)
		if days <= 0 {
			return
		}
		if n, err := db.DeleteOldLogs(days); err == nil && n > 0 {
			log.Printf("[maintenance] 已清理 %d 条过期日志（保留 %d 天）", n, days)
		}
	}
	clean()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			clean()
		}
	}
}

func parsePositiveInt(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int(c-'0')
	}
	return n
}
