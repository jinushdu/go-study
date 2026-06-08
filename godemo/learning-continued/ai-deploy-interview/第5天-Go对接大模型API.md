# 第5天：Go 对接大模型 API（AI+Go 面试热点）

> **核心目标**：掌握用 Go 调用通义千问 / OpenAI API，解决"如何用 Go 对接大模型"面试题
> **预计时间**：5-6 小时
> **前置要求**：已掌握 Go 基础、Gin 框架、项目结构设计

---

## 目录

1. [上午：通义千问 API 对接（2小时）](#1-上午通义千问-api-对接)
2. [下午：集成 AI 助手到 campus-market（2.5小时）](#2-下午集成-ai-助手到-campus-market)
3. [晚上：面试话术准备（0.5小时）](#3-晚上面试话术准备)
4. [面试八股：Go + AI 方向](#4-面试八股go--ai-方向)
5. [面试追问与深度回答](#5-面试追问与深度回答)

---

## 1. 上午：通义千问 API 对接

### 1.1 前置准备

**步骤1**：注册阿里云账号，开通通义千问服务
- 登录 [阿里云官网](https://www.aliyun.com)
- 搜索"百炼"（通义千问的 API 平台名）
- 开通服务，获取 API Key（有免费额度）

**步骤2**：获取环境变量
```bash
# 在 .env 或系统环境变量中设置
export DASHSCOPE_API_KEY="sk-xxxxxxxxxxxxxxxxxxxxxxxx"
```

### 1.2 方案对比：两种对接方式

| 方案 | SDK | 适用场景 | 难度 |
|------|-----|---------|------|
| 阿里云百炼 SDK | `alibabacloud-bailian-go-sdk` | 只用通义千问 | 低 |
| **OpenAI 兼容模式**（推荐） | `github.com/sashabaranov/go-openai` | 兼容多个大模型 | 低 |

> **为什么推荐 OpenAI 兼容模式？**
> 通义千问提供了 OpenAI 兼容的 API 端点，使用 `go-openai` 这个库可以**一套代码同时支持**通义千问、OpenAI、DeepSeek、智谱 等多个大模型。面试时这是一个加分项——"我设计了大模型抽象层，支持多模型切换"。

### 1.3 使用 OpenAI 兼容模式对接通义千问

```bash
go get github.com/sashabaranov/go-openai
```

```go
// pkg/llm/qwen.go
package llm

import (
    "context"
    "fmt"
    "os"

    "github.com/sashabaranov/go-openai"
)

// QwenLLM 通义千问大模型客户端
type QwenLLM struct {
    client *openai.Client
    model  string
}

// QwenConfig 千问配置
type QwenConfig struct {
    APIKey  string // 从环境变量读取
    Model   string // 模型名：qwen-turbo / qwen-plus / qwen-max
    BaseURL string // API 端点
}

// DefaultQwenConfig 默认配置（通义千问兼容 OpenAI 端点）
func DefaultQwenConfig() QwenConfig {
    return QwenConfig{
        APIKey:  os.Getenv("DASHSCOPE_API_KEY"),
        Model:   "qwen-turbo",                                        // 便宜快速
        BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1", // 兼容端点
    }
}

// NewQwenLLM 创建千问客户端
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

// Chat 单轮对话
func (l *QwenLLM) Chat(ctx context.Context, systemPrompt, userMessage string) (string, error) {
    resp, err := l.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
        Model: l.model,
        Messages: []openai.ChatCompletionMessage{
            {
                Role:    openai.ChatMessageRoleSystem,
                Content: systemPrompt,
            },
            {
                Role:    openai.ChatMessageRoleUser,
                Content: userMessage,
            },
        },
        Temperature: 0.7,  // 0=精确 1=创造性
        MaxTokens:   2000, // 限制回复长度，控制成本
    })
    if err != nil {
        return "", fmt.Errorf("千问 API 调用失败: %w", err)
    }

    if len(resp.Choices) == 0 {
        return "", fmt.Errorf("千问返回空结果")
    }

    return resp.Choices[0].Message.Content, nil
}

// ChatStream 流式对话（打字机效果）
func (l *QwenLLM) ChatStream(ctx context.Context, systemPrompt, userMessage string) (<-chan string, <-chan error) {
    contentCh := make(chan string, 100)
    errCh := make(chan error, 1)

    go func() {
        defer close(contentCh)
        defer close(errCh)

        stream, err := l.client.CreateChatCompletionStream(ctx, openai.ChatCompletionRequest{
            Model: l.model,
            Messages: []openai.ChatCompletionMessage{
                {Role: openai.ChatMessageRoleSystem, Content: systemPrompt},
                {Role: openai.ChatMessageRoleUser, Content: userMessage},
            },
            Stream: true,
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
                    return // 正常结束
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
```

### 1.4 大模型抽象层（面试加分项）

```go
// pkg/llm/interface.go
package llm

import "context"

// LLMClient 大模型客户端接口——所有大模型都实现这个接口
type LLMClient interface {
    Chat(ctx context.Context, systemPrompt, userMessage string) (string, error)
    ChatStream(ctx context.Context, systemPrompt, userMessage string) (<-chan string, <-chan error)
}

// 编译期验证
var _ LLMClient = (*QwenLLM)(nil)
// 未来扩展：
// var _ LLMClient = (*OpenAILLM)(nil)
// var _ LLMClient = (*DeepSeekLLM)(nil)
```

```go
// pkg/llm/factory.go
package llm

// NewLLMClient 工厂函数：根据配置创建不同的大模型客户端
// 面试亮点：支持配置驱动的大模型切换
func NewLLMClient(provider string, cfg QwenConfig) LLMClient {
    switch provider {
    case "qwen":
        return NewQwenLLM(cfg)
    case "openai":
        // return NewOpenAILLM(cfg)
        return NewQwenLLM(cfg) // 暂时用千问
    case "deepseek":
        // DeepSeek 也是 OpenAI 兼容的，只需换 BaseURL
        cfg.BaseURL = "https://api.deepseek.com/v1"
        return NewQwenLLM(cfg)
    default:
        return NewQwenLLM(cfg)
    }
}
```

### 1.5 测试调用

```go
// cmd/test_llm/main.go
package main

import (
    "context"
    "fmt"
    "campus-market-ddd/pkg/llm"
)

func main() {
    cfg := llm.DefaultQwenConfig()
    // 可选：切换模型
    // cfg.Model = "qwen-plus"  // 更强的模型
    // cfg.Model = "qwen-max"   // 最强的模型

    client := llm.NewQwenLLM(cfg)

    // 单轮对话
    resp, err := client.Chat(
        context.Background(),
        "你是一个Go语言专家，请用中文回答。", // 系统提示词
        "介绍一下Go语言的并发模型",           // 用户消息
    )
    if err != nil {
        panic(err)
    }
    fmt.Println("AI 回答：")
    fmt.Println(resp)

    // 流式对话（打字机效果）
    fmt.Println("\n流式输出：")
    contentCh, errCh := client.ChatStream(
        context.Background(),
        "你是一个诗人。",
        "写一首关于编程的五言绝句。",
    )
    for {
        select {
        case content, ok := <-contentCh:
            if !ok {
                fmt.Println()
                return
            }
            fmt.Print(content) // 逐字输出
        case err := <-errCh:
            if err != nil {
                fmt.Printf("\n错误: %v\n", err)
                return
            }
        }
    }
}
```

---

## 2. 下午：集成 AI 助手到 campus-market

### 2.1 在项目中添加 LLM 配置

```yaml
# configs/config.yaml（新增部分）
llm:
  provider: "qwen"           # 大模型提供商
  api_key: ""                # 留空，从环境变量读取
  model: "qwen-turbo"        # 模型名
  base_url: "https://dashscope.aliyuncs.com/compatible-mode/v1"
  max_tokens: 2000
  temperature: 0.7
```

```go
// pkg/config/config.go（新增LLM配置结构体）
type LLMConfig struct {
    Provider    string  `mapstructure:"provider"`
    APIKey      string  `mapstructure:"api_key"`
    Model       string  `mapstructure:"model"`
    BaseURL     string  `mapstructure:"base_url"`
    MaxTokens   int     `mapstructure:"max_tokens"`
    Temperature float64 `mapstructure:"temperature"`
}
```

### 2.2 创建 AI Handler

```go
// api/v1/ai_handler.go
package v1

import (
    "net/http"
    "campus-market-ddd/pkg/llm"
    "campus-market-ddd/pkg/response"

    "github.com/gin-gonic/gin"
)

// AIHandler AI 接口处理器
type AIHandler struct {
    llmClient llm.LLMClient
}

func NewAIHandler(llmClient llm.LLMClient) *AIHandler {
    return &AIHandler{llmClient: llmClient}
}

// ========== 请求/响应 DTO ==========

type ChatRequest struct {
    Message string `json:"message" binding:"required,min=1,max=2000" example:"介绍一下Go语言"`
}

type ChatResponse struct {
    Reply string `json:"reply"`
}

// ========== Handler 方法 ==========

// Chat 与AI对话
// @Summary      与AI对话
// @Description  与通义千问大模型进行对话
// @Tags         AI模块
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body ChatRequest true "对话请求"
// @Success      200 {object} response.Response{data=ChatResponse}
// @Router       /ai/chat [post]
func (h *AIHandler) Chat(c *gin.Context) {
    var req ChatRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        response.Fail(c, "参数错误："+err.Error())
        return
    }

    // 调用大模型
    reply, err := h.llmClient.Chat(
        c.Request.Context(),
        "你是一个友好的校园助手，帮助用户解决校园生活中的问题。请用中文回答。",
        req.Message,
    )
    if err != nil {
        response.Fail(c, "AI服务暂时不可用，请稍后重试")
        return
    }

    response.Success(c, ChatResponse{Reply: reply})
}

// ChatStream 流式对话（SSE）
// @Summary      流式AI对话
// @Description  与通义千问进行流式对话（Server-Sent Events）
// @Tags         AI模块
// @Accept       json
// @Produce      text/event-stream
// @Security     BearerAuth
// @Param        request body ChatRequest true "对话请求"
// @Router       /ai/chat/stream [post]
func (h *AIHandler) ChatStream(c *gin.Context) {
    var req ChatRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        response.Fail(c, "参数错误")
        return
    }

    // 设置 SSE 响应头
    c.Header("Content-Type", "text/event-stream")
    c.Header("Cache-Control", "no-cache")
    c.Header("Connection", "keep-alive")

    contentCh, errCh := h.llmClient.ChatStream(
        c.Request.Context(),
        "你是一个友好的校园助手。请用中文回答。",
        req.Message,
    )

    flusher, ok := c.Writer.(http.Flusher)
    if !ok {
        response.Fail(c, "流式输出不支持")
        return
    }

    for {
        select {
        case content, ok := <-contentCh:
            if !ok {
                // 流结束
                c.SSEvent("done", "[DONE]")
                flusher.Flush()
                return
            }
            c.SSEvent("message", content)
            flusher.Flush()

        case err, ok := <-errCh:
            if ok && err != nil {
                c.SSEvent("error", err.Error())
                flusher.Flush()
                return
            }
        }
    }
}
```

### 2.3 注册路由

```go
// cmd/server/router.go（新增 AI 路由）
// 在 auth 路由组内添加：
auth.POST("/ai/chat", aiHandler.Chat)           // 普通对话
auth.POST("/ai/chat/stream", aiHandler.ChatStream) // 流式对话
```

### 2.4 Wire 依赖注入

```go
// cmd/server/wire.go（新增注入）
wire.Build(
    // ... 已有的依赖 ...
    llm.NewQwenLLM,      // 新增：LLM 客户端
    v1.NewAIHandler,     // 新增：AI Handler
)
```

### 2.5 测试接口

```bash
# 普通对话
curl -X POST http://localhost:8088/api/v1/ai/chat \
  -H "Authorization: Bearer <你的JWT>" \
  -H "Content-Type: application/json" \
  -d '{"message": "校园二手交易需要注意什么？"}'

# 期望返回：
{
  "code": 0,
  "data": {
    "reply": "在校园二手交易中，需要注意以下几点：1. 核实卖家身份..."
  }
}
```

---

## 3. 晚上：面试话术准备

### 3.1 标准回答模板

> **面试官问**："你是如何用 Go 对接大模型 API 的？"

**你的回答**（2分钟版本）：

> "我采用了 **OpenAI 兼容模式**对接通义千问。核心设计有三点：
>
> **第一，接口抽象**。我定义了 `LLMClient` 接口，包含 `Chat` 和 `ChatStream` 两个方法。通义千问、DeepSeek、OpenAI 都实现这个接口，通过工厂函数按配置切换模型。
>
> **第二，OpenAI 兼容端点**。通义千问提供了 `https://dashscope.aliyuncs.com/compatible-mode/v1` 这个兼容端点，可以直接用 `go-openai` 这个库调用，不用单独学阿里云 SDK。
>
> **第三，项目中集成**。我把 LLM 客户端注入到 Gin 的 handler 中，通过 `/api/v1/ai/chat` 接口暴露，支持普通对话和 SSE 流式输出。用户可以在校园交易平台里直接问 AI 问题，比如'这个东西值多少钱'。"

### 3.2 面试追问预判

| 追问 | 你的回答 |
|------|---------|
| **为什么选 OpenAI 兼容模式而不是阿里云 SDK？** | "为了多模型切换。阿里云 SDK 只能调通义千问，而 OpenAI 兼容协议是事实标准，DeepSeek、智谱、月之暗面都支持。封装一次，换模型只需改配置。" |
| **流式输出怎么实现的？** | "用 Server-Sent Events，handler 里设 `text/event-stream` 响应头，通过 channel 把大模型返回的 token 逐个推给前端。" |
| **AI 调用的成本怎么控制？** | "第一，设置 `MaxTokens` 限制回复长度；第二，对用户输入做长度校验；第三，考虑对高频用户做频率限制。" |
| **如果大模型 API 挂了怎么办？** | "返回降级文案'AI服务暂时不可用'，不影响核心业务。大模型在这里是辅助功能，不是主流程。" |

---

## 4. 面试八股：Go + AI 方向

### 4.1 Go 语言基础八股（AI项目面试必问）

| # | 问题 | 答案要点 |
|---|------|---------|
| 1 | **Go 的并发模型** | Goroutine（用户态轻量线程，初始2KB栈）+ Channel（CSP通信模型）+ GMP调度器 |
| 2 | **GMP 调度模型** | G=协程，M=内核线程，P=逻辑处理器。Work Stealing + Hand Off。回答了就能展示你懂底层 |
| 3 | **Channel 的关闭行为** | 向已关闭的channel发送→panic；从已关闭的接收→零值+false；向nil的发送/接收→永久阻塞。原则：**发送方关闭** |
| 4 | **`defer` 执行顺序** | 后进先出（LIFO栈）。参数在声明时求值（不是执行时） |
| 5 | **`new` vs `make`** | `new`返回指针（任意类型），`make`返回初始化值（仅slice/map/channel） |
| 6 | **slice 扩容机制** | Go 1.18+：容量<256翻倍，≥256按 `1.25x+192` 平滑增长 |
| 7 | **Map 并发安全** | 原生map不安全，并发写会fatal。方案：`sync.RWMutex` / `sync.Map`（读多写少） |
| 8 | **内存逃逸分析** | 编译器判断变量生命周期，无法在栈上分配时逃逸到堆。常见：返回局部指针、向channel发指针 |
| 9 | **GC 三色标记** | 白（待回收）灰（待扫描）黑（已扫描）+ 混合写屏障，STW在μs级 |
| 10 | **Context 的用法** | 控制goroutine生命周期、传递超时/取消信号、传递request-scope数据 |

### 4.2 AI 方向八股

| # | 问题 | 答案要点 |
|---|------|---------|
| 1 | **大模型的 Temperature 参数** | 控制输出随机性。0=确定性输出（适合代码/翻译），1=更多创造性（适合写作） |
| 2 | **System Prompt vs User Prompt** | System=设定角色和行为规则，User=具体问题。System在整个对话中持续生效 |
| 3 | **Token 是什么？** | 大模型处理文本的最小单位。中文约1.5个字符=1token，英文约4个字符=1token。按token计费 |
| 4 | **流式输出 vs 普通输出** | 普通=等全部生成完再返回（慢），流式=逐token返回（打字机效果，体验好） |
| 5 | **Prompt Engineering 基本技巧** | 角色设定+任务描述+输出格式+示例（Few-shot）。越具体越好 |
| 6 | **什么是 AI Agent？** | LLM + 工具 + 规划能力，能自主完成任务而不仅仅是对话 |

---

## 5. 面试追问与深度回答

### 追问1："你的 AI 接口如何保证安全性？"

> "三层防护：第一，AI 接口放在 auth 路由组里，必须带有效 JWT 才能访问；第二，用户输入长度限制在2000字符以内，防止恶意超长输入；第三，服务端对大模型的回复做长度截断，防止token消耗过大。"

### 追问2："如何避免用户用 AI 接口聊敏感话题？"

> "在 System Prompt 中设定角色边界：'你是校园助手，只回答校园生活相关问题。遇到敏感话题请回复"请咨询学校相关部门"并拒绝回答。' 此外可以对用户的输入做关键词过滤。"

### 追问3："如果让你把 AI 功能做成一个独立的微服务，你会怎么做？"

> "第一步，把 LLM 调用逻辑拆成独立服务，提供 gRPC 接口；第二步，主项目通过 gRPC 调用 AI 服务；第三步，AI 服务可以独立扩缩容，不受主项目流量影响。这是典型的微服务拆分思路——**按功能边界拆**，而不是按代码层级拆。"

---

## 动手练习

### 练习1：对接通义千问（必做）
1. 注册阿里云百炼，获取 API Key
2. 用 `go-openai` 写一个最简单的调用（10行代码）
3. 测试不同模型：`qwen-turbo` vs `qwen-plus` vs `qwen-max`
4. 尝试修改 Temperature：0.1 vs 1.0，观察回复差异

### 练习2：集成到 campus-market（必做）
1. 在 `pkg/llm/` 下创建 `qwen.go`
2. 在 `api/v1/` 下创建 `ai_handler.go`
3. 注册路由，用 Swagger 测试
4. 实现流式输出

### 练习3：多模型切换（进阶）
1. 注册 DeepSeek 账号（也是 OpenAI 兼容，有免费额度）
2. 实现 `LLMClient` 接口
3. 通过配置在千问和 DeepSeek 之间切换
4. 测试两个模型对同一问题的回答差异

---

> **下一站**：[第6天：AI Agent + Docker Compose + K8s 入门](./第6天-AI-Agent-Docker-K8s.md)
