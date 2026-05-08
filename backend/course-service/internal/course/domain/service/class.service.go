package service

import (
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
)

type (
	IClassDomainService interface {
		ValidateClassHasAvailableSlot(class entity.Class) bool

		ValidateNoScheduleConflict(
			newClassSchedule entity.Schedule,
			registeredClassSchedules []entity.Schedule,
		) bool
	}
)

type classDomainService struct {
}

func NewClassDomainService() IClassDomainService {
	return &classDomainService{}
}

// STC
func (s *classDomainService) ValidateClassHasAvailableSlot(class entity.Class) bool {
	// Note: Slot availability should be checked against registration_count table
	// in registration service instead of class_enrollment in course service
	// For now, return true as this logic has moved to registration service
	return true
}

func (s *classDomainService) ValidateNoScheduleConflict(
	newClassSchedule entity.Schedule,
	registeredClassSchedules []entity.Schedule,
) bool {
	if len(registeredClassSchedules) == 0 {
		return false
	}

	for _, registered := range registeredClassSchedules {
		// Bước 1: Kiểm tra cùng ngày trong tuần
		if !sameDayOfWeek(newClassSchedule.DayOfWeek, registered.DayOfWeek) {
			continue
		}

		// Bước 2: Kiểm tra khoảng thời gian có trùng không
		if timeSlotOverlap(newClassSchedule.PeriodStart, newClassSchedule.PeriodEnd, registered.PeriodStart, registered.PeriodEnd) {
			return false
		}
	}

	return true
}

func sameDayOfWeek(day1, day2 int16) bool {
	return day1 == day2
}

func timeSlotOverlap(leftPeriodStart, leftPeriodEnd, rightPeriodStart, rightPeriodEnd int16) bool {
	return leftPeriodEnd >= rightPeriodStart && rightPeriodEnd >= leftPeriodStart
}

// timeSlotOverlap kiểm tra xem hai khoảng thời gian có trùng nhau không
// TimeSlot format: "08:00-09:30", "09:30-11:00", etc.
// Trùng xảy ra khi:
// - start1 < end2 AND start2 < end1
// func timeSlotOverlap(slot1, slot2 string) bool {
// 	if slot1 == "" || slot2 == "" {
// 		return false
// 	}

// 	// Parse slot1
// 	start1, end1, err1 := parseTimeSlot(slot1)
// 	if err1 != nil {
// 		// Nếu không parse được, giả sử có xung đột (conservative approach)
// 		return true
// 	}

// 	// Parse slot2
// 	start2, end2, err2 := parseTimeSlot(slot2)
// 	if err2 != nil {
// 		return true
// 	}

// 	// Kiểm tra trùng lặp: start1 < end2 AND start2 < end1
// 	return start1 < end2 && start2 < end1
// }

// // parseTimeSlot parse time slot string "HH:MM-HH:MM" thành số phút từ đầu ngày
// // Ví dụ: "08:00-09:30" => (480, 570, nil)
// func parseTimeSlot(slot string) (start, end int, err error) {
// 	// Chia thành hai phần: start và end
// 	parts := strings.Split(slot, "-")
// 	if len(parts) != 2 {
// 		// Invalid format, return error
// 		return 0, 0, fmt.Errorf("invalid time slot format: %s", slot)
// 	}

// 	// Parse start time
// 	startStr := strings.TrimSpace(parts[0])
// 	startParts := strings.Split(startStr, ":")
// 	if len(startParts) != 2 {
// 		return 0, 0, fmt.Errorf("invalid start time format: %s", startStr)
// 	}

// 	var startHour, startMin int
// 	if _, err := fmt.Sscanf(startStr, "%d:%d", &startHour, &startMin); err != nil {
// 		return 0, 0, fmt.Errorf("failed to parse start time: %w", err)
// 	}
// 	start = startHour*60 + startMin

// 	// Parse end time
// 	endStr := strings.TrimSpace(parts[1])
// 	var endHour, endMin int
// 	if _, err := fmt.Sscanf(endStr, "%d:%d", &endHour, &endMin); err != nil {
// 		return 0, 0, fmt.Errorf("failed to parse end time: %w", err)
// 	}
// 	end = endHour*60 + endMin

// 	return start, end, nil
// }
