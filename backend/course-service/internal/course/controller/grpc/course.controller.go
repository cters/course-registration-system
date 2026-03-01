package grpc

import (
	"context"
	"database/sql"
	"errors"
	"strconv"

	course_service "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/proto/gen/course"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CourseServer struct {
	courseInfo              course_service.ICourseInfo
	classService            course_service.IClassService
	scheduleService         course_service.IScheduleService
	studentCourseTermService course_service.StudentCourseTermService
	course.UnimplementedCourseServiceServer
}

func (s *CourseServer) GetFullCourseInfoById(ctx context.Context, req *course.GetCourseByIdRequest) (resp *course.GetCourseByIdResponse, err error) {
	courseIdInt32, err := strconv.Atoi(req.Id)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid course id: %v", err)
	}

	out, err := s.courseInfo.GetFullCourseInfoById(ctx, int32(courseIdInt32))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, status.Errorf(codes.NotFound, "course not found")
		}
		return nil, status.Errorf(codes.Internal, "failed to retrieve course: %v", err)
	}

	resp = &course.GetCourseByIdResponse{
		Course: &course.Course{
			CourseID:          out.CourseID,
			SubjectID:         out.SubjectID,
			SemesterID:    out.SemesterID,
			SubjectTitle:      out.SubjectTitle,
			SubjectCredit:     out.SubjectCredit,
			SubjectNote:       out.SubjectNote,
			SubjectLevel: 		out.SubjectLevel,
		},
	}

	return resp, nil
}

func (s *CourseServer) GetClassDetails(ctx context.Context, req *course.GetClassDetailsRequest) (resp *course.GetClassDetailsResponse, err error) {
	out, err := s.classService.GetClassDetails(ctx, req.ClassId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, status.Errorf(codes.NotFound, "class not found")
		}
		return nil, status.Errorf(codes.Internal, "failed to retrieve class details: %v", err)
	}

	// Convert schedules to gRPC format
	var grpcSchedules []*course.Schedule
	if out.Schedules != nil {
		grpcSchedules = make([]*course.Schedule, 0, len(out.Schedules))
		for _, schedule := range out.Schedules {
			grpcSchedules = append(grpcSchedules, &course.Schedule{
				ScheduleID:   schedule.ScheduleID,
				ClassID:      schedule.ClassID,
				DayOfWeek:    int32(schedule.DayOfWeek),
				PeriodStart:  int32(schedule.PeriodStart),
				PeriodEnd:    int32(schedule.PeriodEnd),
				RoomID:       schedule.RoomID,
				RoomName:     schedule.RoomName,
				RoomBuilding: schedule.RoomBuilding,
				Campus:       schedule.Campus,
				ScheduleWeeks: &course.ScheduleWeeks{
					WeeksString: schedule.Weeks,
					WeeksMask:   uint64(schedule.WeeksMask),
				},
			})
		}
	}

	resp = &course.GetClassDetailsResponse{
		Class: &course.ClassDetails{
			ClassId:          out.ClassId,
			SubjectName:      out.SubjectName,
			SubjectId: 		  out.SubjectId,
			Language:         out.Language,
			GroupClass:       out.GroupClass,
			TheoryLecturer:   out.TheoryLecturer,
			PracticeLecturer: out.PracticeLecturer,
			TheoryCapacity:   out.TheoryCapacity,
			PracticeCapacity: out.PracticeCapacity,
			Schedules:        grpcSchedules,
		},
	}

	return resp, nil
}

func (s *CourseServer) GetClassesByIds(ctx context.Context, req *course.GetClassesByIdsRequest) (resp *course.GetClassesByIdsResponse, err error) {
	classes := make([]*course.Class, 0, len(req.ClassIds))
	
	for _, classID := range req.ClassIds {
		out, err := s.classService.GetClassDetails(ctx, classID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				continue // Skip classes not found
			}
			return nil, status.Errorf(codes.Internal, "failed to retrieve class details for ID %d: %v", classID, err)
		}
		
		// Convert schedules to gRPC format
		var grpcSchedules []*course.Schedule
		if out.Schedules != nil {
			grpcSchedules = make([]*course.Schedule, 0, len(out.Schedules))
			for _, schedule := range out.Schedules {
				grpcSchedules = append(grpcSchedules, &course.Schedule{
					ScheduleID:   schedule.ScheduleID,
					ClassID:      schedule.ClassID,
					DayOfWeek:    int32(schedule.DayOfWeek),
					PeriodStart:  int32(schedule.PeriodStart),
					PeriodEnd:    int32(schedule.PeriodEnd),
					RoomID:       schedule.RoomID,
					RoomName:     schedule.RoomName,
					RoomBuilding: schedule.RoomBuilding,
					Campus:       schedule.Campus,
					ScheduleWeeks: &course.ScheduleWeeks{
						WeeksString: schedule.Weeks,
						WeeksMask:   uint64(schedule.WeeksMask),
					},
				})
			}
		}
		
		classes = append(classes, &course.Class{
			ClassId:          out.ClassId,
			SubjectName:      out.SubjectName,
			SubjectId:        out.SubjectId,
			Language:         out.Language,
			GroupClass:       out.GroupClass,
			TheoryLecturer:   out.TheoryLecturer,
			PracticeLecturer: out.PracticeLecturer,
			TheoryCapacity:   out.TheoryCapacity,
			PracticeCapacity: out.PracticeCapacity,
			Schedules:        grpcSchedules,
		})
	}

	return &course.GetClassesByIdsResponse{
		Classes: classes,
	}, nil
}

func (s *CourseServer) GetSchedulesByClassIDs(ctx context.Context, req *course.GetSchedulesByClassIDsRequest) (resp *course.GetSchedulesByClassIDsResponse, err error) {
	out, err := s.scheduleService.GetSchedulesByClassIDs(ctx, req.ClassIDs)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to retrieve schedules: %v", err)
	}

	schedules := make([]*course.Schedule, 0, len(out.Schedules))
	for _, sched := range out.Schedules {
		schedules = append(schedules, &course.Schedule{
			ScheduleID:   sched.ScheduleID,
			ClassID:      sched.ClassID,
			DayOfWeek:    int32(sched.DayOfWeek),
			PeriodStart:  int32(sched.PeriodStart),
			PeriodEnd:    int32(sched.PeriodEnd),
			RoomID:       sched.RoomID,
			RoomName:     sched.RoomName,
			RoomBuilding: sched.RoomBuilding,
			Campus:       sched.Campus,
			ScheduleWeeks: &course.ScheduleWeeks{
				WeeksString: sched.Weeks,
				WeeksMask:   uint64(sched.WeeksMask),
			},
		})
	}

	return &course.GetSchedulesByClassIDsResponse{
		Schedules: schedules,
	}, nil
}

func (s *CourseServer) GetStudentCourseHistoryByCourse(ctx context.Context, req *course.GetStudentCourseHistoryRequest) (resp *course.GetStudentCourseHistoryResponse, err error) {
	courseID := int(req.CourseId)
	
	records, err := s.studentCourseTermService.GetStudentCourseHistoryByCourse(ctx, req.StudentId, courseID)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to retrieve student course history: %v", err)
	}

	studentCourseRecords := make([]*course.StudentCourseRecord, 0, len(records))
	for _, record := range records {
		var grade float64
		if record.Grade != nil {
			grade = *record.Grade
		}
		
		var creditsEarned float64
		if record.CreditsEarned != nil {
			creditsEarned = *record.CreditsEarned
		}
		
		studentCourseRecords = append(studentCourseRecords, &course.StudentCourseRecord{
			Id:               int32(record.ID),
			StudentId:        record.StudentID,
			CourseId:         int32(record.CourseID),
			SubjectId:        record.SubjectID,
			ClassId:          int32(record.ClassID),
			SemesterId:       int32(record.SemesterID),
			RegistrationDate: record.RegistrationDate.Format("2006-01-02"),
			Grade:            grade,
			Status:           record.Status,
			CreditsEarned:    creditsEarned,
		})
	}

	return &course.GetStudentCourseHistoryResponse{
		Records: studentCourseRecords,
	}, nil
}

func (s *CourseServer) CheckIfStudentTakesSubject(ctx context.Context, req *course.CheckIfStudentTakesSubjectRequest) (resp *course.CheckIfStudentTakesSubjectResponse, err error) {
	hasTaken, err := s.studentCourseTermService.CheckIfStudentTakesSubject(ctx, req.StudentId, req.SubjectId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to check if student takes subject: %v", err)
	}

	return &course.CheckIfStudentTakesSubjectResponse{
		HasTaken: hasTaken,
	}, nil
}

func (s *CourseServer) GetStudentPrerequisiteInfo(ctx context.Context, req *course.GetStudentPrerequisiteInfoRequest) (resp *course.GetStudentPrerequisiteInfoResponse, err error) {
	info, err := s.studentCourseTermService.GetStudentPrerequisiteInfo(ctx, req.StudentId, req.SubjectId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get student prerequisite info: %v", err)
	}

	return &course.GetStudentPrerequisiteInfoResponse{
		TotalCreditsEarned: info.TotalCreditsEarned,
		HasTakenSubject:    info.HasTakenSubject,
		HasPassedSubject:   info.HasPassedSubject,
		PrerequisiteSubjects: convertPrerequisiteSubjects(info.PrerequisiteSubjects),
		CorequisiteSubjects: convertPrerequisiteSubjects(info.CorequisiteSubjects),
		RecommendedSubjects: convertPrerequisiteSubjects(info.RecommendedSubjects),
	}, nil
}

func convertPrerequisiteSubjects(subjects []*entity.PrerequisiteSubject) []*course.PrerequisiteSubjectInfo {
	if subjects == nil {
		return nil
	}
	result := make([]*course.PrerequisiteSubjectInfo, 0, len(subjects))
	for _, s := range subjects {
		var grade float64
		if s.Grade != nil {
			grade = *s.Grade
		}
		result = append(result, &course.PrerequisiteSubjectInfo{
			SubjectId:    s.SubjectID,
			SubjectCode:  s.SubjectCode,
			SubjectName:  s.SubjectName,
			SubjectCredit: s.SubjectCredit,
			SubjectType:  s.SubjectType,
			HasTaken:     s.HasTaken,
			HasPassed:    s.HasPassed,
			Grade:        grade,
		})
	}
	return result
}

func (s *CourseServer) GetClassFact(ctx context.Context, req *course.GetClassFactRequest) (resp *course.GetClassFactResponse, err error) {
	classFact, err := s.classService.GetClassFact(ctx, req.ClassID)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get class fact: %v", err)
	}

	return &course.GetClassFactResponse{
		ClassID:          classFact.ClassID,
		TheoryCapacity:   int32(classFact.TheoryCapacity),
		PracticeCapacity: int32(classFact.PracticeCapacity),
		SubjectID:        classFact.SubjectID,
		SubjectCredits:   int32(classFact.SubjectCredits),
		SubjectLevel:     int32(classFact.SubjectLevel),
	}, nil
}

// GetStudentPassedSubjectsMask returns the bitmask of all subjects a student has passed
// This enables O(1) prerequisite checking in Registration Service
func (s *CourseServer) GetStudentPassedSubjectsMask(ctx context.Context, req *course.GetStudentPassedSubjectsMaskRequest) (*course.GetStudentPassedSubjectsMaskResponse, error) {
	if req.StudentId == "" {
		return nil, status.Errorf(codes.InvalidArgument, "student_id is required")
	}

	result, err := s.studentCourseTermService.GetStudentPassedSubjectsMask(ctx, req.StudentId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get student passed subjects mask: %v", err)
	}

	return &course.GetStudentPassedSubjectsMaskResponse{
		PassedSubjectsMask:  result.PassedSubjectsMask,
		PassedSubjectIds:    result.PassedSubjectIDs,
		TotalCreditsEarned:  result.TotalCreditsEarned,
	}, nil
}

// GetSubjectPrerequisiteMask returns the prerequisite bitmasks for a subject
// This enables O(1) prerequisite checking using bitwise AND operation
func (s *CourseServer) GetSubjectPrerequisiteMask(ctx context.Context, req *course.GetSubjectPrerequisiteMaskRequest) (*course.GetSubjectPrerequisiteMaskResponse, error) {
	if req.SubjectId == "" {
		return nil, status.Errorf(codes.InvalidArgument, "subject_id is required")
	}

	masks, err := s.studentCourseTermService.GetSubjectPrerequisiteMask(ctx, req.SubjectId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get subject prerequisite mask: %v", err)
	}

	return &course.GetSubjectPrerequisiteMaskResponse{
		SubjectId:           masks.SubjectID,
		SubjectBitmaskIndex: int32(masks.BitmaskIndex),
		RequiredMask:        masks.RequiredMask,
		ParallelMask:        masks.ParallelMask,
		RecommendedMask:     masks.RecommendedMask,
	}, nil
}

// GetSubjectsMaskByClassIDs returns combined bitmask of subjects for given class IDs
func (s *CourseServer) GetSubjectsMaskByClassIDs(ctx context.Context, req *course.GetSubjectsMaskByClassIDsRequest) (*course.GetSubjectsMaskByClassIDsResponse, error) {
	if len(req.ClassIds) == 0 {
		return &course.GetSubjectsMaskByClassIDsResponse{
			SubjectsMask: nil,
		}, nil
	}

	result, err := s.classService.GetSubjectsMaskByClassIDs(ctx, req.ClassIds)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get subjects mask: %v", err)
	}

	return &course.GetSubjectsMaskByClassIDsResponse{
		SubjectsMask: result.SubjectsMask,
		SubjectIds:   result.SubjectIDs,
	}, nil
}

// GetEnrollmentFacts returns ALL facts needed for enrollment in a single gRPC call
// This optimizes enrollment validation from 4 separate calls to 1 call
// Combines: GetClassFact + GetStudentPassedSubjectsMask + GetSubjectPrerequisiteMask + GetSubjectsMaskByClassIDs
func (s *CourseServer) GetEnrollmentFacts(ctx context.Context, req *course.GetEnrollmentFactsRequest) (*course.GetEnrollmentFactsResponse, error) {
	if req.StudentId == "" {
		return nil, status.Errorf(codes.InvalidArgument, "student_id is required")
	}
	if req.ClassId == 0 {
		return nil, status.Errorf(codes.InvalidArgument, "class_id is required")
	}

	facts, err := s.classService.GetEnrollmentFacts(ctx, req.StudentId, req.ClassId, req.ExistingClassIds)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get enrollment facts: %v", err)
	}

	return &course.GetEnrollmentFactsResponse{
		// Class facts
		ClassId:          facts.ClassID,
		TheoryCapacity:   facts.TheoryCapacity,
		PracticeCapacity: facts.PracticeCapacity,
		SubjectId:        facts.SubjectID,
		SubjectCredits:   facts.SubjectCredits,
		SubjectLevel:     facts.SubjectLevel,
		// Student passed subjects
		PassedSubjectsMask:  facts.PassedSubjectsMask,
		PassedSubjectIds:    facts.PassedSubjectIDs,
		TotalCreditsEarned:  facts.TotalCreditsEarned,
		// Subject prerequisites
		SubjectBitmaskIndex: facts.SubjectBitmaskIndex,
		RequiredMask:        facts.RequiredMask,
		ParallelMask:        facts.ParallelMask,
		RecommendedMask:     facts.RecommendedMask,
		// Registering subjects mask
		RegisteringSubjectsMask: facts.RegisteringSubjectsMask,
	}, nil
}

func NewCourseServer(
	courseInfo course_service.ICourseInfo,
	classService course_service.IClassService,
	scheduleService course_service.IScheduleService,
	studentCourseTermService course_service.StudentCourseTermService,
) *CourseServer {
	return &CourseServer{
		courseInfo:              courseInfo,
		classService:            classService,
		scheduleService:         scheduleService,
		studentCourseTermService: studentCourseTermService,
	}
}
