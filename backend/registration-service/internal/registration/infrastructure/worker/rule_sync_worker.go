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

type RuleSyncWorker struct {
	decisionClient decision.DecisionServiceClient
	ruleCache      port.RuleCache
	logger         *zap.Logger
	interval       time.Duration
	currentVersion string // tracks version for conditional fetch
	cacheFilePath  string // path to JSON cache file for persistence
}

type RuleSyncConfig struct {
	Interval      time.Duration
	CacheFilePath string
}

func DefaultRuleSyncConfig() RuleSyncConfig {
	return RuleSyncConfig{
		Interval:      10 * time.Minute,
		CacheFilePath: defaultCacheFilePath,
	}
}

func NewRuleSyncWorker(
	decisionClient decision.DecisionServiceClient,
	ruleCache port.RuleCache,
	logger *zap.Logger,
	cfg RuleSyncConfig,
) *RuleSyncWorker {
	if cfg.Interval <= 0 {
		cfg.Interval = DefaultRuleSyncConfig().Interval
	}
	if cfg.CacheFilePath == "" {
		cfg.CacheFilePath = defaultCacheFilePath
	}

	return &RuleSyncWorker{
		decisionClient: decisionClient,
		ruleCache:      ruleCache,
		logger:         logger.Named("rule-sync"),
		interval:       cfg.Interval,
		cacheFilePath:  cfg.CacheFilePath,
	}
}

func (w *RuleSyncWorker) Start(ctx context.Context) {
	w.logger.Info("Rule sync worker starting",
		zap.Duration("interval", w.interval),
	)

	// Initial sync on startup
	w.sync(ctx)

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.logger.Info("Rule sync worker stopped")
			return
		case <-ticker.C:
			w.sync(ctx)
		}
	}
}

// sync fetches the latest rule snapshot from Decision Service and updates the cache.
func (w *RuleSyncWorker) sync(ctx context.Context) {
	syncCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	resp, err := w.decisionClient.GetRuleSnapshot(syncCtx, &decision.GetRuleSnapshotRequest{
		CurrentVersion:  w.currentVersion,
		IncludePayloads: true,
	})
	if err != nil {
		w.logger.Error("Failed to fetch rule snapshot from Decision Service",
			zap.String("current_version", w.currentVersion),
			zap.Error(err),
		)
		// Keep previous cache untouched — graceful degradation
		return
	}

	// Not modified — cache is still fresh
	if !resp.IsModified && w.currentVersion != "" {
		w.logger.Debug("Rule snapshot not modified, skipping update",
			zap.String("version", w.currentVersion),
		)
		return
	}

	compiledDecisions := resp.GetCompiledDecisions()
	if compiledDecisions == nil {
		w.logger.Warn("Rule snapshot has no compiled decisions",
			zap.String("version", resp.Version),
		)
		return
	}

	// Validate each payload is valid JSON and build the new cache map
	newItems := make(map[string]json.RawMessage, len(compiledDecisions))
	invalidCount := 0

	for name, payload := range compiledDecisions {
		if !json.Valid(payload) {
			w.logger.Warn("Invalid JSON payload in rule snapshot, skipping",
				zap.String("decision_name", name),
				zap.Int("payload_size", len(payload)),
			)
			invalidCount++
			continue
		}
		newItems[name] = json.RawMessage(payload)
	}

	if invalidCount > 0 {
		w.logger.Warn("Some decision payloads had invalid JSON",
			zap.Int("invalid_count", invalidCount),
			zap.Int("valid_count", len(newItems)),
		)
	}

	// Atomically replace the entire cache
	w.ruleCache.ReplaceAll(newItems)
	w.ruleCache.MarkLoaded()
	w.currentVersion = resp.Version

	w.logger.Info("Rule cache updated successfully",
		zap.String("version", resp.Version),
		zap.String("checksum", resp.Checksum),
		zap.Int("rule_count", len(newItems)),
	)

	// Persist to JSON file (best effort)
	if err := w.saveToFile(newItems); err != nil {
		w.logger.Warn("Failed to persist rules to JSON file after sync",
			zap.String("file", w.cacheFilePath),
			zap.Error(err),
		)
	} else {
		w.logger.Debug("Rules persisted to JSON file after sync",
			zap.String("file", w.cacheFilePath),
			zap.Int("rule_count", len(newItems)),
		)
	}
}

// saveToFile persists rules to a JSON file. Creates the directory if needed.
func (w *RuleSyncWorker) saveToFile(rules map[string]json.RawMessage) error {
	f, err := os.OpenFile(w.cacheFilePath, os.O_CREATE, 0644)
	if err != nil {
		return fmt.Errorf("touch cache file %q: %w", w.cacheFilePath, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close cache file %q: %w", w.cacheFilePath, err)
	}

	data, err := serialization.JSON.MarshalIndent(rules, "", "  ")
	if err != nil {
		return err
	}

	tmpFile := w.cacheFilePath + ".tmp"
	if err := os.WriteFile(tmpFile, data, 0644); err != nil {
		return err
	}

	if err := os.Rename(tmpFile, w.cacheFilePath); err != nil {
		os.Remove(tmpFile)
		return err
	}

	return nil
}

func (w *RuleSyncWorker) ForceSync(ctx context.Context) {
	w.logger.Info("Force sync triggered")
	w.sync(ctx)
}
