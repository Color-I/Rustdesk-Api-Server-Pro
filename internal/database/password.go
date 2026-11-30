package database

import "golang.org/x/crypto/bcrypt"

func hashPassword(pwd string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pwd), bcrypt.DefaultCost)
	return string(b), err
}

// CheckPassword 校验 bcrypt 密码。
func CheckPassword(hash, pwd string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pwd)) == nil
}

// HashPassword 生成 bcrypt 哈希（导出供 admin 安装向导使用）。
func HashPassword(pwd string) (string, error) { return hashPassword(pwd) }
