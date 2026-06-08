// api/v1/agent_handler.go
// AI Agent HTTP 接口
package v1

import (
	"campus-market-ddd/pkg/agent"
	"campus-market-ddd/pkg/response"

	"github.com/gin-gonic/gin"
)

// AgentHandler Agent 接口处理器
type AgentHandler struct {
	agent *agent.Agent
}

// NewAgentHandler 创建 Agent Handler
func NewAgentHandler(a *agent.Agent) *AgentHandler {
	return &AgentHandler{agent: a}
}

// Ask Agent 问答接口
// @Summary      向AI助手提问
// @Description  AI Agent可以搜索商品、计算价格等
// @Tags         AI模块
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body ChatRequest true "问题"
// @Success      200 {object} response.Response{data=ChatResponse}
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
