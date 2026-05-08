package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/port"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/serialization"
	decision "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/decision"
	"go.uber.org/zap"
)

const (
	defaultMaxRetries    = 5
	defaultRetryInterval = 3 * time.Second
	defaultCacheFilePath = "data/rule_cache.json"
)

type RuleCacheBootstrapper struct {
	decisionClient decision.DecisionServiceClient
	ruleCache      port.RuleCache
	logger         *zap.Logger
	maxRetries     int
	retryInterval  time.Duration
	cacheFilePath  string
}

type BootstrapConfig struct {
	MaxRetries    int
	RetryInterval time.Duration
	CacheFilePath string
}

func DefaultBootstrapConfig() BootstrapConfig {
	return BootstrapConfig{
		MaxRetries:    defaultMaxRetries,
		RetryInterval: defaultRetryInterval,
		CacheFilePath: defaultCacheFilePath,
	}
}

func NewRuleCacheBootstrapper(
	decisionClient decision.DecisionServiceClient,
	ruleCache port.RuleCache,
	logger *zap.Logger,
	cfg BootstrapConfig,
) *RuleCacheBootstrapper {
	if cfg.MaxRetries <= 0 {
		cfg.MaxRetries = defaultMaxRetries
	}
	if cfg.RetryInterval <= 0 {
		cfg.RetryInterval = defaultRetryInterval
	}
	if cfg.CacheFilePath == "" {
		cfg.CacheFilePath = defaultCacheFilePath
	}

	return &RuleCacheBootstrapper{
		decisionClient: decisionClient,
		ruleCache:      ruleCache,
		logger:         logger.Named("rule-bootstrap"),
		maxRetries:     cfg.MaxRetries,
		retryInterval:  cfg.RetryInterval,
		cacheFilePath:  cfg.CacheFilePath,
	}
}

func (b *RuleCacheBootstrapper) Bootstrap(ctx context.Context) error {
	b.logger.Info("Starting rule cache bootstrap",
		zap.Int("max_retries", b.maxRetries),
		zap.Duration("retry_interval", b.retryInterval),
		zap.String("cache_file", b.cacheFilePath),
	)

	// Step 1: Try gRPC with retry
	rules, err := b.fetchFromGRPCWithRetry(ctx)
	if err == nil {
		if len(rules) > 0 {
			b.ruleCache.ReplaceAll(rules)
			b.ruleCache.MarkLoaded()
			b.logger.Info("Rule cache bootstrapped from Decision Service (gRPC)",
				zap.Int("rule_count", len(rules)),
			)

			if writeErr := b.saveToFile(rules); writeErr != nil {
				b.logger.Warn("Failed to persist rules to JSON file",
					zap.String("file", b.cacheFilePath),
					zap.Error(writeErr),
				)
			} else {
				b.logger.Info("Rules persisted to JSON file",
					zap.String("file", b.cacheFilePath),
					zap.Int("rule_count", len(rules)),
				)
			}
			return nil
		}

		// gRPC succeeded but returned 0 rules — valid state (no policies configured)
		b.ruleCache.ReplaceAll(make(map[string]json.RawMessage))
		b.ruleCache.MarkLoaded()
		b.logger.Info("Rule cache bootstrapped from Decision Service (gRPC) — 0 rules (allow-all policy)")
		return nil
	}

	b.logger.Warn("Failed to fetch rules from Decision Service after all retries, trying JSON file fallback",
		zap.Error(err),
	)

	// Step 2: Try to load from JSON file
	fileRules, fileErr := b.loadFromFile()
	if fileErr == nil && len(fileRules) > 0 {
		b.ruleCache.ReplaceAll(fileRules)
		b.ruleCache.MarkLoaded()
		b.logger.Info("Rule cache bootstrapped from JSON file (fallback)",
			zap.String("file", b.cacheFilePath),
			zap.Int("rule_count", len(fileRules)),
		)
		return nil
	}

	// Step 3: Neither source available — mark loaded with empty rules (allow-all)
	// This ensures soft rule evaluation doesn't produce 503 errors when no rules exist
	b.ruleCache.ReplaceAll(make(map[string]json.RawMessage))
	b.ruleCache.MarkLoaded()
	if fileErr != nil {
		b.logger.Warn("No rules available from any source — soft rule evaluation is allow-all",
			zap.String("file", b.cacheFilePath),
			zap.Error(fileErr),
		)
	} else {
		b.logger.Warn("No rules available from any source — soft rule evaluation is allow-all")
	}
	return nil
}

// fetchFromGRPCWithRetry attempts to fetch rules from Decision Service with retry.
func (b *RuleCacheBootstrapper) fetchFromGRPCWithRetry(ctx context.Context) (map[string]json.RawMessage, error) {
	var lastErr error

	for attempt := 1; attempt <= b.maxRetries; attempt++ {
		b.logger.Info("Fetching rules from Decision Service",
			zap.Int("attempt", attempt),
			zap.Int("max_retries", b.maxRetries),
		)

		rules, err := b.fetchFromGRPC(ctx)
		if err == nil {
			return rules, nil
		}

		lastErr = err
		b.logger.Warn("gRPC fetch attempt failed",
			zap.Int("attempt", attempt),
			zap.Int("max_retries", b.maxRetries),
			zap.Error(err),
		)

		// Don't sleep after the last attempt
		if attempt < b.maxRetries {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(b.retryInterval):
			}
		}
	}

	return nil, fmt.Errorf("all %d attempts failed, last error: %w", b.maxRetries, lastErr)
}

// fetchFromGRPC makes a single gRPC call to fetch rule snapshot.
func (b *RuleCacheBootstrapper) fetchFromGRPC(ctx context.Context) (map[string]json.RawMessage, error) {
	callCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	resp, err := b.decisionClient.GetRuleSnapshot(callCtx, &decision.GetRuleSnapshotRequest{
		IncludePayloads: true,
	})
	if err != nil {
		return nil, fmt.Errorf("GetRuleSnapshot gRPC call failed: %w", err)
	}

	compiledDecisions := resp.GetCompiledDecisions()
	// Empty is valid — means no soft rules exist yet (allow-all policy)
	if len(compiledDecisions) == 0 {
		return make(map[string]json.RawMessage), nil
	}

	// Validate JSON and build result map
	result := make(map[string]json.RawMessage, len(compiledDecisions))
	for name, payload := range compiledDecisions {
		if !json.Valid(payload) {
			b.logger.Warn("Invalid JSON payload in rule snapshot, skipping",
				zap.String("decision_name", name),
				zap.Int("payload_size", len(payload)),
			)
			continue
		}
		result[name] = json.RawMessage(payload)
	}

	if len(result) == 0 {
		return nil, fmt.Errorf("no valid decision payloads in snapshot")
	}

	return result, nil
}

// saveToFile persists rules to a JSON file. Creates the directory if needed.
func (b *RuleCacheBootstrapper) saveToFile(rules map[string]json.RawMessage) error {
	f, err := os.OpenFile(b.cacheFilePath, os.O_CREATE, 0644)
	if err != nil {
		return fmt.Errorf("touch cache file %q: %w", b.cacheFilePath, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close cache file %q: %w", b.cacheFilePath, err)
	}

	data, err := serialization.JSON.MarshalIndent(rules, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal rules: %w", err)
	}

	// Write to temp file first, then rename (atomic write)
	tmpFile := b.cacheFilePath + ".tmp"
	if err := os.WriteFile(tmpFile, data, 0644); err != nil {
		return fmt.Errorf("write temp file: %w", err)
	}

	if err := os.Rename(tmpFile, b.cacheFilePath); err != nil {
		os.Remove(tmpFile) // cleanup
		return fmt.Errorf("rename temp file: %w", err)
	}

	return nil
}

// loadFromFile reads rules from the JSON cache file.
func (b *RuleCacheBootstrapper) loadFromFile() (map[string]json.RawMessage, error) {
	data, err := os.ReadFile(b.cacheFilePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("cache file %q does not exist", b.cacheFilePath)
		}
		return nil, fmt.Errorf("read cache file: %w", err)
	}

	var rules map[string]json.RawMessage
	if err := serialization.JSON.Unmarshal(data, &rules); err != nil {
		return nil, fmt.Errorf("unmarshal cache file: %w", err)
	}

	if len(rules) == 0 {
		return nil, fmt.Errorf("cache file is empty")
	}

	return rules, nil
}
