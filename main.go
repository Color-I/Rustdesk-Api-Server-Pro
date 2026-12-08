// Rustdesk Api Server Pro 主入口。
//
// 设计约束：
//   - 单二进制（Go + 纯 Go SQLite），Docker 单容器部署；
//   - 客户端高频接口（心跳/设备上报/审计）零阻塞：写操作走异步队列，
//     HTTP 请求毫秒级返回；
//   - 除 OIDC 授权码换取外，请求路径无任何出站调用。
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"raspro/internal/config"
	"raspro/internal/database"
	"raspro/internal/server"
	"raspro/internal/store"
)

var version = "1.0.0"

func main() {
	cfgPath := flag.String("config", "config.yaml", "配置文件路径")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	db, err := database.Open(cfg.Database.Path)
	if err != nil {
		log.Fatalf("打开数据库失败: %v", err)
	}
	if err := db.MigrateGroups(); err != nil {
		log.Fatalf("设备分组迁移失败: %v", err)
	}

	// 恢复设置页保存的 RustDesk 配置（settings 表优先于 config.yaml，重启不丢）
	apply := func(key string, dst *string) {
		if v, _ := db.GetSetting(key); v != "" {
			*dst = v
		}
	}
	apply("id_server", &cfg.RustDesk.IDServer)
	apply("relay_server", &cfg.RustDesk.RelayServer)
	apply("api_server", &cfg.RustDesk.APIServer)
	apply("key", &cfg.RustDesk.Key)
	// 是否向 Web 客户端返回公钥（"0" 关闭：登录态不触发 secure_tcp，适配开源版 hbbs）
	if v, _ := db.GetSetting("deliver_key"); v != "" {
		cfg.RustDesk.DeliverKey = v != "0"
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	async := store.NewAsyncWriter(ctx, 8192)

	// 日志保留策略：每小时按 retention_days 自动清理
	go database.RunLogCleaner(db, ctx.Done())

	// 服务信息
	srvDeps := server.Deps{
		DB:            db,
		Cfg:           cfg,
		Async:         async,
		Version:       version,
		OidcProviders: oidcNames(cfg),
	}

	g := server.New(srvDeps)
	httpSrv := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           g,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("Rustdesk Api Server Pro %s 监听 %s（数据: %s）", version, cfg.Addr(), cfg.Database.Path)
		if cfg.Admin.Password != "admin123" {
			log.Printf("提示: config 中的 admin.password 仅在用户表为空时由安装向导参考使用")
		}
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP 服务异常: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("收到退出信号，正在关闭……")
	shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutCtx)
	fmt.Println("已退出")
}

func oidcNames(cfg *config.Config) []string {
	names := make([]string, 0, len(cfg.Oidc.Providers))
	for _, p := range cfg.Oidc.Providers {
		names = append(names, p.Name)
	}
	return names
}
