package service

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
)

// CacheService handles caching for frequently accessed data
type CacheService interface {
	// GetClassFact retrieves class fact from cache or fetches from course service
	// Returns cached value if exists, otherwise fetches from course service and caches it
	// TTL: 1 hour for class fact (changes rarely)
	GetClassFact(ctx context.Context, classID int32) (*course.GetClassFactResponse, error)

	// InvalidateClassFact removes class fact from cache
	InvalidateClassFact(ctx context.Context, classID int32) error

	// GetPeriodInfo retrieves period info from cache or fetches from repository
	// Returns cached value if exists, otherwise fetches from repository and caches it
	// TTL: 24 hours for period info (changes once per period)
	GetPeriodInfo(ctx context.Context, periodID int32) (*entity.RegistrationPeriods, error)

	GetRegistrationPeriodById(ctx context.Context, periodID int32) (*dto.RegistrationPeriodsRes, error)

	// InvalidatePeriodInfo removes period info from cache
	InvalidatePeriodInfo(ctx context.Context, periodID int32) error

	// GetRegistrationPeriods retrieves cached DTOs of all registration periods
	// Caches immutable DTOs directly, avoiding per-request allocations on cache hit
	// TTL: 24 hours (changes rarely)
	GetRegistrationPeriods(ctx context.Context) ([]*dto.RegistrationPeriodsRes, error)

	// InvalidateRegistrationPeriods removes registration periods list from cache
	InvalidateRegistrationPeriods(ctx context.Context) error

	// GetSemesterInfo retrieves semester info from cache or fetches from repository
	// Returns cached value if exists, otherwise fetches from repository and caches it
	// TTL: 24 hours for semester info (static data, rarely changes)
	GetSemesterInfo(ctx context.Context, semesterID int32) (*entity.Semester, error)

	// InvalidateSemesterInfo removes semester info from cache
	InvalidateSemesterInfo(ctx context.Context, semesterID int32) error

	// ReserveSlot decrements the available slots for a class in Redis
	// Returns nil if successful, error if full or failed
	ReserveSlot(ctx context.Context, classID int32, capacity int32) error

	// ReleaseSlot increments the available slots for a class in Redis (compensation)
	ReleaseSlot(ctx context.Context, classID int32) error
}
