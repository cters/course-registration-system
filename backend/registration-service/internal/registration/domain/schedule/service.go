package schedule

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
)

// ============================================================================
// Schedule Conflict Service - Application Service for Conflict Detection
// ============================================================================
//
// RESPONSIBILITIES:
// 1. Fetch schedules from Course Service via gRPC
// 2. Convert proto schedules to domain bitsets
// 3. Cache bitsets for performance
// 4. Delegate conflict detection to pure domain policy
//
// ARCHITECTURE:
// This service bridges infrastructure (gRPC, cache) with domain logic (policy).
// All actual conflict logic is in ScheduleConflictPolicy (pure functions).

// ScheduleProvider defines the interface for fetching schedules
// This abstraction allows for easy testing and dependency injection
type ScheduleProvider interface {
	GetSchedulesByClassIDs(ctx context.Context, classIDs []int32) ([]*course.Schedule, error)
}

// CourseServiceAdapter adapts the gRPC CourseServiceClient to ScheduleProvider
type CourseServiceAdapter struct {
	client course.CourseServiceClient
}

// NewCourseServiceAdapter creates a new adapter
func NewCourseServiceAdapter(client course.CourseServiceClient) *CourseServiceAdapter {
	return &CourseServiceAdapter{client: client}
}

// GetSchedulesByClassIDs fetches schedules from Course Service via gRPC
func (a *CourseServiceAdapter) GetSchedulesByClassIDs(ctx context.Context, classIDs []int32) ([]*course.Schedule, error) {
	if len(classIDs) == 0 {
		return nil, nil
	}

	resp, err := a.client.GetSchedulesByClassIDs(ctx, &course.GetSchedulesByClassIDsRequest{
		ClassIDs: classIDs,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get schedules from course service: %w", err)
	}

	return resp.GetSchedules(), nil
}

// ============================================================================
// Schedule Conflict Service
// ============================================================================

// ConflictService provides high-performance schedule conflict detection
type ConflictService struct {
	provider ScheduleProvider
	cache    *ScheduleCache
}

// NewConflictService creates a new conflict service
func NewConflictService(provider ScheduleProvider, cache *ScheduleCache) *ConflictService {
	return &ConflictService{
		provider: provider,
		cache:    cache,
	}
}

// ConflictCheckRequest encapsulates input for conflict detection
type ConflictCheckRequest struct {
	// CandidateClassIDs are the classes the student wants to register
	CandidateClassIDs []int32

	// ExistingClassIDs are the classes the student is already registered in
	ExistingClassIDs []int32

	// ClassIDBeingChanged is set when doing a class swap (old class to exclude)
	// This is used to avoid detecting conflict with the class being replaced
	ClassIDBeingChanged int32
}

// ConflictCheckResult contains the result of conflict detection
type ConflictCheckResult struct {
	// HasConflict indicates whether any conflict was found
	HasConflict bool

	// ConflictDetails provides information about the first conflict found (if any)
	ConflictDetails *ConflictDetail

	// ProcessedClassIDs lists all classes that were checked
	ProcessedClassIDs []int32
}

// CheckConflict detects schedule conflicts for registration
// This is the main entry point for conflict detection
func (s *ConflictService) CheckConflict(ctx context.Context, req ConflictCheckRequest) (*ConflictCheckResult, error) {
	// Collect all class IDs we need
	allClassIDs := make([]int32, 0, len(req.CandidateClassIDs)+len(req.ExistingClassIDs))
	allClassIDs = append(allClassIDs, req.CandidateClassIDs...)
	allClassIDs = append(allClassIDs, req.ExistingClassIDs...)

	if len(allClassIDs) == 0 {
		return &ConflictCheckResult{HasConflict: false}, nil
	}

	// Load bitsets (from cache or gRPC)
	bitsets, err := s.loadBitsets(ctx, allClassIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to load schedule bitsets: %w", err)
	}

	// Build lists of existing and candidate bitsets
	var existingBitsets []*ScheduleBitset
	for _, classID := range req.ExistingClassIDs {
		if classID == req.ClassIDBeingChanged {
			continue // Skip the class being replaced
		}
		if bitset, ok := bitsets[classID]; ok {
			existingBitsets = append(existingBitsets, bitset)
		}
	}

	var candidateBitsets []*ScheduleBitset
	for _, classID := range req.CandidateClassIDs {
		if bitset, ok := bitsets[classID]; ok {
			candidateBitsets = append(candidateBitsets, bitset)
		}
	}

	// Build policy using builder pattern
	var excludeClassID *int32
	if req.ClassIDBeingChanged != 0 {
		excludeClassID = &req.ClassIDBeingChanged
	}

	policy := NewScheduleConflictPolicy().
		WithExistingSchedules(existingBitsets).
		WithCandidateSchedules(candidateBitsets)

	if excludeClassID != nil {
		policy.WithExcludeClassID(*excludeClassID)
	}

	// Check for conflicts
	if policy.HasConflict() {
		detail := policy.GetConflictDetail()
		return &ConflictCheckResult{
			HasConflict:       true,
			ConflictDetails:   detail,
			ProcessedClassIDs: allClassIDs,
		}, nil
	}

	return &ConflictCheckResult{
		HasConflict:       false,
		ProcessedClassIDs: allClassIDs,
	}, nil
}

// loadBitsets loads schedule bitsets from cache or fetches from gRPC
func (s *ConflictService) loadBitsets(ctx context.Context, classIDs []int32) (map[int32]*ScheduleBitset, error) {
	// Try cache first
	cached, missing := s.cache.GetMulti(ctx, classIDs)

	if len(missing) == 0 {
		return cached, nil
	}

	// Fetch missing schedules from gRPC
	schedules, err := s.provider.GetSchedulesByClassIDs(ctx, missing)
	if err != nil {
		return nil, err
	}

	// Group schedules by class ID
	schedulesByClass := make(map[int32][]*course.Schedule)
	for _, sched := range schedules {
		schedulesByClass[sched.ClassID] = append(schedulesByClass[sched.ClassID], sched)
	}

	// Convert to bitsets
	newBitsets := make(map[int32]*ScheduleBitset)
	for classID, scheds := range schedulesByClass {
		bitset := protoSchedulesToBitset(classID, scheds)
		newBitsets[classID] = bitset
	}

	// Also create empty bitsets for classes with no schedules
	for _, classID := range missing {
		if _, exists := newBitsets[classID]; !exists {
			newBitsets[classID] = NewScheduleBitset(classID)
		}
	}

	// Cache the new bitsets
	s.cache.SetMulti(ctx, newBitsets)

	// Merge cached and new bitsets
	for k, v := range newBitsets {
		cached[k] = v
	}

	return cached, nil
}

// protoSchedulesToBitset converts proto schedules to a ScheduleBitset
func protoSchedulesToBitset(classID int32, schedules []*course.Schedule) *ScheduleBitset {
	bitset := NewScheduleBitset(classID)

	for _, sched := range schedules {
		// Set day+period range
		bitset.SetPeriodRange(int(sched.DayOfWeek), int(sched.PeriodStart), int(sched.PeriodEnd))
		// Set weeks directly from bitmask - O(1), no parsing overhead
		if sched.GetScheduleWeeks() != nil {
			bitset.SetWeeksMask(sched.GetScheduleWeeks().WeeksMask)
		}
	}

	return bitset
}

// ============================================================================
// Factory Functions
// ============================================================================

// NewConflictServiceWithGRPC creates a ConflictService with gRPC provider and Redis cache
// redisClient can be *redis.Client from go-redis/v9
func NewConflictServiceWithGRPC(
	courseClient course.CourseServiceClient,
	redisClient *redis.Client,
) *ConflictService {
	adapter := NewCourseServiceAdapter(courseClient)

	config := DefaultCacheConfig()
	var cacheClient RedisClient
	if redisClient != nil {
		cacheClient = NewGoRedisClientAdapter(redisClient)
	} else {
		config.EnableL2 = false
	}

	cache := NewScheduleCache(config, cacheClient)

	return NewConflictService(adapter, cache)
}

// NewConflictServiceL1Only creates a ConflictService with only L1 cache (no Redis)
func NewConflictServiceL1Only(courseClient course.CourseServiceClient) *ConflictService {
	adapter := NewCourseServiceAdapter(courseClient)

	config := DefaultCacheConfig()
	config.EnableL2 = false

	cache := NewScheduleCache(config, nil)

	return NewConflictService(adapter, cache)
}
