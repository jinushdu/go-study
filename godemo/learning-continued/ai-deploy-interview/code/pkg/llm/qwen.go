// pkg/llm/qwen.go
// 通义千问大模型客户端（OpenAI 兼容模式）
package llm

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/sashabaranov/go-openai"
)

// QwenLLM 通义千问大模型
type QwenLLM struct {
	client *openai.Client
	model  string
}

// QwenConfig 千问配置
type QwenConfig struct {
	APIKey  string // 从环境变量 DASHSCOPE_API_KEY 读取
	Model   string // qwen-turbo / qwen-plus / qwen-max
	BaseURL string // 兼容端点
}

// DefaultQwenConfig 默认配置
func DefaultQwenConfig() QwenConfig {
	return QwenConfig{
		APIKey:  os.Getenv("DASHSCOPE_API_KEY"),
		Model:   "qwen-turbo",
		BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1",
	}
}

// NewQwenLLM 创建千问客户端
func NewQwenLLM(cfg QwenConfig) *QwenLLM {
	if cfg.APIKey == "" {
		panic("DASHSCOPE_API_KEY 环境变量未设置")
	}
	if cfg.Model == "" {
		cfg.Model = "qwen-turbo"
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://dashscope.aliyuncs.com/compatible-mode/v1"
	}

	clientConf := openai.DefaultConfig(cfg.APIKey)
	clientConf.BaseURL = cfg.BaseURL

	return &QwenLLM{
		client: openai.NewClientWithConfig(clientConf),
		model:  cfg.Model,
	}
}

// Chat 单轮对话
func (l *QwenLLM) Chat(ctx context.Context, systemPrompt, userMessage string) (string, error) {
	messages := []openai.ChatCompletionMessage{}

	if systemPrompt != "" {
		messages = append(messages, openai.ChatCompletionMessage{
			Role:    openai.ChatMessageRoleSystem,
			Content: systemPrompt,
		})
	}

	messages = append(messages, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleUser,
		Content: userMessage,
	})

	resp, err := l.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model:       l.model,
		Messages:    messages,
		Temperature: 0.7,
		MaxTokens:   2000,
	})
	if err != nil {
		return "", fmt.Errorf("千问API调用失败: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("千问返回空结果")
	}

	return resp.Choices[0].Message.Content, nil
}

// ChatStream 流式对话
func (l *QwenLLM) ChatStream(ctx context.Context, systemPrompt, userMessage string) (<-chan string, <-chan error) {
	contentCh := make(chan string, 100)
	errCh := make(chan error, 1)

	go func() {
		defer close(contentCh)
		defer close(errCh)

		messages := []openai.ChatCompletionMessage{}
		if systemPrompt != "" {
			messages = append(messages, openai.ChatCompletionMessage{
				Role:    openai.ChatMessageRoleSystem,
				Content: systemPrompt,
			})
		}
		messages = append(messages, openai.ChatCompletionMessage{
			Role:    openai.ChatMessageRoleUser,
			Content: userMessage,
		})

		stream, err := l.client.CreateChatCompletionStream(ctx, openai.ChatCompletionRequest{
			Model:    l.model,
			Messages: messages,
			Stream:   true,
		})
		if err != nil {
			errCh <- err
			return
		}
		defer stream.Close()

		for {
			response, err := stream.Recv()
			if err != nil {
				if err == io.EOF {
					return
				}
				errCh <- err
				return
			}
			if len(response.Choices) > 0 {
				contentCh <- response.Choices[0].Delta.Content
			}
		}
	}()

	return contentCh, errCh
}

// 编译期验证实现接口
var _ LLMClient = (*QwenLLM)(nil)
