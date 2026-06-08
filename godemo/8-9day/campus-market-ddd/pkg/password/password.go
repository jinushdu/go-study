// 密码工具
// 注意：DDD 架构中密码加密的核心逻辑在 domain/entity/user.go 中
// 这个包提供纯工具函数，供 domain 层调用
package password

import "golang.org/x/crypto/bcrypt"

// Hash 加密密码
func Hash(raw string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(raw), bcrypt.DefaultCost)
	return string(bytes), err
}

// Verify 验证密码
func Verify(raw, hashed string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hashed), []byte(raw)) == nil
}
