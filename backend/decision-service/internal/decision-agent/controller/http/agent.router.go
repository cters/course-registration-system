package http

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/middleware"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/pkg/response"
)

func RegisterAgentRoutes(rg *gin.RouterGroup, handler *AgentHandler, secretKey string) {
	agentsGroup := rg.Group("/chat")
	agentsGroup.Use(middleware.JWTAuthMiddleware(secretKey))
	{
		agentsGroup.POST("/completion", response.Wrap(handler.Completion))
		agentsGroup.POST("/completion/stream", handler.CompletionStream)
	}
}

func RegisterAgentRoutesNoAuth(rg *gin.RouterGroup, handler *AgentHandler) {
	agentsGroup := rg.Group("/chat")
	{
		agentsGroup.POST("/completion", response.Wrap(handler.Completion))
		agentsGroup.POST("/completion/stream", handler.CompletionStream)
	}
}