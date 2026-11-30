package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"raspro/internal/database"
	"raspro/internal/model"
)

// User 当前用户信息、群组用户与设备列表。
type User struct {
	DB *database.DB
}

func (u *User) Info(c *gin.Context) {
	cur := c.MustGet("curUser").(*model.User)
	c.JSON(http.StatusOK, ToPayload(cur))
}

// Users 群组成员：普通用户只见自己，管理员见全部。
func (u *User) Users(c *gin.Context) {
	cur := c.MustGet("curUser").(*model.User)
	data := []UserPayload{}
	total := 0
	if cur.IsAdmin == 1 {
		users, err := u.DB.ListUsers(1, 1000)
		if err == nil {
			for _, uu := range users {
				data = append(data, ToPayload(uu))
			}
			total = len(data)
		}
	} else {
		data = append(data, ToPayload(cur))
		total = 1
	}
	c.JSON(http.StatusOK, gin.H{"total": total, "data": data})
}

// Peers 群组设备列表：客户端「我的设备」来源。
// 普通用户返回绑定到自己名下的设备；管理员返回全部。
func (u *User) Peers(c *gin.Context) {
	cur := c.MustGet("curUser").(*model.User)
	page, _ := strconv.Atoi(c.DefaultQuery("current", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("pageSize", "100"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 1000 {
		size = 100
	}
	peers, total, err := u.DB.ListPeers(cur.IsAdmin == 1, cur.ID, page, size)
	if err != nil {
		badReq(c, "system error")
		return
	}
	data := make([]gin.H, 0, len(peers))
	for _, p := range peers {
		data = append(data, gin.H{
			"id":     p.PeerID,
			"info":   gin.H{"device_name": p.Hostname, "os": p.Os, "username": p.Username},
			"status": peerStatus(p.LastOnline),
			"user":   "",
			"user_name": func() string {
				if owner, err := u.DB.GetUserByID(p.UserID); err == nil && owner != nil {
					return owner.Username
				}
				return ""
			}(),
			"note": p.Note,
		})
	}
	c.JSON(http.StatusOK, gin.H{"total": total, "data": data})
}

// peerStatus 在线判定：3 分钟内有心跳视为在线。
func peerStatus(lastOnline int64) int {
	if timeNow()-lastOnline < 180 {
		return 1
	}
	return 0
}

// DeviceGroups 设备分组：管理员返回全部，普通用户返回名下设备所在组。
func (u *User) DeviceGroups(c *gin.Context) {
	cur := c.MustGet("curUser").(*model.User)
	groups, err := u.DB.ListPeerGroupsFor(cur.IsAdmin == 1, cur.ID)
	if err != nil {
		badReq(c, "system error")
		return
	}
	data := make([]gin.H, 0, len(groups))
	for _, g := range groups {
		data = append(data, gin.H{"id": g["id"], "name": g["name"]})
	}
	c.JSON(http.StatusOK, gin.H{"total": len(data), "data": data})
}
