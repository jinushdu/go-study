// pkg/agent/tools/good_search.go
// 商品搜索工具——让 AI Agent 能搜索校园二手商品
package tools

import (
	"context"
	"fmt"
	"strings"

	"campus-market-ddd/internal/domain/entity"
	"campus-market-ddd/internal/domain/repository"
)

// GoodSearchTool 商品搜索工具
// 对接实际数据库，让 Agent 能搜索商品
type GoodSearchTool struct {
	goodRepo repository.GoodRepository
}

// NewGoodSearchTool 创建商品搜索工具
func NewGoodSearchTool(goodRepo repository.GoodRepository) *GoodSearchTool {
	return &GoodSearchTool{goodRepo: goodRepo}
}

func (g *GoodSearchTool) Name() string {
	return "good_search"
}

func (g *GoodSearchTool) Description() string {
	return "搜索校园二手商品。输入关键词（如'自行车'、'教材'、'手机'）或商品描述。" +
		"返回匹配的商品列表，包含标题和价格信息。"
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
	result.WriteString(fmt.Sprintf("在校园二手市场中搜索「%s」，共找到 %d 个商品：\n", args, total))

	for i, good := range goods {
		result.WriteString(formatGood(i+1, &good))
	}

	return result.String(), nil
}

// formatGood 格式化单个商品信息
func formatGood(index int, good *entity.Good) string {
	return fmt.Sprintf(
		"%d. %s\n   价格：¥%.2f | 状态：%s | 卖家：%s\n",
		index,
		good.Title,
		good.Price,
		good.StatusLabel(),
		good.SellerNickname,
	)
}
