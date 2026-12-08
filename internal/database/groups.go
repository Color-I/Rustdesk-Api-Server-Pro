package database

import (
	"raspro/internal/model"
)

// MigrateGroups 追加设备分组结构（对已有库做 ALTER，失败忽略=已存在）。
func (db *DB) MigrateGroups() error {
	_, _ = db.Exec(`ALTER TABLE peers ADD COLUMN group_id INTEGER NOT NULL DEFAULT 0`)
	_, _ = db.Exec(`CREATE INDEX IF NOT EXISTS idx_peers_group ON peers(group_id)`)
	_, _ = db.Exec(`CREATE TABLE IF NOT EXISTS peer_groups (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		created_at INTEGER NOT NULL DEFAULT 0
	)`)
	return nil
}

// ---- peer groups ----

func (db *DB) ListPeerGroups() ([]map[string]interface{}, error) {
	rows, err := db.Query(`SELECT g.id, g.name, g.created_at,
		(SELECT COUNT(*) FROM peers p WHERE p.group_id = g.id) AS cnt,
		(SELECT COUNT(*) FROM peers p WHERE p.group_id = g.id AND p.last_online > ?) AS online_cnt
		FROM peer_groups g ORDER BY g.id`, now()-180)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []map[string]interface{}
	for rows.Next() {
		var id, cnt, createdAt, onlineCnt int64
		var name string
		if err := rows.Scan(&id, &name, &createdAt, &cnt, &onlineCnt); err != nil {
			return nil, err
		}
		out = append(out, map[string]interface{}{
			"id": id, "name": name, "created_at": createdAt, "count": cnt, "online": onlineCnt,
		})
	}
	return out, rows.Err()
}

// GetPeerGroup 查询单个分组，不存在时返回错误。
func (db *DB) GetPeerGroup(id int64) (string, error) {
	var name string
	err := db.QueryRow(`SELECT name FROM peer_groups WHERE id=?`, id).Scan(&name)
	return name, err
}

func (db *DB) CreatePeerGroup(name string) error {	_, err := db.Exec(`INSERT INTO peer_groups(name,created_at) VALUES(?,?)`, name, now())
	return err
}

func (db *DB) RenamePeerGroup(id int64, name string) error {
	_, err := db.Exec(`UPDATE peer_groups SET name=? WHERE id=?`, name, id)
	return err
}

func (db *DB) DeletePeerGroup(id int64) error {
	if _, err := db.Exec(`UPDATE peers SET group_id=0 WHERE group_id=?`, id); err != nil {
		return err
	}
	_, err := db.Exec(`DELETE FROM peer_groups WHERE id=?`, id)
	return err
}

// SetPeerGroup 按 RustDesk 设备 ID 设置分组（groupID=0 表示移出分组）。
func (db *DB) SetPeerGroup(peerIDStr string, groupID int64) error {
	_, err := db.Exec(`UPDATE peers SET group_id=? WHERE id_str=?`, groupID, peerIDStr)
	return err
}

var _ = model.User{}

// ListPeerGroupsFor 非管理员仅返回其名下设备所在分组。
func (db *DB) ListPeerGroupsFor(all bool, uid uint) ([]map[string]interface{}, error) {
	if all {
		return db.ListPeerGroups()
	}
	rows, err := db.Query(`SELECT DISTINCT g.id, g.name FROM peer_groups g
		JOIN peers p ON p.group_id = g.id WHERE p.user_id = ?`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []map[string]interface{}
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		out = append(out, map[string]interface{}{"id": id, "name": name})
	}
	return out, rows.Err()
}
