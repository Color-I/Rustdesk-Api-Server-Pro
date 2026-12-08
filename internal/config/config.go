// Package config 提供运行配置：优先读 config.yaml，其次环境变量覆盖。
package config

import (
	"fmt"
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

type Server struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
	// Mode: release / debug（gin 模式）
	Mode string `yaml:"mode"`
}

type Database struct {
	Path string `yaml:"path"`
}

type Admin struct {
	// 初始管理员密码：仅在 users 表为空（首次启动）时用于创建 admin 账号。
	// 优先读环境变量 RASPRO_ADMIN_PASSWORD。
	Password string `yaml:"password"`
}

type RustDesk struct {
	// 下发到客户端的 /api/server-config（Web 客户端用），也用于运维页面展示。
	// JSON 标签必须与设置页前端读取的键一致（snake_case）。
	IDServer    string `yaml:"id_server" json:"id_server"`
	RelayServer string `yaml:"relay_server" json:"relay_server"`
	APIServer   string `yaml:"api_server" json:"api_server"`
	Key         string `yaml:"key" json:"key"`
	// DeliverKey 是否把服务器公钥下发给客户端。
	//   true （默认）：正常下发。主控端登录后客户端会走 secure_tcp 安全握手，
	//                  需要 hbbs 支持签名 ID / token 校验（RustDesk Pro）；
	//   false        ：下发空 key，legacy_secure 恒不成立，登录态也不会触发
	//                  secure_tcp —— 开源版 hbbs 部署时用它规避
	//                  「Failed to secure tcp / 登录后无法发起远程连接」。
	// 代价：客户端失去服务器公钥的强校验；若 hbbs 以 -k 启动，客户端拿不到
	// key 会连不上，需把 hbbs 的 -k 一起去掉。
	DeliverKey bool `yaml:"deliver_key" json:"deliver_key"`
}

type Security struct {
	// 登录失败限制：窗口期内最多尝试次数，超过后锁定窗口期。
	LoginMaxAttempts int `yaml:"login_max_attempts"`
	LoginWindowSec   int `yaml:"login_window_sec"`
	LoginLockSec     int `yaml:"login_lock_sec"`
	// token 有效期（天），滑动续期。
	TokenDays int `yaml:"token_days"`
}

type Oidc struct {
	Providers []OidcProvider `yaml:"providers"`
}

// OidcProvider OIDC/OAuth 提供方（用户配置文件中的结构）。
type OidcProvider struct {
	Name         string `yaml:"name"`
	Issuer       string `yaml:"issuer"`
	ClientID     string `yaml:"client_id"`
	ClientSecret string `yaml:"client_secret"`
	Scopes       string `yaml:"scopes"`
}

type Config struct {
	Server   Server   `yaml:"server"`
	Database Database `yaml:"database"`
	Admin    Admin    `yaml:"admin"`
	RustDesk RustDesk `yaml:"rustdesk"`
	Security Security `yaml:"security"`
	Oidc     Oidc     `yaml:"oidc"`
}

func defaults() *Config {
	return &Config{
		Server:   Server{Host: "0.0.0.0", Port: 21114, Mode: "release"},
		Database: Database{Path: "./data/raspro.db"},
		Admin:    Admin{Password: "admin123"},
		// 默认下发公钥（与官方行为一致）；开源版 hbbs 部署可在配置或设置页关掉。
		RustDesk: RustDesk{DeliverKey: true},
		Security: Security{
			LoginMaxAttempts: 10,
			LoginWindowSec:   300,
			LoginLockSec:     600,
			TokenDays:        30,
		},
	}
}

// Load 依次读取 path（默认 ./config.yaml，不存在则跳过），
// 然后用环境变量 RASPRO_* 覆盖。
func Load(path string) (*Config, error) {
	cfg := defaults()
	if path != "" {
		if data, err := os.ReadFile(path); err == nil {
			if err := yaml.Unmarshal(data, cfg); err != nil {
				return nil, fmt.Errorf("解析配置文件 %s 失败: %w", path, err)
			}
		} else if !os.IsNotExist(err) {
			return nil, err
		}
	}
	applyEnv(cfg)
	return cfg, nil
}

func applyEnv(cfg *Config) {
	if v := os.Getenv("RASPRO_SERVER_HOST"); v != "" {
		cfg.Server.Host = v
	}
	if v := os.Getenv("RASPRO_SERVER_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			cfg.Server.Port = p
		}
	}
	if v := os.Getenv("RASPRO_SERVER_MODE"); v != "" {
		cfg.Server.Mode = v
	}
	if v := os.Getenv("RASPRO_DB_PATH"); v != "" {
		cfg.Database.Path = v
	}
	if v := os.Getenv("RASPRO_ADMIN_PASSWORD"); v != "" {
		cfg.Admin.Password = v
	}
	if v := os.Getenv("RASPRO_ID_SERVER"); v != "" {
		cfg.RustDesk.IDServer = v
	}
	if v := os.Getenv("RASPRO_RELAY_SERVER"); v != "" {
		cfg.RustDesk.RelayServer = v
	}
	if v := os.Getenv("RASPRO_API_SERVER"); v != "" {
		cfg.RustDesk.APIServer = v
	}
	if v := os.Getenv("RASPRO_KEY"); v != "" {
		cfg.RustDesk.Key = v
	}
	if v := os.Getenv("RASPRO_TOKEN_DAYS"); v != "" {
		if d, err := strconv.Atoi(v); err == nil && d > 0 {
			cfg.Security.TokenDays = d
		}
	}
}

// Addr 返回监听地址。
func (c *Config) Addr() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port)
}
