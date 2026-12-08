// Package database 负责 SQLite 打开、PRAGMA、建表迁移与数据访问。
// 使用 modernc.org/sqlite（纯 Go，无 CGO），单二进制可直接交叉编译。
package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// DB 包装 *sql.DB，提供类型化数据访问方法。
type DB struct {
	*sql.DB
}

// Open 打开（必要时创建）数据库并完成迁移。
func Open(path string) (*DB, error) {
	if dir := filepath.Dir(path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("创建数据目录失败: %w", err)
		}
	}
	dsn := path + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=synchronous(NORMAL)"
	sdb, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// 客户端心跳/sysinfo 高频小查询；SQLite 单写者，限制连接数降低写竞争。
	sdb.SetMaxOpenConns(8)
	sdb.SetMaxIdleConns(8)
	sdb.SetConnMaxLifetime(time.Hour)

	if err := migrate(sdb); err != nil {
		sdb.Close()
		return nil, err
	}
	return &DB{sdb}, nil
}

func migrate(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT NOT NULL UNIQUE,
			email TEXT NOT NULL DEFAULT '',
			note TEXT NOT NULL DEFAULT '',
			password TEXT NOT NULL,
			status INTEGER NOT NULL DEFAULT 1,
			is_admin INTEGER NOT NULL DEFAULT 0,
			group_id INTEGER NOT NULL DEFAULT 0,
			created_at INTEGER NOT NULL DEFAULT 0,
			updated_at INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS user_tokens (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			token TEXT NOT NULL UNIQUE,
			user_id INTEGER NOT NULL,
			ip TEXT NOT NULL DEFAULT '',
			client INTEGER NOT NULL DEFAULT 0,
			expires_at INTEGER NOT NULL DEFAULT 0,
			created_at INTEGER NOT NULL DEFAULT 0,
			updated_at INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE INDEX IF NOT EXISTS idx_user_tokens_user ON user_tokens(user_id)`,
		`CREATE TABLE IF NOT EXISTS peers (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			id_str TEXT NOT NULL,
			uuid TEXT NOT NULL DEFAULT '',
			cpu TEXT NOT NULL DEFAULT '',
			hostname TEXT NOT NULL DEFAULT '',
			memory TEXT NOT NULL DEFAULT '',
			os TEXT NOT NULL DEFAULT '',
			username TEXT NOT NULL DEFAULT '',
			version TEXT NOT NULL DEFAULT '',
			user_id INTEGER NOT NULL DEFAULT 0,
			last_online INTEGER NOT NULL DEFAULT 0,
			last_online_ip TEXT NOT NULL DEFAULT '',
			note TEXT NOT NULL DEFAULT '',
			created_at INTEGER NOT NULL DEFAULT 0,
			updated_at INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_peers_id_str ON peers(id_str)`,
		`CREATE INDEX IF NOT EXISTS idx_peers_user ON peers(user_id)`,
		`CREATE TABLE IF NOT EXISTS address_books (
			row_id INTEGER PRIMARY KEY AUTOINCREMENT,
			id_str TEXT NOT NULL DEFAULT '',
			username TEXT NOT NULL DEFAULT '',
			password TEXT NOT NULL DEFAULT '',
			hostname TEXT NOT NULL DEFAULT '',
			alias TEXT NOT NULL DEFAULT '',
			platform TEXT NOT NULL DEFAULT '',
			tags TEXT NOT NULL DEFAULT '[]',
			hash TEXT NOT NULL DEFAULT '',
			user_id INTEGER NOT NULL DEFAULT 0,
			force_always_relay INTEGER NOT NULL DEFAULT 0,
			rdp_port TEXT NOT NULL DEFAULT '',
			rdp_username TEXT NOT NULL DEFAULT '',
			online INTEGER NOT NULL DEFAULT 0,
			login_name TEXT NOT NULL DEFAULT '',
			same_server INTEGER NOT NULL DEFAULT 0,
			collection_id INTEGER NOT NULL DEFAULT 0,
			created_at INTEGER NOT NULL DEFAULT 0,
			updated_at INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE INDEX IF NOT EXISTS idx_ab_user_cid ON address_books(user_id, collection_id)`,
		`CREATE INDEX IF NOT EXISTS idx_ab_id_str ON address_books(id_str)`,
		`CREATE TABLE IF NOT EXISTS ab_collections (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL DEFAULT 0,
			name TEXT NOT NULL DEFAULT '',
			created_at INTEGER NOT NULL DEFAULT 0,
			updated_at INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS ab_share_rules (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL DEFAULT 0,
			collection_id INTEGER NOT NULL DEFAULT 0,
			rule INTEGER NOT NULL DEFAULT 1,
			type INTEGER NOT NULL DEFAULT 1,
			to_id INTEGER NOT NULL DEFAULT 0,
			created_at INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS tags (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			user_id INTEGER NOT NULL DEFAULT 0,
			color INTEGER NOT NULL DEFAULT 0,
			collection_id INTEGER NOT NULL DEFAULT 0,
			created_at INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE INDEX IF NOT EXISTS idx_tags_user_cid ON tags(user_id, collection_id)`,
		`CREATE TABLE IF NOT EXISTS audit_conn (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			action TEXT NOT NULL DEFAULT '',
			conn_id INTEGER NOT NULL DEFAULT 0,
			peer_id TEXT NOT NULL DEFAULT '',
			from_peer TEXT NOT NULL DEFAULT '',
			from_name TEXT NOT NULL DEFAULT '',
			ip TEXT NOT NULL DEFAULT '',
			session_id TEXT NOT NULL DEFAULT '',
			type INTEGER NOT NULL DEFAULT 0,
			uuid TEXT NOT NULL DEFAULT '',
			close_time INTEGER NOT NULL DEFAULT 0,
			created_at INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE INDEX IF NOT EXISTS idx_audit_conn_peer ON audit_conn(peer_id, conn_id)`,
		`CREATE INDEX IF NOT EXISTS idx_audit_conn_created ON audit_conn(created_at)`,
		`CREATE TABLE IF NOT EXISTS audit_file (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			peer_id TEXT NOT NULL DEFAULT '',
			from_peer TEXT NOT NULL DEFAULT '',
			from_name TEXT NOT NULL DEFAULT '',
			ip TEXT NOT NULL DEFAULT '',
			num INTEGER NOT NULL DEFAULT 0,
			path TEXT NOT NULL DEFAULT '',
			info TEXT NOT NULL DEFAULT '',
			is_file INTEGER NOT NULL DEFAULT 0,
			type INTEGER NOT NULL DEFAULT 0,
			uuid TEXT NOT NULL DEFAULT '',
			created_at INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE INDEX IF NOT EXISTS idx_audit_file_created ON audit_file(created_at)`,
		`CREATE TABLE IF NOT EXISTS login_logs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL DEFAULT 0,
			ip TEXT NOT NULL DEFAULT '',
			client INTEGER NOT NULL DEFAULT 0,
			device_id TEXT NOT NULL DEFAULT '',
			uuid TEXT NOT NULL DEFAULT '',
			platform TEXT NOT NULL DEFAULT '',
			type INTEGER NOT NULL DEFAULT 0,
			created_at INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE INDEX IF NOT EXISTS idx_login_logs_created ON login_logs(created_at)`,
		`CREATE TABLE IF NOT EXISTS settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE IF NOT EXISTS password_resets (
			token TEXT PRIMARY KEY,
			user_id INTEGER NOT NULL,
			expires_at INTEGER NOT NULL DEFAULT 0,
			created_at INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS register_codes (
			email TEXT NOT NULL,
			code TEXT NOT NULL,
			expires_at INTEGER NOT NULL DEFAULT 0,
			created_at INTEGER NOT NULL DEFAULT 0
		)`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("迁移失败: %w (sql=%s)", err, s)
		}
	}
	// 增量迁移：已存在的库补列（忽略 duplicate column 错误）
	for _, s := range []string{
		`ALTER TABLE peers ADD COLUMN color INTEGER NOT NULL DEFAULT 0`,
	} {
		_, _ = db.Exec(s)
	}
	// 存量修复：历史上登录流程没有回写归属，设备会停在 user_id=0。
	// 这里用登录日志按设备号反查补一次（只动未分配的行，幂等，可每次启动执行）。
	_, _ = db.Exec(`
		UPDATE peers SET user_id = (
			SELECT l.user_id FROM login_logs l
			JOIN users u ON u.id = l.user_id
			WHERE l.device_id = peers.id_str
			ORDER BY l.id DESC LIMIT 1
		)
		WHERE (peers.user_id IS NULL OR peers.user_id = 0)
		  AND EXISTS (
			SELECT 1 FROM login_logs l2 JOIN users u2 ON u2.id = l2.user_id
			WHERE l2.device_id = peers.id_str
		  )`)
	return nil
}
