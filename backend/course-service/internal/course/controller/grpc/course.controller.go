package grpc

import (
	"context"
	"database/sql"
	"errors"
	"strconv"

	course_service "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/proto/gen/course"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CourseServer struct {
	courseInfo    course_service.ICourseInfo
	classService  course_service.IClassService
	scheduleService course_service.IScheduleService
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
			CourseSemester:    out.CourseSemester,
			CourseMaxSlot:     int32(out.CourseMaxSlot),
			CourseCurrentSlot: int32(out.CourseCurrentSlot),
			SubjectTitle:      out.SubjectTitle,
			SubjectCredit:     out.SubjectCredit,
			SubjectNote:       out.SubjectNote,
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

	resp = &course.GetClassDetailsResponse{
		Class: &course.Class{
			ClassId:           out.ClassId,
			SubjectCode:       out.SubjectCode,
			SubjectName:       out.SubjectName,
			Language:          out.Language,
			GroupClass:        out.GroupClass,
			TheoryLecturer:    out.TheoryLecturer,
			PracticeLecturer:  out.PracticeLecturer,
			TheoryCapacity:    out.TheoryCapacity,
			PracticeCapacity:  out.PracticeCapacity,
			CurrentEnrollment: int32(out.CurrentEnrollment),
			DayOfWeek:         out.DayOfWeek,
			TimeSlot:          out.TimeSlot,
			Room:              out.Room,
			Campus:            out.Campus,
			PracticeRoom:      out.PracticeRoom,
			StudyWeek:         out.StudyWeek,
		},
	}

	return resp, nil
}

func (s *CourseServer) ValidateClassAvailabilityAndGetVersion(ctx context.Context, req *course.ValidateClassAvailabilityAndGetVersionRequest) (res *course.ValidateClassAvailabilityAndGetVersionResponse, err error) {
	isAvailable, version, err := s.classService.ValidateClassAvailabilityAndGetVersion(ctx, req.NewClassID, req.RegisteredClassIDs, req.HasSchedules)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to validate class availability: %v", err)
	}

	return &course.ValidateClassAvailabilityAndGetVersionResponse{
		IsAvailable: isAvailable,
		Version:     version,
	}, err
}

func (s *CourseServer) UpdateClassAddOneEnrollment(ctx context.Context, req *course.UpdateClassAddOneEnrollmentRequest) (res *course.UpdateClassAddOneEnrollmentResponse, err error) {
	err = s.classService.UpdateClassAddOneEnrollment(ctx, req.ClassID)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update class enrollment: %v", err)
	}

	return &course.UpdateClassAddOneEnrollmentResponse{}, nil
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
			Weeks:        sched.Weeks,
		})
	}

	return &course.GetSchedulesByClassIDsResponse{
		Schedules: schedules,
	}, nil
}

func NewCourseServer(
	courseInfo course_service.ICourseInfo,
	classService course_service.IClassService,
	scheduleService course_service.IScheduleService,
) *CourseServer {
	return &CourseServer{
		courseInfo:      courseInfo,
		classService:    classService,
		scheduleService: scheduleService,
	}
}
