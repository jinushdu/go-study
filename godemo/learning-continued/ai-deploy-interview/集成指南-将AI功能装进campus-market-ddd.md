# 集成指南：将 AI 功能装进 campus-market-ddd

> **前提**：项目当前能正常编译运行，再开始集成。
> **预计时间**：1-2 小时
> **原则**：每完成一步就 `go build` 验证，编译通过再做下一步。

---

## 总览：要做什么？

```
新增文件（9个）：
  pkg/llm/interface.go        ← LLM 接口定义
  pkg/llm/qwen.go             ← 通义千问客户端
  pkg/agent/agent.go          ← AI Agent 核心
  pkg/agent/tools/calculator.go  ← 计算器工具
  pkg/agent/tools/good_search.go ← 商品搜索工具
  api/v1/ai_handler.go        ← AI 对话接口
  api/v1/agent_handler.go     ← Agent 接口

修改文件（4个）：
  go.mod                      ← 添加 go-openai、govaluate 依赖
  configs/config.yaml          ← 添加 llm 配置段
  pkg/config/config.go         ← 添加 LLMConfig 结构体
  cmd/server/init.go           ← 注入 LLM → Agent → Handler → Router
  cmd/server/router.go         ← 添加 AI 路由
  cmd/server/wire.go           ← 保持同步（可选）
```

---

## 步骤 0：确认当前项目能编译

```bash
cd c:/Users/ASUSA/Desktop/haha/gowork/godemo/8-9day/campus-market-ddd
go build ./...
```

如果编译不过，先修好再继续。

---

## 步骤 1：安装依赖包

```bash
cd c:/Users/ASUSA/Desktop/haha/gowork/godemo/8-9day/campus-market-ddd

# 安装 OpenAI 兼容 SDK（用于对接通义千问）
go get github.com/sashabaranov/go-openai

# 安装数学表达式计算库（Agent 计算器工具用）
go get github.com/Knetic/govaluate
```

执行完后 `go.mod` 会自动新增两行依赖。验证：

```bash
grep "go-openai" go.mod
grep "govaluate" go.mod


# 应该各有一行
```

---

## 步骤 2：创建 LLM 接口和实现

### 2.1 创建目录

```bash
mkdir -p pkg/llm
mkdir -p pkg/agent/tools
```

### 2.2 创建 `pkg/llm/interface.go`

```go
// pkg/llm/interface.go
// 大模型客户端接口——所有大模型都实现这个接口
package llm

import "context"

// LLMClient 大模型客户端接口
type LLMClient interface {
	// Chat 单轮对话
	Chat(ctx context.Context, systemPrompt, userMessage string) (string, error)
	// ChatStream 流式对话（SSE）
	ChatStream(ctx context.Context, systemPrompt, userMessage string) (<-chan string, <-chan error)
}
```

### 2.3 创建 `pkg/llm/qwen.go`

> ⚠️ 可以直接复制 [code/pkg/llm/qwen.go](code/pkg/llm/qwen.go)

```go
// pkg/llm/qwen.go
package llm

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/sashabaranov/go-openai"
)

type QwenLLM struct {
	client *openai.Client
	model  string
}

// QwenConfig 千问配置
type QwenConfig struct {
	APIKey  string
	Model   string
	BaseURL string
}

// DefaultQwenConfig 从环境变量读取配置
func DefaultQwenConfig() QwenConfig {
	return QwenConfig{
		APIKey:  os.Getenv("DASHSCOPE_API_KEY"),
		Model:   "qwen-turbo",
		BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1",
	}
}

func NewQwenLLM(cfg QwenConfig) *QwenLLM {
	if cfg.APIKey == "" {
		panic("DASHSCOPE_API_KEY 环境变量未设置")
	}
	clientConf := openai.DefaultConfig(cfg.APIKey)
	clientConf.BaseURL = cfg.BaseURL
	return &QwenLLM{
		client: openai.NewClientWithConfig(clientConf),
		model:  cfg.Model,
	}
}

func (l *QwenLLM) Chat(ctx context.Context, systemPrompt, userMessage string) (string, error) {
	messages := []openai.ChatCompletionMessage{}
	if systemPrompt != "" {
		messages = append(messages, openai.ChatCompletionMessage{
			Role: openai.ChatMessageRoleSystem, Content: systemPrompt,
		})
	}
	messages = append(messages, openai.ChatCompletionMessage{
		Role: openai.ChatMessageRoleUser, Content: userMessage,
	})

	resp, err := l.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: l.model, Messages: messages, Temperature: 0.7, MaxTokens: 2000,
	})
	if err != nil {
		return "", fmt.Errorf("千问API调用失败: %w", err)
	}
	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("千问返回空结果")
	}
	return resp.Choices[0].Message.Content, nil
}

func (l *QwenLLM) ChatStream(ctx context.Context, systemPrompt, userMessage string) (<-chan string, <-chan error) {
	contentCh := make(chan string, 100)
	errCh := make(chan error, 1)

	go func() {
		defer close(contentCh)
		defer close(errCh)

		messages := []openai.ChatCompletionMessage{}
		if systemPrompt != "" {
			messages = append(messages, openai.ChatCompletionMessage{
				Role: openai.ChatMessageRoleSystem, Content: systemPrompt,
			})
		}
		messages = append(messages, openai.ChatCompletionMessage{
			Role: openai.ChatMessageRoleUser, Content: userMessage,
		})

		stream, err := l.client.CreateChatCompletionStream(ctx, openai.ChatCompletionRequest{
			Model: l.model, Messages: messages, Stream: true,
		})
		if err != nil {
			errCh <- err
			return
		}
		defer stream.Close()

		for {
			response, err := stream.Recv()
			if err != nil {
				if err == io.EOF { return }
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

var _ LLMClient = (*QwenLLM)(nil)
```

### 2.4 验证编译

```bash
go build ./pkg/llm/...
# 应该成功
```

---

## 步骤 3：创建 AI Agent

### 3.1 创建 `pkg/agent/agent.go`

> ⚠️ 可以直接复制 [code/pkg/agent/agent.go](code/pkg/agent/agent.go)

```go
// pkg/agent/agent.go
package agent

import (
	"context"
	"fmt"
	"strings"
	"campus-market-ddd/pkg/llm"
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
```

### 3.2 创建 `pkg/agent/tools/calculator.go`

> ⚠️ 可以直接复制 [code/pkg/agent/tools/calculator.go](code/pkg/agent/tools/calculator.go)

```go
// pkg/agent/tools/calculator.go
package tools

import (
	"fmt"
	"github.com/Knetic/govaluate"
)

type CalculatorTool struct{}

func (c *CalculatorTool) Name() string        { return "calculator" }
func (c *CalculatorTool) Description() string {
	return "数学计算器。输入数学表达式（如 '1+2*3'），返回计算结果。支持加减乘除、幂运算(^)、sqrt、abs、sin/cos/tan"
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
```

### 3.3 创建 `pkg/agent/tools/good_search.go`

> ⚠️ 这个文件依赖你的项目，需要 import 正确的路径

```go
// pkg/agent/tools/good_search.go
package tools

import (
	"context"
	"fmt"
	"strings"

	"campus-market-ddd/internal/domain/entity"
	"campus-market-ddd/internal/domain/repository"
)

type GoodSearchTool struct {
	goodRepo repository.GoodRepository
}

func NewGoodSearchTool(goodRepo repository.GoodRepository) *GoodSearchTool {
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
```

### 3.4 验证编译

```bash
go build ./pkg/agent/...
# 应该成功
```

---

## 步骤 4：创建 API Handler

### 4.1 创建 `api/v1/ai_handler.go`

```go
// api/v1/ai_handler.go
package v1

import (
	"net/http"
	"campus-market-ddd/pkg/llm"
	"campus-market-ddd/pkg/response"

	"github.com/gin-gonic/gin"
)

type AIHandler struct {
	llmClient llm.LLMClient
}

func NewAIHandler(llmClient llm.LLMClient) *AIHandler {
	return &AIHandler{llmClient: llmClient}
}

// Chat 与AI对话
func (h *AIHandler) Chat(c *gin.Context) {
	var req struct {
		Message string `json:"message" binding:"required,min=1,max=2000"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, "参数错误："+err.Error())
		return
	}

	reply, err := h.llmClient.Chat(
		c.Request.Context(),
		"你是一个友好的校园助手，帮助用户解决校园生活中的问题。请用中文回答。",
		req.Message,
	)
	if err != nil {
		response.Fail(c, "AI服务暂时不可用，请稍后重试")
		return
	}

	response.Success(c, gin.H{"reply": reply})
}
```

### 4.2 创建 `api/v1/agent_handler.go`

```go
// api/v1/agent_handler.go
package v1

import (
	"campus-market-ddd/pkg/agent"
	"campus-market-ddd/pkg/response"

	"github.com/gin-gonic/gin"
)

type AgentHandler struct {
	agent *agent.Agent
}

func NewAgentHandler(a *agent.Agent) *AgentHandler {
	return &AgentHandler{agent: a}
}

func (h *AgentHandler) Ask(c *gin.Context) {
	var req struct {
		Message string `json:"message" binding:"required,min=1,max=2000"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, "参数错误")
		return
	}

	result, err := h.agent.Run(c.Request.Context(), req.Message)
	if err != nil {
		response.Fail(c, "AI助手处理失败："+err.Error())
		return
	}

	response.Success(c, gin.H{"reply": result})
}
```

### 4.3 验证编译

```bash
go build ./api/v1/...
# 应该成功
```

---

## 步骤 5：修改 `cmd/server/init.go`——组装依赖

这是最关键的一步。打开 `cmd/server/init.go`，在现有依赖组装链中加入 LLM → Agent → Handler。

**找到这段代码（约第55行）：**
```go
// 8. 接口层
userHandler := v1.NewUserHandler(userUC)
goodHandler := v1.NewGoodHandler(goodUC)
orderHandler := v1.NewOrderHandler(orderUC)
uploadHandler := v1.NewUploadHandler()
```

**在它上面插入 LLM 和 Agent 的初始化：**
```go
// ── 新增：AI 大模型 ──

// LLM 客户端（从环境变量读取 API Key）
// 设置环境变量：export DASHSCOPE_API_KEY="sk-xxx"
llmCfg := llm.DefaultQwenConfig()
llmClient := llm.NewQwenLLM(llmCfg)

// AI Agent（带计算器和商品搜索工具）
agentTools := []agent.Tool{
    &tools.CalculatorTool{},
    tools.NewGoodSearchTool(goodRepo), // 用已有的 goodRepo
}
aiAgent := agent.NewAgent(llmClient, agentTools)
```

**然后在"接口层"那段下面加上新的 Handler：**
```go
// 8. 接口层
userHandler := v1.NewUserHandler(userUC)
goodHandler := v1.NewGoodHandler(goodUC)
orderHandler := v1.NewOrderHandler(orderUC)
uploadHandler := v1.NewUploadHandler()

// ── 新增：AI Handler ──
aiHandler := v1.NewAIHandler(llmClient)
agentHandler := v1.NewAgentHandler(aiAgent)
```

**最后修改 Router 调用，传入新的 Handler：**
```go
// 9. 路由（加 aiHandler、agentHandler）
router := NewRouter(cfg, jwtSvc, userHandler, goodHandler, orderHandler, uploadHandler, aiHandler, agentHandler)

return &App{Engine: router, Config: cfg}, nil
```

**还要在 import 区域加上新的包引用。** 最终 `init.go` 完整的 import 区域应该是：

```go
import (
	v1 "campus-market-ddd/api/v1"
	"campus-market-ddd/internal/application"
	"campus-market-ddd/internal/infrastructure/cache"
	"campus-market-ddd/internal/infrastructure/persistence"
	"campus-market-ddd/pkg/agent"
	"campus-market-ddd/pkg/agent/tools"
	"campus-market-ddd/pkg/config"
	"campus-market-ddd/pkg/jwt"
	"campus-market-ddd/pkg/llm"
	"campus-market-ddd/pkg/logger"

	"github.com/gin-gonic/gin"
)
```

---

## 步骤 6：修改 `cmd/server/router.go`——注册路由

### 6.1 修改 NewRouter 函数签名

打开 `cmd/server/router.go`，找到 `NewRouter` 函数定义（约第27行），在参数列表末尾加上两个 Handler：

```go
func NewRouter(
	cfg *config.Config,
	jwtSvc *jwt.Service,
	userHandler *v1.UserHandler,
	goodHandler *v1.GoodHandler,
	orderHandler *v1.OrderHandler,
	uploadHandler *v1.UploadHandler,
	aiHandler *v1.AIHandler,        // ← 新增
	agentHandler *v1.AgentHandler,   // ← 新增
) *gin.Engine {
```

### 6.2 添加 AI 路由

找到 `auth` 路由组（约第74行），在最后一个路由后面加上：

```go
// AI 助手
auth.POST("/ai/chat", aiHandler.Chat)
auth.POST("/ai/agent", agentHandler.Ask)
```

完整效果（在 `auth.POST("/upload/image", uploadHandler.UploadImage)` 下面）：

```go
auth := apiV1.Group("")
auth.Use(middleware.AuthMiddleware(jwtSvc))
{
    auth.GET("/user/info", userHandler.GetUserInfo)

    auth.POST("/goods", goodHandler.Publish)
    auth.PUT("/goods/:id", goodHandler.Update)
    auth.DELETE("/goods/:id", goodHandler.Delete)

    auth.POST("/orders", orderHandler.Create)
    auth.GET("/orders", orderHandler.GetMyOrders)
    auth.GET("/orders/:id", orderHandler.GetDetail)
    auth.PUT("/orders/:id/confirm", orderHandler.Confirm)
    auth.PUT("/orders/:id/cancel", orderHandler.Cancel)

    auth.POST("/upload/image", uploadHandler.UploadImage)

    // ── 新增：AI 接口 ──
    auth.POST("/ai/chat", aiHandler.Chat)     // AI 对话
    auth.POST("/ai/agent", agentHandler.Ask)  // AI Agent 问答
}
```

---

## 步骤 7：修改 `pkg/config/config.go`——加 LLM 配置（可选）

这一步不是必须的（目前 LLM 配置从环境变量读取），但为了完整性，可以加上：

```go
// 在 Config struct 中添加（约第17行）
type Config struct {
	Server    ServerConfig    `mapstructure:"server"`
	MySQL     MySQLConfig     `mapstructure:"mysql"`
	Redis     RedisConfig     `mapstructure:"redis"`
	JWT       JWTConfig       `mapstructure:"jwt"`
	RateLimit RateLimitConfig `mapstructure:"ratelimit"`
	LLM       LLMConfig       `mapstructure:"llm"`       // ← 新增
}

// 在文件末尾添加
type LLMConfig struct {
	Provider    string  `mapstructure:"provider"`
	Model       string  `mapstructure:"model"`
	BaseURL     string  `mapstructure:"base_url"`
	MaxTokens   int     `mapstructure:"max_tokens"`
	Temperature float64 `mapstructure:"temperature"`
}
```

**注意**：当前实现里 LLM 的 API Key 是从 `DASHSCOPE_API_KEY` 环境变量读的，不经过 config.yaml，这更安全。

---

## 步骤 8：同步 `cmd/server/wire.go`（可选）

如果你的项目要用 Wire 工具自动生成依赖注入代码，同步修改 `wire.go`：

```go
wire.Build(
	// ... 已有的 ...
	
	// ── 新增：LLM ──
	wire.Value(llm.DefaultQwenConfig()),
	wire.Struct(new(llm.QwenLLM), "client", "model"),
	wire.Bind(new(llm.LLMClient), new(*llm.QwenLLM)),

	// ── 新增：Agent ──
	// （Agent 的构造比较特殊，手动注入）
	wire.Struct(new(agent.Agent), "llm", "tools"),

	// ── 新增：Handler ──
	v1.NewAIHandler,
	v1.NewAgentHandler,
	
	// 路由（参数会变，需要同步更新 NewRouter）
	NewRouter,
	
	wire.Struct(new(App), "Engine", "Config"),
)
```

如果暂时不用 Wire，跳过这一步也行——`init.go` 的手动注入已经可以让项目正常运行。

---

## 步骤 9：编译全项目

```bash
cd c:/Users/ASUSA/Desktop/haha/gowork/godemo/8-9day/campus-market-ddd
go build ./...
```

如果编译报错，检查：
- import 路径是否正确（全部以 `campus-market-ddd/` 开头）
- `init.go` 中的变量名是否一致（`llmClient`、`aiAgent`、`aiHandler`、`agentHandler`）
- `router.go` 的 `NewRouter` 函数签名参数数量是否和 `init.go` 调用处一致

---

## 步骤 10：设置 API Key 并启动

```bash
# 设置通义千问 API Key（去阿里云百炼获取）
export DASHSCOPE_API_KEY="sk-xxxxxxxxxxxxxxxxxxxxxxxx"

# 启动项目
go run ./cmd/server/
```

如果你还没有 API Key：
1. 去 [阿里云百炼](https://bailian.console.aliyun.com/) 注册
2. 开通通义千问服务（有免费额度）
3. 在控制台生成 API Key

---

## 步骤 11：测试

### 11.1 Swagger 测试

启动项目后访问 `http://localhost:8088/swagger/index.html`

应该能看到新增的两个接口：
- `POST /api/v1/ai/chat` — AI 对话
- `POST /api/v1/ai/agent` — AI Agent 问答

### 11.2 用 curl 测试

```bash
# 1. 先登录获取 Token
curl -X POST http://localhost:8088/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"username":"test","password":"123456"}'

# 拿到返回的 Token，设为变量
TOKEN="eyJhbGciOiJI..."

# 2. 测试 AI 对话
curl -X POST http://localhost:8088/api/v1/ai/chat \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"message":"校园二手交易需要注意什么？"}'

# 期望返回：
# {"code":0,"data":{"reply":"在校园二手交易中，需要注意以下几点：1.核实卖家身份..."}}

# 3. 测试 Agent（计算器工具）
curl -X POST http://localhost:8088/api/v1/ai/agent \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"message":"128乘以256等于多少？"}'

# Agent 会自动调用 calculator 工具计算，返回结果

# 4. 测试 Agent（商品搜索工具）
curl -X POST http://localhost:8088/api/v1/ai/agent \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"message":"帮我搜一下有没有二手自行车"}'

# Agent 会自动调用 good_search 工具查数据库
```

---

## 步骤 12：检查最终的文件清单

完成后，你的 `campus-market-ddd` 项目应该多了这些文件：

```
campus-market-ddd/
│
├── pkg/llm/                        ★ 新增
│   ├── interface.go
│   └── qwen.go
│
├── pkg/agent/                      ★ 新增
│   ├── agent.go
│   └── tools/
│       ├── calculator.go
│       └── good_search.go
│
├── api/v1/
│   ├── ai_handler.go               ★ 新增
│   └── agent_handler.go            ★ 新增
│
├── cmd/server/
│   ├── init.go                     ✎ 修改
│   ├── router.go                   ✎ 修改
│   └── wire.go                     ✎ 可选修改
│
├── pkg/config/
│   └── config.go                   ✎ 可选修改
│
└── go.mod                          ✎ 自动修改（go get 时）
```

---

## 快速排错

| 报错 | 原因 | 解决 |
|------|------|------|
| `cannot find package "campus-market-ddd/pkg/llm"` | 目录不存在 | 检查 `pkg/llm/` 是否创建、package 声明是否写对 |
| `undefined: llm` in init.go | init.go 没 import llm 包 | 在 import 区加 `"campus-market-ddd/pkg/llm"` |
| `too many arguments in call to NewRouter` | router.go 的参数没同步 | 检查 router.go 是否加了 `aiHandler`、`agentHandler` 参数 |
| `DASHSCOPE_API_KEY 环境变量未设置` | 没设 API Key | `export DASHSCOPE_API_KEY="sk-xxx"` |
| 接口返回"AI服务暂时不可用" | 网络问题或 API Key 无效 | 检查 API Key 是否正确、网络是否能访问阿里云 |

---

> **集成完毕后，你的项目就在 Go 后端基础之上具备了 AI 能力。这在面试中是一个很强的差异化亮点。**
