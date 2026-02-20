package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/generative-ai-go/genai"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
	domainService "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/service"
)

// --- Mocks ---

type MockAgentRepository struct {
	mock.Mock
}

func (m *MockAgentRepository) GetMessagesByConversationID(ctx context.Context, conversationID string, limit int) ([]entities.Message, error) {
	args := m.Called(ctx, conversationID, limit)
	return args.Get(0).([]entities.Message), args.Error(1)
}

func (m *MockAgentRepository) SaveMessage(ctx context.Context, msg entities.Message) error {
	args := m.Called(ctx, msg)
	return args.Error(0)
}

func (m *MockAgentRepository) CreateConversation(ctx context.Context, conv entities.Conversation) error {
	args := m.Called(ctx, conv)
	return args.Error(0)
}

func (m *MockAgentRepository) GetConversationByID(ctx context.Context, conversationID string) (*entities.Conversation, error) {
	args := m.Called(ctx, conversationID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Conversation), args.Error(1)
}

// --- Tests for HistoryConverter (unit) ---

func TestHistoryConverter_EmptyMessages(t *testing.T) {
	converter := domainService.NewHistoryConverter()
	result := converter.ToGeminiHistory([]entities.Message{})
	assert.Empty(t, result)
}

func TestHistoryConverter_MultiTurnConversation(t *testing.T) {
	converter := domainService.NewHistoryConverter()

	messages := []entities.Message{
		{Role: "user", Content: "Thêm node input"},
		{Role: "model", Content: "Đã thêm input node"},
		{Role: "user", Content: "Thêm node output"},
	}

	result := converter.ToGeminiHistory(messages)

	assert.Len(t, result, 3)
	assert.Equal(t, "user", result[0].Role)
	assert.Equal(t, "model", result[1].Role)
	assert.Equal(t, "user", result[2].Role)
	assert.Equal(t, genai.Text("Thêm node input"), result[0].Parts[0])
	assert.Equal(t, genai.Text("Đã thêm input node"), result[1].Parts[0])
}

// --- Tests for ConversationMemory flow ---

func TestMockAgentRepository_GetMessages(t *testing.T) {
	repo := new(MockAgentRepository)
	ctx := context.Background()
	convID := uuid.New().String()

	expectedMessages := []entities.Message{
		{ID: uuid.New().String(), ConversationID: convID, Role: "user", Content: "Hello", CreatedAt: time.Now().Add(-2 * time.Minute)},
		{ID: uuid.New().String(), ConversationID: convID, Role: "model", Content: "Hi there", CreatedAt: time.Now().Add(-1 * time.Minute)},
	}

	repo.On("GetMessagesByConversationID", ctx, convID, 10).Return(expectedMessages, nil)

	messages, err := repo.GetMessagesByConversationID(ctx, convID, 10)

	assert.NoError(t, err)
	assert.Len(t, messages, 2)
	assert.Equal(t, "user", messages[0].Role)
	assert.Equal(t, "model", messages[1].Role)
	repo.AssertExpectations(t)
}

func TestMockAgentRepository_SaveMessage(t *testing.T) {
	repo := new(MockAgentRepository)
	ctx := context.Background()

	msg := entities.Message{
		ID:             uuid.New().String(),
		ConversationID: uuid.New().String(),
		Role:           "user",
		Content:        "Thêm node quyết định",
	}

	repo.On("SaveMessage", ctx, msg).Return(nil)

	err := repo.SaveMessage(ctx, msg)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestMockAgentRepository_CreateConversation(t *testing.T) {
	repo := new(MockAgentRepository)
	ctx := context.Background()

	conv := entities.Conversation{
		ID:    uuid.New().String(),
		Title: "New conversation",
	}

	repo.On("CreateConversation", ctx, conv).Return(nil)

	err := repo.CreateConversation(ctx, conv)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestMockAgentRepository_GetConversationByID_NotFound(t *testing.T) {
	repo := new(MockAgentRepository)
	ctx := context.Background()
	convID := uuid.New().String()

	repo.On("GetConversationByID", ctx, convID).Return(nil, nil)

	conv, err := repo.GetConversationByID(ctx, convID)

	assert.NoError(t, err)
	assert.Nil(t, conv)
	repo.AssertExpectations(t)
}

// --- Tests for full flow: fetch history → convert → build prompt ---

func TestConversationMemoryFlow_WithHistory(t *testing.T) {
	repo := new(MockAgentRepository)
	converter := domainService.NewHistoryConverter()
	ctx := context.Background()
	convID := uuid.New().String()

	// Simulate existing conversation with 4 messages
	existingMessages := []entities.Message{
		{Role: "user", Content: "Tạo decision table mới"},
		{Role: "model", Content: "Đã tạo decision table với input và output node"},
		{Role: "user", Content: "Thêm cột điểm trung bình"},
		{Role: "model", Content: "Đã thêm cột điểm trung bình vào decision table"},
	}

	repo.On("GetMessagesByConversationID", ctx, convID, 10).Return(existingMessages, nil)

	// Step 1: Fetch history
	messages, err := repo.GetMessagesByConversationID(ctx, convID, 10)
	assert.NoError(t, err)
	assert.Len(t, messages, 4)

	// Step 2: Convert to Gemini format
	history := converter.ToGeminiHistory(messages)
	assert.Len(t, history, 4)
	assert.Equal(t, "user", history[0].Role)
	assert.Equal(t, "model", history[1].Role)

	// Step 3: Append new user message
	newUserMessage := "Thêm điều kiện xếp loại"
	history = append(history, &genai.Content{
		Role:  "user",
		Parts: []genai.Part{genai.Text(newUserMessage)},
	})
	assert.Len(t, history, 5)
	assert.Equal(t, "user", history[4].Role)

	repo.AssertExpectations(t)
}

func TestConversationMemoryFlow_NewConversation(t *testing.T) {
	repo := new(MockAgentRepository)
	converter := domainService.NewHistoryConverter()
	ctx := context.Background()
	convID := uuid.New().String()

	// No existing messages for new conversation
	repo.On("GetMessagesByConversationID", ctx, convID, 10).Return([]entities.Message{}, nil)

	// Step 1: Fetch history (empty)
	messages, err := repo.GetMessagesByConversationID(ctx, convID, 10)
	assert.NoError(t, err)
	assert.Empty(t, messages)

	// Step 2: Convert (empty)
	history := converter.ToGeminiHistory(messages)
	assert.Empty(t, history)

	// Step 3: Only the new user message
	newMessage := "Tạo decision table xếp loại sinh viên"
	history = append(history, &genai.Content{
		Role:  "user",
		Parts: []genai.Part{genai.Text(newMessage)},
	})
	assert.Len(t, history, 1)

	repo.AssertExpectations(t)
}

func TestConversationMemoryFlow_SaveAfterSuccess(t *testing.T) {
	repo := new(MockAgentRepository)
	ctx := context.Background()
	convID := uuid.New().String()

	userMsg := entities.Message{
		ID:             uuid.New().String(),
		ConversationID: convID,
		Role:           "user",
		Content:        "Thêm node quyết định",
	}

	aiMsg := entities.Message{
		ID:             uuid.New().String(),
		ConversationID: convID,
		Role:           "model",
		Content:        "Đã thực hiện: add_node(decision_table)",
	}

	repo.On("SaveMessage", ctx, userMsg).Return(nil)
	repo.On("SaveMessage", ctx, aiMsg).Return(nil)

	// Save user message
	err := repo.SaveMessage(ctx, userMsg)
	assert.NoError(t, err)

	// Save AI response
	err = repo.SaveMessage(ctx, aiMsg)
	assert.NoError(t, err)

	repo.AssertExpectations(t)
}
