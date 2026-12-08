package admin

import (
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"raspro/internal/model"
)

var procStart = time.Now()

// ---- 仪表盘统计 ----

func daySeq(days int) []string {
	out := make([]string, 0, days)
	today := time.Now().Truncate(24 * time.Hour)
	for i := days - 1; i >= 0; i-- {
		out = append(out, today.AddDate(0, 0, -i).Format("2006-01-02"))
	}
	return out
}

// StatsTrend GET /admin/api/stats/trend?days=7 —— 按天统计连接/登录/文件传输。
func (a *Admin) StatsTrend(c *gin.Context) {
	days := atoiOr(c.Query("days"), 7)
	if days < 1 || days > 90 {
		days = 7
	}
	cutoff := time.Now().AddDate(0, 0, -days).Unix()
	dates := daySeq(days)
	idx := make(map[string]int, len(dates))
	for i, d := range dates {
		idx[d] = i
	}
	conns := make([]int, days)
	logins := make([]int, days)
	files := make([]int, days)

	if rows, err := a.DB.Query(`SELECT strftime('%Y-%m-%d',created_at,'unixepoch'),COUNT(*)
		FROM audit_conn WHERE created_at>=? AND action='new' GROUP BY 1`, cutoff); err == nil {
		for rows.Next() {
			var d string
			var n int
			if rows.Scan(&d, &n) == nil {
				if i, ok := idx[d]; ok {
					conns[i] = n
				}
			}
		}
		rows.Close()
	}
	if rows, err := a.DB.Query(`SELECT strftime('%Y-%m-%d',created_at,'unixepoch'),COUNT(*)
		FROM login_logs WHERE created_at>=? GROUP BY 1`, cutoff); err == nil {
		for rows.Next() {
			var d string
			var n int
			if rows.Scan(&d, &n) == nil {
				if i, ok := idx[d]; ok {
					logins[i] = n
				}
			}
		}
		rows.Close()
	}
	if rows, err := a.DB.Query(`SELECT strftime('%Y-%m-%d',created_at,'unixepoch'),COALESCE(SUM(num),0)
		FROM audit_file WHERE created_at>=? GROUP BY 1`, cutoff); err == nil {
		for rows.Next() {
			var d string
			var n int
			if rows.Scan(&d, &n) == nil {
				if i, ok := idx[d]; ok {
					files[i] = n
				}
			}
		}
		rows.Close()
	}
	okData(c, gin.H{"dates": dates, "conns": conns, "logins": logins, "files": files})
}

// StatItem 通用 name/value 统计项。
type StatItem struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

// StatsOsDist GET /admin/api/stats/os-dist —— 设备平台分布。
func (a *Admin) StatsOsDist(c *gin.Context) {
	rows, err := a.DB.Query(`SELECT CASE
		WHEN os LIKE '%Windows%' OR os LIKE '%win%' THEN 'Windows'
		WHEN os LIKE '%macOS%' OR os LIKE '%Mac%' THEN 'macOS'
		WHEN os LIKE '%Linux%' THEN 'Linux'
		WHEN os LIKE '%Android%' THEN 'Android'
		WHEN os LIKE '%iPhone%' OR os LIKE '%iOS%' THEN 'iOS'
		ELSE 'Other' END AS grp, COUNT(*) FROM peers GROUP BY grp ORDER BY 2 DESC`)
	if err != nil {
		errJSON(c, 500, "system error")
		return
	}
	defer rows.Close()
	out := []StatItem{}
	for rows.Next() {
		var it StatItem
		if rows.Scan(&it.Name, &it.Value) == nil {
			out = append(out, it)
		}
	}
	okData(c, out)
}

// StatsConnSummary GET /admin/api/stats/conn-summary —— 连接结果构成。
func (a *Admin) StatsConnSummary(c *gin.Context) {
	var attempted, established, closed int
	_ = a.DB.QueryRow(`SELECT COUNT(*) FROM audit_conn WHERE action='new'`).Scan(&attempted)
	_ = a.DB.QueryRow(`SELECT COUNT(*) FROM audit_conn WHERE action=''`).Scan(&established)
	_ = a.DB.QueryRow(`SELECT COUNT(*) FROM audit_conn WHERE action='close'`).Scan(&closed)
	okData(c, gin.H{"attempted": attempted, "established": established, "closed": closed})
}

// StatsFileTop GET /admin/api/stats/file-top —— 文件传输按设备聚合 Top。
func (a *Admin) StatsFileTop(c *gin.Context) {
	rows, err := a.DB.Query(`SELECT peer_id, SUM(num), COUNT(*) FROM audit_file
		GROUP BY peer_id ORDER BY 2 DESC LIMIT 8`)
	if err != nil {
		errJSON(c, 500, "system error")
		return
	}
	defer rows.Close()
	type item struct {
		PeerID string `json:"peer_id"`
		Files  int    `json:"files"`
		Times  int    `json:"times"`
	}
	out := []item{}
	for rows.Next() {
		var it item
		if rows.Scan(&it.PeerID, &it.Files, &it.Times) == nil {
			out = append(out, it)
		}
	}
	okData(c, out)
}

// StatsLoginDist GET /admin/api/stats/login-dist —— 登录平台/客户端分布。
func (a *Admin) StatsLoginDist(c *gin.Context) {
	rows, err := a.DB.Query(`SELECT CASE
		WHEN client=3 THEN '管理台'
		WHEN client=2 THEN '移动端'
		WHEN client=1 THEN '桌面端'
		ELSE '其他' END AS grp, COUNT(*) FROM login_logs GROUP BY grp ORDER BY 2 DESC`)
	if err != nil {
		errJSON(c, 500, "system error")
		return
	}
	defer rows.Close()
	out := []StatItem{}
	for rows.Next() {
		var it StatItem
		if rows.Scan(&it.Name, &it.Value) == nil {
			out = append(out, it)
		}
	}
	okData(c, out)
}

// StatsActivities GET /admin/api/stats/activities —— 最近连接与登录动态。
func (a *Admin) StatsActivities(c *gin.Context) {
	type conn struct {
		PeerID    string `json:"peer_id"`
		FromName  string `json:"from_name"`
		Action    string `json:"action"`
		CreatedAt int64  `json:"created_at"`
	}
	type login struct {
		Username  string `json:"username"`
		IP        string `json:"ip"`
		Platform  string `json:"platform"`
		CreatedAt int64  `json:"created_at"`
	}
	conns := []conn{}
	logins := []login{}
	if rows, err := a.DB.Query(`SELECT peer_id,from_name,action,created_at FROM audit_conn ORDER BY id DESC LIMIT 8`); err == nil {
		for rows.Next() {
			var x conn
			if rows.Scan(&x.PeerID, &x.FromName, &x.Action, &x.CreatedAt) == nil {
				conns = append(conns, x)
			}
		}
		rows.Close()
	}
	if rows, err := a.DB.Query(`SELECT COALESCE(u.username,''),l.ip,l.platform,l.created_at
		FROM login_logs l LEFT JOIN users u ON u.id=l.user_id ORDER BY l.id DESC LIMIT 8`); err == nil {
		for rows.Next() {
			var x login
			if rows.Scan(&x.Username, &x.IP, &x.Platform, &x.CreatedAt) == nil {
				logins = append(logins, x)
			}
		}
		rows.Close()
	}
	okData(c, gin.H{"conns": conns, "logins": logins})
}

// StatsSuspicious GET /admin/api/stats/suspicious —— 24 小时内高频登录 IP。
func (a *Admin) StatsSuspicious(c *gin.Context) {
	cutoff := time.Now().Add(-24 * time.Hour).Unix()
	rows, err := a.DB.Query(`SELECT ip,COUNT(*) n FROM login_logs WHERE created_at>=? AND ip<>''
		GROUP BY ip HAVING n>=5 ORDER BY n DESC LIMIT 10`, cutoff)
	if err != nil {
		errJSON(c, 500, "system error")
		return
	}
	defer rows.Close()
	out := []StatItem{}
	for rows.Next() {
		var it StatItem
		if rows.Scan(&it.Name, &it.Value) == nil {
			out = append(out, it)
		}
	}
	okData(c, out)
}

// ---- 批量操作 ----

// BatchUsers POST /admin/api/users/batch {ids,action} action=enable|disable|delete
func (a *Admin) BatchUsers(c *gin.Context) {
	cur := c.MustGet("curUser").(*model.User)
	f := &struct {
		IDs    []uint `json:"ids"`
		Action string `json:"action"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil || len(f.IDs) == 0 {
		errJSON(c, 400, "params error")
		return
	}
	for _, id := range f.IDs {
		if id == cur.ID && f.Action == "delete" {
			errJSON(c, 400, "不能删除当前账户")
			return
		}
	}
	switch f.Action {
	case "enable", "disable":
		status := 0
		if f.Action == "enable" {
			status = 1
		}
		for _, id := range f.IDs {
			_, _ = a.DB.Exec(`UPDATE users SET status=?,updated_at=? WHERE id=?`, status, time.Now().Unix(), id)
		}
	case "delete":
		for _, id := range f.IDs {
			_ = a.DB.DeleteUser(id)
		}
	default:
		errJSON(c, 400, "unknown action")
		return
	}
	okData(c, nil)
}

// BatchPeers POST /admin/api/peers/batch {ids,action,group_id,user_id}
func (a *Admin) BatchPeers(c *gin.Context) {
	f := &struct {
		IDs     []string `json:"ids"`
		Action  string   `json:"action"`
		GroupID int64    `json:"group_id"`
		UserID  uint     `json:"user_id"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil || len(f.IDs) == 0 {
		errJSON(c, 400, "params error")
		return
	}
	switch f.Action {
	case "delete":
		for _, id := range f.IDs {
			_ = a.DB.DeletePeer(id)
		}
	case "group":
		for _, id := range f.IDs {
			_ = a.DB.SetPeerGroup(id, f.GroupID)
		}
	case "owner":
		for _, id := range f.IDs {
			_ = a.DB.UpdatePeerOwner(id, f.UserID)
		}
	default:
		errJSON(c, 400, "unknown action")
		return
	}
	okData(c, nil)
}

// SetPeerColor PUT /admin/api/peers/:id/color {color} —— 设备彩色标签（0=无）。
func (a *Admin) SetPeerColor(c *gin.Context) {
	f := &struct {
		Color int `json:"color"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil {
		errJSON(c, 400, "params error")
		return
	}
	if f.Color < 0 || f.Color > 7 {
		f.Color = 0
	}
	if err := a.DB.SetPeerColor(c.Param("id"), f.Color); err != nil {
		errJSON(c, 500, "update failed")
		return
	}
	okData(c, nil)
}

// ---- 服务器自检 ----

// HealthCheck POST /admin/api/maintenance/health-check —— TCP 拨测 ID/中继/API。
func (a *Admin) HealthCheck(c *gin.Context) {
	check := func(addr string) string {
		if addr == "" {
			return "未配置"
		}
		if !strings.Contains(addr, ":") {
			return "未含端口"
		}
		conn, err := net.DialTimeout("tcp", addr, 3*time.Second)
		if err != nil {
			return "不可达"
		}
		conn.Close()
		return "正常"
	}
	idAddr := a.Cfg.RustDesk.IDServer
	if !strings.Contains(idAddr, ":") {
		idAddr += ":21116"
	}
	relayAddr := a.Cfg.RustDesk.RelayServer
	if !strings.Contains(relayAddr, ":") {
		relayAddr += ":21117"
	}
	apiAddr := a.Cfg.RustDesk.APIServer
	if apiAddr == "" {
		apiAddr = "127.0.0.1:" + strconv.Itoa(a.Cfg.Server.Port)
	} else if !strings.Contains(apiAddr, ":") {
		apiAddr += ":21114"
	} else {
		apiAddr = strings.TrimPrefix(strings.TrimPrefix(apiAddr, "http://"), "https://")
	}
	okData(c, gin.H{
		"id_server":    check(idAddr),
		"relay_server": check(relayAddr),
		"api_server":   check(apiAddr),
		"uptime":       int64(time.Since(procStart).Seconds()),
		"checked_at":   time.Now().Unix(),
	})
}

// ServerRuntime GET /admin/api/stats/runtime —— 运行时长与数据库大小。
func (a *Admin) ServerRuntime(c *gin.Context) {
	var dbSize int64
	_ = a.DB.QueryRow(`SELECT page_count*page_size FROM pragma_page_count(),pragma_page_size()`).Scan(&dbSize)
	okData(c, gin.H{"uptime": int64(time.Since(procStart).Seconds()), "db_size": dbSize})
}
