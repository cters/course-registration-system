package decision

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type authKey struct{}

// ErrDecisionNotFound is returned by GetDecision when the remote service reports 404.
var ErrDecisionNotFound = errors.New("decision not found")

// DecisionDTO holds the fields agent-service needs from decision-service.
type DecisionDTO struct {
	ID          int    `json:"id"`
	Payload     []byte `json:"payload"` // raw graph JSON
	InputSchema []byte `json:"input_schema_raw"`
	ETag        string `json:"etag"`
}

// Client calls decision-service over HTTP.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// GetDecision fetches a decision definition by ID.
// It propagates the Authorization header from the incoming request context if present.
func (c *Client) GetDecision(ctx context.Context, id int, authHeader string) (*DecisionDTO, error) {
	url := fmt.Sprintf("%s/v1/api/decisions/%d", c.baseURL, id)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("decision-service GET %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrDecisionNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("decision-service GET %s: unexpected status %d", url, resp.StatusCode)
	}

	var envelope struct {
		Data struct {
			ID          int                    `json:"id"`
			Payload     []byte                 `json:"payload"`
			InputSchema map[string]interface{} `json:"input_schema"`
			ETag        string                 `json:"etag"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return nil, fmt.Errorf("decode decision response: %w", err)
	}

	inputSchemaBytes, _ := json.Marshal(envelope.Data.InputSchema)

	return &DecisionDTO{
		ID:          envelope.Data.ID,
		Payload:     envelope.Data.Payload,
		InputSchema: inputSchemaBytes,
		ETag:        envelope.Data.ETag,
	}, nil
}

// UpdateDecisionGraph patches only the graph payload of a decision.
func (c *Client) UpdateDecisionGraph(ctx context.Context, id int, payload []byte, authHeader string) error {
	url := fmt.Sprintf("%s/v1/api/decisions/%d/graph", c.baseURL, id)

	body, err := json.Marshal(map[string]interface{}{
		"payload":    payload,
		"updated_by": "agent-service",
	})
	if err != nil {
		return fmt.Errorf("marshal patch body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("decision-service PATCH %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("decision-service PATCH %s: unexpected status %d", url, resp.StatusCode)
	}

	return nil
}

func AuthFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(authKey{}).(string); ok {
		return v
	}
	return ""
}

func ContextWithAuth(ctx context.Context, authHeader string) context.Context {
	return context.WithValue(ctx, authKey{}, authHeader)
}
