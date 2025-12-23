package service

import (
	"strings"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
)

// ScheduleConflictDetector là một helper service để phát hiện xung đột lịch học
// giữa các lớp học
type ScheduleConflictDetector interface {
	// DetectConflict kiểm tra xem newClass có xung đột với bất kỳ class nào trong registeredClasses không
	DetectConflict(newClass *course.Class, registeredClasses []*course.Class) bool
}

type scheduleConflictDetector struct{}

// NewScheduleConflictDetector tạo một schedule conflict detector mới
func NewScheduleConflictDetector() ScheduleConflictDetector {
	return &scheduleConflictDetector{}
}

// DetectConflict kiểm tra xung đột giữa newClass và các registeredClasses
// Xung đột xảy ra khi:
// - Cùng một ngày trong tuần (DayOfWeek)
// - Các khoảng thời gian (PeriodStart, PeriodEnd) trùng nhau
func (d *scheduleConflictDetector) DetectConflict(newClass *course.Class, registeredClasses []*course.Class) bool {
	if newClass == nil || len(registeredClasses) == 0 {
		return false
	}

	// Nếu newClass không có schedules, không có xung đột
	if len(newClass.Schedules) == 0 {
		return false
	}

	for _, registered := range registeredClasses {
		if registered == nil || len(registered.Schedules) == 0 {
			continue
		}

		// Kiểm tra xung đột giữa tất cả schedule của newClass và registered class
		if hasScheduleConflict(newClass.Schedules, registered.Schedules) {
			return true
		}
	}

	return false
}

// hasScheduleConflict kiểm tra xem hai slice của schedules có xung đột không
func hasScheduleConflict(schedules1 []*course.Schedule, schedules2 []*course.Schedule) bool {
	for _, sched1 := range schedules1 {
		for _, sched2 := range schedules2 {
			// Cùng ngày trong tuần
			if sched1.DayOfWeek != sched2.DayOfWeek {
				continue
			}

			// Kiểm tra khoảng thời gian trùng: start1 < end2 AND start2 < end1
			if sched1.PeriodStart < sched2.PeriodEnd && sched2.PeriodStart < sched1.PeriodEnd {
				return true
			}
		}
	}
	return false
}


// sameDayOfWeek kiểm tra xem hai lớp có cùng ngày trong tuần không
// Nếu một trong hai để trống hoặc "Any", coi như không xung đột
func sameDayOfWeek(day1, day2 string) bool {
	if day1 == "" || day2 == "" {
		return false
	}

	// Chuẩn hóa (loại bỏ khoảng trắng, chuyển thành chữ thường)
	day1 = strings.TrimSpace(strings.ToLower(day1))
	day2 = strings.TrimSpace(strings.ToLower(day2))

	// Nếu là "any", coi như có thể xảy ra xung đột
	if day1 == "any" || day2 == "any" {
		return true
	}

	return day1 == day2
}
