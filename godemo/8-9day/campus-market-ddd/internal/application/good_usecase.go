// 商品应用层：用例编排
package application

import (
	"context"
	"campus-market-ddd/internal/domain"
	"campus-market-ddd/internal/domain/entity"
	"campus-market-ddd/internal/domain/repository"
)

// GoodUsecase 商品用例
type GoodUsecase struct {
	goodRepo  repository.GoodRepository
	goodCache repository.GoodCache
}

func NewGoodUsecase(goodRepo repository.GoodRepository, goodCache repository.GoodCache) *GoodUsecase {
	return &GoodUsecase{
		goodRepo:  goodRepo,
		goodCache: goodCache,
	}
}

// ========== 用例方法 ==========

// Publish 发布商品
func (uc *GoodUsecase) Publish(ctx context.Context, sellerID uint, title, description string, price float64) (*entity.Good, error) {
	// 1. 通过工厂方法创建实体（领域校验在实体内部）
	good, err := entity.NewGood(sellerID, title, description, price)
	if err != nil {
		return nil, err
	}

	// 2. 持久化
	if err := uc.goodRepo.Create(ctx, good); err != nil {
		return nil, err
	}

	return good, nil
}

// GetDetail 获取商品详情（Cache-Aside）
func (uc *GoodUsecase) GetDetail(ctx context.Context, id uint) (*entity.Good, error) {
	// 1. 先查缓存
	if good, err := uc.goodCache.Get(ctx, id); err == nil {
		return good, nil
	}

	// 2. 缓存 miss → 查数据库
	good, err := uc.goodRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 3. 回写缓存（异步忽略错误）
	_ = uc.goodCache.Set(ctx, good)

	return good, nil
}

// ListOnSale 分页查询在售商品
func (uc *GoodUsecase) ListOnSale(ctx context.Context, page, pageSize int) (*GoodListResult, error) {
	goods, total, err := uc.goodRepo.FindOnSale(ctx, page, pageSize)
	if err != nil {
		return nil, err
	}

	return &GoodListResult{
		List:  goods,
		Total: total,
		Page:  page,
	}, nil
}

// Search 搜索商品
func (uc *GoodUsecase) Search(ctx context.Context, keyword string, page, pageSize int) (*GoodListResult, error) {
	goods, total, err := uc.goodRepo.SearchByKeyword(ctx, keyword, page, pageSize)
	if err != nil {
		return nil, err
	}

	return &GoodListResult{
		List:  goods,
		Total: total,
		Page:  page,
	}, nil
}

// Update 更新商品
func (uc *GoodUsecase) Update(ctx context.Context, userID, goodID uint, title, description string, price float64) (*entity.Good, error) {
	// 1. 查询商品
	good, err := uc.goodRepo.FindByID(ctx, goodID)
	if err != nil {
		return nil, err
	}

	// 2. 权限校验：只能修改自己的商品
	if !good.IsOwnedBy(userID) {
		return nil, domain.ErrGoodNotOwned
	}

	// 3. 领域行为：更新商品信息
	if err := good.Update(title, description, price); err != nil {
		return nil, err
	}

	// 4. 持久化
	if err := uc.goodRepo.Update(ctx, good); err != nil {
		return nil, err
	}

	// 5. 删除缓存
	_ = uc.goodCache.Delete(ctx, goodID)

	return good, nil
}

// Delete 删除商品
func (uc *GoodUsecase) Delete(ctx context.Context, userID, goodID uint) error {
	// 仓储层做权限校验（WHERE id = ? AND user_id = ?）
	if err := uc.goodRepo.DeleteByID(ctx, goodID, userID); err != nil {
		return err
	}

	// 删除缓存
	_ = uc.goodCache.Delete(ctx, goodID)

	return nil
}

// ========== DTO ==========

type GoodListResult struct {
	List  []entity.Good `json:"list"`
	Total int64         `json:"total"`
	Page  int           `json:"page"`
}
