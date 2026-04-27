package http

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/port"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/usecase"
	controllerdto "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/controller/mapper"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/pkg/response"
)

// ============================================================================
// Thin HTTP Handler - Pure Adapter Layer
// ============================================================================

type DecisionHandler struct {
	service port.DecisionApplicationService
}

// NewDecisionHandler creates a new DecisionHandler
func NewDecisionHandler(service port.DecisionApplicationService) *DecisionHandler {
	return &DecisionHandler{
		service: service,
	}
}

// ============================================================================
// Handlers
// ============================================================================

// CreateDecision godoc
// @Summary Create a new decision
// @Description Create a new decision definition with the given payload
// @Tags Decisions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body controllerdto.CreateDecisionRequest true "Decision creation data"
// @Success 201 {object} response.StatusResponse{data=controllerdto.DecisionWithPayloadResult}
// @Failure 400 {object} response.APIResponse
// @Failure 409 {object} response.APIResponse
// @Failure 500 {object} response.APIResponse
// @Router /decisions [post]
func (h *DecisionHandler) CreateDecision(ctx *gin.Context) (interface{}, error) {
	var req controllerdto.CreateDecisionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request body", err.Error())
	}

	cmd := mapper.ToCreateDecisionCommand(req)
	result, err := h.service.CreateDecision(ctx.Request.Context(), cmd)
	if err != nil {
		return nil, mapApplicationError(err)
	}

	// Fetch full decision with payload for response
	query := mapper.ToGetDecisionQuery(result.ID)
	fullResult, err := h.service.GetDecision(ctx.Request.Context(), query)
	if err != nil {
		return nil, mapApplicationError(err)
	}

	return response.StatusResponse{
		Status:  http.StatusCreated,
		Message: "Decision created successfully",
		Data:    mapper.ToDecisionWithPayloadResult(fullResult),
	}, nil
}

// GetDecision godoc
// @Summary Get a decision by id
// @Description Retrieve a decision definition including its payload
// @Tags Decisions
// @Produce json
// @Param id path int true "Decision ID"
// @Success 200 {object} response.StatusResponse{data=controllerdto.DecisionWithPayloadResult}
// @Failure 404 {object} response.APIResponse
// @Failure 500 {object} response.APIResponse
// @Router /decisions/{id} [get]
func (h *DecisionHandler) GetDecision(ctx *gin.Context) (interface{}, error) {
	id, err := parseIDParam(ctx)
	if err != nil {
		return nil, err
	}

	query := mapper.ToGetDecisionQuery(id)
	result, err := h.service.GetDecision(ctx.Request.Context(), query)
	if err != nil {
		return nil, mapApplicationError(err)
	}

	return response.StatusResponse{
		Status:  http.StatusOK,
		Message: "Decision retrieved successfully",
		Data:    mapper.ToDecisionWithPayloadResult(result),
	}, nil
}

// UpdateDecision godoc
// @Summary Update an existing decision
// @Description Update a decision's payload or description
// @Tags Decisions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Decision ID"
// @Param payload body controllerdto.UpdateDecisionRequest true "Decision update data"
// @Success 200 {object} response.StatusResponse{data=controllerdto.DecisionWithPayloadResult}
// @Failure 400 {object} response.APIResponse
// @Failure 404 {object} response.APIResponse
// @Failure 500 {object} response.APIResponse
// @Router /decisions/{id} [put]
func (h *DecisionHandler) UpdateDecision(ctx *gin.Context) (interface{}, error) {
	id, err := parseIDParam(ctx)
	if err != nil {
		return nil, err
	}

	var req controllerdto.UpdateDecisionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request body", err.Error())
	}

	userID := getUserIDFromContext(ctx)
	cmd := mapper.ToUpdateDecisionCommand(id, req, userID)
	_, err = h.service.UpdateDecision(ctx.Request.Context(), cmd)
	if err != nil {
		return nil, mapApplicationError(err)
	}

	// Fetch full decision with payload for response
	query := mapper.ToGetDecisionQuery(id)
	fullResult, err := h.service.GetDecision(ctx.Request.Context(), query)
	if err != nil {
		return nil, mapApplicationError(err)
	}

	return response.StatusResponse{
		Status:  http.StatusOK,
		Message: "Decision updated successfully",
		Data:    mapper.ToDecisionWithPayloadResult(fullResult),
	}, nil
}

// DeleteDecision godoc
// @Summary Delete a decision
// @Description Delete a decision by ID
// @Tags Decisions
// @Produce json
// @Security BearerAuth
// @Param id path int true "Decision ID"
// @Success 204 "No Content"
// @Failure 400 {object} response.APIResponse
// @Failure 404 {object} response.APIResponse
// @Failure 500 {object} response.APIResponse
// @Router /decisions/{id} [delete]
func (h *DecisionHandler) DeleteDecision(ctx *gin.Context) (interface{}, error) {
	id, err := parseIDParam(ctx)
	if err != nil {
		return nil, err
	}

	userID := getUserIDFromContext(ctx)
	cmd := mapper.ToDeleteDecisionCommand(id, userID)

	if err := h.service.DeleteDecision(ctx.Request.Context(), cmd); err != nil {
		return nil, mapApplicationError(err)
	}

	return response.StatusResponse{
		Status:  http.StatusNoContent,
		Message: "Decision deleted successfully",
	}, nil
}

// ListDecisions godoc
// @Summary List all decisions
// @Description Retrieve a list of all decisions with optional filters, pagination, and sorting
// @Tags Decisions
// @Produce json
// @Param status query string false "Filter by status (active/inactive)"
// @Param search query string false "Search by name (case-insensitive, partial match)"
// @Param limit query int false "Maximum number of results (1-100)" default(20)
// @Param offset query int false "Offset for pagination" default(0)
// @Param sort_by query string false "Sort by field (name, created_at, updated_at)" default(created_at)
// @Param sort_order query string false "Sort order (asc, desc)" default(desc)
// @Success 200 {object} controllerdto.ListDecisionsResult
// @Failure 400 {object} response.APIResponse
// @Failure 500 {object} response.APIResponse
// @Router /decisions [get]
func (h *DecisionHandler) ListDecisions(ctx *gin.Context) (interface{}, error) {
	limit := parseIntQueryParam(ctx, "limit", 20)
	offset := parseIntQueryParam(ctx, "offset", 0)

	// Validate limit
	if limit < 1 || limit > 100 {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid limit", "limit must be between 1 and 100")
	}

	var status *decision.DecisionStatus
	if statusStr := ctx.Query("status"); statusStr != "" {
		s := decision.DecisionStatus(statusStr)
		if s != decision.Active && s != decision.Inactive {
			return nil, response.NewAPIError(http.StatusBadRequest, "Invalid status", "status must be 'active' or 'inactive'")
		}
		status = &s
	}

	var search *string
	if searchStr := ctx.Query("search"); searchStr != "" {
		search = &searchStr
	}

	// Parse sort parameters
	sortBy := ctx.DefaultQuery("sort_by", "created_at")
	if sortBy != "name" && sortBy != "created_at" && sortBy != "updated_at" {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid sort_by", "sort_by must be 'name', 'created_at', or 'updated_at'")
	}

	sortOrder := ctx.DefaultQuery("sort_order", "desc")
	if sortOrder != "asc" && sortOrder != "desc" {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid sort_order", "sort_order must be 'asc' or 'desc'")
	}

	query := dto.ListDecisionsQuery{
		Status:    status,
		Search:    search,
		Limit:     limit,
		Offset:    offset,
		SortBy:    sortBy,
		SortOrder: sortOrder,
	}

	result, err := h.service.ListDecisions(ctx.Request.Context(), query)
	if err != nil {
		return nil, mapApplicationError(err)
	}

	return mapper.ToListDecisionsResult(result), nil
}

// ValidateDecision godoc
// @Summary Validate a decision payload
// @Description Validate a decision payload without persisting it
// @Tags Decisions
// @Accept json
// @Produce json
// @Param payload body controllerdto.ValidateDecisionRequest true "Decision payload to validate"
// @Success 200 {object} controllerdto.ValidationResult
// @Failure 400 {object} response.APIResponse
// @Failure 500 {object} response.APIResponse
// @Router /decisions/validate [post]
func (h *DecisionHandler) ValidateDecision(ctx *gin.Context) (interface{}, error) {
	var req controllerdto.ValidateDecisionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request body", err.Error())
	}

	cmd := mapper.ToValidateDecisionCommand(req)
	result, err := h.service.ValidateDecision(ctx.Request.Context(), cmd)
	if err != nil {
		return nil, mapApplicationError(err)
	}

	return mapper.ToValidationResult(result), nil
}

// RollbackDecision godoc
// @Summary Rollback a decision to a previous version
// @Description Rollback a decision to a previous version using its payload hash
// @Tags Decisions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Decision ID"
// @Param payload body controllerdto.RollbackDecisionRequest true "Rollback data"
// @Success 200 {object} response.StatusResponse{data=controllerdto.RollbackResult}
// @Failure 400 {object} response.APIResponse
// @Failure 404 {object} response.APIResponse
// @Failure 500 {object} response.APIResponse
// @Router /decisions/{id}/rollback [post]
func (h *DecisionHandler) RollbackDecision(ctx *gin.Context) (interface{}, error) {
	id, err := parseIDParam(ctx)
	if err != nil {
		return nil, err
	}

	var req controllerdto.RollbackDecisionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request body", err.Error())
	}

	userID := getUserIDFromContext(ctx)
	cmd := mapper.ToRollbackDecisionCommand(id, req, userID)

	result, err := h.service.RollbackDecision(ctx.Request.Context(), cmd)
	if err != nil {
		return nil, mapApplicationError(err)
	}

	return response.StatusResponse{
		Status:  http.StatusOK,
		Message: "Decision rolled back successfully",
		Data:    mapper.ToRollbackResult(result),
	}, nil
}

// GetDecisionHistory godoc
// @Summary Get decision audit history
// @Description Retrieve the audit history for a decision
// @Tags Decisions
// @Produce json
// @Param id path int true "Decision ID"
// @Param limit query int false "Maximum number of results" default(20)
// @Param offset query int false "Offset for pagination" default(0)
// @Success 200 {object} controllerdto.DecisionHistoryResult
// @Failure 400 {object} response.APIResponse
// @Failure 404 {object} response.APIResponse
// @Failure 500 {object} response.APIResponse
// @Router /decisions/{id}/history [get]
func (h *DecisionHandler) GetDecisionHistory(ctx *gin.Context) (interface{}, error) {
	id, err := parseIDParam(ctx)
	if err != nil {
		return nil, err
	}

	limit := parseIntQueryParam(ctx, "limit", 20)
	offset := parseIntQueryParam(ctx, "offset", 0)

	query := mapper.ToGetDecisionHistoryQuery(id, limit, offset)
	result, err := h.service.GetDecisionHistory(ctx.Request.Context(), query)
	if err != nil {
		return nil, mapApplicationError(err)
	}

	return mapper.ToDecisionHistoryResult(result), nil
}

// ExecuteDecision godoc
// @Summary Execute a decision with Zen Engine
// @Description Execute a decision by ID using the provided input data
// @Tags Decisions
// @Accept json
// @Produce json
// @Param id path int true "Decision ID"
// @Param payload body controllerdto.ExecuteDecisionRequest true "Decision execution input"
// @Success 200 {object} response.StatusResponse{data=controllerdto.ExecuteDecisionResult}
// @Failure 400 {object} response.APIResponse
// @Failure 404 {object} response.APIResponse
// @Failure 500 {object} response.APIResponse
// @Router /decisions/{id}/execute [post]
func (h *DecisionHandler) ExecuteDecision(ctx *gin.Context) (interface{}, error) {
	id, err := parseIDParam(ctx)
	if err != nil {
		return nil, err
	}

	// Read raw request body to pass as-is to decision execution
	var rawBody map[string]interface{}
	if err := ctx.ShouldBindJSON(&rawBody); err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request body", err.Error())
	}

	// Create command with entire request body as input
	cmd := dto.ExecuteDecisionCommand{
		DecisionID: id,
		Input:      rawBody,
	}

	result, err := h.service.ExecuteDecision(ctx.Request.Context(), cmd)
	if err != nil {
		return nil, mapApplicationError(err)
	}

	return response.StatusResponse{
		Status:  http.StatusOK,
		Message: "Decision executed successfully",
		Data:    mapper.ToExecuteDecisionResult(result),
	}, nil
}

// TestDecision godoc
// @Summary Test a decision payload in sandbox mode
// @Description Test/execute a decision payload without persisting it. Useful for testing before saving.
// @Tags Decisions
// @Accept json
// @Produce json
// @Param payload body controllerdto.TestDecisionRequest true "Decision test data with payload and input"
// @Success 200 {object} response.StatusResponse{data=controllerdto.TestDecisionResult}
// @Failure 400 {object} response.APIResponse
// @Failure 500 {object} response.APIResponse
// @Router /decisions/test [post]
func (h *DecisionHandler) TestDecision(ctx *gin.Context) (interface{}, error) {
	var req controllerdto.TestDecisionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request body", err.Error())
	}

	cmd := mapper.ToTestDecisionCommand(req)
	result, err := h.service.TestDecision(ctx.Request.Context(), cmd)
	if err != nil {
		return nil, mapApplicationError(err)
	}

	return response.StatusResponse{
		Status:  http.StatusOK,
		Message: "Decision tested successfully",
		Data:    mapper.ToTestDecisionResult(result),
	}, nil
}

// PublishDecision godoc
// @Summary Save and publish a decision atomically
// @Description Saves the decision payload and sets status to active in one atomic transaction
// @Tags Decisions
// @Accept json
// @Produce json
// @Param id path int true "Decision ID"
// @Param payload body controllerdto.PublishDecisionRequest true "Decision publish data"
// @Success 200 {object} response.StatusResponse{data=controllerdto.DecisionWithPayloadResult}
// @Failure 400 {object} response.APIResponse
// @Failure 404 {object} response.APIResponse
// @Failure 500 {object} response.APIResponse
// @Router /decisions/{id}/publish [post]
func (h *DecisionHandler) PublishDecision(ctx *gin.Context) (interface{}, error) {
	id, err := parseIDParam(ctx)
	if err != nil {
		return nil, err
	}

	var req controllerdto.PublishDecisionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request body", err.Error())
	}

	// Override published_by with authenticated user if available
	userID := getUserIDFromContext(ctx)
	cmd := mapper.ToPublishDecisionCommand(id, req, userID)

	result, err := h.service.PublishDecision(ctx.Request.Context(), cmd)
	if err != nil {
		return nil, mapApplicationError(err)
	}

	return response.StatusResponse{
		Status:  http.StatusOK,
		Message: "Decision published successfully",
		Data:    mapper.ToDecisionResult(result),
	}, nil
}

// DeactivateDecision godoc
// @Summary Deactivate (soft-disable) a decision
// @Description Sets the decision status to inactive without deleting it. Can be reactivated by publishing.
// @Tags Decisions
// @Accept json
// @Produce json
// @Param id path int true "Decision ID"
// @Success 200 {object} response.StatusResponse{data=controllerdto.DecisionResult}
// @Failure 404 {object} response.APIResponse
// @Failure 500 {object} response.APIResponse
// @Router /decisions/{id}/deactivate [post]
func (h *DecisionHandler) DeactivateDecision(ctx *gin.Context) (interface{}, error) {
	id, err := parseIDParam(ctx)
	if err != nil {
		return nil, err
	}

	// Get user from context
	userID := getUserIDFromContext(ctx)
	cmd := mapper.ToDeactivateDecisionCommand(id, userID)

	result, err := h.service.DeactivateDecision(ctx.Request.Context(), cmd)
	if err != nil {
		return nil, mapApplicationError(err)
	}

	return response.StatusResponse{
		Status:  http.StatusOK,
		Message: "Decision deactivated successfully",
		Data:    mapper.ToDecisionResult(result),
	}, nil
}

// CloneDecision godoc
// @Summary Clone an existing decision
// @Description Create a copy of an existing decision with a new identity
// @Tags Decisions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Source Decision ID"
// @Param payload body controllerdto.CloneDecisionRequest true "Clone options"
// @Success 201 {object} response.StatusResponse{data=controllerdto.DecisionWithPayloadResult}
// @Failure 400 {object} response.APIResponse
// @Failure 404 {object} response.APIResponse
// @Failure 409 {object} response.APIResponse
// @Failure 500 {object} response.APIResponse
// @Router /decisions/{id}/clone [post]
func (h *DecisionHandler) CloneDecision(ctx *gin.Context) (interface{}, error) {
	// Parse source decision ID
	id, err := parseIDParam(ctx)
	if err != nil {
		return nil, err
	}

	// Parse request body
	var req controllerdto.CloneDecisionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		// Clone can be called with empty body (use defaults)
		req = controllerdto.CloneDecisionRequest{}
	}

	// Get user from auth context
	userID := getUserIDFromContext(ctx)

	// Execute clone
	cmd := mapper.ToCloneDecisionCommand(id, req, userID)
	result, err := h.service.CloneDecision(ctx.Request.Context(), cmd)
	if err != nil {
		return nil, mapApplicationError(err)
	}

	// Fetch full decision with payload for response
	query := mapper.ToGetDecisionQuery(result.ID)
	fullResult, err := h.service.GetDecision(ctx.Request.Context(), query)
	if err != nil {
		return nil, mapApplicationError(err)
	}

	return response.StatusResponse{
		Status:  http.StatusCreated,
		Message: "Decision cloned successfully",
		Data:    mapper.ToDecisionWithPayloadResult(fullResult),
	}, nil
}

// RenameDecision godoc
// @Summary Rename decision
// @Description Update the name of an existing decision
// @Tags Decisions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Decision ID"
// @Param payload body controllerdto.RenameDecisionRequest true "New name"
// @Success 200 {object} response.StatusResponse{data=controllerdto.DecisionWithPayloadResult}
// @Failure 400 {object} response.APIResponse
// @Failure 404 {object} response.APIResponse
// @Failure 500 {object} response.APIResponse
// @Router /decisions/{id}/rename [post]
func (h *DecisionHandler) RenameDecision(ctx *gin.Context) (interface{}, error) {
	id, err := parseIDParam(ctx)
	if err != nil {
		return nil, err
	}

	var req controllerdto.RenameDecisionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request body", err.Error())
	}

	userID := getUserIDFromContext(ctx)
	cmd := mapper.ToRenameDecisionCommand(id, req, userID)
	_, err = h.service.RenameDecision(ctx.Request.Context(), cmd)
	if err != nil {
		return nil, mapApplicationError(err)
	}

	// Fetch full decision with payload for response
	query := mapper.ToGetDecisionQuery(id)
	fullResult, err := h.service.GetDecision(ctx.Request.Context(), query)
	if err != nil {
		return nil, mapApplicationError(err)
	}

	return response.StatusResponse{
		Status:  http.StatusOK,
		Message: "Decision name updated successfully",
		Data:    mapper.ToDecisionWithPayloadResult(fullResult),
	}, nil
}

// PatchGraph godoc
// @Summary Patch only the graph payload of a decision
// @Description Replaces the graph payload of a decision without touching other fields.
// @Description Intended for use by the agent-service after AI-driven graph modification.
// @Tags Decisions
// @Accept json
// @Produce json
// @Param id path int true "Decision ID"
// @Param payload body controllerdto.PatchGraphRequest true "Graph patch data"
// @Success 200 {object} response.StatusResponse{data=controllerdto.DecisionWithPayloadResult}
// @Failure 400 {object} response.APIResponse
// @Failure 404 {object} response.APIResponse
// @Failure 500 {object} response.APIResponse
// @Router /decisions/{id}/graph [patch]
func (h *DecisionHandler) PatchGraph(ctx *gin.Context) (interface{}, error) {
	id, err := parseIDParam(ctx)
	if err != nil {
		return nil, err
	}

	var req controllerdto.PatchGraphRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request body", err.Error())
	}

	updatedBy := req.UpdatedBy
	if updatedBy == "" {
		updatedBy = getUserIDFromContext(ctx)
	}

	cmd := dto.UpdateDecisionCommand{
		ID:        id,
		Payload:   req.Payload,
		UpdatedBy: updatedBy,
	}
	_, err = h.service.PatchGraph(ctx.Request.Context(), cmd)
	if err != nil {
		return nil, mapApplicationError(err)
	}

	query := mapper.ToGetDecisionQuery(id)
	fullResult, err := h.service.GetDecision(ctx.Request.Context(), query)
	if err != nil {
		return nil, mapApplicationError(err)
	}

	return response.StatusResponse{
		Status:  http.StatusOK,
		Message: "Graph updated successfully",
		Data:    mapper.ToDecisionWithPayloadResult(fullResult),
	}, nil
}

// ============================================================================
// Helper Functions - HTTP-level only
// ============================================================================

// parseIDParam extracts and validates ID from path parameter
func parseIDParam(ctx *gin.Context) (int, error) {
	idStr := ctx.Param("id")
	if idStr == "" {
		return 0, response.NewAPIError(http.StatusBadRequest, "Invalid request", "decision ID is required")
	}

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		return 0, response.NewAPIError(http.StatusBadRequest, "Invalid request", "decision ID must be a positive integer")
	}

	return id, nil
}

// getUserIDFromContext extracts the user ID from the gin context
func getUserIDFromContext(ctx *gin.Context) string {
	if userID, exists := ctx.Get("user_id"); exists {
		if id, ok := userID.(string); ok {
			return id
		}
	}
	return "system"
}

// parseIntQueryParam parses an integer query parameter with a default value
func parseIntQueryParam(ctx *gin.Context, key string, defaultVal int) int {
	if valStr := ctx.Query(key); valStr != "" {
		if val, err := strconv.Atoi(valStr); err == nil && val >= 0 {
			return val
		}
	}
	return defaultVal
}

// mapApplicationError maps application errors to HTTP API errors
func mapApplicationError(err error) *response.APIError {
	if appErr, ok := err.(*usecase.UseCaseError); ok {
		switch appErr.Code {
		case usecase.ErrCodeNotFound:
			return response.NewAPIError(http.StatusNotFound, appErr.Message, appErr.Details)
		case usecase.ErrCodeAlreadyExists:
			return response.NewAPIError(http.StatusConflict, appErr.Message, appErr.Details)
		case usecase.ErrCodeValidationFailed:
			return response.NewAPIError(http.StatusBadRequest, appErr.Message, appErr.Details)
		case usecase.ErrCodeInvalidInput:
			return response.NewAPIError(http.StatusBadRequest, appErr.Message, appErr.Details)
		case usecase.ErrCodeRollbackFailed:
			return response.NewAPIError(http.StatusBadRequest, appErr.Message, appErr.Details)
		default:
			return response.NewAPIError(http.StatusInternalServerError, "Internal server error", appErr.Message)
		}
	}
	return response.NewAPIError(http.StatusInternalServerError, "Internal server error", err.Error())
}
