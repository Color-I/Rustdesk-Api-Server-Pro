package admin

import (
	"github.com/gin-gonic/gin"
)

// ListDeviceGroups GET /admin/api/device-groups
func (a *Admin) ListDeviceGroups(c *gin.Context) {
	groups, err := a.DB.ListPeerGroups()
	if err != nil {
		errJSON(c, 500, "system error")
		return
	}
	okData(c, gin.H{"list": groups})
}

// CreateDeviceGroup POST /admin/api/device-groups {name}
func (a *Admin) CreateDeviceGroup(c *gin.Context) {
	f := &struct {
		Name string `json:"name"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil || f.Name == "" {
		errJSON(c, 400, "需要 name")
		return
	}
	if err := a.DB.CreatePeerGroup(f.Name); err != nil {
		errJSON(c, 500, "create failed")
		return
	}
	okData(c, nil)
}

// RenameDeviceGroup PUT /admin/api/device-groups/:id {name}
func (a *Admin) RenameDeviceGroup(c *gin.Context) {
	id := atoiOr(c.Param("id"), 0)
	f := &struct {
		Name string `json:"name"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil || f.Name == "" {
		errJSON(c, 400, "需要 name")
		return
	}
	if err := a.DB.RenamePeerGroup(int64(id), f.Name); err != nil {
		errJSON(c, 500, "update failed")
		return
	}
	okData(c, nil)
}

// DeleteDeviceGroup DELETE /admin/api/device-groups/:id —— 设备归组清零
func (a *Admin) DeleteDeviceGroup(c *gin.Context) {
	if err := a.DB.DeletePeerGroup(int64(atoiOr(c.Param("id"), 0))); err != nil {
		errJSON(c, 500, "delete failed")
		return
	}
	okData(c, nil)
}

// SetPeerGroup PUT /admin/api/peers/:id/group {group_id}（:id 为 RustDesk 设备 ID 字符串）
func (a *Admin) SetPeerGroup(c *gin.Context) {
	f := &struct {
		GroupID int64 `json:"group_id"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil {
		errJSON(c, 400, "params error")
		return
	}
	if f.GroupID != 0 {
		if _, err := a.DB.GetPeerGroup(f.GroupID); err != nil {
			errJSON(c, 400, "分组不存在")
			return
		}
	}
	if err := a.DB.SetPeerGroup(c.Param("id"), f.GroupID); err != nil {
		errJSON(c, 500, "update failed")
		return
	}
	okData(c, nil)
}
