package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"raspro/internal/database"
	"raspro/internal/dto"
	"raspro/internal/model"
)

// Ab 地址簿：个人（collection_id=0）+ 共享集合 + 标签。
// guid 格式 "gid-uid-cid"（与官方客户端 1.5.x 序列化地址簿一致）。
type Ab struct {
	DB *database.DB
}

// composeGuid 生成 guid。
func (a *Ab) composeGuid(uid, cid uint) string {
	return "0-" + strconv.Itoa(int(uid)) + "-" + strconv.Itoa(int(cid))
}

// parseGuid 解析 guid，格式不符返回 ok=false。
func (a *Ab) parseGuid(guid string) (uid, cid uint, ok bool) {
	parts := strings.Split(guid, "-")
	if len(parts) < 2 {
		return 0, 0, false
	}
	if len(parts) == 2 {
		parts = append(parts, "0")
	}
	u, err1 := strconv.Atoi(parts[1])
	c, err2 := strconv.Atoi(parts[2])
	if err1 != nil || err2 != nil || u <= 0 {
		return 0, 0, false
	}
	return uint(u), uint(c), true
}

// checkGuid 校验 guid 指向的地址簿集合：本人 or 共享可读。
func (a *Ab) checkGuid(cur *model.User, guid string, needWrite bool) (uid, cid uint, ok bool) {
	uid, cid, ok = a.parseGuid(guid)
	if !ok {
		return 0, 0, false
	}
	// 自己的
	if uid == cur.ID {
		if cid > 0 {
			col, err := a.DB.GetCollection(cid)
			if err != nil || col == nil || col.UserID != cur.ID {
				return 0, 0, false
			}
		}
		return uid, cid, true
	}
	// 共享规则
	rule, err := a.DB.GetShareRuleFor(cur.ID, cid)
	if err != nil || rule == 0 {
		return 0, 0, false
	}
	if needWrite && rule < 2 {
		return 0, 0, false
	}
	return uid, cid, true
}

func abToJSONString(list []*model.AddressBook, tagNames []string, tagColors map[string]uint) (string, error) {
	peers := make([]map[string]interface{}, 0, len(list))
	for _, ab := range list {
		var tags []interface{}
		_ = json.Unmarshal([]byte(ab.Tags), &tags)
		peers = append(peers, map[string]interface{}{
			"id":               ab.PeerID,
			"username":         ab.Username,
			"password":         ab.Password,
			"hostname":         ab.Hostname,
			"alias":            ab.Alias,
			"platform":         ab.Platform,
			"tags":             tags,
			"hash":             ab.Hash,
			"forceAlwaysRelay": ab.ForceAlwaysRelay,
			"rdpPort":          ab.RdpPort,
			"rdpUsername":      ab.RdpUsername,
			"online":           ab.Online,
			"loginName":        ab.LoginName,
			"sameServer":       ab.SameServer,
		})
	}
	tc, _ := json.Marshal(tagColors)
	payload := map[string]interface{}{
		"peers":      peers,
		"tags":       tagNames,
		"tag_colors": string(tc),
	}
	b, err := json.Marshal(payload)
	return string(b), err
}

func (a *Ab) tagNamesColors(uid, cid uint) ([]string, map[string]uint) {
	tags, err := a.DB.ListTags(uid, cid)
	names := []string{}
	colors := map[string]uint{}
	if err == nil {
		for _, t := range tags {
			names = append(names, t.Name)
			colors[t.Name] = t.Color
		}
	}
	return names, colors
}

// List GET /api/ab —— 个人地址簿整体拉取。
func (a *Ab) List(c *gin.Context) {
	cur := c.MustGet("curUser").(*model.User)
	abs, err := a.DB.ListAddressBooks(cur.ID, 0)
	if err != nil {
		badReq(c, "system error")
		return
	}
	names, colors := a.tagNamesColors(cur.ID, 0)
	s, _ := abToJSONString(abs, names, colors)
	c.JSON(http.StatusOK, gin.H{"data": s})
}

type abSyncForm struct {
	Data string `json:"data"`
}

type abSyncData struct {
	Tags      []string          `json:"tags"`
	Peers     []*dto.AbPeerItem `json:"peers"`
	TagColors map[string]uint   `json:"tag_colors"`
}

// Sync POST /api/ab —— 全量同步（旧式接口，客户端整体覆盖）。
func (a *Ab) Sync(c *gin.Context) {
	cur := c.MustGet("curUser").(*model.User)
	f := &abSyncForm{}
	if err := c.ShouldBindJSON(f); err != nil {
		badReq(c, "params error")
		return
	}
	d := &abSyncData{}
	if err := json.Unmarshal([]byte(f.Data), d); err != nil {
		badReq(c, "params error: "+err.Error())
		return
	}
	if err := a.DB.SyncAddressBooks(cur.ID, 0, d.Peers); err != nil {
		badReq(c, "system error: "+err.Error())
		return
	}
	if err := a.DB.SyncTags(cur.ID, 0, d.TagColors); err != nil {
		badReq(c, "system error: "+err.Error())
		return
	}
	c.JSON(http.StatusOK, nil)
}

// Personal POST /api/ab/personal —— 返回个人地址簿 guid。
func (a *Ab) Personal(c *gin.Context) {
	cur := c.MustGet("curUser").(*model.User)
	c.JSON(http.StatusOK, gin.H{
		"guid": a.composeGuid(cur.ID, 0),
		"name": cur.Username,
		"rule": 3,
	})
}

// Settings POST /api/ab/settings —— 客户端地址簿策略。
func (a *Ab) Settings(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"max_peer_one_ab": 0})
}

// SharedProfiles POST /api/ab/shared/profiles —— 我拥有 + 被共享的地址簿集合。
func (a *Ab) SharedProfiles(c *gin.Context) {
	cur := c.MustGet("curUser").(*model.User)
	res := []map[string]interface{}{}
	own, err := a.DB.ListCollectionsByUser(cur.ID)
	if err == nil {
		for _, col := range own {
			res = append(res, map[string]interface{}{
				"guid": a.composeGuid(cur.ID, col.ID), "name": col.Name,
				"owner": cur.Username, "note": "", "rule": 3,
			})
		}
	}
	shared, err := a.DB.ListSharedToUser(cur.ID)
	if err == nil {
		for _, item := range shared {
			res = append(res, map[string]interface{}{
				"guid": item.Guid, "name": item.Name, "owner": item.Owner,
				"note": item.Note, "rule": item.Rule,
			})
		}
	}
	c.JSON(http.StatusOK, gin.H{"total": len(res), "data": res})
}

// PeersList POST /api/ab/peers?ab=guid —— 指定集合的条目列表。
func (a *Ab) PeersList(c *gin.Context) {
	cur := c.MustGet("curUser").(*model.User)
	uid, cid, ok := a.checkGuid(cur, c.Query("ab"), false)
	if !ok {
		badReq(c, "No access")
		return
	}
	abs, err := a.DB.ListAddressBooks(uid, cid)
	if err != nil {
		badReq(c, "system error")
		return
	}
	peers := make([]map[string]interface{}, 0, len(abs))
	for _, ab := range abs {
		var tags []interface{}
		_ = json.Unmarshal([]byte(ab.Tags), &tags)
		peers = append(peers, map[string]interface{}{
			"id": ab.PeerID, "username": ab.Username, "password": ab.Password,
			"hostname": ab.Hostname, "alias": ab.Alias, "platform": ab.Platform,
			"tags": tags, "hash": ab.Hash, "forceAlwaysRelay": ab.ForceAlwaysRelay,
			"rdpPort": ab.RdpPort, "rdpUsername": ab.RdpUsername,
			"online": ab.Online, "loginName": ab.LoginName, "sameServer": ab.SameServer,
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"total":            len(peers),
		"data":             peers,
		"licensed_devices": 99999,
	})
}

// Tags POST /api/ab/tags/:guid —— 集合的标签列表。
func (a *Ab) Tags(c *gin.Context) {
	cur := c.MustGet("curUser").(*model.User)
	uid, cid, ok := a.checkGuid(cur, c.Param("guid"), false)
	if !ok {
		badReq(c, "No access")
		return
	}
	tags, err := a.DB.ListTags(uid, cid)
	if err != nil {
		badReq(c, "system error")
		return
	}
	// 客户端要求 JSON 数组：空列表必须返回 [] 而不是裸 null
	if tags == nil {
		tags = []*model.Tag{}
	}
	c.JSON(http.StatusOK, tags)
}

// ---- peer 条目 ----

type personalAbForm struct {
	ID               string   `json:"id"`
	Username         string   `json:"username"`
	Password         string   `json:"password"`
	Hostname         string   `json:"hostname"`
	Alias            string   `json:"alias"`
	Platform         string   `json:"platform"`
	Tags             []string `json:"tags"`
	Hash             string   `json:"hash"`
	ForceAlwaysRelay string   `json:"forceAlwaysRelay"`
	RdpPort          string   `json:"rdpPort"`
	RdpUsername      string   `json:"rdpUsername"`
	Online           bool     `json:"online"`
	LoginName        string   `json:"loginName"`
	SameServer       bool     `json:"sameServer"`
}

// PeerAdd POST /api/ab/peer/add/:guid
func (a *Ab) PeerAdd(c *gin.Context) {
	cur := c.MustGet("curUser").(*model.User)
	uid, cid, ok := a.checkGuid(cur, c.Param("guid"), true)
	if !ok {
		badReq(c, "No access")
		return
	}
	f := &personalAbForm{}
	if err := c.ShouldBindJSON(f); err != nil {
		badReq(c, "params error")
		return
	}
	tags, _ := json.Marshal(f.Tags)
	ab := &model.AddressBook{
		PeerID: f.ID, Username: f.Username, Password: f.Password,
		Hostname: f.Hostname, Alias: f.Alias, Platform: f.Platform,
		Tags: string(tags), Hash: f.Hash, UserID: uid,
		ForceAlwaysRelay: f.ForceAlwaysRelay == "true",
		RdpPort:          f.RdpPort, RdpUsername: f.RdpUsername,
		Online: f.Online, LoginName: f.LoginName, SameServer: f.SameServer,
		CollectionID: cid,
	}
	if err := a.DB.AddAddressBook(ab); err != nil {
		badReq(c, "system error: "+err.Error())
		return
	}
	c.String(http.StatusOK, "")
}

// PeerDel DELETE /api/ab/peer/:guid —— body 为设备 ID 数组。
func (a *Ab) PeerDel(c *gin.Context) {
	cur := c.MustGet("curUser").(*model.User)
	uid, cid, ok := a.checkGuid(cur, c.Param("guid"), true)
	if !ok {
		badReq(c, "No access")
		return
	}
	ids := []string{}
	if err := c.ShouldBindJSON(&ids); err != nil {
		badReq(c, "params error")
		return
	}
	for _, id := range ids {
		if err := a.DB.DeleteAddressBook(uid, cid, id); err != nil {
			badReq(c, "system error")
			return
		}
	}
	c.String(http.StatusOK, "")
}

// PeerUpdate PUT /api/ab/peer/update/:guid —— 仅允许 password/hash/tags/alias 字段。
func (a *Ab) PeerUpdate(c *gin.Context) {
	cur := c.MustGet("curUser").(*model.User)
	uid, cid, ok := a.checkGuid(cur, c.Param("guid"), true)
	if !ok {
		badReq(c, "No access")
		return
	}
	f := map[string]interface{}{}
	if err := c.ShouldBindJSON(&f); err != nil {
		badReq(c, "params error")
		return
	}
	pid, _ := f["id"].(string)
	if pid == "" {
		badReq(c, "params error")
		return
	}
	allow := map[string]bool{"password": true, "hash": true, "tags": true, "alias": true}
	for k := range f {
		if !allow[k] {
			delete(f, k)
		}
	}
	if t, ok := f["tags"]; ok {
		if b, err := json.Marshal(t); err == nil {
			f["tags"] = string(b)
		}
	}
	if err := a.DB.UpdateAddressBookFields(uid, cid, pid, f); err != nil {
		badReq(c, "system error")
		return
	}
	c.String(http.StatusOK, "")
}

// ---- 标签 ----

// TagAdd POST /api/ab/tag/add/:guid
func (a *Ab) TagAdd(c *gin.Context) {
	cur := c.MustGet("curUser").(*model.User)
	uid, cid, ok := a.checkGuid(cur, c.Param("guid"), true)
	if !ok {
		badReq(c, "No access")
		return
	}
	t := &struct {
		Name  string `json:"name"`
		Color uint   `json:"color"`
	}{}
	if err := c.ShouldBindJSON(t); err != nil || t.Name == "" {
		badReq(c, "params error")
		return
	}
	if err := a.DB.AddTag(uid, cid, t.Name, t.Color); err != nil {
		badReq(c, "system error")
		return
	}
	c.String(http.StatusOK, "")
}

// TagRename PUT /api/ab/tag/rename/:guid
func (a *Ab) TagRename(c *gin.Context) {
	cur := c.MustGet("curUser").(*model.User)
	uid, cid, ok := a.checkGuid(cur, c.Param("guid"), true)
	if !ok {
		badReq(c, "No access")
		return
	}
	f := &struct {
		Old string `json:"old"`
		New string `json:"new"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil {
		badReq(c, "params error")
		return
	}
	if err := a.DB.RenameTag(uid, cid, f.Old, f.New); err != nil {
		badReq(c, "system error")
		return
	}
	c.String(http.StatusOK, "")
}

// TagUpdate PUT /api/ab/tag/update/:guid —— 修改标签颜色。
func (a *Ab) TagUpdate(c *gin.Context) {
	cur := c.MustGet("curUser").(*model.User)
	uid, cid, ok := a.checkGuid(cur, c.Param("guid"), true)
	if !ok {
		badReq(c, "No access")
		return
	}
	f := &struct {
		Name  string `json:"name"`
		Color uint   `json:"color"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil {
		badReq(c, "params error")
		return
	}
	if err := a.DB.UpdateTagColor(uid, cid, f.Name, f.Color); err != nil {
		badReq(c, "system error")
		return
	}
	c.String(http.StatusOK, "")
}

// TagDel DELETE /api/ab/tag/:guid —— body 为标签名数组。
func (a *Ab) TagDel(c *gin.Context) {
	cur := c.MustGet("curUser").(*model.User)
	uid, cid, ok := a.checkGuid(cur, c.Param("guid"), true)
	if !ok {
		badReq(c, "No access")
		return
	}
	names := []string{}
	if err := c.ShouldBindJSON(&names); err != nil {
		badReq(c, "params error")
		return
	}
	for _, name := range names {
		if err := a.DB.DeleteTag(uid, cid, name); err != nil {
			badReq(c, "system error")
			return
		}
	}
	c.String(http.StatusOK, "")
}
