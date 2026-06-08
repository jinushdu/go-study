// pkg/agent/agent.go
// AI Agent 核心实现：LLM + 工具 + 规划
package agent

import (
	"context"
	"fmt"
	"strings"

	"campus-market-ddd/pkg/llm"
)

// Tool 工具接口
type Tool interface {
	Name() string
	Description() string
	Run(args string) (string, error)
}

// ToolCall 大模型返回的工具调用指令
type ToolCall struct {
	ToolName string
	Args     string
}

// Agent AI 智能体
type Agent struct {
	llm   llm.LLMClient
	tools map[string]Tool
}

// NewAgent 创建 Agent
func NewAgent(llmClient llm.LLMClient, tools []Tool) *Agent {
	toolMap := make(map[string]Tool)
	for _, t := range tools {
		toolMap[t.Name()] = t
	}
	return &Agent{
		llm:   llmClient,
		tools: toolMap,
	}
}

// Run 运行 Agent，处理用户请求
func (a *Agent) Run(ctx context.Context, query string) (string, error) {
	// 第一步：让大模型判断是否需要使用工具
	decisionPrompt := a.buildDecisionPrompt(query)
	decision, err := a.llm.Chat(ctx, "", decisionPrompt)
	if err != nil {
		return "", fmt.Errorf("Agent决策失败: %w", err)
	}

	// 第二步：解析工具调用
	toolCall := a.parseToolCall(decision)
	if toolCall == nil {
		return decision, nil // 不需要工具，直接返回
	}

	// 第三步：执行工具
	tool, ok := a.tools[toolCall.ToolName]
	if !ok {
		return "", fmt.Errorf("未知工具: %s", toolCall.ToolName)
	}

	toolResult, err := tool.Run(toolCall.Args)
	if err != nil {
		return "", fmt.Errorf("工具执行失败(%s): %w", toolCall.ToolName, err)
	}

	// 第四步：将工具结果返回给大模型生成最终回答
	finalPrompt := fmt.Sprintf(
		"用户问题：%s\n\n工具「%s」的执行结果：\n%s\n\n请根据工具的执行结果，用自然语言回答用户的问题。",
		query, toolCall.ToolName, toolResult,
	)

	return a.llm.Chat(ctx, "你是一个友好的校园助手。请用中文回答。", finalPrompt)
}

// buildDecisionPrompt 构建决策提示词
func (a *Agent) buildDecisionPrompt(query string) string {
	var toolDescs strings.Builder
	for _, t := range a.tools {
		toolDescs.WriteString(fmt.Sprintf("- %s: %s\n", t.Name(), t.Description()))
	}

	return fmt.Sprintf(`你是一个智能助手，可以访问以下工具：

%s
使用规则：
1. 如果用户的问题可以直接回答（不需要工具），直接给出回答。
2. 如果需要使用工具，必须按以下格式回复（只输出指令，不要其他内容）：
   [TOOL:工具名] 参数
   例如：[TOOL:calculator] 100+200
   例如：[TOOL:good_search] 二手自行车

用户问题：%s`, toolDescs.String(), query)
}

// parseToolCall 解析工具调用指令
func (a *Agent) parseToolCall(response string) *ToolCall {
	response = strings.TrimSpace(response)

	if !strings.HasPrefix(response, "[TOOL:") {
		return nil
	}

	endIdx := strings.Index(response, "]")
	if endIdx == -1 {
		return nil
	}

	toolName := strings.TrimPrefix(response[:endIdx], "[TOOL:")
	args := strings.TrimSpace(response[endIdx+1:])

	if toolName == "" {
		return nil
	}

	return &ToolCall{
		ToolName: toolName,
		Args:     args,
	}
}
