// 用户应用层：用例编排
package application

import (
	"context"
	"campus-market-ddd/internal/domain"
	"campus-market-ddd/internal/domain/entity"
	"campus-market-ddd/internal/domain/repository"
	"campus-market-ddd/pkg/jwt"
)

// UserUsecase 用户用例
type UserUsecase struct {
	userRepo repository.UserRepository
	jwtSvc   *jwt.Service
}

func NewUserUsecase(userRepo repository.UserRepository, jwtSvc *jwt.Service) *UserUsecase {
	return &UserUsecase{
		userRepo: userRepo,
		jwtSvc:   jwtSvc,
	}
}

// ========== 用例方法 ==========

// Register 注册
func (uc *UserUsecase) Register(ctx context.Context, username, password, nickname, phone string) (*entity.User, error) {
	// 1. 检查用户名是否已存在
	_, err := uc.userRepo.FindByUsername(ctx, username)
	if err == nil {
		return nil, domain.ErrUserAlreadyExists
	}

	// 2. 通过工厂方法创建实体（密码加密在实体内部完成）
	user, err := entity.NewUser(username, password, nickname, phone)
	if err != nil {
		return nil, err
	}

	// 3. 持久化
	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// Login 登录
func (uc *UserUsecase) Login(ctx context.Context, username, password string) (*LoginResult, error) {
	// 1. 查找用户
	user, err := uc.userRepo.FindByUsername(ctx, username)
	if err != nil {
		return nil, domain.ErrWrongPassword // 不暴露"用户不存在"
	}

	// 2. 验证密码（领域行为）
	if !user.CheckPassword(password) {
		return nil, domain.ErrWrongPassword
	}

	// 3. 生成 JWT
	token, err := uc.jwtSvc.GenerateToken(user.ID)
	if err != nil {
		return nil, err
	}

	return &LoginResult{
		Token:    token,
		UserID:   user.ID,
		Username: user.Username,
	}, nil
}

// GetUserInfo 获取用户信息
func (uc *UserUsecase) GetUserInfo(ctx context.Context, userID uint) (*entity.User, error) {
	return uc.userRepo.FindByID(ctx, userID)
}

// ========== DTO ==========

type LoginResult struct {
	Token    string `json:"token"`
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
}
