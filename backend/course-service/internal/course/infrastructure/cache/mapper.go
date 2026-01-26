package cache

import (
	appdto "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/application/service/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
)

// MapFullCourseInfoToCacheModel converts DTO to cache model (denormalized for Redis)
func MapFullCourseInfoToCacheModel(dto *appdto.FullCourseInfo) *CacheableFullCourseInfo {
	return &CacheableFullCourseInfo{
		CourseID:                              dto.CourseID,
		SubjectID:                             dto.SubjectID,
		SemesterID:                        dto.SemesterID,
		SubjectTitle:                          dto.SubjectTitle,
		SubjectCredit:                         dto.SubjectCredit,
		SubjectGraduationType:                 dto.SubjectGraduationType,
		SubjectRequiredAccumulatedCreditRatio: dto.SubjectRequiredAccumulatedCreditRatio,
		SubjectForeignLanguageRequired:        dto.SubjectForeignLanguageRequired,
		SubjectNote:                           dto.SubjectNote,
		SubjectLevel:                          dto.SubjectLevel,
	}
}

// MapCacheModelToFullCourseInfo converts cache model back to DTO for client response
func MapCacheModelToFullCourseInfo(model *CacheableFullCourseInfo) *appdto.FullCourseInfo {
	return &appdto.FullCourseInfo{
		CourseID:                              model.CourseID,
		SubjectID:                             model.SubjectID,
		SemesterID:                        model.SemesterID,
		SubjectTitle:                          model.SubjectTitle,
		SubjectCredit:                         model.SubjectCredit,
		SubjectGraduationType:                 model.SubjectGraduationType,
		SubjectRequiredAccumulatedCreditRatio: model.SubjectRequiredAccumulatedCreditRatio,
		SubjectForeignLanguageRequired:        model.SubjectForeignLanguageRequired,
		SubjectNote:                           model.SubjectNote,
		SubjectLevel:                          model.SubjectLevel,
	}
}

// MapCourseToCacheSummary converts DTO to lightweight cache model
func MapCourseToCacheSummary(course *appdto.Course, subjectTitle string) *CacheableCourseSummary {
	return &CacheableCourseSummary{
		CourseID:          course.CourseID,
		SubjectID:         course.SubjectID,
		SemesterID:    course.SemesterID,
		SubjectTitle:      subjectTitle,
	}
}

func MapSearchCourseToCacheSummary(course *appdto.SearchCoursesBySubjectCodeAppDTO) *CacheableSearchCourse {
	return &CacheableSearchCourse{
		CourseID:      course.CourseID,
		SubjectID:     course.SubjectID,
		SemesterID: course.SemesterID,
		SubjectTitle:  course.SubjectTitle,
		SubjectCredit: course.SubjectCredit,
	}
}

func MapCacheSearchCourseToDTO(model *CacheableSearchCourse) *appdto.SearchCoursesBySubjectCodeAppDTO {
	return &appdto.SearchCoursesBySubjectCodeAppDTO{
		CourseID:      model.CourseID,
		SubjectID:     model.SubjectID,
		SemesterID: model.SemesterID,
		SubjectTitle:  model.SubjectTitle,
		SubjectCredit: model.SubjectCredit,
	}
}

// MapCacheSummaryToCourse converts cache model back to DTO
func MapCacheSummaryToCourse(model *CacheableCourseSummary) *appdto.Course {
	return &appdto.Course{
		CourseID:          model.CourseID,
		SubjectID:         model.SubjectID,
		SemesterID:    model.SemesterID,
	}
}

// MapSubjectToCacheSummary converts subject DTO to cache model
func MapSubjectToCacheSummary(subject *appdto.Subject) *CacheableSubjectSummary {
	return &CacheableSubjectSummary{
		SubjectID:     subject.SubjectID,
		SubjectTitle:  subject.SubjectTitle,
		SubjectCredit: subject.SubjectCredit,
		SubjectNote:   subject.SubjectNote,
	}
}

// MapCacheSummaryToSubject converts cache model back to subject DTO
func MapCacheSummaryToSubject(model *CacheableSubjectSummary) *appdto.Subject {
	return &appdto.Subject{
		SubjectID:     model.SubjectID,
		SubjectTitle:  model.SubjectTitle,
		SubjectCredit: model.SubjectCredit,
		SubjectNote:   model.SubjectNote,
	}
}

// MapClassToClassSummary converts HTTP DTO to cache model for class list
func MapClassToClassSummary(class *dto.GetClassRes) *CacheableClassSummary {
	return &CacheableClassSummary{
		ClassID:              class.ClassID,
		GroupClass:           class.GroupClass,
		Language:             class.Language,
		TheoryLecturer:       class.TheoryLecturer,
		PracticeLecturer:     class.PracticeLecturer,
		TheoryCapacity:       class.TheoryCapacity,
		PracticeCapacity:     class.PracticeCapacity,
		TheoryInstructorID:   class.TheoryInstructorID,
		PracticeInstructorID: class.PracticeInstructorID,
	}
}

// MapClassSummaryToClassRes converts cache model back to HTTP DTO for class list
func MapClassSummaryToClassRes(summary *CacheableClassSummary, schedules []dto.GetScheduleRes) *dto.GetClassRes {
	return &dto.GetClassRes{
		ClassID:              summary.ClassID,
		GroupClass:           summary.GroupClass,
		Language:             summary.Language,
		TheoryLecturer:       summary.TheoryLecturer,
		PracticeLecturer:     summary.PracticeLecturer,
		TheoryCapacity:       summary.TheoryCapacity,
		PracticeCapacity:     summary.PracticeCapacity,
		TheoryInstructorID:   summary.TheoryInstructorID,
		PracticeInstructorID: summary.PracticeInstructorID,
		Schedules:            schedules,
	}
}

// MapScheduleToScheduleSummary converts HTTP DTO to cache model for schedule list
func MapScheduleToScheduleSummary(schedule *dto.GetScheduleRes) *CacheableScheduleSummary {
	return &CacheableScheduleSummary{
		ScheduleID:   schedule.ScheduleID,
		ClassID:      schedule.ClassID,
		SubjectID:    schedule.SubjectID,
		SubjectTitle: schedule.SubjectTitle,
		ClassGroup:   schedule.ClassGroup,
		DayOfWeek:    schedule.DayOfWeek,
		PeriodStart:  schedule.PeriodStart,
		PeriodEnd:    schedule.PeriodEnd,
		RoomID:       schedule.RoomID,
		RoomName:     schedule.RoomName,
		RoomBuilding: schedule.RoomBuilding,
		Campus:       schedule.Campus,
		Weeks: 			schedule.Weeks,
		WeeksMask:   schedule.WeeksMask,
	}
}

// MapScheduleSummaryToScheduleRes converts cache model back to HTTP DTO for schedule list
func MapScheduleSummaryToScheduleRes(summary *CacheableScheduleSummary) *dto.GetScheduleRes {
	return &dto.GetScheduleRes{
		ScheduleID:   summary.ScheduleID,
		ClassID:      summary.ClassID,
		SubjectID:    summary.SubjectID,
		SubjectTitle: summary.SubjectTitle,
		ClassGroup:   summary.ClassGroup,
		DayOfWeek:    summary.DayOfWeek,
		PeriodStart:  summary.PeriodStart,
		PeriodEnd:    summary.PeriodEnd,
		RoomID:       summary.RoomID,
		RoomName:     summary.RoomName,
		RoomBuilding: summary.RoomBuilding,
		Campus:       summary.Campus,
		Weeks:        summary.Weeks,
		WeeksMask:   summary.WeeksMask,
	}
}

// MapCacheableClassWithSchedulesToClassRes converts cache model to DTO (cache hit path)
func MapCacheableClassWithSchedulesToClassRes(cached *CacheableClassWithSchedules) (*dto.GetClassRes, error) {
    // Handle time parsing with error checking
    // createdAt, err := time.Parse(time.RFC3339, cached.CreatedAt)
    // if err != nil {
    //     return nil, fmt.Errorf("parse CreatedAt: %w", err)
    // }
    
    // updatedAt, err := time.Parse(time.RFC3339, cached.UpdatedAt)
    // if err != nil {
    //     return nil, fmt.Errorf("parse UpdatedAt: %w", err)
    // }

    schedules := make([]dto.GetScheduleRes, len(cached.Schedules))
    for i, s := range cached.Schedules {
        schedules[i] = dto.GetScheduleRes{
            ScheduleID:   s.ScheduleID,
            ClassID:      s.ClassID,
            SubjectID:    s.SubjectID,
            SubjectTitle: s.SubjectTitle,
            ClassGroup:   s.ClassGroup,
            DayOfWeek:    s.DayOfWeek,
            PeriodStart:  s.PeriodStart,
            PeriodEnd:    s.PeriodEnd,
            RoomID:       s.RoomID,
            RoomName:     s.RoomName,
            RoomBuilding: s.RoomBuilding,
            Campus:       s.Campus,
            Weeks:        s.Weeks,
            WeeksMask:   s.WeeksMask,
        }
    }

    return &dto.GetClassRes{
        ClassID:              cached.ClassID,
        SemesterID:           cached.SemesterID,
        CourseID:             cached.CourseID,
        ClassSemester:        cached.ClassSemester,
        GroupClass:           cached.GroupClass,
        RoomID:               cached.RoomID,
        Language:             cached.Language,
        TheoryLecturer:       cached.TheoryLecturer,
        PracticeLecturer:     cached.PracticeLecturer,
        PracticeRoomID:       cached.PracticeRoomID,
        TheoryCapacity:       cached.TheoryCapacity,
        PracticeCapacity:     cached.PracticeCapacity,
        TheoryInstructorID:   cached.TheoryInstructorID,
        PracticeInstructorID: cached.PracticeInstructorID,
        // CreatedAt:            createdAt,
        // UpdatedAt:            updatedAt,
        Schedules:            schedules,
    }, nil
}

// MapClassResToCacheableClassWithSchedules (hàm ngược lại)
func MapClassResToCacheableClassWithSchedules(classRes *dto.GetClassRes) *CacheableClassWithSchedules {
    schedules := make([]CacheableScheduleSummary, len(classRes.Schedules))
    for i, s := range classRes.Schedules {
        schedules[i] = CacheableScheduleSummary{
            ScheduleID:   s.ScheduleID,
            ClassID:      s.ClassID,
            SubjectID:    s.SubjectID,
            SubjectTitle: s.SubjectTitle,
            ClassGroup:   s.ClassGroup,
            DayOfWeek:    s.DayOfWeek,
            PeriodStart:  s.PeriodStart,
            PeriodEnd:    s.PeriodEnd,
            RoomID:       s.RoomID,
            RoomName:     s.RoomName,
            RoomBuilding: s.RoomBuilding,
            Campus:       s.Campus,
            Weeks:        s.Weeks,
            WeeksMask:   s.WeeksMask,
        }
    }

    return &CacheableClassWithSchedules{
        ClassID:              classRes.ClassID,
        SemesterID:           classRes.SemesterID,
        CourseID:             classRes.CourseID,
        ClassSemester:        classRes.ClassSemester,
        GroupClass:           classRes.GroupClass,
        RoomID:               classRes.RoomID,
        Language:             classRes.Language,
        TheoryLecturer:       classRes.TheoryLecturer,
        PracticeLecturer:     classRes.PracticeLecturer,
        PracticeRoomID:       classRes.PracticeRoomID,
        TheoryCapacity:       classRes.TheoryCapacity,
        PracticeCapacity:     classRes.PracticeCapacity,
        TheoryInstructorID:   classRes.TheoryInstructorID,
        PracticeInstructorID: classRes.PracticeInstructorID,
        // CreatedAt:            classRes.CreatedAt.Format(time.RFC3339),
        // UpdatedAt:            classRes.UpdatedAt.Format(time.RFC3339),
        Schedules:            schedules,
    }
}