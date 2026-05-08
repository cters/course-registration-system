package decision_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	decisionClient "gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/infrastructure/client/decision"
)

func TestGetDecision_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/api/decisions/42", r.URL.Path)
		assert.Equal(t, "Bearer tok", r.Header.Get("Authorization"))

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"id":           42,
				"payload":      []byte(`{"nodes":[]}`),
				"input_schema": map[string]interface{}{"type": "object"},
				"etag":         "abc123",
			},
		})
	}))
	defer srv.Close()

	client := decisionClient.NewClient(srv.URL)
	got, err := client.GetDecision(context.Background(), 42, "Bearer tok")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, 42, got.ID)
	assert.Equal(t, "abc123", got.ETag)
}

func TestGetDecision_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	client := decisionClient.NewClient(srv.URL)
	got, err := client.GetDecision(context.Background(), 99, "")
	require.ErrorIs(t, err, decisionClient.ErrDecisionNotFound)
	assert.Nil(t, got)
}

func TestGetDecision_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	client := decisionClient.NewClient(srv.URL)
	_, err := client.GetDecision(context.Background(), 1, "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unexpected status 500")
}

func TestUpdateDecisionGraph_Success(t *testing.T) {
	var capturedBody map[string]interface{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPatch, r.Method)
		assert.Equal(t, "/v1/api/decisions/5/graph", r.URL.Path)
		json.NewDecoder(r.Body).Decode(&capturedBody)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := decisionClient.NewClient(srv.URL)
	err := client.UpdateDecisionGraph(context.Background(), 5, []byte(`{"nodes":[]}`), "Bearer tok")
	require.NoError(t, err)
	assert.Equal(t, "agent-service", capturedBody["updated_by"])
}

func TestUpdateDecisionGraph_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
	}))
	defer srv.Close()

	client := decisionClient.NewClient(srv.URL)
	err := client.UpdateDecisionGraph(context.Background(), 1, []byte(`{}`), "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unexpected status 422")
}

func TestContextWithAuth(t *testing.T) {
	ctx := decisionClient.ContextWithAuth(context.Background(), "Bearer mytoken")
	assert.Equal(t, "Bearer mytoken", decisionClient.AuthFromContext(ctx))
}

func TestAuthFromContext_Missing(t *testing.T) {
	assert.Equal(t, "", decisionClient.AuthFromContext(context.Background()))
}
