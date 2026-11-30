// Package dto 存放跨包共享的数据传输结构（api 层与 database 层共用，避免循环依赖）。
package dto

// AbPeerItem 地址簿条目（客户端全量同步 /ab POST 中的 peers 元素）。
type AbPeerItem struct {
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
