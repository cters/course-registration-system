package usecase

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/google/generative-ai-go/genai"
	"github.com/google/uuid"
	agentAggregates "gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	agentPrompts "gitlab.com/dacn9315724/course-registration-ddd/agent/prompts"
	agentTools "gitlab.com/dacn9315724/course-registration-ddd/agent/tools"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/application/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
	domainAgentRepo "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/repository"
	domainAgentService "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/service"
	domainDecisionRepo "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
	"go.uber.org/zap"
)

const maxHistoryMessages = 10

type ModifyGraphUseCase struct {
	logger           *zap.Logger
	decisionRepo     domainDecisionRepo.DecisionRepository
	agent            domainAgentService.DecisionAgentService
	agentRepo        domainAgentRepo.AgentRepository
	historyConverter *domainAgentService.HistoryConverter
}

func NewModifyGraphUseCase(
	logger *zap.Logger,
	decisionRepo domainDecisionRepo.DecisionRepository,
	agent domainAgentService.DecisionAgentService,
	agentRepo domainAgentRepo.AgentRepository,
) *ModifyGraphUseCase {
	return &ModifyGraphUseCase{
		logger:           logger,
		decisionRepo:     decisionRepo,
		agent:            agent,
		agentRepo:        agentRepo,
		historyConverter: domainAgentService.NewHistoryConverter(),
	}
}

func (uc *ModifyGraphUseCase) Execute(
	ctx context.Context,
	cmd dto.ModifyGraphCommand,
) (*dto.ModifyGraphResult, error) {

	uc.logger.Info("ModifyGraphUseCase: Starting execution",
		zap.String("decision_id", cmd.DecisionID),
		zap.String("conversation_id", cmd.ConversationID),
		zap.String("message", cmd.Message),
	)

	// Step 1: Sanitize user message
	sanitized, err := domainAgentService.SanitizeUserMessage(cmd.Message)
	if err != nil {
		return nil, fmt.Errorf("invalid message: %w", err)
	}
	userMessage := sanitized.Message

	// Step 2: Load Decision from Database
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

	// Step 3: Parse Current Graph
	currentGraph, err := agentAggregates.NewDecisionGraphFromJSON(decision.Payload())
	if err != nil {
		return nil, fmt.Errorf("failed to parse decision payload: %w", err)
	}

	uc.logger.Info("Current graph parsed",
		zap.Int("nodes_count", len(currentGraph.Nodes)),
		zap.Int("edges_count", len(currentGraph.Edges)),
	)

	inputSchema := string(decision.InputSchema())

	// Step 4: Load conversation history and call AI
	actions, err := uc.generateActions(ctx, currentGraph, inputSchema, cmd.ConversationID, userMessage)
	if err != nil {
		return nil, fmt.Errorf("ai action generation failed: %w", err)
	}

	uc.logger.Info("AI generated actions", zap.Int("actions_count", len(actions)))

	// Step 5: Execute Actions on Graph
	actionSummaries := []dto.ActionSummary{}
	modifiedGraph := currentGraph

	for _, action := range actions {
		summary := dto.ActionSummary{
			Action:     action.Name,
			Parameters: action.Args,
		}

		actionResp := &agentPrompts.ActionResponse{
			Action:     action.Name,
			Parameters: action.Args,
		}

		result, err := agentTools.ExecuteAction(ctx, modifiedGraph, actionResp)

		if err != nil {
			if askErr, ok := err.(*agentTools.AskUserError); ok {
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

			if refuseErr, ok := err.(*agentTools.RefusalError); ok {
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

			if validErr, ok := err.(*agentTools.ValidationError); ok {
				uc.logger.Error("Validation failed", zap.Error(validErr))
				summary.Status = "failed"
				summary.Error = validErr.Error()
				actionSummaries = append(actionSummaries, summary)

				return &dto.ModifyGraphResult{
					DecisionID:      cmd.DecisionID,
					ValidationError: validErr.Error(),
					ActionsExecuted: actionSummaries,
					NewGraph:        currentGraph,
				}, nil
			}

			summary.Status = "failed"
			summary.Error = err.Error()
			actionSummaries = append(actionSummaries, summary)
			uc.logger.Error("Action execution failed", zap.Error(err))
			continue
		}

		summary.Status = "success"
		actionSummaries = append(actionSummaries, summary)
		modifiedGraph = result
	}

	// Step 6: Validate Modified Graph
	if err := uc.validateGraph(modifiedGraph); err != nil {
		uc.logger.Error("Graph validation failed", zap.Error(err))
		return &dto.ModifyGraphResult{
			DecisionID:      cmd.DecisionID,
			ValidationError: err.Error(),
			NewGraph:        currentGraph,
			ActionsExecuted: actionSummaries,
		}, nil
	}

	// Step 7: Persist graph
	if err := decision.UpdateGraph(modifiedGraph); err != nil {
		return nil, fmt.Errorf("failed to update decision payload: %w", err)
	}
	if err := uc.decisionRepo.Update(ctx, decision); err != nil {
		return nil, fmt.Errorf("failed to save updated decision: %w", err)
	}

	// Step 8: Save conversation messages (best-effort — don't fail the request)
	if cmd.ConversationID != "" {
		uc.saveMessages(ctx, cmd.ConversationID, userMessage, actionSummaries)
	}

	uc.logger.Info("Graph successfully updated",
		zap.Int("new_nodes_count", len(modifiedGraph.Nodes)),
		zap.Int("new_edges_count", len(modifiedGraph.Edges)),
		zap.Int("actions_executed", len(actionSummaries)),
	)

	return &dto.ModifyGraphResult{
		DecisionID:      cmd.DecisionID,
		NewGraph:        modifiedGraph,
		Success:         true,
		ActionsExecuted: actionSummaries,
	}, nil
}

// ExecuteStream runs the same pipeline as Execute but streams SSE events through a channel.
// The channel is closed when the pipeline completes (success or error).
func (uc *ModifyGraphUseCase) ExecuteStream(
	ctx context.Context,
	cmd dto.ModifyGraphCommand,
	events chan<- dto.SSEEvent,
) {
	defer close(events)

	send := func(e dto.SSEEvent) {
		select {
		case events <- e:
		case <-ctx.Done():
		}
	}

	send(dto.SSEEvent{
		Type:    dto.SSEEventThinking,
		Step:    "thinking",
		Message: "AI is analyzing your request...",
	})

	uc.logger.Info("ExecuteStream: Starting execution",
		zap.String("decision_id", cmd.DecisionID),
		zap.String("conversation_id", cmd.ConversationID),
		zap.String("message", cmd.Message),
	)

	// Sanitize message
	sanitized, err := domainAgentService.SanitizeUserMessage(cmd.Message)
	if err != nil {
		send(dto.SSEEvent{Type: dto.SSEEventError, Message: fmt.Sprintf("invalid message: %v", err)})
		return
	}
	userMessage := sanitized.Message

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

	currentGraph, err := agentAggregates.NewDecisionGraphFromJSON(decision.Payload())
	if err != nil {
		send(dto.SSEEvent{Type: dto.SSEEventError, Message: fmt.Sprintf("failed to parse decision payload: %v", err)})
		return
	}

	uc.logger.Info("Current graph parsed",
		zap.Int("nodes_count", len(currentGraph.Nodes)),
		zap.Int("edges_count", len(currentGraph.Edges)),
	)

	inputSchema := string(decision.InputSchema())

	actions, err := uc.generateActions(ctx, currentGraph, inputSchema, cmd.ConversationID, userMessage)
	if err != nil {
		uc.logger.Error("AI action generation failed", zap.Error(err))
		send(dto.SSEEvent{Type: dto.SSEEventError, Message: fmt.Sprintf("AI action generation failed: %v", err)})
		return
	}

	uc.logger.Info("AI generated actions", zap.Int("actions_count", len(actions)))

	actionSummaries := []dto.ActionSummary{}
	modifiedGraph := currentGraph
	totalActions := len(actions)

	for i, action := range actions {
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

		actionResp := &agentPrompts.ActionResponse{
			Action:     action.Name,
			Parameters: action.Args,
		}

		result, err := agentTools.ExecuteAction(ctx, modifiedGraph, actionResp)

		if err != nil {
			if askErr, ok := err.(*agentTools.AskUserError); ok {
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

			if refuseErr, ok := err.(*agentTools.RefusalError); ok {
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

			if validErr, ok := err.(*agentTools.ValidationError); ok {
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

	// Save conversation messages (best-effort)
	if cmd.ConversationID != "" {
		uc.saveMessages(ctx, cmd.ConversationID, userMessage, actionSummaries)
	}

	uc.logger.Info("Graph successfully updated (stream)",
		zap.Int("new_nodes_count", len(modifiedGraph.Nodes)),
		zap.Int("new_edges_count", len(modifiedGraph.Edges)),
		zap.Int("actions_executed", len(actionSummaries)),
	)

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

	send(dto.SSEEvent{Type: dto.SSEEventDone})
}

// generateActions loads conversation history (if any) and dispatches to the correct AI path.
// Multi-turn: history = past turns + current user message appended; graphContext sent as trigger.
// Single-turn: full prompt (graphContext + user request) sent as one message.
func (uc *ModifyGraphUseCase) generateActions(
	ctx context.Context,
	graph *agentAggregates.DecisionGraph,
	inputSchema string,
	conversationID string,
	userMessage string,
) ([]*genai.FunctionCall, error) {
	if conversationID == "" {
		return uc.agent.GenerateActions(ctx, graph, inputSchema, userMessage)
	}

	// Load past messages for this conversation
	pastMessages, err := uc.agentRepo.GetMessagesByConversationID(ctx, conversationID, maxHistoryMessages)
	if err != nil {
		uc.logger.Warn("Failed to load conversation history, falling back to single-turn",
			zap.String("conversation_id", conversationID),
			zap.Error(err),
		)
		return uc.agent.GenerateActions(ctx, graph, inputSchema, userMessage)
	}

	if len(pastMessages) == 0 {
		// First turn of a new conversation — single-turn path
		return uc.agent.GenerateActions(ctx, graph, inputSchema, userMessage)
	}

	// Build Gemini history from past turns, appending current user message as last entry
	history := uc.historyConverter.ToGeminiHistory(pastMessages)
	history = append(history, &genai.Content{
		Role:  "user",
		Parts: []genai.Part{genai.Text(userMessage)},
	})

	return uc.agent.GenerateActionsWithHistory(ctx, graph, inputSchema, history)
}

// saveMessages persists the user message and AI action summary to the conversation log.
// Failures are logged but do not propagate — conversation persistence is best-effort.
func (uc *ModifyGraphUseCase) saveMessages(
	ctx context.Context,
	conversationID string,
	userMessage string,
	summaries []dto.ActionSummary,
) {
	now := time.Now().UTC()

	userMsg := entities.Message{
		ID:             uuid.New().String(),
		ConversationID: conversationID,
		Role:           "user",
		Content:        userMessage,
		CreatedAt:      now,
	}
	if err := uc.agentRepo.SaveMessage(ctx, userMsg); err != nil {
		uc.logger.Warn("Failed to save user message", zap.String("conversation_id", conversationID), zap.Error(err))
	}

	modelMsg := entities.Message{
		ID:             uuid.New().String(),
		ConversationID: conversationID,
		Role:           "model",
		Content:        buildActionSummary(summaries),
		CreatedAt:      now.Add(time.Millisecond), // ensure ordering
	}
	if err := uc.agentRepo.SaveMessage(ctx, modelMsg); err != nil {
		uc.logger.Warn("Failed to save model message", zap.String("conversation_id", conversationID), zap.Error(err))
	}
}

// buildActionSummary converts executed action summaries into a concise model-turn string.
func buildActionSummary(summaries []dto.ActionSummary) string {
	if len(summaries) == 0 {
		return "No actions executed."
	}
	summary := fmt.Sprintf("Executed %d action(s): ", len(summaries))
	for i, s := range summaries {
		if i > 0 {
			summary += ", "
		}
		summary += s.Action + "(" + s.Status + ")"
	}
	return summary
}

// validateGraph runs safety checks before persisting
func (uc *ModifyGraphUseCase) validateGraph(graph *agentAggregates.DecisionGraph) error {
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

	return nil
}
