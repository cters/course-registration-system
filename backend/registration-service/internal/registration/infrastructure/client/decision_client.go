package client

import (
	"context"
	"fmt"
	"sync"
	"time"

	decision "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/decision"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// DecisionClient provides a gRPC client for the Decision Service
// with built-in caching for rule snapshots
type DecisionClient struct {
	conn   *grpc.ClientConn
	client decision.DecisionServiceClient
	logger *zap.Logger

	// Rule snapshot cache
	cacheMu      sync.RWMutex
	cachedSnapshot *CachedRuleSnapshot
}

// CachedRuleSnapshot holds the cached rule snapshot with metadata
type CachedRuleSnapshot struct {
	Snapshot  *decision.GetRuleSnapshotResponse
	FetchedAt time.Time
	TTL       time.Duration
}

// NewDecisionClient creates a new Decision Service client
func NewDecisionClient(decisionServiceURL string, logger *zap.Logger) (*DecisionClient, error) {
	conn, err := grpc.Dial(decisionServiceURL, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to decision service: %w", err)
	}

	client := decision.NewDecisionServiceClient(conn)

	return &DecisionClient{
		conn:   conn,
		client: client,
		logger: logger,
	}, nil
}

// GetRuleSnapshot retrieves the current rule snapshot from Decision Service
// Uses conditional fetch to avoid unnecessary data transfer if rules haven't changed
func (dc *DecisionClient) GetRuleSnapshot(ctx context.Context, opts ...grpc.CallOption) (*decision.GetRuleSnapshotResponse, error) {
	// Check cache first
	dc.cacheMu.RLock()
	cached := dc.cachedSnapshot
	dc.cacheMu.RUnlock()

	// Prepare request with current version for conditional fetch
	req := &decision.GetRuleSnapshotRequest{
		IncludePayloads: true,
	}
	if cached != nil && !dc.isCacheExpired(cached) {
		req.CurrentVersion = cached.Snapshot.Version
	}

	// Make gRPC call
	resp, err := dc.client.GetRuleSnapshot(ctx, req, opts...)
	if err != nil {
		dc.logger.Error("Failed to get rule snapshot", zap.Error(err))
		
		// Return cached version if available (graceful degradation)
		if cached != nil {
			dc.logger.Warn("Using cached rule snapshot due to error",
				zap.String("version", cached.Snapshot.Version),
				zap.Duration("age", time.Since(cached.FetchedAt)),
			)
			return cached.Snapshot, nil
		}
		return nil, fmt.Errorf("failed to get rule snapshot: %w", err)
	}

	// Update cache if rules changed
	if resp.IsModified {
		dc.cacheMu.Lock()
		dc.cachedSnapshot = &CachedRuleSnapshot{
			Snapshot:  resp,
			FetchedAt: time.Now(),
			TTL:       5 * time.Minute, // Cache TTL
		}
		dc.cacheMu.Unlock()
		
		dc.logger.Info("Rule snapshot updated",
			zap.String("version", resp.Version),
			zap.Int("rule_count", len(resp.Rules)),
		)
	} else if cached != nil {
		// No changes, return cached version
		return cached.Snapshot, nil
	}

	return resp, nil
}

// GetRuleSnapshotIfNeeded returns the cached snapshot or fetches a new one if cache is expired
func (dc *DecisionClient) GetRuleSnapshotIfNeeded(ctx context.Context) (*decision.GetRuleSnapshotResponse, error) {
	dc.cacheMu.RLock()
	cached := dc.cachedSnapshot
	dc.cacheMu.RUnlock()

	// Return cached version if valid
	if cached != nil && !dc.isCacheExpired(cached) {
		return cached.Snapshot, nil
	}

	// Fetch new snapshot
	return dc.GetRuleSnapshot(ctx)
}

// isCacheExpired checks if the cached snapshot has expired
func (dc *DecisionClient) isCacheExpired(cached *CachedRuleSnapshot) bool {
	if cached == nil {
		return true
	}
	return time.Since(cached.FetchedAt) > cached.TTL
}

// InvalidateCache clears the cached rule snapshot
func (dc *DecisionClient) InvalidateCache() {
	dc.cacheMu.Lock()
	dc.cachedSnapshot = nil
	dc.cacheMu.Unlock()
	dc.logger.Info("Rule snapshot cache invalidated")
}

// ExecuteDecision executes a decision by ID with the provided input
func (dc *DecisionClient) ExecuteDecision(ctx context.Context, req *decision.ExecuteDecisionRequest, opts ...grpc.CallOption) (*decision.ExecuteDecisionResponse, error) {
	return dc.client.ExecuteDecision(ctx, req, opts...)
}

// ValidateDecision validates a decision payload without executing it
func (dc *DecisionClient) ValidateDecision(ctx context.Context, req *decision.ValidateDecisionRequest, opts ...grpc.CallOption) (*decision.ValidateDecisionResponse, error) {
	return dc.client.ValidateDecision(ctx, req, opts...)
}

// GetDecision retrieves a decision by ID
func (dc *DecisionClient) GetDecision(ctx context.Context, req *decision.GetDecisionRequest, opts ...grpc.CallOption) (*decision.GetDecisionResponse, error) {
	return dc.client.GetDecision(ctx, req, opts...)
}

// Close closes the gRPC connection
func (dc *DecisionClient) Close() error {
	return dc.conn.Close()
}

// GetCachedVersion returns the current cached rule version (for monitoring)
func (dc *DecisionClient) GetCachedVersion() string {
	dc.cacheMu.RLock()
	defer dc.cacheMu.RUnlock()
	
	if dc.cachedSnapshot != nil {
		return dc.cachedSnapshot.Snapshot.Version
	}
	return ""
}
