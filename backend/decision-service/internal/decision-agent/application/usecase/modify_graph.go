package usecase

import (
	"context"
	"fmt"
	"strconv"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/application/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/application/services"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/aggregates"
	domainAgentRepo "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/repository"
	domainAgentService "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/infrastructure/agent/prompts"
	domainDecisionRepo "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
	"go.uber.org/zap"
)

type ModifyGraphUseCase struct {
	logger         *zap.Logger
	decisionRepo   domainDecisionRepo.DecisionRepository
	agent          domainAgentService.DecisionAgentService
	actionExecutor *services.ActionExecutor
	agentRepo      domainAgentRepo.AgentRepository
}

func NewModifyGraphUseCase(
	logger *zap.Logger,
	decisionRepo domainDecisionRepo.DecisionRepository,
	agent domainAgentService.DecisionAgentService,
	actionExecutor *services.ActionExecutor,
	agentRepo domainAgentRepo.AgentRepository,
) *ModifyGraphUseCase {
	return &ModifyGraphUseCase{
		logger:         logger,
		decisionRepo:   decisionRepo,
		agent:          agent,
		actionExecutor: actionExecutor,
		agentRepo:      agentRepo,
	}
}

func (uc *ModifyGraphUseCase) Execute(
	ctx context.Context,
	cmd dto.ModifyGraphCommand,
) (*dto.ModifyGraphResult, error) {
	
	uc.logger.Info("ModifyGraphUseCase: Starting execution",
		zap.String("decision_id", cmd.DecisionID),
		zap.String("message", cmd.Message),
	)
	
	// Step 1: Load Decision from Database
	decisionIDInt, err := strconv.Atoi(cmd.DecisionID)
	if err != nil {
		return nil, fmt.Errorf("invalid decision id: %w", err)
	}

	decision, err := uc.decisionRepo.FindByID(ctx, decisionIDInt)
	if err != nil {
		uc.logger.Error("Failed to load decision", zap.Error(err))
		return nil, err
	}
	if decision == nil {
		return nil, fmt.Errorf("decision not found with id: %d", decisionIDInt)
	}

	// Step 2: Parse Current Graph
	currentGraph, err := aggregates.NewDecisionGraphFromJSON(decision.Payload())
	if err != nil {
		return nil, fmt.Errorf("failed to parse decision payload: %w", err)
	}
	
	uc.logger.Info("Current graph parsed",
		zap.Int("nodes_count", len(currentGraph.Nodes)),
		zap.Int("edges_count", len(currentGraph.Edges)),
	)

	// Step 3: Call AI Agent to Generate Actions
	actions, err := uc.agent.GenerateActions(ctx, currentGraph, cmd.Message)
	if err != nil {
		return nil, fmt.Errorf("ai action generation failed: %w", err)
	}
	
	uc.logger.Info("AI generated actions",
		zap.Int("actions_count", len(actions)),
	)

	// Step 4: Execute Actions on Graph
	actionSummaries := []dto.ActionSummary{}
	modifiedGraph := currentGraph // Start with current graph
	
	for _, action := range actions {
		summary := dto.ActionSummary{
			Action:     action.Name,
			Parameters: action.Args,
		}
		
		// Convert FunctionCall to ActionResponse
		actionResp := &prompts.ActionResponse{
			Action:     action.Name,
			Parameters: action.Args,
		}
		
		// Execute the action
		result, err := uc.actionExecutor.ExecuteAction(ctx, modifiedGraph, actionResp)
		
		if err != nil {
			// Handle special error types
			if askErr, ok := err.(*services.AskUserError); ok {
				uc.logger.Info("AI needs clarification",
					zap.String("question", askErr.Question),
					zap.Strings("options", askErr.Options),
				)
				return &dto.ModifyGraphResult{
					DecisionID:         cmd.DecisionID,
					NeedsClarification: true,
					Question:           askErr.Question,
					Options:            askErr.Options,
					Context:            askErr.Context,
					ActionsExecuted:    actionSummaries,
				}, nil
			}
			
			if refuseErr, ok := err.(*services.RefusalError); ok {
				uc.logger.Warn("AI refused request",
					zap.String("reason", refuseErr.Reason),
					zap.String("suggestion", refuseErr.Suggestion),
				)
				summary.Status = "failed"
				summary.Error = refuseErr.Reason
				summary.Reasoning = refuseErr.Suggestion
				actionSummaries = append(actionSummaries, summary)
				
				return &dto.ModifyGraphResult{
					DecisionID:      cmd.DecisionID,
					ValidationError: refuseErr.Reason,
					ActionsExecuted: actionSummaries,
				}, nil
			}
			
			if validErr, ok := err.(*services.ValidationError); ok {
				uc.logger.Error("Validation failed", zap.Error(validErr))
				summary.Status = "failed"
				summary.Error = validErr.Error()
				actionSummaries = append(actionSummaries, summary)
				
				return &dto.ModifyGraphResult{
					DecisionID:      cmd.DecisionID,
					ValidationError: validErr.Error(),
					ActionsExecuted: actionSummaries,
					NewGraph:        currentGraph, // Rollback
				}, nil
			}
			
			// Unknown error
			summary.Status = "failed"
			summary.Error = err.Error()
			actionSummaries = append(actionSummaries, summary)
			uc.logger.Error("Action execution failed", zap.Error(err))
			continue
		}
		
		summary.Status = "success"
		actionSummaries = append(actionSummaries, summary)
		modifiedGraph = result // Apply changes
	}

	// Step 5: Validate Modified Graph
	if err := uc.validateGraph(modifiedGraph); err != nil {
		uc.logger.Error("Graph validation failed", zap.Error(err))
		return &dto.ModifyGraphResult{
			DecisionID:      cmd.DecisionID,
			ValidationError: err.Error(),
			NewGraph:        currentGraph, // Rollback
			ActionsExecuted: actionSummaries,
		}, nil
	}

	// Step 6: Update Decision with New Graph
	err = decision.UpdateGraph(modifiedGraph)
	if err != nil {
		return nil, fmt.Errorf("failed to update decision payload: %w", err)
	}

	// Step 7: Persist to Database (Atomic)
	err = uc.decisionRepo.Update(ctx, decision)
	if err != nil {
		return nil, fmt.Errorf("failed to save updated decision: %w", err)
	}
	
	uc.logger.Info("Graph successfully updated",
		zap.Int("new_nodes_count", len(modifiedGraph.Nodes)),
		zap.Int("new_edges_count", len(modifiedGraph.Edges)),
		zap.Int("actions_executed", len(actionSummaries)),
	)

	result := &dto.ModifyGraphResult{
		DecisionID:      cmd.DecisionID,
		NewGraph:        modifiedGraph,
		Success:         true,
		ActionsExecuted: actionSummaries,
	}

	return result, nil
}

// ExecuteStream runs the same pipeline as Execute but streams SSE events through a channel.
// The channel is closed when the pipeline completes (success or error).
func (uc *ModifyGraphUseCase) ExecuteStream(
	ctx context.Context,
	cmd dto.ModifyGraphCommand,
	events chan<- dto.SSEEvent,
) {
	defer close(events)

	// Helper to send events
	send := func(e dto.SSEEvent) {
		select {
		case events <- e:
		case <-ctx.Done():
		}
	}

	// Step 1: Thinking
	send(dto.SSEEvent{
		Type:    dto.SSEEventThinking,
		Step:    "thinking",
		Message: "AI is analyzing your request...",
	})

	uc.logger.Info("ExecuteStream: Starting execution",
		zap.String("decision_id", cmd.DecisionID),
		zap.String("message", cmd.Message),
	)

	// Step 2: Load Decision from Database
	decisionIDInt, err := strconv.Atoi(cmd.DecisionID)
	if err != nil {
		send(dto.SSEEvent{Type: dto.SSEEventError, Message: fmt.Sprintf("invalid decision id: %v", err)})
		return
	}

	decision, err := uc.decisionRepo.FindByID(ctx, decisionIDInt)
	if err != nil {
		send(dto.SSEEvent{Type: dto.SSEEventError, Message: fmt.Sprintf("failed to load decision: %v", err)})
		return
	}
	if decision == nil {
		send(dto.SSEEvent{Type: dto.SSEEventError, Message: fmt.Sprintf("decision not found with id: %d", decisionIDInt)})
		return
	}

	// Step 3: Parse Current Graph
	currentGraph, err := aggregates.NewDecisionGraphFromJSON(decision.Payload())
	if err != nil {
		send(dto.SSEEvent{Type: dto.SSEEventError, Message: fmt.Sprintf("failed to parse decision payload: %v", err)})
		return
	}

	uc.logger.Info("Current graph parsed",
		zap.Int("nodes_count", len(currentGraph.Nodes)),
		zap.Int("edges_count", len(currentGraph.Edges)),
	)

	// Step 4: Call AI Agent to Generate Actions
	actions, err := uc.agent.GenerateActions(ctx, currentGraph, cmd.Message)
	if err != nil {
		uc.logger.Error("AI action generation failed", zap.Error(err))
		send(dto.SSEEvent{Type: dto.SSEEventError, Message: fmt.Sprintf("AI action generation failed: %v", err)})
		return
	}

	uc.logger.Info("AI generated actions", zap.Int("actions_count", len(actions)))

	// Step 5: Execute Actions on Graph
	actionSummaries := []dto.ActionSummary{}
	modifiedGraph := currentGraph
	totalActions := len(actions)

	for i, action := range actions {
		// Notify action started
		send(dto.SSEEvent{
			Type:    dto.SSEEventActionStarted,
			Action:  action.Name,
			Index:   i + 1,
			Total:   totalActions,
			Message: fmt.Sprintf("Executing action: %s (%d/%d)", action.Name, i+1, totalActions),
		})

		summary := dto.ActionSummary{
			Action:     action.Name,
			Parameters: action.Args,
		}

		actionResp := &prompts.ActionResponse{
			Action:     action.Name,
			Parameters: action.Args,
		}

		result, err := uc.actionExecutor.ExecuteAction(ctx, modifiedGraph, actionResp)

		if err != nil {
			// Handle special error types
			if askErr, ok := err.(*services.AskUserError); ok {
				uc.logger.Info("AI needs clarification", zap.String("question", askErr.Question))
				send(dto.SSEEvent{
					Type:    dto.SSEEventClarification,
					Message: askErr.Question,
					Payload: &dto.ModifyGraphResult{
						DecisionID:         cmd.DecisionID,
						NeedsClarification: true,
						Question:           askErr.Question,
						Options:            askErr.Options,
						Context:            askErr.Context,
						ActionsExecuted:    actionSummaries,
					},
				})
				return
			}

			if refuseErr, ok := err.(*services.RefusalError); ok {
				uc.logger.Warn("AI refused request", zap.String("reason", refuseErr.Reason))
				summary.Status = "failed"
				summary.Error = refuseErr.Reason
				summary.Reasoning = refuseErr.Suggestion
				actionSummaries = append(actionSummaries, summary)

				send(dto.SSEEvent{
					Type:    dto.SSEEventError,
					Message: refuseErr.Reason,
					Payload: &dto.ModifyGraphResult{
						DecisionID:      cmd.DecisionID,
						ValidationError: refuseErr.Reason,
						ActionsExecuted: actionSummaries,
					},
				})
				return
			}

			if validErr, ok := err.(*services.ValidationError); ok {
				uc.logger.Error("Validation failed", zap.Error(validErr))
				summary.Status = "failed"
				summary.Error = validErr.Error()
				actionSummaries = append(actionSummaries, summary)

				send(dto.SSEEvent{
					Type:    dto.SSEEventError,
					Message: validErr.Error(),
					Payload: &dto.ModifyGraphResult{
						DecisionID:      cmd.DecisionID,
						ValidationError: validErr.Error(),
						ActionsExecuted: actionSummaries,
						NewGraph:        currentGraph,
					},
				})
				return
			}

			// Unknown error — log and continue
			summary.Status = "failed"
			summary.Error = err.Error()
			actionSummaries = append(actionSummaries, summary)
			uc.logger.Error("Action execution failed", zap.Error(err))

			send(dto.SSEEvent{
				Type:    dto.SSEEventActionComplete,
				Action:  action.Name,
				Index:   i + 1,
				Total:   totalActions,
				Status:  "failed",
				Message: err.Error(),
			})
			continue
		}

		summary.Status = "success"
		actionSummaries = append(actionSummaries, summary)
		modifiedGraph = result

		send(dto.SSEEvent{
			Type:   dto.SSEEventActionComplete,
			Action: action.Name,
			Index:  i + 1,
			Total:  totalActions,
			Status: "success",
		})
	}

	// Step 6: Validate Modified Graph
	send(dto.SSEEvent{
		Type:    dto.SSEEventValidating,
		Step:    "validating",
		Message: "Validating modified graph...",
	})

	if err := uc.validateGraph(modifiedGraph); err != nil {
		uc.logger.Error("Graph validation failed", zap.Error(err))
		send(dto.SSEEvent{
			Type:    dto.SSEEventError,
			Message: fmt.Sprintf("Graph validation failed: %v", err),
			Payload: &dto.ModifyGraphResult{
				DecisionID:      cmd.DecisionID,
				ValidationError: err.Error(),
				NewGraph:        currentGraph,
				ActionsExecuted: actionSummaries,
			},
		})
		return
	}

	// Step 7: Persist to Database
	send(dto.SSEEvent{
		Type:    dto.SSEEventPersisting,
		Step:    "persisting",
		Message: "Saving changes to database...",
	})

	if err := decision.UpdateGraph(modifiedGraph); err != nil {
		send(dto.SSEEvent{Type: dto.SSEEventError, Message: fmt.Sprintf("failed to update decision payload: %v", err)})
		return
	}

	if err := uc.decisionRepo.Update(ctx, decision); err != nil {
		send(dto.SSEEvent{Type: dto.SSEEventError, Message: fmt.Sprintf("failed to save updated decision: %v", err)})
		return
	}

	uc.logger.Info("Graph successfully updated (stream)",
		zap.Int("new_nodes_count", len(modifiedGraph.Nodes)),
		zap.Int("new_edges_count", len(modifiedGraph.Edges)),
		zap.Int("actions_executed", len(actionSummaries)),
	)

	// Step 8: Send final result
	finalResult := &dto.ModifyGraphResult{
		DecisionID:      cmd.DecisionID,
		NewGraph:        modifiedGraph,
		Success:         true,
		ActionsExecuted: actionSummaries,
	}

	send(dto.SSEEvent{
		Type:    dto.SSEEventGraphUpdated,
		Message: "Graph updated successfully",
		Payload: finalResult,
	})

	send(dto.SSEEvent{
		Type: dto.SSEEventDone,
	})
}

// validateGraph runs safety checks before persisting
func (uc *ModifyGraphUseCase) validateGraph(graph *aggregates.DecisionGraph) error {
	// Check for required nodes
	hasInput := false
	hasOutput := false
	
	for _, node := range graph.Nodes {
		if node.Type == "inputNode" {
			hasInput = true
		}
		if node.Type == "outputNode" {
			hasOutput = true
		}
	}
	
	if !hasInput {
		return fmt.Errorf("graph must have an input node")
	}
	if !hasOutput {
		return fmt.Errorf("graph must have an output node")
	}
	
	// TODO: Add more validation
	// - Check for cycles using graph.HasCycle()
	// - Check for orphaned nodes
	// - Validate node content schemas
	
	return nil
}