package provider

import (
	"context"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/port"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/schedule"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/cache"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
)

type ScheduleProvider struct {
	client course.CourseServiceClient
	cache  *cache.ScheduleCache
}

func NewScheduleProvider(client course.CourseServiceClient, cache *cache.ScheduleCache) port.ScheduleBitsetProvider {
	return &ScheduleProvider{
		client: client,
		cache:  cache,
	}
}

func (p *ScheduleProvider) GetBitSetByClassIDs(ctx context.Context, classIDs []int32) (map[int32]*schedule.ScheduleBitset, error) {
	// 1. Thử lấy từ Cache
	cached, missing := p.cache.GetMulti(ctx, classIDs)
	if len(missing) == 0 {
		return cached, nil
	}

	// 2. Gọi gRPC lấy những thằng bị thiếu
	resp, err := p.client.GetSchedulesByClassIDs(ctx, &course.GetSchedulesByClassIDsRequest{
		ClassIDs: missing,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get schedules from course service: %w", err)
	}

	// 3. Gom nhóm theo ClassID
	schedulesByClass := make(map[int32][]*course.Schedule)
	for _, sched := range resp.GetSchedules() {
		schedulesByClass[sched.ClassID] = append(schedulesByClass[sched.ClassID], sched)
	}

	// 4. CHUYỂN ĐỔI PROTOBUF THÀNH PURE DOMAIN OBJECT
	newBitsets := make(map[int32]*schedule.ScheduleBitset)
	for classID, scheds := range schedulesByClass {
		newBitsets[classID] = p.protoSchedulesToBitset(classID, scheds)
	}

	// Đảm bảo tạo bitset rỗng cho các class không có lịch
	for _, classID := range missing {
		if _, exists := newBitsets[classID]; !exists {
			newBitsets[classID] = schedule.NewScheduleBitset(classID)
		}
	}

	// 5. Lưu Cache
	p.cache.SetMulti(ctx, newBitsets)

	// 6. Merge kết quả
	for k, v := range newBitsets {
		cached[k] = v
	}

	return cached, nil
}

// Hàm này chứa logic dính chặt vào gRPC, nên để ở Infrastructure là ĐÚNG NHẤT
func (p *ScheduleProvider) protoSchedulesToBitset(classID int32, schedules []*course.Schedule) *schedule.ScheduleBitset {
	bitset := schedule.NewScheduleBitset(classID)
	for _, sched := range schedules {
		bitset.SetPeriodRange(int(sched.DayOfWeek), int(sched.PeriodStart), int(sched.PeriodEnd))
		if sched.GetScheduleWeeks() != nil {
			bitset.SetWeeksMask(sched.GetScheduleWeeks().WeeksMask)
		}
	}
	return bitset
}