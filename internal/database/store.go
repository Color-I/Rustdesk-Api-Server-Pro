package database

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"raspro/internal/model"
)

var ErrNotFound = errors.New("not found")

func now() int64 { return time.Now().Unix() }

// NewToken 生成 64 位十六进制随机 token。
func NewToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// ---- users ----

func (db *DB) GetUserByID(id uint) (*model.User, error) {
	u := &model.User{}
	err := db.QueryRow(`SELECT id,username,email,note,password,status,is_admin,group_id,created_at,updated_at
		FROM users WHERE id=?`, id).
		Scan(&u.ID, &u.Username, &u.Email, &u.Note, &u.Password, &u.Status, &u.IsAdmin, &u.GroupID, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return u, err
}

func (db *DB) GetUserByName(username string) (*model.User, error) {
	u := &model.User{}
	err := db.QueryRow(`SELECT id,username,email,note,password,status,is_admin,group_id,created_at,updated_at
		FROM users WHERE username=?`, username).
		Scan(&u.ID, &u.Username, &u.Email, &u.Note, &u.Password, &u.Status, &u.IsAdmin, &u.GroupID, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return u, err
}

func (db *DB) CountUsers() (int, error) {
	var n int
	err := db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	return n, err
}

func (db *DB) CreateUser(u *model.User, passwordHash string) error {
	t := now()
	res, err := db.Exec(`INSERT INTO users(username,email,note,password,status,is_admin,group_id,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?)`,
		u.Username, u.Email, u.Note, passwordHash, u.Status, u.IsAdmin, u.GroupID, t, t)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	u.ID = uint(id)
	u.CreatedAt, u.UpdatedAt = t, t
	return nil
}

// ---- tokens ----

func (db *DB) GetToken(token string) (*model.UserToken, error) {
	t := &model.UserToken{}
	err := db.QueryRow(`SELECT id,token,user_id,ip,client,expires_at,created_at,updated_at
		FROM user_tokens WHERE token=?`, token).
		Scan(&t.ID, &t.Token, &t.UserID, &t.IP, &t.Client, &t.ExpiresAt, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if t.ExpiresAt > 0 && t.ExpiresAt < now() {
		return nil, nil // 过期
	}
	return t, nil
}

func (db *DB) CreateToken(token string, userID uint, ip string, client int, days int) error {
	t := now()
	_, err := db.Exec(`INSERT INTO user_tokens(token,user_id,ip,client,expires_at,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?)`,
		token, userID, ip, client, t+int64(days)*86400, t, t)
	return err
}

func (db *DB) TouchToken(token string, nowTS, newExp int64) error {
	_, err := db.Exec(`UPDATE user_tokens SET updated_at=?, expires_at=? WHERE token=?`,
		nowTS, newExp, token)
	return err
}

func (db *DB) DeleteToken(token string) error {
	_, err := db.Exec(`DELETE FROM user_tokens WHERE token=?`, token)
	return err
}

// ---- peers ----

func (db *DB) GetPeerByIDStr(idStr string) (*model.Peer, error) {
	p := &model.Peer{}
	err := db.QueryRow(`SELECT id,id_str,uuid,cpu,hostname,memory,os,username,version,user_id,last_online,last_online_ip,note,created_at,updated_at
		FROM peers WHERE id_str=?`, idStr).
		Scan(&p.ID, &p.PeerID, &p.UUID, &p.CPU, &p.Hostname, &p.Memory, &p.Os, &p.Username, &p.Version,
			&p.UserID, &p.LastOnline, &p.LastOnlineIP, &p.Note, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return p, err
}

func (db *DB) TouchPeerOnline(idStr, ip string, ts int64) error {
	_, err := db.Exec(`UPDATE peers SET last_online=?, last_online_ip=?, updated_at=? WHERE id_str=?`,
		ts, ip, ts, idStr)
	return err
}

// UpsertPeer 新建或更新设备信息（心跳/上报异步调用）。
// 注意：user_id 只在「本次能确定归属（>0）」时才覆盖，否则保留库里的值。
// 因为 sysinfo 与登录绑定是并发异步的：若把 0 直接写回，会覆盖掉刚绑定好的归属。
func (db *DB) UpsertPeer(p *model.Peer) error {
	t := now()
	res, err := db.Exec(`UPDATE peers SET uuid=?,cpu=?,hostname=?,memory=?,os=?,username=?,version=?,
		user_id=CASE WHEN ?>0 THEN ? ELSE user_id END, updated_at=?,last_online=?
		WHERE id_str=?`,
		p.UUID, p.CPU, p.Hostname, p.Memory, p.Os, p.Username, p.Version, p.UserID, p.UserID, t, t, p.PeerID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n > 0 {
		return nil
	}
	_, err = db.Exec(`INSERT INTO peers(id_str,uuid,cpu,hostname,memory,os,username,version,user_id,last_online,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`,
		p.PeerID, p.UUID, p.CPU, p.Hostname, p.Memory, p.Os, p.Username, p.Version, p.UserID, t, t, t)
	return err
}

// BindPeerToUser 客户端登录成功后，把该设备直接归属到登录用户。
// 必须在这里显式绑定：登录日志是异步写入的，而客户端 sysinfo 往往紧跟着登录
// 就开始上报，靠 sysinfo 反查登录日志会因写入竞态拿到 0，设备就永远挂在
// 「未分配」下——表现就是用户管理里该用户的设备数一直是 0。
// 设备尚未上报过 sysinfo 时先建一条最小档案，保证设备数立刻正确。
func (db *DB) BindPeerToUser(idStr, uuid, osName string, uid uint) error {
	if idStr == "" || uid == 0 {
		return nil
	}
	existing, err := db.GetPeerByIDStr(idStr)
	if err != nil {
		return err
	}
	t := now()
	if existing == nil {
		_, err = db.Exec(`INSERT INTO peers(id_str,uuid,os,user_id,last_online,created_at,updated_at)
			VALUES(?,?,?,?,0,?,?)`, idStr, uuid, osName, uid, t, t)
		return err
	}
	_, err = db.Exec(`UPDATE peers SET user_id=?,
		uuid=CASE WHEN uuid='' THEN ? ELSE uuid END,
		os=CASE WHEN os='' THEN ? ELSE os END,
		updated_at=? WHERE id_str=?`, uid, uuid, osName, t, idStr)
	return err
}

// FindLatestUserIDByUuid 从登录日志反查设备归属用户。
func (db *DB) FindLatestUserIDByUuid(uuid, deviceID string) uint {
	var uid uint
	err := db.QueryRow(`SELECT user_id FROM login_logs WHERE uuid=? AND device_id=? ORDER BY id DESC LIMIT 1`,
		uuid, deviceID).Scan(&uid)
	if err != nil {
		return 0
	}
	return uid
}

// ---- audit ----

func (db *DB) InsertAuditConn(a *model.AuditConn) error {
	a.CreatedAt = now()
	res, err := db.Exec(`INSERT INTO audit_conn(action,conn_id,peer_id,from_peer,from_name,ip,session_id,type,uuid,close_time,created_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
		a.Action, a.ConnID, a.PeerID, a.FromPeer, a.FromName, a.IP, a.SessionID, a.Type, a.UUID, a.CloseTime, a.CreatedAt)
	if err != nil {
		return err
	}
	a.ID, _ = res.LastInsertId()
	return nil
}

func (db *DB) GetAuditConn(peerID string, connID int64) (*model.AuditConn, error) {
	a := &model.AuditConn{}
	err := db.QueryRow(`SELECT id,action,conn_id,peer_id,from_peer,from_name,ip,session_id,type,uuid,close_time,created_at
		FROM audit_conn WHERE peer_id=? AND conn_id=? ORDER BY id DESC LIMIT 1`, peerID, connID).
		Scan(&a.ID, &a.Action, &a.ConnID, &a.PeerID, &a.FromPeer, &a.FromName, &a.IP, &a.SessionID, &a.Type, &a.UUID, &a.CloseTime, &a.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return a, err
}

func (db *DB) CloseAuditConn(id int64, closeTime int64) error {
	_, err := db.Exec(`UPDATE audit_conn SET close_time=? WHERE id=?`, closeTime, id)
	return err
}

func (db *DB) InsertAuditFile(a *model.AuditFile) error {
	a.CreatedAt = now()
	_, err := db.Exec(`INSERT INTO audit_file(peer_id,from_peer,from_name,ip,num,path,info,is_file,type,uuid,created_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
		a.PeerID, a.FromPeer, a.FromName, a.IP, a.Num, a.Path, a.Info, a.IsFile, a.Type, a.UUID, a.CreatedAt)
	return err
}

// ---- login logs ----

func (db *DB) InsertLoginLog(l *model.LoginLog) error {
	l.CreatedAt = now()
	_, err := db.Exec(`INSERT INTO login_logs(user_id,ip,client,device_id,uuid,platform,type,created_at)
		VALUES(?,?,?,?,?,?,?,?)`,
		l.UserID, l.IP, l.Client, l.DeviceID, l.UUID, l.Platform, l.Type, l.CreatedAt)
	return err
}

// UpdateAuditConn 空心跳补全连接审计的发起方信息。
func (db *DB) UpdateAuditConn(id int64, fromPeer, fromName, sessionID string, typ int) error {
	_, err := db.Exec(`UPDATE audit_conn SET from_peer=?, from_name=?, session_id=?, type=? WHERE id=?`,
		fromPeer, fromName, sessionID, typ, id)
	return err
}

// ---- 列表查询 ----

func (db *DB) ListUsers(page, size int) ([]*model.User, error) {
	rows, err := db.Query(`SELECT id,username,email,note,password,status,is_admin,group_id,created_at,updated_at
		FROM users ORDER BY id LIMIT ? OFFSET ?`, size, (page-1)*size)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.User
	for rows.Next() {
		u := &model.User{}
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Note, &u.Password, &u.Status,
			&u.IsAdmin, &u.GroupID, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (db *DB) ListPeers(all bool, curUserID uint, page, size int) ([]*model.Peer, int, error) {
	where := "WHERE 1=1"
	args := []interface{}{}
	if !all {
		where = "WHERE user_id=?"
		args = append(args, curUserID)
	}
	var total int
	if err := db.QueryRow(`SELECT COUNT(*) FROM peers `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, size, (page-1)*size)
	rows, err := db.Query(`SELECT id,id_str,uuid,cpu,hostname,memory,os,username,version,user_id,last_online,last_online_ip,note,created_at,updated_at,group_id,color
		FROM peers `+where+` ORDER BY last_online DESC LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []*model.Peer{}
	for rows.Next() {
		p := &model.Peer{}
		if err := rows.Scan(&p.ID, &p.PeerID, &p.UUID, &p.CPU, &p.Hostname, &p.Memory, &p.Os,
			&p.Username, &p.Version, &p.UserID, &p.LastOnline, &p.LastOnlineIP, &p.Note, &p.CreatedAt, &p.UpdatedAt, &p.GroupID, &p.Color); err != nil {
			return nil, 0, err
		}
		out = append(out, p)
	}
	return out, total, rows.Err()
}

// ---- 管理台统计 ----

func (db *DB) CountPeers() (int, error) {
	var n int
	err := db.QueryRow(`SELECT COUNT(*) FROM peers`).Scan(&n)
	return n, err
}

func (db *DB) CountOnlinePeers() (int, error) {
	var n int
	err := db.QueryRow(`SELECT COUNT(*) FROM peers WHERE last_online > ?`, time.Now().Unix()-180).Scan(&n)
	return n, err
}

func (db *DB) CountTodayAuditConns() (int, error) {
	var n int
	err := db.QueryRow(`SELECT COUNT(*) FROM audit_conn WHERE created_at >= ?`, startOfToday()).Scan(&n)
	return n, err
}

func (db *DB) CountTodayLogins() (int, error) {
	var n int
	err := db.QueryRow(`SELECT COUNT(*) FROM login_logs WHERE created_at >= ?`, startOfToday()).Scan(&n)
	return n, err
}

func startOfToday() int64 {
	t := time.Now()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location()).Unix()
}

// ---- 管理台用户 CRUD ----

func (db *DB) SearchUsers(page, size int, keyword string) ([]*model.User, int, error) {
	where := "WHERE 1=1"
	args := []interface{}{}
	if keyword != "" {
		where += " AND (username LIKE ? OR email LIKE ?)"
		kw := "%" + keyword + "%"
		args = append(args, kw, kw)
	}
	var total int
	if err := db.QueryRow(`SELECT COUNT(*) FROM users `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, size, (page-1)*size)
	rows, err := db.Query(`SELECT id,username,email,note,password,status,is_admin,group_id,created_at,updated_at
		FROM users `+where+` ORDER BY id LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []*model.User
	for rows.Next() {
		u := &model.User{}
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Note, &u.Password, &u.Status,
			&u.IsAdmin, &u.GroupID, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, u)
	}
	return out, total, rows.Err()
}

func (db *DB) UpdateUserProfile(u *model.User) error {
	_, err := db.Exec(`UPDATE users SET email=?, note=?, status=?, updated_at=? WHERE id=?`,
		u.Email, u.Note, u.Status, time.Now().Unix(), u.ID)
	return err
}

func (db *DB) UpdateUserPassword(id uint, hash string) error {
	_, err := db.Exec(`UPDATE users SET password=?, updated_at=? WHERE id=?`,
		hash, time.Now().Unix(), id)
	return err
}

func (db *DB) DeleteUser(id uint) error {
	// 先解除该用户名下设备的归属，避免产生指向不存在用户的孤儿设备
	if _, err := db.Exec(`UPDATE peers SET user_id=0 WHERE user_id=?`, id); err != nil {
		return err
	}
	if _, err := db.Exec(`DELETE FROM users WHERE id=?`, id); err != nil {
		return err
	}
	_, err := db.Exec(`DELETE FROM user_tokens WHERE user_id=?`, id)
	return err
}

// CountPeersByUserIDs 批量统计每个用户的设备数，用于用户列表展示。
func (db *DB) CountPeersByUserIDs() (map[uint]int, error) {
	rows, err := db.Query(`SELECT user_id, COUNT(*) FROM peers WHERE user_id>0 GROUP BY user_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[uint]int)
	for rows.Next() {
		var uid uint
		var n int
		if err := rows.Scan(&uid, &n); err != nil {
			return nil, err
		}
		out[uid] = n
	}
	return out, rows.Err()
}

// ListPeersByOwner 列出指定用户名下的设备（用户管理展开用）。
func (db *DB) ListPeersByOwner(userID uint) ([]*model.Peer, error) {
	rows, err := db.Query(`SELECT id_str,hostname,os,last_online,last_online_ip
		FROM peers WHERE user_id=? ORDER BY last_online DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*model.Peer{}
	for rows.Next() {
		p := &model.Peer{}
		if err := rows.Scan(&p.PeerID, &p.Hostname, &p.Os, &p.LastOnline, &p.LastOnlineIP); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// UpdatePeerOwner 显式设置设备归属用户（userID=0 表示解绑）。
func (db *DB) UpdatePeerOwner(idStr string, userID uint) error {
	_, err := db.Exec(`UPDATE peers SET user_id=?, updated_at=? WHERE id_str=?`, userID, now(), idStr)
	return err
}

// SetPeerColor 设置设备标签颜色（0=无）。
func (db *DB) SetPeerColor(idStr string, color int) error {
	_, err := db.Exec(`UPDATE peers SET color=?, updated_at=? WHERE id_str=?`, color, now(), idStr)
	return err
}

func (db *DB) DeleteTokensByUser(id uint) error {
	_, err := db.Exec(`DELETE FROM user_tokens WHERE user_id=?`, id)
	return err
}

// ---- 管理台设备 ----

func (db *DB) SearchPeers(page, size int, keyword string, filterUser, filterGroup uint, filterOnline *int) ([]*model.Peer, int, error) {
	where := "WHERE 1=1"
	args := []interface{}{}
	if keyword != "" {
		where += " AND (id_str LIKE ? OR hostname LIKE ? OR os LIKE ? OR username LIKE ? OR note LIKE ?)"
		kw := "%" + keyword + "%"
		for i := 0; i < 5; i++ {
			args = append(args, kw)
		}
	}
	if filterUser > 0 {
		where += " AND user_id=?"
		args = append(args, filterUser)
	}
	if filterGroup > 0 {
		where += " AND group_id=?"
		args = append(args, filterGroup)
	}
	if filterOnline != nil {
		if *filterOnline == 1 {
			where += " AND last_online>?"
			args = append(args, now()-180)
		} else {
			where += " AND (last_online=0 OR last_online<=?)"
			args = append(args, now()-180)
		}
	}
	var total int
	if err := db.QueryRow(`SELECT COUNT(*) FROM peers `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, size, (page-1)*size)
	rows, err := db.Query(`SELECT id,id_str,uuid,cpu,hostname,memory,os,username,version,user_id,last_online,last_online_ip,note,created_at,updated_at,group_id,color
		FROM peers `+where+` ORDER BY last_online DESC LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []*model.Peer{}
	for rows.Next() {
		p := &model.Peer{}
		if err := rows.Scan(&p.ID, &p.PeerID, &p.UUID, &p.CPU, &p.Hostname, &p.Memory, &p.Os,
			&p.Username, &p.Version, &p.UserID, &p.LastOnline, &p.LastOnlineIP, &p.Note, &p.CreatedAt, &p.UpdatedAt, &p.GroupID, &p.Color); err != nil {
			return nil, 0, err
		}
		out = append(out, p)
	}
	return out, total, rows.Err()
}

func (db *DB) UpdatePeerNote(idStr string, note string) error {
	_, err := db.Exec(`UPDATE peers SET note=?, updated_at=? WHERE id_str=?`, note, time.Now().Unix(), idStr)
	return err
}

func (db *DB) DeletePeer(idStr string) error {
	_, err := db.Exec(`DELETE FROM peers WHERE id_str=?`, idStr)
	return err
}

// ---- 管理台审计/日志查询 ----

func (db *DB) SearchAuditConns(page, size int, keyword string, dateFrom, dateTo int64) ([]*model.AuditConn, int, error) {
	where := "WHERE 1=1"
	args := []interface{}{}
	if keyword != "" {
		where += " AND (peer_id LIKE ? OR from_peer LIKE ? OR from_name LIKE ? OR ip LIKE ?)"
		kw := "%" + keyword + "%"
		for i := 0; i < 4; i++ {
			args = append(args, kw)
		}
	}
	if dateFrom > 0 {
		where += " AND created_at>=?"
		args = append(args, dateFrom)
	}
	if dateTo > 0 {
		where += " AND created_at<=?"
		args = append(args, dateTo)
	}
	var total int
	if err := db.QueryRow(`SELECT COUNT(*) FROM audit_conn `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, size, (page-1)*size)
	rows, err := db.Query(`SELECT id,action,conn_id,peer_id,from_peer,from_name,ip,session_id,type,uuid,close_time,created_at
		FROM audit_conn `+where+` ORDER BY id DESC LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []*model.AuditConn
	for rows.Next() {
		a := &model.AuditConn{}
		if err := rows.Scan(&a.ID, &a.Action, &a.ConnID, &a.PeerID, &a.FromPeer, &a.FromName,
			&a.IP, &a.SessionID, &a.Type, &a.UUID, &a.CloseTime, &a.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, a)
	}
	return out, total, rows.Err()
}

func (db *DB) SearchAuditFiles(page, size int, keyword string, dateFrom, dateTo int64) ([]*model.AuditFile, int, error) {
	where := "WHERE 1=1"
	args := []interface{}{}
	if keyword != "" {
		where += " AND (peer_id LIKE ? OR from_peer LIKE ? OR path LIKE ?)"
		kw := "%" + keyword + "%"
		for i := 0; i < 3; i++ {
			args = append(args, kw)
		}
	}
	if dateFrom > 0 {
		where += " AND created_at>=?"
		args = append(args, dateFrom)
	}
	if dateTo > 0 {
		where += " AND created_at<=?"
		args = append(args, dateTo)
	}
	var total int
	if err := db.QueryRow(`SELECT COUNT(*) FROM audit_file `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, size, (page-1)*size)
	rows, err := db.Query(`SELECT id,peer_id,from_peer,from_name,ip,num,path,info,is_file,type,uuid,created_at
		FROM audit_file `+where+` ORDER BY id DESC LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []*model.AuditFile
	for rows.Next() {
		a := &model.AuditFile{}
		var isFile int
		if err := rows.Scan(&a.ID, &a.PeerID, &a.FromPeer, &a.FromName, &a.IP, &a.Num,
			&a.Path, &a.Info, &isFile, &a.Type, &a.UUID, &a.CreatedAt); err != nil {
			return nil, 0, err
		}
		a.IsFile = isFile == 1
		out = append(out, a)
	}
	return out, total, rows.Err()
}

func (db *DB) ListLoginLogs(page, size int, keyword string, userID uint, dateFrom, dateTo int64) ([]map[string]interface{}, int, error) {
	where := "WHERE 1=1"
	args := []interface{}{}
	if keyword != "" {
		where += " AND (u.username LIKE ? OR l.ip LIKE ? OR l.device_id LIKE ?)"
		kw := "%" + keyword + "%"
		for i := 0; i < 3; i++ {
			args = append(args, kw)
		}
	}
	if userID > 0 {
		where += " AND l.user_id=?"
		args = append(args, userID)
	}
	if dateFrom > 0 {
		where += " AND l.created_at>=?"
		args = append(args, dateFrom)
	}
	if dateTo > 0 {
		where += " AND l.created_at<=?"
		args = append(args, dateTo)
	}
	var total int
	if err := db.QueryRow(`SELECT COUNT(*) FROM login_logs l LEFT JOIN users u ON u.id=l.user_id `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	qargs := append(append([]interface{}{}, args...), size, (page-1)*size)
	rows, err := db.Query(`SELECT l.id,l.user_id,u.username,l.ip,l.client,l.device_id,l.uuid,l.platform,l.type,l.created_at
		FROM login_logs l LEFT JOIN users u ON u.id=l.user_id `+where+`
		ORDER BY l.id DESC LIMIT ? OFFSET ?`, qargs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []map[string]interface{}
	for rows.Next() {
		var id, uid, client, typ, createdAt int64
		var username, ip, deviceID, uuid, platform sql.NullString
		if err := rows.Scan(&id, &uid, &username, &ip, &client, &deviceID, &uuid, &platform, &typ, &createdAt); err != nil {
			return nil, 0, err
		}
		out = append(out, map[string]interface{}{
			"id": id, "user_id": uid, "username": username.String, "ip": ip.String,
			"client": client, "device_id": deviceID.String, "uuid": uuid.String,
			"platform": platform.String, "type": typ, "created_at": createdAt,
		})
	}
	return out, total, rows.Err()
}

// ---- settings ----

func (db *DB) GetSetting(key string) (string, error) {
	var v string
	err := db.QueryRow(`SELECT value FROM settings WHERE key=?`, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return v, err
}

func (db *DB) SetSetting(key, value string) error {
	_, err := db.Exec(`INSERT INTO settings(key,value) VALUES(?,?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

// ---- 日志保留 ----

// DeleteOldLogs 删除 retention_days 天前的审计与登录日志（0 表示关闭清理）。
func (db *DB) DeleteOldLogs(retentionDays int) (int64, error) {
	if retentionDays <= 0 {
		return 0, nil
	}
	cutoff := time.Now().Unix() - int64(retentionDays)*86400
	var total int64
	for _, table := range []string{"audit_conn", "audit_file", "login_logs"} {
		res, err := db.Exec(`DELETE FROM `+table+` WHERE created_at < ?`, cutoff)
		if err != nil {
			return total, err
		}
		n, _ := res.RowsAffected()
		total += n
	}
	return total, nil
}

// PurgeExpiredAuthData 清理过期的临时数据：密码重置令牌、注册验证码、过期 user token。
func (db *DB) PurgeExpiredAuthData() (int64, error) {
	nowTS := time.Now().Unix()
	var total int64
	for _, q := range []struct{ sql string }{
		{`DELETE FROM password_resets WHERE expires_at < ?`},
		{`DELETE FROM register_codes WHERE expires_at < ?`},
		{`DELETE FROM user_tokens WHERE expires_at > 0 AND expires_at < ?`},
	} {
		res, err := db.Exec(q.sql, nowTS)
		if err != nil {
			return total, err
		}
		n, _ := res.RowsAffected()
		total += n
	}
	return total, nil
}

// ClearLogs 清空指定日志表：conn / file / logins。
func (db *DB) ClearLogs(scope string) error {
	switch scope {
	case "conn":
		_, err := db.Exec(`DELETE FROM audit_conn`)
		return err
	case "file":
		_, err := db.Exec(`DELETE FROM audit_file`)
		return err
	case "logins":
		_, err := db.Exec(`DELETE FROM login_logs`)
		return err
	}
	return fmt.Errorf("unknown scope")
}

// ---- 找回密码 / 注册验证码 ----

// PasswordReset 密码重置令牌。
type PasswordReset struct {
	Token     string
	UserID    uint
	ExpiresAt int64
}

func (db *DB) CreatePasswordReset(token string, userID uint, ttlSec int64) error {
	_, err := db.Exec(`INSERT INTO password_resets(token,user_id,expires_at,created_at) VALUES(?,?,?,?)`,
		token, userID, time.Now().Unix()+ttlSec, time.Now().Unix())
	return err
}

func (db *DB) GetPasswordReset(token string) (uint, error) {
	var uid int64
	var exp int64
	err := db.QueryRow(`SELECT user_id, expires_at FROM password_resets WHERE token=?`, token).Scan(&uid, &exp)
	if err != nil {
		return 0, err
	}
	if exp < time.Now().Unix() {
		_ = db.DeletePasswordReset(token)
		return 0, sql.ErrNoRows
	}
	return uint(uid), nil
}

func (db *DB) DeletePasswordReset(token string) error {
	_, err := db.Exec(`DELETE FROM password_resets WHERE token=?`, token)
	return err
}

// RegisterCode 邮箱注册验证码。
func (db *DB) SaveRegisterCode(email, code string, ttlSec int64) error {
	_, err := db.Exec(`INSERT INTO register_codes(email,code,expires_at,created_at) VALUES(?,?,?,?)`,
		strings.ToLower(email), code, time.Now().Unix()+ttlSec, time.Now().Unix())
	return err
}

func (db *DB) CheckRegisterCode(email, code string) bool {
	var n int
	err := db.QueryRow(`SELECT COUNT(*) FROM register_codes
		WHERE email=? AND code=? AND expires_at > ?`,
		strings.ToLower(email), code, time.Now().Unix()).Scan(&n)
	return err == nil && n > 0
}

func (db *DB) ClearRegisterCodes(email string) error {
	_, err := db.Exec(`DELETE FROM register_codes WHERE email=?`, strings.ToLower(email))
	return err
}
