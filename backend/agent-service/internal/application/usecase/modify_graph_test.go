package usecase_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	agentAggregates "gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	aiTypes "gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/domain/ai"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/domain/entities"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/application/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/application/usecase"
	decisionClient "gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/infrastructure/client/decision"
	"go.uber.org/zap"
)

// validGraphJSON is a minimal graph that satisfies validateGraph (inputNode + outputNode).
const validGraphJSON = `{"nodes":[{"id":"in","name":"Input","type":"inputNode","position":{"x":0,"y":0}},{"id":"out","name":"Output","type":"outputNode","position":{"x":100,"y":0}}],"edges":[]}`

// stubAgentService stubs DecisionAgentService.
type stubAgentService struct {
	calls []aiTypes.ToolCall
	err   error
	// historyUsed is set to true when GenerateActionsWithHistory is called.
	historyUsed bool
}

func (s *stubAgentService) GenerateActions(_ context.Context, _ *agentAggregates.DecisionGraph, _ string, _ string) ([]aiTypes.ToolCall, error) {
	return s.calls, s.err
}

func (s *stubAgentService) GenerateActionsWithHistory(_ context.Context, _ *agentAggregates.DecisionGraph, _ string, _ []aiTypes.ChatMessage) ([]aiTypes.ToolCall, error) {
	s.historyUsed = true
	return s.calls, s.err
}

// stubConvRepo stubs ConversationRepository.
type stubConvRepo struct {
	history []entities.Message
	saved   []entities.Message
}

func (r *stubConvRepo) CreateConversation(_ context.Context, _ entities.Conversation) error { return nil }
func (r *stubConvRepo) GetConversationByID(_ context.Context, _ string) (*entities.Conversation, error) {
	return nil, nil
}
func (r *stubConvRepo) SaveMessage(_ context.Context, msg entities.Message) error {
	r.saved = append(r.saved, msg)
	return nil
}
func (r *stubConvRepo) GetMessagesByConversationID(_ context.Context, _ string, _ int) ([]entities.Message, error) {
	return r.history, nil
}

// decisionServer returns a test HTTP server that serves the given graph JSON on GET and accepts PATCH.
func decisionServer(t *testing.T, graphJSON []byte) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"data": map[string]interface{}{
					"id":           1,
					"payload":      graphJSON,
					"input_schema": map[string]interface{}{},
					"etag":         "abc",
				},
			})
		case http.MethodPatch:
			w.WriteHeader(http.StatusOK)
		}
	}))
}

func newUC(t *testing.T, srvURL string, agent *stubAgentService, repo *stubConvRepo) *usecase.ModifyGraphUseCase {
	t.Helper()
	client := decisionClient.NewClient(srvURL)
	return usecase.NewModifyGraphUseCase(zap.NewNop(), client, agent, repo, 10, 2000)
}

func TestModifyGraphUseCase_Execute_HappyPath(t *testing.T) {
	agent := &stubAgentService{}
	repo := &stubConvRepo{}
	srv := decisionServer(t, []byte(validGraphJSON))
	defer srv.Close()

	result, err := newUC(t, srv.URL, agent, repo).Execute(
		context.Background(),
		dto.ModifyGraphCommand{DecisionID: "1", Message: "do nothing"},
	)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, result.Success)
	assert.Equal(t, "1", result.DecisionID)
	assert.Empty(t, result.ActionsExecuted)
}

func TestModifyGraphUseCase_Execute_SavesMessagesWhenConversationSet(t *testing.T) {
	agent := &stubAgentService{}
	repo := &stubConvRepo{}
	srv := decisionServer(t, []byte(validGraphJSON))
	defer srv.Close()

	result, err := newUC(t, srv.URL, agent, repo).Execute(
		context.Background(),
		dto.ModifyGraphCommand{DecisionID: "1", Message: "do nothing", ConversationID: "conv-1"},
	)

	require.NoError(t, err)
	assert.True(t, result.Success)
	require.Len(t, repo.saved, 2, "user + model messages should be persisted")
	assert.Equal(t, "user", repo.saved[0].Role)
	assert.Equal(t, "model", repo.saved[1].Role)
}

func TestModifyGraphUseCase_Execute_UsesHistoryWhenMessagesExist(t *testing.T) {
	agent := &stubAgentService{}
	repo := &stubConvRepo{
		history: []entities.Message{
			{ID: "m1", ConversationID: "conv-1", Role: "user", Content: "prev message"},
		},
	}
	srv := decisionServer(t, []byte(validGraphJSON))
	defer srv.Close()

	_, err := newUC(t, srv.URL, agent, repo).Execute(
		context.Background(),
		dto.ModifyGraphCommand{DecisionID: "1", Message: "follow up", ConversationID: "conv-1"},
	)

	require.NoError(t, err)
	assert.True(t, agent.historyUsed, "GenerateActionsWithHistory should be called when history exists")
}

func TestModifyGraphUseCase_Execute_DecisionNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	_, err := newUC(t, srv.URL, &stubAgentService{}, &stubConvRepo{}).Execute(
		context.Background(),
		dto.ModifyGraphCommand{DecisionID: "99", Message: "test"},
	)

	require.Error(t, err)
	assert.True(t, errors.Is(err, usecase.ErrNotFound))
}

func TestModifyGraphUseCase_Execute_InvalidDecisionID(t *testing.T) {
	_, err := newUC(t, "http://unused", &stubAgentService{}, &stubConvRepo{}).Execute(
		context.Background(),
		dto.ModifyGraphCommand{DecisionID: "not-a-number", Message: "test"},
	)

	require.Error(t, err)
	assert.True(t, errors.Is(err, usecase.ErrInvalidInput))
}

func TestModifyGraphUseCase_Execute_AgentError(t *testing.T) {
	agent := &stubAgentService{
		err: &aiTypes.Error{Code: aiTypes.ErrCodeTimeout, Provider: "gemini", Message: "timed out"},
	}
	srv := decisionServer(t, []byte(validGraphJSON))
	defer srv.Close()

	_, err := newUC(t, srv.URL, agent, &stubConvRepo{}).Execute(
		context.Background(),
		dto.ModifyGraphCommand{DecisionID: "1", Message: "do something"},
	)

	require.Error(t, err)
	var aiErr *aiTypes.Error
	require.True(t, errors.As(err, &aiErr))
	assert.Equal(t, aiTypes.ErrCodeTimeout, aiErr.Code)
}

func TestModifyGraphUseCase_Execute_AskUserClarification(t *testing.T) {
	agent := &stubAgentService{
		calls: []aiTypes.ToolCall{
			{Name: "ask_user", Args: map[string]interface{}{
				"question": "What type of node?",
				"options":  []interface{}{"switch", "table"},
			}},
		},
	}
	srv := decisionServer(t, []byte(validGraphJSON))
	defer srv.Close()

	result, err := newUC(t, srv.URL, agent, &stubConvRepo{}).Execute(
		context.Background(),
		dto.ModifyGraphCommand{DecisionID: "1", Message: "add a node"},
	)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, result.NeedsClarification)
	assert.Equal(t, "What type of node?", result.Question)
}

func TestModifyGraphUseCase_Execute_RefusalError(t *testing.T) {
	agent := &stubAgentService{
		calls: []aiTypes.ToolCall{
			{Name: "REFUSE", Args: map[string]interface{}{
				"reason":     "Cannot delete a required node",
				"suggestion": "Try a different operation",
			}},
		},
	}
	srv := decisionServer(t, []byte(validGraphJSON))
	defer srv.Close()

	result, err := newUC(t, srv.URL, agent, &stubConvRepo{}).Execute(
		context.Background(),
		dto.ModifyGraphCommand{DecisionID: "1", Message: "delete input node"},
	)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.NotEmpty(t, result.ValidationError)
	assert.Contains(t, result.ValidationError, "Cannot delete a required node")
}
