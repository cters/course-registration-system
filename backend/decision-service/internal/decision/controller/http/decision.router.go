package http

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/pkg/response"
)

// RegisterDecisionRoutes registers the decision service HTTP routes
func RegisterDecisionRoutes(rg *gin.RouterGroup, handler *DecisionHandler) {
	// Decision management routes
	decisionsGroup := rg.Group("/decisions")
	{
		// CRUD operations
		decisionsGroup.POST("", response.Wrap(handler.CreateDecision))
		decisionsGroup.GET("", response.Wrap(handler.ListDecisions))
		decisionsGroup.GET("/:id", response.Wrap(handler.GetDecision))           // Get by ID
		decisionsGroup.PUT("/:id", response.Wrap(handler.UpdateDecision))         // Update by ID
		decisionsGroup.DELETE("/:id", response.Wrap(handler.DeleteDecision))      // Delete by ID

		// Validation endpoint (no auth required for validation-only)
		decisionsGroup.POST("/validate", response.Wrap(handler.ValidateDecision))

		// Decision execution endpoint
		decisionsGroup.POST("/:id/execute", response.Wrap(handler.ExecuteDecision))

		// Decision history and rollback
		decisionsGroup.GET("/:id/history", response.Wrap(handler.GetDecisionHistory))
		decisionsGroup.POST("/:id/rollback", response.Wrap(handler.RollbackDecision))
	}
}