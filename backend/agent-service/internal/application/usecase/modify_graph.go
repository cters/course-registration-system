package usecase

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	agentAggregates "gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	agentPrompts "gitlab.com/dacn9315724/course-registration-ddd/agent/prompts"
	agentTools "gitlab.com/dacn9315724/course-registration-ddd/agent/tools"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/application/dto"
	aiTypes "gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/domain/ai"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/domain/entities"
	domainRepo "gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/domain/repository"
	domainService "gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/domain/service"
	decisionClient "gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/infrastructure/client/decision"
	"go.uber.org/zap"
)

type ModifyGraphUseCase struct {
	logger             *zap.Logger
	decisionClient     *decisionClient.Client
	agent              domainService.DecisionAgentService
	convRepo           domainRepo.ConversationRepository
	historyConverter   *domainService.HistoryConverter
	maxHistoryMessages int
	maxMessageLength   int
}

func NewModifyGraphUseCase(
	logger *zap.Logger,
	client *decisionClient.Client,
	agent domainService.DecisionAgentService,
	convRepo domainRepo.ConversationRepository,
	maxHistoryMessages int,
	maxMessageLength int,
) *ModifyGraphUseCase {
	return &ModifyGraphUseCase{
		logger:             logger,
		decisionClient:     client,
		agent:              agent,
		convRepo:           convRepo,
		historyConverter:   domainService.NewHistoryConverter(),
		maxHistoryMessages: maxHistoryMessages,
		maxMessageLength:   maxMessageLength,
	}
}

func (uc *ModifyGraphUseCase) Execute(
	ctx context.Context,
	cmd dto.ModifyGraphCommand,
) (*dto.ModifyGraphResult, error) {
	sanitized, err := domainService.SanitizeUserMessage(cmd.Message, uc.maxMessageLength)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidInput, err)
	}
	userMessage := sanitized.Message

	decisionIDInt, err := strconv.Atoi(cmd.DecisionID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid decision id %q: %w", ErrInvalidInput, cmd.DecisionID, err)
	}

	authHeader := decisionClient.AuthFromContext(ctx)
	decision, err := uc.decisionClient.GetDecision(ctx, decisionIDInt, authHeader)
	if err != nil {
		if errors.Is(err, decisionClient.ErrDecisionNotFound) {
			return nil, fmt.Errorf("%w: decision %d", ErrNotFound, decisionIDInt)
		}
		return nil, fmt.Errorf("failed to load decision: %w", err)
	}

	currentGraph, err := agentAggregates.NewDecisionGraphFromJSON(decision.Payload)
	if err != nil {
		return nil, fmt.Errorf("failed to parse decision payload: %w", err)
	}

	inputSchema := string(decision.InputSchema)

	actions, err := uc.generateActions(ctx, currentGraph, inputSchema, cmd.ConversationID, userMessage)
	if err != nil {
		return nil, fmt.Errorf("ai action generation failed: %w", err)
	}

	actionSummaries := []dto.ActionSummary{}
	modifiedGraph := currentGraph

	for _, action := range actions {
		summary := dto.ActionSummary{Action: action.Name, Parameters: action.Args}
		actionResp := &agentPrompts.ActionResponse{Action: action.Name, Parameters: action.Args}

		result, err := agentTools.ExecuteAction(ctx, modifiedGraph, actionResp)
		if err != nil {
			summary, _, done := uc.handleActionError(err, cmd.DecisionID, summary, actionSummaries, currentGraph)
			if done != nil {
				return done, nil
			}
			actionSummaries = append(actionSummaries, summary)
			continue
		}

		summary.Status = "success"
		actionSummaries = append(actionSummaries, summary)
		modifiedGraph = result
	}

	if err := validateGraph(modifiedGraph); err != nil {
		return &dto.ModifyGraphResult{
			DecisionID:      cmd.DecisionID,
			ValidationError: err.Error(),
			NewGraph:        currentGraph,
			ActionsExecuted: actionSummaries,
		}, nil
	}

	graphJSON, err := modifiedGraph.ToJSON()
	if err != nil {
		return nil, fmt.Errorf("failed to serialize graph: %w", err)
	}
	if err := uc.decisionClient.UpdateDecisionGraph(ctx, decisionIDInt, graphJSON, authHeader); err != nil {
		return nil, fmt.Errorf("failed to save updated decision: %w", err)
	}

	if cmd.ConversationID != "" {
		uc.saveMessages(ctx, cmd.ConversationID, userMessage, actionSummaries)
	}

	return &dto.ModifyGraphResult{
		DecisionID:      cmd.DecisionID,
		NewGraph:        modifiedGraph,
		Success:         true,
		ActionsExecuted: actionSummaries,
	}, nil
}

// ExecuteStream runs the same pipeline as Execute but emits typed SSE events through a channel.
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

	send(dto.SSEEvent{Type: dto.SSEEventThinking, Step: "thinking", Message: "AI is analyzing your request..."})

	sanitized, err := domainService.SanitizeUserMessage(cmd.Message, uc.maxMessageLength)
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

	authHeader := decisionClient.AuthFromContext(ctx)
	decision, err := uc.decisionClient.GetDecision(ctx, decisionIDInt, authHeader)
	if err != nil {
		if errors.Is(err, decisionClient.ErrDecisionNotFound) {
			send(dto.SSEEvent{Type: dto.SSEEventError, Message: fmt.Sprintf("decision not found with id: %d", decisionIDInt)})
		} else {
			send(dto.SSEEvent{Type: dto.SSEEventError, Message: fmt.Sprintf("failed to load decision: %v", err)})
		}
		return
	}

	currentGraph, err := agentAggregates.NewDecisionGraphFromJSON(decision.Payload)
	if err != nil {
		send(dto.SSEEvent{Type: dto.SSEEventError, Message: fmt.Sprintf("failed to parse decision payload: %v", err)})
		return
	}

	inputSchema := string(decision.InputSchema)

	actions, err := uc.generateActions(ctx, currentGraph, inputSchema, cmd.ConversationID, userMessage)
	if err != nil {
		send(dto.SSEEvent{Type: dto.SSEEventError, Message: fmt.Sprintf("AI action generation failed: %v", err)})
		return
	}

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

		summary := dto.ActionSummary{Action: action.Name, Parameters: action.Args}
		actionResp := &agentPrompts.ActionResponse{Action: action.Name, Parameters: action.Args}

		result, err := agentTools.ExecuteAction(ctx, modifiedGraph, actionResp)
		if err != nil {
			if askErr, ok := err.(*agentTools.AskUserError); ok {
				send(dto.SSEEvent{
					Type:    dto.SSEEventClarification,
					Message: askErr.Question,
					Payload: &dto.ModifyGraphResult{
						DecisionID: cmd.DecisionID, NeedsClarification: true,
						Question: askErr.Question, Options: askErr.Options, Context: askErr.Context,
						ActionsExecuted: actionSummaries,
					},
				})
				return
			}
			if refuseErr, ok := err.(*agentTools.RefusalError); ok {
				summary.Status = "failed"
				summary.Error = refuseErr.Reason
				summary.Reasoning = refuseErr.Suggestion
				actionSummaries = append(actionSummaries, summary)
				send(dto.SSEEvent{
					Type:    dto.SSEEventError,
					Message: refuseErr.Reason,
					Payload: &dto.ModifyGraphResult{DecisionID: cmd.DecisionID, ValidationError: refuseErr.Reason, ActionsExecuted: actionSummaries},
				})
				return
			}
			if validErr, ok := err.(*agentTools.ValidationError); ok {
				summary.Status = "failed"
				summary.Error = validErr.Error()
				actionSummaries = append(actionSummaries, summary)
				send(dto.SSEEvent{
					Type:    dto.SSEEventError,
					Message: validErr.Error(),
					Payload: &dto.ModifyGraphResult{DecisionID: cmd.DecisionID, ValidationError: validErr.Error(), NewGraph: currentGraph, ActionsExecuted: actionSummaries},
				})
				return
			}
			summary.Status = "failed"
			summary.Error = err.Error()
			actionSummaries = append(actionSummaries, summary)
			send(dto.SSEEvent{Type: dto.SSEEventActionComplete, Action: action.Name, Index: i + 1, Total: totalActions, Status: "failed", Message: err.Error()})
			continue
		}

		summary.Status = "success"
		actionSummaries = append(actionSummaries, summary)
		modifiedGraph = result
		send(dto.SSEEvent{Type: dto.SSEEventActionComplete, Action: action.Name, Index: i + 1, Total: totalActions, Status: "success"})
	}

	send(dto.SSEEvent{Type: dto.SSEEventValidating, Step: "validating", Message: "Validating modified graph..."})

	if err := validateGraph(modifiedGraph); err != nil {
		send(dto.SSEEvent{
			Type:    dto.SSEEventError,
			Message: fmt.Sprintf("Graph validation failed: %v", err),
			Payload: &dto.ModifyGraphResult{DecisionID: cmd.DecisionID, ValidationError: err.Error(), NewGraph: currentGraph, ActionsExecuted: actionSummaries},
		})
		return
	}

	send(dto.SSEEvent{Type: dto.SSEEventPersisting, Step: "persisting", Message: "Saving changes..."})

	graphJSON, err := modifiedGraph.ToJSON()
	if err != nil {
		send(dto.SSEEvent{Type: dto.SSEEventError, Message: fmt.Sprintf("failed to serialize graph: %v", err)})
		return
	}
	if err := uc.decisionClient.UpdateDecisionGraph(ctx, decisionIDInt, graphJSON, authHeader); err != nil {
		send(dto.SSEEvent{Type: dto.SSEEventError, Message: fmt.Sprintf("failed to save updated decision: %v", err)})
		return
	}

	if cmd.ConversationID != "" {
		uc.saveMessages(ctx, cmd.ConversationID, userMessage, actionSummaries)
	}

	finalResult := &dto.ModifyGraphResult{
		DecisionID: cmd.DecisionID, NewGraph: modifiedGraph,
		Success: true, ActionsExecuted: actionSummaries,
	}
	send(dto.SSEEvent{Type: dto.SSEEventGraphUpdated, Message: "Graph updated successfully", Payload: finalResult})
	send(dto.SSEEvent{Type: dto.SSEEventDone})
}

func (uc *ModifyGraphUseCase) generateActions(
	ctx context.Context,
	graph *agentAggregates.DecisionGraph,
	inputSchema string,
	conversationID string,
	userMessage string,
) ([]aiTypes.ToolCall, error) {
	if conversationID == "" {
		return uc.agent.GenerateActions(ctx, graph, inputSchema, userMessage)
	}

	pastMessages, err := uc.convRepo.GetMessagesByConversationID(ctx, conversationID, uc.maxHistoryMessages)
	if err != nil || len(pastMessages) == 0 {
		return uc.agent.GenerateActions(ctx, graph, inputSchema, userMessage)
	}

	history := uc.historyConverter.ToHistory(pastMessages)
	history = append(history, aiTypes.ChatMessage{Role: "user", Content: userMessage})
	return uc.agent.GenerateActionsWithHistory(ctx, graph, inputSchema, history)
}

func (uc *ModifyGraphUseCase) saveMessages(
	ctx context.Context,
	conversationID string,
	userMessage string,
	summaries []dto.ActionSummary,
) {
	now := time.Now().UTC()

	// Lazily initialise the conversation record; HSetNX means repeated calls are no-ops.
	conv := entities.Conversation{
		ID: conversationID, Title: deriveTitle(userMessage),
		CreatedAt: now, UpdatedAt: now,
	}
	if err := uc.convRepo.CreateConversation(ctx, conv); err != nil {
		uc.logger.Warn("Failed to create conversation", zap.String("conversation_id", conversationID), zap.Error(err))
	}

	userMsg := entities.Message{
		ID: uuid.New().String(), ConversationID: conversationID,
		Role: "user", Content: userMessage, CreatedAt: now,
	}
	if err := uc.convRepo.SaveMessage(ctx, userMsg); err != nil {
		uc.logger.Warn("Failed to save user message", zap.String("conversation_id", conversationID), zap.Error(err))
	}

	modelMsg := entities.Message{
		ID: uuid.New().String(), ConversationID: conversationID,
		Role: "model", Content: buildActionSummary(summaries), CreatedAt: now.Add(time.Millisecond),
	}
	if err := uc.convRepo.SaveMessage(ctx, modelMsg); err != nil {
		uc.logger.Warn("Failed to save model message", zap.String("conversation_id", conversationID), zap.Error(err))
	}
}

// deriveTitle returns a short title for a conversation based on the opening message.
func deriveTitle(msg string) string {
	const maxLen = 60
	runes := []rune(msg)
	if len(runes) > maxLen {
		return string(runes[:maxLen]) + "..."
	}
	return msg
}

// handleActionError interprets tool-execution errors and returns either an early-exit result or a failed summary.
// Returns (summary, currentGraph, earlyReturn); if earlyReturn != nil, the caller should return it immediately.
func (uc *ModifyGraphUseCase) handleActionError(
	err error,
	decisionID string,
	summary dto.ActionSummary,
	summaries []dto.ActionSummary,
	currentGraph *agentAggregates.DecisionGraph,
) (dto.ActionSummary, *agentAggregates.DecisionGraph, *dto.ModifyGraphResult) {
	if askErr, ok := err.(*agentTools.AskUserError); ok {
		return summary, currentGraph, &dto.ModifyGraphResult{
			DecisionID: decisionID, NeedsClarification: true,
			Question: askErr.Question, Options: askErr.Options, Context: askErr.Context,
			ActionsExecuted: summaries,
		}
	}
	if refuseErr, ok := err.(*agentTools.RefusalError); ok {
		summary.Status = "failed"
		summary.Error = refuseErr.Reason
		summary.Reasoning = refuseErr.Suggestion
		return summary, currentGraph, &dto.ModifyGraphResult{
			DecisionID: decisionID, ValidationError: refuseErr.Reason,
			ActionsExecuted: append(summaries, summary),
		}
	}
	if validErr, ok := err.(*agentTools.ValidationError); ok {
		summary.Status = "failed"
		summary.Error = validErr.Error()
		return summary, currentGraph, &dto.ModifyGraphResult{
			DecisionID: decisionID, ValidationError: validErr.Error(),
			NewGraph: currentGraph, ActionsExecuted: append(summaries, summary),
		}
	}
	summary.Status = "failed"
	summary.Error = err.Error()
	return summary, currentGraph, nil
}

func buildActionSummary(summaries []dto.ActionSummary) string {
	if len(summaries) == 0 {
		return "No actions executed."
	}
	s := fmt.Sprintf("Executed %d action(s): ", len(summaries))
	for i, a := range summaries {
		if i > 0 {
			s += ", "
		}
		s += a.Action + "(" + a.Status + ")"
	}
	return s
}

func validateGraph(graph *agentAggregates.DecisionGraph) error {
	hasInput, hasOutput := false, false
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
