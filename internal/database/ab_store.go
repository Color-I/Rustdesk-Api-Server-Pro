package database

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"raspro/internal/dto"
	"raspro/internal/model"
)

// ---- address books ----

func (db *DB) ListAddressBooks(userID, cid uint) ([]*model.AddressBook, error) {
	rows, err := db.Query(`SELECT row_id,id_str,username,password,hostname,alias,platform,tags,hash,user_id,
		force_always_relay,rdp_port,rdp_username,online,login_name,same_server,collection_id,created_at,updated_at
		FROM address_books WHERE user_id=? AND collection_id=? ORDER BY row_id`, userID, cid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.AddressBook
	for rows.Next() {
		ab := &model.AddressBook{}
		var force, online, same int
		if err := rows.Scan(&ab.RowID, &ab.PeerID, &ab.Username, &ab.Password, &ab.Hostname, &ab.Alias,
			&ab.Platform, &ab.Tags, &ab.Hash, &ab.UserID, &force, &ab.RdpPort, &ab.RdpUsername,
			&online, &ab.LoginName, &same, &ab.CollectionID, &ab.CreatedAt, &ab.UpdatedAt); err != nil {
			return nil, err
		}
		ab.ForceAlwaysRelay = force == 1
		ab.Online = online == 1
		ab.SameServer = same == 1
		out = append(out, ab)
	}
	return out, rows.Err()
}

func (db *DB) AddAddressBook(ab *model.AddressBook) error {
	t := now()
	tags := ab.Tags
	if tags == "" {
		tags = "[]"
	}
	force, online, same := boolInt(ab.ForceAlwaysRelay), boolInt(ab.Online), boolInt(ab.SameServer)
	res, err := db.Exec(`INSERT INTO address_books(id_str,username,password,hostname,alias,platform,tags,hash,user_id,
		force_always_relay,rdp_port,rdp_username,online,login_name,same_server,collection_id,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		ab.PeerID, ab.Username, ab.Password, ab.Hostname, ab.Alias, ab.Platform, tags, ab.Hash, ab.UserID,
		force, ab.RdpPort, ab.RdpUsername, online, ab.LoginName, same, ab.CollectionID, t, t)
	if err != nil {
		return err
	}
	ab.RowID, _ = res.LastInsertId()
	ab.CreatedAt, ab.UpdatedAt = t, t
	return nil
}

func (db *DB) DeleteAddressBook(userID, cid uint, peerID string) error {
	_, err := db.Exec(`DELETE FROM address_books WHERE user_id=? AND collection_id=? AND id_str=?`,
		userID, cid, peerID)
	return err
}

func (db *DB) UpdateAddressBookFields(userID, cid uint, peerID string, fields map[string]interface{}) error {
	sets := []string{}
	args := []interface{}{}
	for k, v := range fields {
		sets = append(sets, k+"=?")
		args = append(args, v)
	}
	if len(sets) == 0 {
		return nil
	}
	sets = append(sets, "updated_at=?")
	args = append(args, now(), userID, cid, peerID)
	_, err := db.Exec(`UPDATE address_books SET `+joinStrings(sets, ",")+` WHERE user_id=? AND collection_id=? AND id_str=?`, args...)
	return err
}

// SyncAddressBooks 全量同步：先删后插（同 reference 实现），tags 保留客户端传的数组。
func (db *DB) SyncAddressBooks(userID, cid uint, peers []*dto.AbPeerItem) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`DELETE FROM address_books WHERE user_id=? AND collection_id=?`, userID, cid); err != nil {
		return err
	}
	t := now()
	for _, p := range peers {
		tags, _ := json.Marshal(p.Tags)
		if _, err = tx.Exec(`INSERT INTO address_books(id_str,username,password,hostname,alias,platform,tags,hash,user_id,
			force_always_relay,rdp_port,rdp_username,online,login_name,same_server,collection_id,created_at,updated_at)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			p.ID, p.Username, p.Password, p.Hostname, p.Alias, p.Platform, string(tags), p.Hash, userID,
			boolInt(p.ForceAlwaysRelay == "true"), p.RdpPort, p.RdpUsername,
			boolInt(p.Online), p.LoginName, boolInt(p.SameServer), cid, t, t); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ---- tags ----

func (db *DB) ListTags(userID, cid uint) ([]*model.Tag, error) {
	rows, err := db.Query(`SELECT id,name,user_id,color,collection_id,created_at FROM tags
		WHERE user_id=? AND collection_id=? ORDER BY id`, userID, cid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Tag
	for rows.Next() {
		t := &model.Tag{}
		if err := rows.Scan(&t.ID, &t.Name, &t.UserID, &t.Color, &t.CollectionID, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (db *DB) AddTag(userID, cid uint, name string, color uint) error {
	var exists int
	if err := db.QueryRow(`SELECT COUNT(*) FROM tags WHERE user_id=? AND collection_id=? AND name=?`,
		userID, cid, name).Scan(&exists); err != nil {
		return err
	}
	if exists > 0 {
		return errors.New("tag exists")
	}
	_, err := db.Exec(`INSERT INTO tags(name,user_id,color,collection_id,created_at) VALUES(?,?,?,?,?)`,
		name, userID, color, cid, now())
	return err
}

func (db *DB) RenameTag(userID, cid uint, oldName, newName string) error {
	_, err := db.Exec(`UPDATE tags SET name=? WHERE user_id=? AND collection_id=? AND name=?`,
		newName, userID, cid, oldName)
	if err == nil {
		// 同步地址簿条目里的 tags 数组中的标签名
		abs, err2 := db.ListAddressBooks(userID, cid)
		if err2 == nil {
			for _, ab := range abs {
				var tags []string
				if json.Unmarshal([]byte(ab.Tags), &tags) == nil {
					changed := false
					for i, tg := range tags {
						if tg == oldName {
							tags[i] = newName
							changed = true
						}
					}
					if changed {
						b, _ := json.Marshal(tags)
						_ = db.UpdateAddressBookFields(userID, cid, ab.PeerID, map[string]interface{}{"tags": string(b)})
					}
				}
			}
		}
	}
	return err
}

func (db *DB) UpdateTagColor(userID, cid uint, name string, color uint) error {
	_, err := db.Exec(`UPDATE tags SET color=? WHERE user_id=? AND collection_id=? AND name=?`,
		color, userID, cid, name)
	return err
}

func (db *DB) DeleteTag(userID, cid uint, name string) error {
	if _, err := db.Exec(`DELETE FROM tags WHERE user_id=? AND collection_id=? AND name=?`, userID, cid, name); err != nil {
		return err
	}
	// 从地址簿条目中移除该标签
	abs, err := db.ListAddressBooks(userID, cid)
	if err != nil {
		return err
	}
	for _, ab := range abs {
		var tags []string
		if json.Unmarshal([]byte(ab.Tags), &tags) == nil {
			var kept []string
			changed := false
			for _, tg := range tags {
				if tg == name {
					changed = true
					continue
				}
				kept = append(kept, tg)
			}
			if changed {
				b, _ := json.Marshal(kept)
				_ = db.UpdateAddressBookFields(userID, cid, ab.PeerID, map[string]interface{}{"tags": string(b)})
			}
		}
	}
	return nil
}

// SyncTags 按 tag_colors 全量同步标签。
func (db *DB) SyncTags(userID, cid uint, colors map[string]uint) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`DELETE FROM tags WHERE user_id=? AND collection_id=?`, userID, cid); err != nil {
		return err
	}
	t := now()
	for name, color := range colors {
		if _, err = tx.Exec(`INSERT INTO tags(name,user_id,color,collection_id,created_at) VALUES(?,?,?,?,?)`,
			name, userID, color, cid, t); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ---- collections & share rules ----

func (db *DB) GetCollection(id uint) (*model.AddressBookCollection, error) {
	col := &model.AddressBookCollection{}
	err := db.QueryRow(`SELECT id,user_id,name,created_at,updated_at FROM ab_collections WHERE id=?`, id).
		Scan(&col.ID, &col.UserID, &col.Name, &col.CreatedAt, &col.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return col, err
}

func (db *DB) ListCollectionsByUser(userID uint) ([]*model.AddressBookCollection, error) {
	rows, err := db.Query(`SELECT id,user_id,name,created_at,updated_at FROM ab_collections WHERE user_id=? ORDER BY id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.AddressBookCollection
	for rows.Next() {
		col := &model.AddressBookCollection{}
		if err := rows.Scan(&col.ID, &col.UserID, &col.Name, &col.CreatedAt, &col.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, col)
	}
	return out, rows.Err()
}

// GetShareRuleFor 查询 targetUser 对某集合的有效规则（与参考实现语义对齐：
// type=1 个人共享，to_id=被授权人，按最大规则取值）。
func (db *DB) GetShareRuleFor(targetUser, cid uint) (int, error) {
	var rule int
	err := db.QueryRow(`SELECT COALESCE(MAX(rule),0) FROM ab_share_rules
		WHERE type=1 AND to_id=? AND collection_id=?`, targetUser, cid).Scan(&rule)
	return rule, err
}

// SharedItem 共享列表项。
type SharedItem struct {
	Guid  string `json:"guid"`
	Name  string `json:"name"`
	Owner string `json:"owner"`
	Note  string `json:"note"`
	Rule  int    `json:"rule"`
}

// ListSharedToUser 被共享给 targetUser 的集合列表。
func (db *DB) ListSharedToUser(targetUser uint) ([]*SharedItem, error) {
	rows, err := db.Query(`SELECT c.id,c.name,c.user_id,MAX(r.rule) AS rule,u.username
		FROM ab_share_rules r
		JOIN ab_collections c ON c.id=r.collection_id
		JOIN users u ON u.id=c.user_id
		WHERE r.type=1 AND r.to_id=?
		GROUP BY c.id,c.name,c.user_id,u.username`, targetUser)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*SharedItem
	for rows.Next() {
		var id, ownerID uint
		var name, owner string
		var rule int
		if err := rows.Scan(&id, &name, &ownerID, &rule, &owner); err != nil {
			return nil, err
		}
		out = append(out, &SharedItem{
			Guid: "0-" + uintStr(ownerID) + "-" + uintStr(id), Name: name,
			Owner: owner, Rule: rule,
		})
	}
	return out, rows.Err()
}

// ---- helpers ----

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func uintStr(v uint) string {
	return strconv.FormatUint(uint64(v), 10)
}

func joinStrings(arr []string, sep string) string {
	out := ""
	for i, s := range arr {
		if i > 0 {
			out += sep
		}
		out += s
	}
	return out
}

var _ = time.Now // 保底引用

// ---- 管理台：集合与规则 CRUD ----

func (db *DB) CreateCollection(userID uint, name string) (*model.AddressBookCollection, error) {
	t := now()
	res, err := db.Exec(`INSERT INTO ab_collections(user_id,name,created_at,updated_at) VALUES(?,?,?,?)`,
		userID, name, t, t)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &model.AddressBookCollection{ID: uint(id), UserID: userID, Name: name, CreatedAt: t, UpdatedAt: t}, nil
}

func (db *DB) DeleteCollection(id uint) error {
	if _, err := db.Exec(`DELETE FROM ab_collections WHERE id=?`, id); err != nil {
		return err
	}
	if _, err := db.Exec(`DELETE FROM ab_share_rules WHERE collection_id=?`, id); err != nil {
		return err
	}
	_, err := db.Exec(`DELETE FROM address_books WHERE collection_id=?`, id)
	return err
}

func (db *DB) ListShareRules(collectionID uint) ([]map[string]interface{}, error) {
	rows, err := db.Query(`SELECT r.id,r.user_id,u.username,r.rule,r.type,r.to_id,r.created_at
		FROM ab_share_rules r LEFT JOIN users u ON u.id=r.to_id
		WHERE r.collection_id=? ORDER BY r.id`, collectionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []map[string]interface{}
	for rows.Next() {
		var id, uid, toID, typ, rule, createdAt int64
		var username sql.NullString
		if err := rows.Scan(&id, &uid, &username, &rule, &typ, &toID, &createdAt); err != nil {
			return nil, err
		}
		out = append(out, map[string]interface{}{
			"id": id, "user_id": uid, "username": username.String,
			"rule": rule, "type": typ, "to_id": toID, "created_at": createdAt,
		})
	}
	return out, rows.Err()
}

// CreateShareRule 创建个人共享规则：user_id=集合所有者，to_id=被授权人（参考实现语义）。
func (db *DB) CreateShareRule(collectionID, ownerID, toID uint, rule int) error {
	_, err := db.Exec(`INSERT INTO ab_share_rules(user_id,collection_id,rule,type,to_id,created_at)
		VALUES(?,?,?,1,?,?)`, ownerID, collectionID, rule, toID, now())
	return err
}

func (db *DB) DeleteShareRule(id uint) error {
	_, err := db.Exec(`DELETE FROM ab_share_rules WHERE id=?`, id)
	return err
}

// ListCollectionsByUserAll 管理台用：全部集合。
func (db *DB) ListCollectionsByUserAll() ([]map[string]interface{}, error) {
	rows, err := db.Query(`SELECT c.id,c.user_id,c.name,c.created_at,u.username,
		(SELECT COUNT(*) FROM address_books a WHERE a.collection_id=c.id) AS dev_cnt,
		(SELECT COUNT(*) FROM ab_share_rules r WHERE r.collection_id=c.id) AS rule_cnt
		FROM ab_collections c LEFT JOIN users u ON u.id=c.user_id ORDER BY c.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []map[string]interface{}
	for rows.Next() {
		var id, uid, createdAt, devCnt, ruleCnt int64
		var name string
		var username sql.NullString
		if err := rows.Scan(&id, &uid, &name, &createdAt, &username, &devCnt, &ruleCnt); err != nil {
			return nil, err
		}
		out = append(out, map[string]interface{}{
			"id": id, "user_id": uid, "name": name,
			"created_at": createdAt, "username": username.String,
			"device_count": devCnt, "rule_count": ruleCnt,
		})
	}
	return out, rows.Err()
}

// ListCollectionDevices 列出某共享集合内的地址簿条目（设备卡片展示）。
func (db *DB) ListCollectionDevices(collectionID uint) ([]map[string]interface{}, error) {
	rows, err := db.Query(`SELECT row_id,id_str,hostname,alias,platform,username,online
		FROM address_books WHERE collection_id=? ORDER BY row_id`, collectionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []map[string]interface{}
	for rows.Next() {
		var rowID, online int64
		var idStr, hostname, alias, platform, username string
		if err := rows.Scan(&rowID, &idStr, &hostname, &alias, &platform, &username, &online); err != nil {
			return nil, err
		}
		out = append(out, map[string]interface{}{
			"row_id": rowID, "id": idStr, "hostname": hostname, "alias": alias,
			"platform": platform, "username": username, "online": online,
		})
	}
	return out, rows.Err()
}
