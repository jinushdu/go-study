# 第6天：AI Agent 基础 + Docker Compose + K8s 入门

> **核心目标**：理解 AI Agent 原理并动手实现，掌握 Docker Compose 多容器编排和 K8s 基础概念
> **预计时间**：5-6 小时
> **前置要求**：已掌握第5天的 LLM 调用、Docker 基础

---

## 目录

1. [上午：AI Agent 实现（2小时）](#1-上午ai-agent-实现)
2. [下午：Docker Compose + K8s 入门（2.5小时）](#2-下午docker-compose--k8s-入门)
3. [晚上：面试话术准备（0.5小时）](#3-晚上面试话术准备)
4. [面试八股：AI Agent + 容器编排](#4-面试八股ai-agent--容器编排)

---

## 1. 上午：AI Agent 实现

### 1.1 AI Agent 是什么？

> **一句话**：AI Agent = LLM（大脑） + Tools（手脚） + Planning（规划能力）

```
传统 LLM 对话：
  你: "123*456等于多少？"
  AI: "我无法计算..."  ← 只是语言模型，不会计算

AI Agent：
  你: "123*456等于多少？"
  Agent: → 判断需要计算 → 调用计算器工具 → 得到56088
  AI: "123*456等于56088"  ← 能真正做事了！
```

**核心三要素**：

| 组件 | 作用 | 比喻 |
|------|------|------|
| **LLM（大脑）** | 理解问题、推理、决策 | 指挥官 |
| **Tools（工具）** | 执行具体操作（计算、搜索、查数据库） | 士兵 |
| **Planning（规划）** | 把复杂任务拆成步骤 | 作战计划 |

### 1.2 设计 Tool 接口

```go
// pkg/agent/tool.go
package agent

// Tool 工具接口——所有工具都实现它
type Tool interface {
    Name() string        // 工具名称（如 "calculator"）
    Description() string // 工具描述（告诉大模型这个工具能做什么）
    Run(args string) (string, error) // 执行工具
}
```

### 1.3 实现计算器工具

```bash
# 安装数学表达式计算库
go get github.com/Knetic/govaluate
```

```go
// pkg/agent/tools/calculator.go
package tools

import (
    "fmt"
    "github.com/Knetic/govaluate"
)

// CalculatorTool 数学计算器工具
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
```

### 1.4 实现商品搜索工具（对接项目数据库）

```go
// pkg/agent/tools/good_search.go
package tools

import (
    "context"
    "fmt"
    "strings"
    "campus-market-ddd/internal/domain/repository"
)

// GoodSearchTool 商品搜索工具
// 让 AI Agent 能搜索校园二手商品
type GoodSearchTool struct {
    goodRepo repository.GoodRepository
}

func NewGoodSearchTool(goodRepo repository.GoodRepository) *GoodSearchTool {
    return &GoodSearchTool{goodRepo: goodRepo}
}

func (g *GoodSearchTool) Name() string {
    return "good_search"
}

func (g *GoodSearchTool) Description() string {
    return "搜索校园二手商品。输入关键词（如'自行车'、'教材'），返回匹配的商品列表。" +
        "返回格式：每行一个商品，包含标题和价格。"
}

func (g *GoodSearchTool) Run(args string) (string, error) {
    ctx := context.Background()
    goods, _, err := g.goodRepo.SearchByKeyword(ctx, args, 1, 5)
    if err != nil {
        return "", fmt.Errorf("搜索失败: %w", err)
    }

    if len(goods) == 0 {
        return "未找到相关商品", nil
    }

    var result strings.Builder
    result.WriteString(fmt.Sprintf("找到 %d 个相关商品：\n", len(goods)))
    for i, good := range goods {
        result.WriteString(fmt.Sprintf("%d. %s - ¥%.2f [%s]\n",
            i+1, good.Title, good.Price, good.StatusLabel()))
    }
    return result.String(), nil
}
```

### 1.5 实现 Agent 核心逻辑

```go
// pkg/agent/agent.go
package agent

import (
    "context"
    "fmt"
    "strings"
    "campus-market-ddd/pkg/llm"
)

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
    // ── 第1步：让大模型判断是否需要使用工具 ──
    decisionPrompt := a.buildDecisionPrompt(query)

    decision, err := a.llm.Chat(ctx, "", decisionPrompt)
    if err != nil {
        return "", fmt.Errorf("Agent 决策失败: %w", err)
    }

    // ── 第2步：解析大模型的决策 ──
    // 大模型返回格式：
    //   不需要工具：直接返回回答文本
    //   需要工具：[TOOL:calculator] 1+2*3
    toolCall := a.parseToolCall(decision)
    if toolCall == nil {
        // 不需要工具，直接返回答案
        return decision, nil
    }

    // ── 第3步：执行工具 ──
    tool, ok := a.tools[toolCall.ToolName]
    if !ok {
        return "", fmt.Errorf("未知工具: %s", toolCall.ToolName)
    }

    toolResult, err := tool.Run(toolCall.Args)
    if err != nil {
        return "", fmt.Errorf("工具执行失败(%s): %w", toolCall.ToolName, err)
    }

    // ── 第4步：将工具结果返回给大模型，生成最终回答 ──
    finalPrompt := fmt.Sprintf(
        "用户问题：%s\n"+
        "工具「%s」的执行结果：\n%s\n\n"+
        "请根据工具的执行结果，用自然语言回答用户的问题。",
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
2. 如果需要使用工具，必须按以下格式回复：
   [TOOL:工具名] 参数
   例如：[TOOL:calculator] 100+200
   例如：[TOOL:good_search] 二手自行车
3. 一次只能使用一个工具。只输出工具调用或回答，不要输出其他内容。

用户问题：%s`, toolDescs.String(), query)
}

// ToolCall 工具调用指令
type ToolCall struct {
    ToolName string
    Args     string
}

// parseToolCall 解析大模型返回的工具调用指令
func (a *Agent) parseToolCall(response string) *ToolCall {
    response = strings.TrimSpace(response)

    // 检查是否包含工具调用标记 [TOOL:xxx]
    if !strings.HasPrefix(response, "[TOOL:") {
        return nil // 不需要工具
    }

    // 解析 [TOOL:calculator] 1+2*3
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
```

### 1.6 在项目中集成 Agent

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

func NewAgentHandler(agent *agent.Agent) *AgentHandler {
    return &AgentHandler{agent: agent}
}

// Ask Agent 问答接口
// @Summary      向AI助手提问
// @Description  AI Agent可以搜索商品、计算价格等
// @Tags         AI模块
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body ChatRequest true "问题"
// @Success      200 {object} response.Response
// @Router       /ai/agent [post]
func (h *AgentHandler) Ask(c *gin.Context) {
    var req ChatRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        response.Fail(c, "参数错误")
        return
    }

    result, err := h.agent.Run(c.Request.Context(), req.Message)
    if err != nil {
        response.Fail(c, "AI助手处理失败："+err.Error())
        return
    }

    response.Success(c, ChatResponse{Reply: result})
}
```

### 1.7 测试 Agent

```bash
# 测试1：不需要工具的问答
curl -X POST http://localhost:8088/api/v1/ai/agent \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"message": "校园二手交易要注意什么？"}'

# 测试2：需要计算器工具
curl ... -d '{"message": "128乘以256等于多少？"}'
# Agent → 调用calculator → 返回结果

# 测试3：需要商品搜索工具
curl ... -d '{"message": "帮我搜一下有没有二手自行车"}'
# Agent → 调用good_search → 返回数据库中的商品
```

---

## 2. 下午：Docker Compose + K8s 入门

### 2.1 Docker Compose 多容器编排

**为什么需要 Docker Compose？**
你的 campus-market 项目依赖 MySQL + Redis，手动启动三个容器太麻烦。Compose 一键启动所有服务。

```yaml
# deployments/docker-compose.yaml
version: '3.8'

services:
  # ========== MySQL 数据库 ==========
  mysql:
    image: mysql:8.0
    container_name: campus-mysql
    restart: always
    environment:
      MYSQL_ROOT_PASSWORD: ${DB_PASSWORD:-123456}
      MYSQL_DATABASE: campus_market
      MYSQL_CHARSET: utf8mb4
    ports:
      - "3306:3306"
    volumes:
      - mysql-data:/var/lib/mysql
      - ./init.sql:/docker-entrypoint-initdb.d/init.sql  # 初始化脚本
    healthcheck:
      test: ["CMD", "mysqladmin", "ping", "-h", "localhost"]
      interval: 10s
      timeout: 5s
      retries: 5

  # ========== Redis 缓存 ==========
  redis:
    image: redis:7.0-alpine
    container_name: campus-redis
    restart: always
    command: redis-server --appendonly yes --requirepass ${REDIS_PASSWORD:-}
    ports:
      - "6379:6379"
    volumes:
      - redis-data:/data
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 10s
      timeout: 3s
      retries: 5

  # ========== Go 应用 ==========
  app:
    build:
      context: ..
      dockerfile: deployments/Dockerfile
    container_name: campus-app
    restart: always
    ports:
      - "8080:8080"
    depends_on:
      mysql:
        condition: service_healthy  # 等 MySQL 就绪再启动
      redis:
        condition: service_healthy
    environment:
      - GIN_MODE=release
      - SERVER_PORT=8080
      - DB_HOST=mysql
      - DB_PORT=3306
      - DB_USER=root
      - DB_PASSWORD=${DB_PASSWORD:-123456}
      - DB_NAME=campus_market
      - REDIS_HOST=redis
      - REDIS_PORT=6379
      - REDIS_PASSWORD=${REDIS_PASSWORD:-}
      - DASHSCOPE_API_KEY=${DASHSCOPE_API_KEY}
    volumes:
      - ./uploads:/app/uploads  # 上传文件持久化

volumes:
  mysql-data:
    driver: local
  redis-data:
    driver: local
```

### 2.2 Dockerfile（多阶段构建）

```dockerfile
# deployments/Dockerfile
# ── 阶段1：编译 ──
FROM golang:1.22-alpine AS builder

# 安装编译依赖
RUN apk add --no-cache gcc musl-dev

WORKDIR /build

# 先复制依赖文件（利用 Docker 缓存层）
COPY go.mod go.sum ./
RUN go mod download

# 复制源码并编译
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app ./cmd/server

# ── 阶段2：运行 ──
FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata
ENV TZ=Asia/Shanghai

WORKDIR /app

# 只复制编译好的二进制文件和配置
COPY --from=builder /app .
COPY configs/ ./configs/

EXPOSE 8080

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

ENTRYPOINT ["./app", "configs/config.yaml"]
```

### 2.3 一键启动

```bash
# 启动所有服务
docker-compose -f deployments/docker-compose.yaml up -d

# 查看运行状态
docker-compose -f deployments/docker-compose.yaml ps

# 查看日志
docker-compose -f deployments/docker-compose.yaml logs -f app

# 停止所有服务
docker-compose -f deployments/docker-compose.yaml down
```

### 2.4 K8s 核心概念速成

> **面试要求**：不需要会操作 K8s，但要能说清楚核心概念。

#### K8s 是什么？

```
一句话：K8s 是一个容器编排平台，帮你管理成百上千个容器的部署、扩缩容、负载均衡、故障恢复。

你的项目在 K8s 上的样子：
┌──────────────────────────────────────────────┐
│                    Ingress                    │  ← 外部流量入口
│            (域名路由 + HTTPS)                  │
└──────────────────┬───────────────────────────┘
                   │
┌──────────────────▼───────────────────────────┐
│                   Service                     │  ← 负载均衡
│           (稳定IP + 端口映射)                  │
└──────┬───────────────┬───────────────┬───────┘
       │               │               │
┌──────▼──────┐ ┌──────▼──────┐ ┌──────▼──────┐
│    Pod 1    │ │    Pod 2    │ │    Pod 3    │  ← 应用副本
│  (app容器)  │ │  (app容器)  │ │  (app容器)  │
└─────────────┘ └─────────────┘ └─────────────┘
       │               │               │
       └───────────────┴───────────────┘
                       │
       ┌───────────────┴───────────────┐
       │         Deployment             │  ← 管理 Pod 副本
       │    (声明期望状态：3个副本)      │
       └───────────────────────────────┘
```

#### 四大核心对象（面试必问）

| 对象 | 一句话解释 | 解决什么问题 |
|------|-----------|-------------|
| **Pod** | K8s 最小调度单元，含1+个容器 | "容器运行在哪里？" |
| **Deployment** | 管理 Pod 副本数、滚动更新、回滚 | "怎么保证一直有3个副本在跑？" |
| **Service** | 为 Pod 提供**稳定访问入口**（Pod IP 会变） | "Pod 重启后 IP 变了怎么办？" |
| **Ingress** | 七层 HTTP 路由（域名→Service） | "怎么让外部用户访问？" |

#### 面试核心关系链

```
Deployment → ReplicaSet → Pod（应用副本）
Service → Endpoints → Pod（负载均衡）
Ingress → Service → Pod（外部访问）
```

#### K8s YAML 示例（你的项目部署）

```yaml
# deployments/k8s/deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: campus-market
spec:
  replicas: 2  # 2个副本
  selector:
    matchLabels:
      app: campus-market
  template:
    metadata:
      labels:
        app: campus-market
    spec:
      containers:
      - name: app
        image: campus-market:latest
        ports:
        - containerPort: 8080
        env:
        - name: DB_HOST
          value: mysql-service  # ← 用 Service 名访问数据库
        - name: REDIS_HOST
          value: redis-service
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
          limits:
            memory: "256Mi"
            cpu: "500m"
        livenessProbe:   # 存活探针
          httpGet:
            path: /health
            port: 8080
        readinessProbe:  # 就绪探针
          httpGet:
            path: /health
            port: 8080
---
apiVersion: v1
kind: Service
metadata:
  name: campus-market-service
spec:
  type: LoadBalancer  # 对外暴露（云环境）
  selector:
    app: campus-market
  ports:
  - port: 80
    targetPort: 8080
```

### 2.5 Docker vs K8s 对比

| 维度 | Docker Compose | Kubernetes |
|------|---------------|------------|
| **规模** | 单机，几个容器 | 集群，成百上千容器 |
| **自动扩缩** | ❌ 不支持 | ✅ HPA 自动扩缩 |
| **滚动更新** | ❌ 手动 | ✅ Deployment 原生支持 |
| **服务发现** | 简单（容器名） | 完整（Service + DNS） |
| **自愈** | restart: always | ✅ 自动重建故障 Pod |
| **适用场景** | 开发/测试/小项目 | **生产环境/大规模** |
| **学习曲线** | 低 | 高 |

---

## 3. 晚上：面试话术准备

### 3.1 AI Agent 面试话术

> **面试官问**："什么是 AI Agent？你是如何实现的？"

**你的回答**（2分钟版本）：

> "AI Agent 是能**自主完成任务的智能体**，核心是 **大模型 + 工具 + 规划** 三者结合。
>
> 我用 Go 实现了一个简单的 Agent。核心设计是：
>
> **第一，Tool 接口抽象**。所有工具实现统一的 `Tool` 接口，包含 `Name`、`Description`、`Run` 三个方法。`Description` 特别重要，它是给大模型看的，告诉大模型这个工具能做什么、怎么调用。
>
> **第二，两阶段决策**。Agent 运行时先让大模型判断'我需要用工具吗？用什么工具？参数是什么？'如果不需要工具直接回答。如果需要工具，Agent 执行工具后把结果再喂给大模型，生成最终回答。
>
> **第三，项目中的应用**。我实现了两个工具：计算器工具（处理数学计算）和商品搜索工具（对接数据库搜索校园二手商品）。用户问'帮我看看有没有二手自行车'，Agent 会自动调用搜索工具查数据库，然后用自然语言返回结果。"

### 3.2 Docker Compose 面试话术

> **面试官问**："你是如何部署项目的？"

**你的回答**：

> "我使用 **Docker 多阶段构建 + Docker Compose 多容器编排** 来部署。
>
> **Dockerfile 用了多阶段构建**：第一阶段用 `golang:alpine` 编译出静态二进制文件，第二阶段用 `alpine` 运行，最终镜像只有约 15MB。
>
> **Docker Compose 管理三个服务**：MySQL、Redis 和 Go 应用。我配置了 `depends_on` + `healthcheck` 确保 MySQL 和 Redis 就绪后应用才启动，避免数据库连接失败。
>
> **环境变量管理**：数据库密码、Redis 密码、大模型 API Key 都通过环境变量注入，代码里不存在硬编码的密码。"

### 3.3 K8s 面试话术

> **面试官问**："了解 K8s 吗？知道哪些核心概念？"

**你的回答**：

> "了解。K8s 是容器编排平台，核心概念有四个：
>
> **Pod** 是最小调度单元，一个 Pod 可以包含多个共享网络和存储的容器。
>
> **Deployment** 管理无状态应用的副本数和滚动更新。我声明'我要 3 个副本'，它保证一直有 3 个在跑。
>
> **Service** 给 Pod 提供稳定的访问入口。因为 Pod IP 会变化，Service 通过 Label Selector 自动发现健康的 Pod 并负载均衡。
>
> **Ingress** 管理七层 HTTP 流量，基于域名和路径把外部请求路由到不同的 Service。
>
> 另外我知道 **HPA** 可以根据 CPU/内存自动调整 Pod 数量，**探针**（liveness/readiness）控制 Pod 的生命周期和流量切换。"

---

## 4. 面试八股：AI Agent + 容器编排

### 4.1 AI Agent 核心八股

| # | 问题 | 答案要点 |
|---|------|---------|
| 1 | **Agent 和普通 LLM 调用的区别** | 普通调用=一问一答；Agent=能使用工具、能多步推理、能自主完成任务 |
| 2 | **Tool 的 Description 为什么重要？** | 大模型通过 Description 理解工具的用途和调用方式。写得好不好直接影响 Agent 能否正确选择工具 |
| 3 | **Agent 的规划（Planning）** | 把复杂任务拆成多步：理解任务→选择工具→执行→观察结果→决定下一步 |
| 4 | **ReAct 模式** | Reasoning + Acting：思考→行动→观察→思考…循环直到任务完成 |
| 5 | **Function Calling vs 文本解析** | Function Calling 是大模型原生支持的结构化工具调用（JSON Schema），更可靠；文本解析是让大模型输出特定格式文本再解析 |
| 6 | **Agent 的安全风险** | 工具权限过大（能删数据库）、Prompt 注入（用户诱导 Agent 做坏事） |

### 4.2 Docker 高频八股

| # | 问题 | 答案要点 |
|---|------|---------|
| 1 | **Docker 镜像分层** | 每行指令生成一个只读层，共享基础层节省空间。修改文件=在顶层写新版本 |
| 2 | **多阶段构建** | 编译阶段用大镜像（含编译工具），运行阶段只复制编译产物到精简镜像。镜像体积从 800MB 降到 15MB |
| 3 | **Docker 网络模式** | Bridge（默认，容器间通过IP通信）、Host（共享宿主机网络）、None（无网络） |
| 4 | **数据卷 vs 绑定挂载** | Volume 由 Docker 管理（推荐），Bind Mount 挂载宿主机目录（开发用） |
| 5 | **CMD vs ENTRYPOINT** | CMD=默认参数可覆盖，ENTRYPOINT=固定启动命令。组合用：ENTRYPOINT定义程序，CMD定义默认参数 |

### 4.3 K8s 高频八股

| # | 问题 | 答案要点 |
|---|------|---------|
| 1 | **Pod 创建流程** | kubectl → API Server（认证鉴权）→ etcd（存储）→ Scheduler（调度）→ kubelet（创建容器） |
| 2 | **Deployment 滚动更新** | 逐步用新 Pod 替换旧 Pod，通过 maxSurge/maxUnavailable 控制更新速度 |
| 3 | **Service 四种类型** | ClusterIP（仅内部）、NodePort（NodeIP:端口）、LoadBalancer（云LB）、ExternalName（DNS映射） |
| 4 | **Ingress vs Service** | Service=L4（IP+端口），Ingress=L7（域名+路径路由）。Ingress 依赖 Ingress Controller |
| 5 | **三种探针** | Startup（启动探测）→ Liveness（存活探测，失败重建）→ Readiness（就绪探测，失败摘流） |
| 6 | **ConfigMap / Secret** | ConfigMap=非敏感配置，Secret=敏感信息（密码/token）。都是键值对，可挂载为环境变量或文件 |

---

## 动手练习

### 练习1：实现 AI Agent（必做）
1. 实现 `CalculatorTool`，测试 `"100*200+30"` 的计算
2. 实现 `GoodSearchTool`，对接你的商品数据库
3. 测试 Agent 能否正确选择工具

### 练习2：Docker Compose 部署（必做）
1. 写 Dockerfile（多阶段构建）
2. 写 docker-compose.yaml
3. `docker-compose up -d` 一键启动
4. 访问 Swagger 页面验证服务正常

### 练习3：K8s YAML 编写（进阶）
1. 为你的项目写 Deployment YAML（2副本）
2. 写 Service YAML（LoadBalancer 类型）
3. 加上 livenessProbe 和 readinessProbe
4. 在面试中能画出架构图并解释每个组件的作用

### 练习4：Agent 扩展（进阶）
1. 添加一个"天气查询"工具（调用免费天气 API）
2. 让 Agent 支持多轮对话（记住上下文）
3. 思考：如何让 Agent 自己决定工具的调用顺序？

---

> **下一站**：[第7天：全流程模拟面试 + 查漏补缺](./第7天-全流程模拟面试.md)
