package admin

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ListAbCollections GET /admin/api/ab/collections
func (a *Admin) ListAbCollections(c *gin.Context) {
	cols, err := a.DB.ListCollectionsByUserAll()
	if err != nil {
		errJSON(c, 500, "system error")
		return
	}
	okData(c, gin.H{"list": cols})
}

// CreateAbCollection POST /admin/api/ab/collections {user_id, name}
func (a *Admin) CreateAbCollection(c *gin.Context) {
	f := &struct {
		UserID uint   `json:"user_id"`
		Name   string `json:"name"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil || f.Name == "" || f.UserID == 0 {
		errJSON(c, 400, "需要 user_id 与 name")
		return
	}
	if u, _ := a.DB.GetUserByID(f.UserID); u == nil {
		errJSON(c, 400, "用户不存在")
		return
	}
	col, err := a.DB.CreateCollection(f.UserID, f.Name)
	if err != nil {
		errJSON(c, 500, "create failed")
		return
	}
	okData(c, col)
}

// DeleteAbCollection DELETE /admin/api/ab/collections/:id —— 连带规则与条目
func (a *Admin) DeleteAbCollection(c *gin.Context) {
	id := atoiOr(c.Param("id"), 0)
	if err := a.DB.DeleteCollection(uint(id)); err != nil {
		errJSON(c, 500, "delete failed")
		return
	}
	okData(c, nil)
}

// ListAbRules GET /admin/api/ab/collections/:id/rules
func (a *Admin) ListAbRules(c *gin.Context) {
	id := uint(atoiOr(c.Param("id"), 0))
	rules, err := a.DB.ListShareRules(id)
	if err != nil {
		errJSON(c, 500, "system error")
		return
	}
	okData(c, gin.H{"list": rules})
}

// CreateAbRule POST /admin/api/ab/collections/:id/rules {user_id, rule:1|2|3}
// user_id 为被授权人；集合所有者取自集合本身（与参考实现语义一致）。
func (a *Admin) CreateAbRule(c *gin.Context) {
	cid := uint(atoiOr(c.Param("id"), 0))
	f := &struct {
		UserID uint `json:"user_id"`
		Rule   int  `json:"rule"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil || f.UserID == 0 || f.Rule < 1 || f.Rule > 3 {
		errJSON(c, 400, "需要 user_id 与 rule(1只读/2读写/3完全控制)")
		return
	}
	col, err := a.DB.GetCollection(cid)
	if err != nil || col == nil {
		errJSON(c, 400, "集合不存在")
		return
	}
	if col.UserID == f.UserID {
		errJSON(c, 400, "不能共享给集合所有者本人")
		return
	}
	if u, _ := a.DB.GetUserByID(f.UserID); u == nil {
		errJSON(c, 400, "用户不存在")
		return
	}
	if err := a.DB.CreateShareRule(cid, col.UserID, f.UserID, f.Rule); err != nil {
		errJSON(c, 500, "create failed")
		return
	}
	okData(c, nil)
}

// CollectionDevices GET /admin/api/collections/:id/devices —— 集合内设备卡片展示。
func (a *Admin) CollectionDevices(c *gin.Context) {
	id := uint(atoiOr(c.Param("id"), 0))
	list, err := a.DB.ListCollectionDevices(id)
	if err != nil {
		errJSON(c, 500, "system error")
		return
	}
	okData(c, gin.H{"list": list})
}

// DeleteAbRule DELETE /admin/api/ab/share-rules/:id
func (a *Admin) DeleteAbRule(c *gin.Context) {
	id := uint(atoiOr(c.Param("id"), 0))
	if err := a.DB.DeleteShareRule(id); err != nil {
		errJSON(c, 500, "delete failed")
		return
	}
	okData(c, nil)
}

var _ = http.StatusOK
