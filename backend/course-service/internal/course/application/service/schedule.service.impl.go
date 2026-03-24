package service

import (
	"bytes"
	"context"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg"
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
	repo "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/cache"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/client"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/serialization"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/proto/gen/registration"
	"go.uber.org/zap"
	"golang.org/x/sync/singleflight"
)

// Pre-allocate sentinel bytes to avoid string conversion on every cache comparison
var notFoundSentinelBytesSchedule = []byte(cache.NotFoundSentinel)

type sScheduleService struct {
	config             setting.Config
	scheduleRepo       repo.ScheduleRepository
	registrationClient client.IRegistrationClient
	logger             *zap.Logger
	redisClient        *redis.Client
	singleflight       singleflight.Group
	cacheExecutor      *cache.AsyncCacheExecutor
}

// GetSchedulesBySemesterID implements [IScheduleService].
func (s *sScheduleService) GetSchedulesByStudentIdAndPeriodId(ctx context.Context, studentID string, periodID int32) (output *dto.GetSchedulesRes, err error) {
	req := &registration.GetClassIDsByPeriodIDRequest{
		StudentID: studentID,
		PeriodID:  periodID,
	}

	resp, err := s.registrationClient.GetClassIDsByPeriodID(ctx, req)
	if err != nil {
		s.logger.Error("Failed to get class IDs by period ID", zap.Error(err))
		return nil, err
	}

	classIDs := make([]int32, 0, len(resp.ClassIDs))
	for _, id := range resp.ClassIDs {
		classIDs = append(classIDs, id)
	}

	timeout := time.Duration(s.config.DBQueryTimeout) * time.Second
	if timeout == 0 {
		timeout = 5 * time.Second
	}
	dbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer cancel()
	result, err := s.scheduleRepo.GetSchedulesByClassIDs(dbCtx, classIDs)
	if err != nil {
		s.logger.Error("Failed to get schedules by class IDs", zap.Error(err))
		return nil, err
	}

	output = &dto.GetSchedulesRes{
		Schedules: make([]dto.GetScheduleRes, 0, len(*result)),
	}
	for _, sched := range *result {
		output.Schedules = append(output.Schedules, dto.GetScheduleRes{
			ScheduleID:   sched.ScheduleID,
			ClassID:      sched.ClassID,
			SubjectID:    sched.SubjectID,
			SubjectTitle: sched.SubjectTitle,
			ClassGroup:   sched.ClassGroup,
			DayOfWeek:    sched.DayOfWeek,
			PeriodStart:  sched.PeriodStart,
			PeriodEnd:    sched.PeriodEnd,
			RoomID:       sched.RoomID,
			RoomName:     sched.RoomName,
			RoomBuilding: sched.RoomBuilding,
			Campus:       sched.Campus,
			Weeks:        sched.Weeks,
			WeeksMask:    sched.WeeksMask,
		})
	}
	return output, nil
}

// GetScheduleByClassIDs implements [IScheduleService].
func (s *sScheduleService) GetSchedulesByClassIDs(ctx context.Context, classIDs []int32) (output *dto.GetSchedulesRes, err error) {
	cacheKey := cache.BuildSchedulesByClassesKey(classIDs)

	cachedData, err := s.redisClient.Get(ctx, cacheKey).Bytes()
	if err == nil {
		if bytes.Equal(cachedData, notFoundSentinelBytesSchedule) {
			return &dto.GetSchedulesRes{
				Schedules: make([]dto.GetScheduleRes, 0),
			}, nil
		}

		// PERF: Use jsoniter decoder with bytes reader (faster than Unmarshal)
		var cacheModels []cache.CacheableScheduleSummary
		decoder := serialization.JSON.NewDecoder(bytes.NewReader(cachedData))
		if decodeErr := decoder.Decode(&cacheModels); decodeErr == nil {
			schedules := make([]dto.GetScheduleRes, len(cacheModels))
			for i, model := range cacheModels {
				schedules[i] = *cache.MapScheduleSummaryToScheduleRes(&model)
			}
			return &dto.GetSchedulesRes{
				Schedules: schedules,
			}, nil
		}
		s.logger.Warn("Failed to unmarshal cached schedule data")
		_ = s.redisClient.Del(ctx, cacheKey).Err()
	} else if err != redis.Nil {
		s.logger.Error("Redis error", zap.Error(err))
	}

	// PERF: Use singleflight to prevent cache stampede on concurrent cache misses
	result, err, _ := s.singleflight.Do(cacheKey, func() (interface{}, error) {
		defer func() {
			if r := recover(); r != nil {
				s.logger.Error("panic in singleflight GetSchedulesByClassIDs", zap.Any("panic", r))
			}
		}()

		timeout := time.Duration(s.config.DBQueryTimeout) * time.Second
		if timeout == 0 {
			timeout = 5 * time.Second
		}
		dbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
		defer cancel()

		result, err := s.scheduleRepo.GetSchedulesByClassIDs(dbCtx, classIDs)
		if err != nil {
			s.logger.Error("Failed to get schedules by class IDs", zap.Error(err))
			return nil, err
		}

		if result == nil {
			empty := make([]entity.Schedule, 0)
			result = &empty
		}

		if len(*result) == 0 {
			s.cacheExecutor.Do(ctx, func(asyncCtx context.Context) error {
				_ = s.redisClient.Set(asyncCtx, cacheKey, notFoundSentinelBytesSchedule, cache.AddJitter(cache.NotFoundTTL)).Err()
				return nil
			})
			return &dto.GetSchedulesRes{
				Schedules: make([]dto.GetScheduleRes, 0),
			}, nil
		}

		output := &dto.GetSchedulesRes{
			Schedules: make([]dto.GetScheduleRes, 0, len(*result)),
		}
		cacheModels := make([]cache.CacheableScheduleSummary, 0, len(*result))

		for _, sched := range *result {
			schedRes := dto.GetScheduleRes{
				ScheduleID:   sched.ScheduleID,
				ClassID:      sched.ClassID,
				SubjectID:    sched.SubjectID,
				SubjectTitle: sched.SubjectTitle,
				ClassGroup:   sched.ClassGroup,
				DayOfWeek:    sched.DayOfWeek,
				PeriodStart:  sched.PeriodStart,
				PeriodEnd:    sched.PeriodEnd,
				RoomID:       sched.RoomID,
				RoomName:     sched.RoomName,
				RoomBuilding: sched.RoomBuilding,
				Campus:       sched.Campus,
				Weeks:        sched.Weeks,
				WeeksMask:    sched.WeeksMask,
			}
			output.Schedules = append(output.Schedules, schedRes)

			// Also build cache model
			cacheModels = append(cacheModels, *cache.MapScheduleToScheduleSummary(&schedRes))
		}

		// PERF: Use buffer pool to reduce allocation pressure
		buf := cache.AcquireBuffer()
		defer cache.ReleaseBuffer(buf)

		// PERF: jsoniter Marshal with buffer (2-3x faster than encoding/json)
		encoder := serialization.JSON.NewEncoder(buf)
		if err := encoder.Encode(cacheModels); err != nil {
			s.logger.Error("Failed to marshal schedules for cache", zap.Error(err))
			return output, nil
		}

		// PERF: Copy buffer data before async write (bytes.Buffer can be reused after release)
		cachedBytes := make([]byte, buf.Len())
		copy(cachedBytes, buf.Bytes())

		// Use async executor to avoid blocking on cache write
		s.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
			if err := s.redisClient.Set(ctxAsync, cacheKey, cachedBytes, cache.AddJitter(cache.ScheduleListTTL)).Err(); err != nil {
				cache.LogCacheError(s.logger, "set_schedules_by_classes", err)
			}
			return nil
		})

		return output, nil
	})

	if err != nil {
		s.logger.Error("Failed to get schedules", zap.Error(err))
		return nil, err
	}

	out, ok := result.(*dto.GetSchedulesRes)
	if !ok {
		return nil, nil
	}

	return out, nil
}

func ScheduleServiceImpl(
	scheduleRepo repo.ScheduleRepository,
	config setting.Config,
	registrationClient client.IRegistrationClient,
	logger *zap.Logger,
	redisClient *redis.Client,
	cacheExecutor *cache.AsyncCacheExecutor,
) IScheduleService {
	return &sScheduleService{
		scheduleRepo:       scheduleRepo,
		config:             config,
		registrationClient: registrationClient,
		logger:             logger,
		redisClient:        redisClient,
		cacheExecutor:      cacheExecutor,
	}
}
