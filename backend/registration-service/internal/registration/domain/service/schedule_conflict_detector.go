package service

import (
	"fmt"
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
// - Các khoảng thời gian (TimeSlot) trùng nhau
func (d *scheduleConflictDetector) DetectConflict(newClass *course.Class, registeredClasses []*course.Class) bool {
	if newClass == nil || len(registeredClasses) == 0 {
		return false
	}

	for _, registered := range registeredClasses {
		if registered == nil {
			continue
		}

		// Bước 1: Kiểm tra cùng ngày trong tuần
		if !sameDayOfWeek(newClass.DayOfWeek, registered.DayOfWeek) {
			continue
		}

		// Bước 2: Kiểm tra khoảng thời gian có trùng không
		if timeSlotOverlap(newClass.TimeSlot, registered.TimeSlot) {
			return true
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

// timeSlotOverlap kiểm tra xem hai khoảng thời gian có trùng nhau không
// TimeSlot format: "08:00-09:30", "09:30-11:00", etc.
// Trùng xảy ra khi:
// - start1 < end2 AND start2 < end1
func timeSlotOverlap(slot1, slot2 string) bool {
	if slot1 == "" || slot2 == "" {
		return false
	}

	// Parse slot1
	start1, end1, err1 := parseTimeSlot(slot1)
	if err1 != nil {
		// Nếu không parse được, giả sử có xung đột (conservative approach)
		return true
	}

	// Parse slot2
	start2, end2, err2 := parseTimeSlot(slot2)
	if err2 != nil {
		return true
	}

	// Kiểm tra trùng lặp: start1 < end2 AND start2 < end1
	return start1 < end2 && start2 < end1
}

// parseTimeSlot parse time slot string "HH:MM-HH:MM" thành số phút từ đầu ngày
// Ví dụ: "08:00-09:30" => (480, 570, nil)
func parseTimeSlot(slot string) (start, end int, err error) {
	// Chia thành hai phần: start và end
	parts := strings.Split(slot, "-")
	if len(parts) != 2 {
		// Invalid format, return error
		return 0, 0, fmt.Errorf("invalid time slot format: %s", slot)
	}

	// Parse start time
	startStr := strings.TrimSpace(parts[0])
	startParts := strings.Split(startStr, ":")
	if len(startParts) != 2 {
		return 0, 0, fmt.Errorf("invalid start time format: %s", startStr)
	}

	var startHour, startMin int
	if _, err := fmt.Sscanf(startStr, "%d:%d", &startHour, &startMin); err != nil {
		return 0, 0, fmt.Errorf("failed to parse start time: %w", err)
	}
	start = startHour*60 + startMin

	// Parse end time
	endStr := strings.TrimSpace(parts[1])
	var endHour, endMin int
	if _, err := fmt.Sscanf(endStr, "%d:%d", &endHour, &endMin); err != nil {
		return 0, 0, fmt.Errorf("failed to parse end time: %w", err)
	}
	end = endHour*60 + endMin

	return start, end, nil
}
