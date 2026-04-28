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

		// Validation endpoint (no auth required for validation-only)
		decisionsGroup.POST("/validate", response.Wrap(handler.ValidateDecision))

		// Test/Sandbox execution endpoint (no persistence, for testing payloads before saving)
		decisionsGroup.POST("/test", response.Wrap(handler.TestDecision))

		// Routes with :id parameter (must come after static routes to avoid conflicts)
		decisionsGroup.GET("/:id", response.Wrap(handler.GetDecision))           // Get by ID
		decisionsGroup.PUT("/:id", response.Wrap(handler.UpdateDecision))         // Update by ID
		decisionsGroup.DELETE("/:id", response.Wrap(handler.DeleteDecision))      // Delete by ID

		// Decision execution endpoint
		decisionsGroup.POST("/:id/execute", response.Wrap(handler.ExecuteDecision))

		// Decision publish endpoint (atomic save + status change to active)
		decisionsGroup.POST("/:id/publish", response.Wrap(handler.PublishDecision))

		// Decision deactivate endpoint (soft-disable, sets status to inactive)
		decisionsGroup.POST("/:id/deactivate", response.Wrap(handler.DeactivateDecision))

		// Decision clone endpoint (copy decision with new identity)
		decisionsGroup.POST("/:id/clone", response.Wrap(handler.CloneDecision))

		// Decision rename endpoint (update name only)
		decisionsGroup.POST("/:id/rename", response.Wrap(handler.RenameDecision))

		// Decision history and rollback
		decisionsGroup.GET("/:id/history", response.Wrap(handler.GetDecisionHistory))
		decisionsGroup.POST("/:id/rollback", response.Wrap(handler.RollbackDecision))

		// Patch graph payload only — used by agent-service to persist AI-modified graphs
		decisionsGroup.PATCH("/:id/graph", response.Wrap(handler.PatchGraph))
	}
}