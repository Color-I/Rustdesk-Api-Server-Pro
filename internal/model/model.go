// Package model 定义全部数据模型（SQLite）。
package model

// User 平台账号
type User struct {
	ID        uint   `json:"id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	Note      string `json:"note"`
	Password  string `json:"-"` // bcrypt hash，绝不外泄
	Status    int    `json:"status"` // 1 正常 0 禁用
	IsAdmin   int    `json:"is_admin"`
	GroupID   uint   `json:"group_id"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

func (User) TableName() string { return "users" }

// UserToken 登录令牌（客户端与管理台共用一套表）
type UserToken struct {
	ID        int64  `json:"id"`
	Token     string `json:"token"`
	UserID    uint   `json:"user_id"`
	IP        string `json:"ip"`
	Client    int    `json:"client"` // 0 未知 1 web 2 app 3 admin
	ExpiresAt int64  `json:"expires_at"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

func (UserToken) TableName() string { return "user_tokens" }

// Peer 设备（心跳/系统信息上报）
type Peer struct {
	ID     int64  `json:"-"`
	PeerID string `json:"id"` // RustDesk 设备 ID
	UUID   string `json:"uuid"`
	CPU    string `json:"cpu"`
	Hostname string `json:"hostname"`
	Memory string `json:"memory"`
	Os     string `json:"os"`
	Username string `json:"username"`
	Version  string `json:"version"`
	UserID   uint   `json:"user_id"`
	LastOnline int64  `json:"last_online_time"`
	LastOnlineIP string `json:"last_online_ip"`
	Note           string `json:"note"`
	GroupID        uint   `json:"group_id"`
	Color          int    `json:"color"`
	CreatedAt      int64  `json:"created_at"`
	UpdatedAt      int64  `json:"updated_at"`
}

func (Peer) TableName() string { return "peers" }

// AddressBook 地址簿条目（个人 cid=0，共享 cid=collection id）
type AddressBook struct {
	RowID            int64  `json:"row_id"`
	PeerID           string `json:"id"` // RustDesk 设备 ID
	Username         string `json:"username"`
	Password         string `json:"password"`
	Hostname         string `json:"hostname"`
	Alias            string `json:"alias"`
	Platform         string `json:"platform"`
	Tags             string `json:"tags"` // JSON array string
	Hash             string `json:"hash"`
	UserID           uint   `json:"user_id"`
	ForceAlwaysRelay bool   `json:"forceAlwaysRelay"`
	RdpPort          string `json:"rdpPort"`
	RdpUsername      string `json:"rdpUsername"`
	Online           bool   `json:"online"`
	LoginName        string `json:"loginName"`
	SameServer       bool   `json:"sameServer"`
	CollectionID     uint   `json:"collection_id"`
	CreatedAt        int64  `json:"created_at"`
	UpdatedAt        int64  `json:"updated_at"`
}

func (AddressBook) TableName() string { return "address_books" }

// AddressBookCollection 共享地址簿（集合）
type AddressBookCollection struct {
	ID        uint   `json:"id"`
	UserID    uint   `json:"user_id"`
	Name      string `json:"name"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

func (AddressBookCollection) TableName() string { return "ab_collections" }

// AddressBookShareRule 共享规则：1 只读 2 读写 3 完全控制；Type: 1 个人 2 群组
type AddressBookShareRule struct {
	ID           uint   `json:"id"`
	UserID       uint   `json:"user_id"` // 被授权人
	CollectionID uint   `json:"collection_id"`
	Rule         int    `json:"rule"`
	Type         int    `json:"type"`
	ToID         uint   `json:"to_id"`
	CreatedAt    int64  `json:"created_at"`
}

func (AddressBookShareRule) TableName() string { return "ab_share_rules" }

// Tag 地址簿标签
type Tag struct {
	ID           uint   `json:"id"`
	Name         string `json:"name"`
	UserID       uint   `json:"user_id"`
	Color        uint   `json:"color"`
	CollectionID uint   `json:"collection_id"`
	CreatedAt    int64  `json:"created_at"`
}

func (Tag) TableName() string { return "tags" }

// AuditConn 连接审计
type AuditConn struct {
	ID        int64  `json:"id"`
	Action    string `json:"action"`
	ConnID    int64  `json:"conn_id"`
	PeerID    string `json:"peer_id"`
	FromPeer  string `json:"from_peer"`
	FromName  string `json:"from_name"`
	IP        string `json:"ip"`
	SessionID string `json:"session_id"`
	Type      int    `json:"type"`
	UUID      string `json:"uuid"`
	CloseTime int64  `json:"close_time"`
	CreatedAt int64  `json:"created_at"`
}

func (AuditConn) TableName() string { return "audit_conn" }

// AuditFile 文件传输审计
type AuditFile struct {
	ID        int64  `json:"id"`
	PeerID    string `json:"peer_id"`
	FromPeer  string `json:"from_peer"`
	FromName  string `json:"from_name"`
	IP        string `json:"ip"`
	Num       int    `json:"num"`
	Path      string `json:"path"`
	Info      string `json:"info"`
	IsFile    bool   `json:"is_file"`
	Type      int    `json:"type"`
	UUID      string `json:"uuid"`
	CreatedAt int64  `json:"created_at"`
}

func (AuditFile) TableName() string { return "audit_file" }

// LoginLog 登录日志
type LoginLog struct {
	ID        int64  `json:"id"`
	UserID    uint   `json:"user_id"`
	IP        string `json:"ip"`
	Client    int    `json:"client"`
	DeviceID  string `json:"device_id"`
	UUID      string `json:"uuid"`
	Platform  string `json:"platform"`
	Type      int    `json:"type"`
	CreatedAt int64  `json:"created_at"`
}

func (LoginLog) TableName() string { return "login_logs" }

// Setting KV 配置（管理台可改的运行参数）
type Setting struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

func (Setting) TableName() string { return "settings" }
