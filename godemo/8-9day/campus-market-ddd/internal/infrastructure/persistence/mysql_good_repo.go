// 商品仓储的 MySQL 实现
package persistence

import (
	"context"
	"campus-market-ddd/internal/domain"
	"campus-market-ddd/internal/domain/entity"
	"campus-market-ddd/internal/domain/repository"
	"errors"

	"gorm.io/gorm"
)

var _ repository.GoodRepository = (*mysqlGoodRepo)(nil)

type mysqlGoodRepo struct {
	db *gorm.DB
}

func NewMySQLGoodRepo(db *gorm.DB) repository.GoodRepository {
	return &mysqlGoodRepo{db: db}
}

func (r *mysqlGoodRepo) Create(ctx context.Context, good *entity.Good) error {
	var m GoodModel
	m.FromEntity(good)

	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}
	good.ID = m.ID
	return nil
}

func (r *mysqlGoodRepo) FindByID(ctx context.Context, id uint) (*entity.Good, error) {
	var m GoodModel
	if err := r.db.WithContext(ctx).First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrGoodNotFound
		}
		return nil, err
	}
	return m.ToEntity(), nil
}

func (r *mysqlGoodRepo) Update(ctx context.Context, good *entity.Good) error {
	var m GoodModel
	m.FromEntity(good)
	return r.db.WithContext(ctx).Save(&m).Error
}

func (r *mysqlGoodRepo) DeleteByID(ctx context.Context, id, userID uint) error {
	result := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).Delete(&GoodModel{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrGoodNotFound
	}
	return nil
}

func (r *mysqlGoodRepo) FindOnSale(ctx context.Context, page, pageSize int) ([]entity.Good, int64, error) {
	var models []GoodModel
	var total int64

	query := r.db.WithContext(ctx).Model(&GoodModel{}).Where("status = ?", entity.GoodStatusOnSale)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&models).Error; err != nil {
		return nil, 0, err
	}

	goods := make([]entity.Good, len(models))
	for i, m := range models {
		goods[i] = *m.ToEntity()
	}

	return goods, total, nil
}

func (r *mysqlGoodRepo) SearchByKeyword(ctx context.Context, keyword string, page, pageSize int) ([]entity.Good, int64, error) {
	var models []GoodModel
	var total int64

	query := r.db.WithContext(ctx).Model(&GoodModel{}).
		Where("status = ? AND title LIKE ?", entity.GoodStatusOnSale, "%"+keyword+"%")

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&models).Error; err != nil {
		return nil, 0, err
	}

	goods := make([]entity.Good, len(models))
	for i, m := range models {
		goods[i] = *m.ToEntity()
	}

	return goods, total, nil
}

func (r *mysqlGoodRepo) UpdateStatus(ctx context.Context, id uint, status entity.GoodStatus) error {
	return r.db.WithContext(ctx).Model(&GoodModel{}).Where("id = ?", id).
		Update("status", int(status)).Error
}
