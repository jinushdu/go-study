// 用户仓储的 MySQL 实现
package persistence

import (
	"context"
	"campus-market-ddd/internal/domain"
	"campus-market-ddd/internal/domain/entity"
	"campus-market-ddd/internal/domain/repository"
	"errors"

	"gorm.io/gorm"
)

// 编译期验证实现接口
var _ repository.UserRepository = (*mysqlUserRepo)(nil)

type mysqlUserRepo struct {
	db *gorm.DB
}

func NewMySQLUserRepo(db *gorm.DB) repository.UserRepository {
	return &mysqlUserRepo{db: db}
}

func (r *mysqlUserRepo) Create(ctx context.Context, user *entity.User) error {
	var m UserModel
	m.FromEntity(user)

	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		// GORM 唯一索引冲突 → 领域错误
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return domain.ErrUserAlreadyExists
		}
		return err
	}

	// 回填自增 ID
	user.ID = m.ID
	return nil
}

func (r *mysqlUserRepo) FindByID(ctx context.Context, id uint) (*entity.User, error) {
	var m UserModel
	if err := r.db.WithContext(ctx).First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrUserNotFound
		}
		return nil, err
	}
	return m.ToEntity(), nil
}

func (r *mysqlUserRepo) FindByUsername(ctx context.Context, username string) (*entity.User, error) {
	var m UserModel
	if err := r.db.WithContext(ctx).Where("username = ?", username).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrUserNotFound
		}
		return nil, err
	}
	return m.ToEntity(), nil
}

func (r *mysqlUserRepo) Update(ctx context.Context, user *entity.User) error {
	var m UserModel
	m.FromEntity(user)
	return r.db.WithContext(ctx).Save(&m).Error
}
