package initialize

import (
	"github.com/gin-gonic/gin"
	agentHttp "gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/controller/http"
)

func InitRouter(handler *agentHttp.AgentHandler) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())
	r.Use(agentHttp.CORS())
	r.Use(agentHttp.RequestID())
	r.Use(agentHttp.BodySizeLimit(agentHttp.DefaultBodyLimit))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	v1 := r.Group("/v1/api")
	agentHttp.RegisterAgentRoutes(v1, handler)

	return r
}
