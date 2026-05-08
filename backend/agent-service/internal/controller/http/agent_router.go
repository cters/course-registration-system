package http

import "github.com/gin-gonic/gin"

func RegisterAgentRoutes(rg *gin.RouterGroup, handler *AgentHandler) {
	chat := rg.Group("/chat")
	{
		chat.POST("/completion", handler.Completion)
		chat.POST("/completion/stream", handler.CompletionStream)
	}
}
