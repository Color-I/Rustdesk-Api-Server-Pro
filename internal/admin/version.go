package admin

// CfgVersion 当前服务版本（注入于构建时/启动时）。
func (a *Admin) CfgVersion() string {
	if a.Version == "" {
		return "dev"
	}
	return a.Version
}
