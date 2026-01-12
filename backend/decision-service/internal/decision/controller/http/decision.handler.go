package http

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/service"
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
	service service.DecisionService
}

// NewDecisionHandler creates a new DecisionHandler
func NewDecisionHandler(service service.DecisionService) *DecisionHandler {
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
// @Description Retrieve a list of all decisions with optional filters
// @Tags Decisions
// @Produce json
// @Param status query string false "Filter by status (active/inactive)"
// @Param limit query int false "Maximum number of results" default(20)
// @Param offset query int false "Offset for pagination" default(0)
// @Success 200 {object} controllerdto.ListDecisionsResult
// @Failure 400 {object} response.APIResponse
// @Failure 500 {object} response.APIResponse
// @Router /decisions [get]
func (h *DecisionHandler) ListDecisions(ctx *gin.Context) (interface{}, error) {
	limit := parseIntQueryParam(ctx, "limit", 20)
	offset := parseIntQueryParam(ctx, "offset", 0)

	var status *decision.DecisionStatus
	if statusStr := ctx.Query("status"); statusStr != "" {
		s := decision.DecisionStatus(statusStr)
		if s != decision.Active && s != decision.Inactive {
			return nil, response.NewAPIError(http.StatusBadRequest, "Invalid status", "status must be 'active' or 'inactive'")
		}
		status = &s
	}

	query := dto.ListDecisionsQuery{
		Status: status,
		Limit:  limit,
		Offset: offset,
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
