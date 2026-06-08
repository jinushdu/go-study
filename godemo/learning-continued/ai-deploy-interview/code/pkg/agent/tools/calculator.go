// pkg/agent/tools/calculator.go
// 数学计算器工具
package tools

import (
	"fmt"

	"github.com/Knetic/govaluate"
)

// CalculatorTool 数学计算器工具
// 让 AI Agent 能够执行数学计算
type CalculatorTool struct{}

func (c *CalculatorTool) Name() string {
	return "calculator"
}

func (c *CalculatorTool) Description() string {
	return "数学计算器。输入数学表达式（如 '1+2*3' 或 'sqrt(16)'），返回计算结果。" +
		"支持：加减乘除、幂运算(^)、sqrt、abs、sin/cos/tan"
}

func (c *CalculatorTool) Run(args string) (string, error) {
	expr, err := govaluate.NewEvaluableExpression(args)
	if err != nil {
		return "", fmt.Errorf("表达式解析失败: %w", err)
	}

	result, err := expr.Evaluate(nil)
	if err != nil {
		return "", fmt.Errorf("计算失败: %w", err)
	}

	return fmt.Sprintf("%v", result), nil
}
