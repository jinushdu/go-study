// 用户充血实体
// 领域层的 User 不包含任何 ORM 标签，是纯粹的领域对象
package entity

import (
	"campus-market-ddd/internal/domain"
	"golang.org/x/crypto/bcrypt"
	"unicode/utf8"
)

// User 用户聚合根
type User struct {
	ID       uint
	Username string
	Password string // bcrypt 密文，不允许外部直接修改
	Nickname string
	Phone    string
}

// NewUser 工厂方法：创建用户（入口校验在这里）
func NewUser(username, password, nickname, phone string) (*User, error) {
	// 领域规则：用户名长度 3-20
	if utf8.RuneCountInString(username) < 3 || utf8.RuneCountInString(username) > 20 {
		return nil, domain.ErrInvalidUsername
	}
	// 领域规则：密码长度 6-20
	if len(password) < 6 || len(password) > 20 {
		return nil, domain.ErrInvalidPassword
	}

	u := &User{
		Username: username,
		Nickname: nickname,
		Phone:    phone,
	}

	// 密码加密是领域行为
	if err := u.SetPassword(password); err != nil {
		return nil, err
	}

	return u, nil
}

// SetPassword 设置密码（领域行为）
func (u *User) SetPassword(rawPassword string) error {
	if len(rawPassword) < 6 {
		return domain.ErrInvalidPassword
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(rawPassword), bcrypt.DefaultCost)
	if err != nil {
		return domain.ErrPasswordEncryptFailed
	}
	u.Password = string(hashed)
	return nil
}

// CheckPassword 验证密码（领域行为）
func (u *User) CheckPassword(rawPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(rawPassword))
	return err == nil
}

// UpdateProfile 更新个人资料（领域行为）
func (u *User) UpdateProfile(nickname, phone string) {
	u.Nickname = nickname
	u.Phone = phone
}
