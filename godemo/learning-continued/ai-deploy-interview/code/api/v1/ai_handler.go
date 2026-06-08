// api/v1/ai_handler.go
// AI 助手 HTTP 接口（集成到 campus-market-ddd）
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

// NewAIHandler 创建 AI Handler
func NewAIHandler(llmClient llm.LLMClient) *AIHandler {
	return &AIHandler{llmClient: llmClient}
}

// ========== 请求/响应 DTO ==========

// ChatRequest AI对话请求
type ChatRequest struct {
	Message string `json:"message" binding:"required,min=1,max=2000" example:"介绍一下Go语言"`
}

// ChatResponse AI对话响应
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

// ChatStream 流式AI对话（SSE）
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
	c.Header("X-Accel-Buffering", "no") // 禁用 Nginx 缓冲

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
