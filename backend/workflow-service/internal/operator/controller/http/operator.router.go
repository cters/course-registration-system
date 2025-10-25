package http

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/operator-service/pkg/response"
)

func RegisterOperatorRoutes(rg *gin.RouterGroup, handler *OperatorHandler) {
	// Register the routes for operator 
	operatorGroup := rg.Group("/operator")
	{
		operatorGroup.GET("/test", response.Wrap(handler.Test))
	}
}