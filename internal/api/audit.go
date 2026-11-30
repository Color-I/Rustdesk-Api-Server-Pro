package api

import (
	"encoding/json"
	"strconv"

	"github.com/gin-gonic/gin"

	"raspro/internal/database"
	"raspro/internal/model"
	"raspro/internal/store"
)

// Audit 连接/文件审计上报。
type Audit struct {
	DB    *database.DB
	Async *store.AsyncWriter
}

type auditConnForm struct {
	Action    string   `json:"action"`
	ConnID    int64    `json:"conn_id"`
	ID        string   `json:"id"`
	Peer      []string `json:"peer"`
	IP        string   `json:"ip"`
	SessionID float64  `json:"session_id"`
	Type      int      `json:"type"`
	UUID      string   `json:"uuid"`
}

func (f *auditConnForm) toModel() *model.AuditConn {
	fp, fn := "", ""
	if len(f.Peer) >= 1 {
		fp = f.Peer[0]
		if len(f.Peer) == 2 {
			fn = f.Peer[1]
		}
	}
	return &model.AuditConn{
		Action:    f.Action,
		ConnID:    f.ConnID,
		PeerID:    f.ID,
		FromPeer:  fp,
		FromName:  fn,
		IP:        f.IP,
		SessionID: strconv.FormatFloat(f.SessionID, 'f', -1, 64),
		Type:      f.Type,
		UUID:      f.UUID,
	}
}

// AuditConn 连接审计：action=new 建、close 关闭、空为信息补全。
func (a *Audit) AuditConn(c *gin.Context) {
	f := &auditConnForm{}
	if err := c.ShouldBindJSON(f); err != nil {
		badReq(c, "params error: "+err.Error())
		return
	}
	db := a.DB
	ac := f.toModel()
	switch f.Action {
	case "new":
		a.Async.Submit(func() { _ = db.InsertAuditConn(ac) })
	case "close":
		id, connID := f.ID, f.ConnID
		a.Async.Submit(func() {
			ex, err := db.GetAuditConn(id, connID)
			if err == nil && ex != nil {
				_ = db.CloseAuditConn(ex.ID, timeNow())
			}
		})
	case "":
		id, connID := f.ID, f.ConnID
		upd := ac
		a.Async.Submit(func() {
			ex, err := db.GetAuditConn(id, connID)
			if err == nil && ex != nil {
				_ = db.UpdateAuditConn(ex.ID, upd.FromPeer, upd.FromName, upd.SessionID, upd.Type)
			}
		})
	}
	okJSON(c, "")
}

// AuditFile 文件传输审计。
type auditFileForm struct {
	ID     string `json:"id"`
	Info   string `json:"info"`
	IsFile bool   `json:"is_file"`
	Path   string `json:"path"`
	PeerID string `json:"peer_id"`
	Type   int    `json:"type"`
	UUID   string `json:"uuid"`
}

type auditFileInfo struct {
	IP   string `json:"ip"`
	Name string `json:"name"`
	Num  int    `json:"num"`
}

func (f *auditFileForm) toModel() *model.AuditFile {
	fi := &auditFileInfo{}
	_ = json.Unmarshal([]byte(f.Info), fi)
	return &model.AuditFile{
		PeerID:   f.ID,
		Info:     f.Info,
		IsFile:   f.IsFile,
		FromPeer: f.PeerID,
		Path:     f.Path,
		Type:     f.Type,
		UUID:     f.UUID,
		FromName: fi.Name,
		IP:       fi.IP,
		Num:      fi.Num,
	}
}

func (a *Audit) AuditFile(c *gin.Context) {
	f := &auditFileForm{}
	if err := c.ShouldBindJSON(f); err != nil {
		badReq(c, "params error: "+err.Error())
		return
	}
	af := f.toModel()
	a.Async.Submit(func() { _ = a.DB.InsertAuditFile(af) })
	okJSON(c, "")
}
