// pkg/llm/interface.go
// 大模型客户端接口——所有大模型都实现这个接口
// 面试亮点：一套代码支持多模型切换
package llm

import "context"

// LLMClient 大模型客户端接口
type LLMClient interface {
	// Chat 单轮对话
	Chat(ctx context.Context, systemPrompt, userMessage string) (string, error)

	// ChatStream 流式对话（SSE 推送）
	ChatStream(ctx context.Context, systemPrompt, userMessage string) (<-chan string, <-chan error)
}
