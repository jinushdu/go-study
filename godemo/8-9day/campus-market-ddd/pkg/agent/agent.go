package agent

import(
	"campus-market-ddd/pkg/llm"
	"fmt"
	"strings"
	"context"
)


type Tool interface {
	Name() string
	Description() string
	Run(args string) (string, error)
}

type ToolCall struct {
	ToolName string
	Args     string
}

type Agent struct {
	llm   llm.LLMClient
	tools map[string]Tool
}

func NewAgent(llmClient llm.LLMClient, tools []Tool) *Agent {
	toolMap := make(map[string]Tool)
	for _, t := range tools {
		toolMap[t.Name()] = t
	}
	return &Agent{llm: llmClient, tools: toolMap}
}

func (a *Agent) Run(ctx context.Context, query string) (string, error) {
	decision, err := a.llm.Chat(ctx, "", a.buildDecisionPrompt(query))
	if err != nil {
		return "", fmt.Errorf("Agent决策失败: %w", err)
	}

	toolCall := a.parseToolCall(decision)
	if toolCall == nil {
		return decision, nil
	}

	tool, ok := a.tools[toolCall.ToolName]
	if !ok {
		return "", fmt.Errorf("未知工具: %s", toolCall.ToolName)
	}

	toolResult, err := tool.Run(toolCall.Args)
	if err != nil {
		return "", fmt.Errorf("工具执行失败(%s): %w", toolCall.ToolName, err)
	}

	finalPrompt := fmt.Sprintf(
		"用户问题：%s\n\n工具「%s」的执行结果：\n%s\n\n请根据工具的执行结果，用自然语言回答用户的问题。",
		query, toolCall.ToolName, toolResult,
	)
	return a.llm.Chat(ctx, "你是一个友好的校园助手。请用中文回答。", finalPrompt)
}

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
	return &ToolCall{ToolName: toolName, Args: args}
}