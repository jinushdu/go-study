package tools

import(
	"context"
	"fmt"
	"strings"

	"campus-market-ddd/internal/domain/entity"
	"campus-market-ddd/internal/domain/repository"
)

type GoodSearchTool struct{
	goodRepo repository.GoodRepository
}

func NewGoodSearchTool(goodRepo repository.GoodRepository)
*GoodSearchTool{
	return &GoodSearchTool{goodRepo: goodRepo}
}

func (g *GoodSearchTool) Name() string        { return "good_search" }
func (g *GoodSearchTool) Description() string {
	return "搜索校园二手商品。输入关键词（如'自行车'、'教材'），返回匹配的商品列表，包含标题和价格。"
}

func (g *GoodSearchTool) Run(args string) (string, error) {
	ctx := context.Background()
	goods, total, err := g.goodRepo.SearchByKeyword(ctx, args, 1, 5)
	if err != nil {
		return "", fmt.Errorf("搜索失败: %w", err)
	}
	if total == 0 {
		return fmt.Sprintf("在校园二手市场中未找到与「%s」相关的商品。", args), nil
	}
	var result strings.Builder
	result.WriteString(fmt.Sprintf("搜索「%s」，共找到 %d 个商品：\n", args, total))
	for i, good := range goods {
		// 注意：这里用了 entity.Good 的 SellerNickname 字段
		nickname := good.SellerNickname
		if nickname == "" {
			nickname = "匿名用户"
		}
		result.WriteString(fmt.Sprintf(
			"%d. %s — ¥%.2f [%s] 卖家：%s\n",
			i+1, good.Title, good.Price, good.StatusLabel(), nickname,
		))
	}
	return result.String(), nil
}