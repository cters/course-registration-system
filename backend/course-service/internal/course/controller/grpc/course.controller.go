package grpc

import (
	"context"
	"database/sql"
	"errors"
	"strconv"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/proto/gen/course"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CourseServer struct {
	courseInfo service.ICourseInfo
	course.UnimplementedCourseServiceServer
}

func (s *CourseServer) GetFullCourseInfoById(ctx context.Context, req *course.GetCourseByIdRequest) (resp *course.GetCourseByIdResponse, err error) {
	courseIdInt32, err := strconv.Atoi(req.Id)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid course id: %v", err)
	}

	_, out, err := s.courseInfo.GetFullCourseInfoById(ctx, int32(courseIdInt32))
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
			CourseSemester:        out.CourseSemester,
			CourseMaxSlot:     int32(out.CourseMaxSlot),
			CourseCurrentSlot: int32(out.CourseCurrentSlot),
			SubjectTitle: 	out.SubjectTitle,
			SubjectCredit:   out.SubjectCredit,
			SubjectNote: 	out.SubjectNote,
		},
	}

	return resp, nil
}

func NewCourseServer(
	courseInfo service.ICourseInfo,
) *CourseServer {
	return &CourseServer{
		courseInfo: courseInfo,
	}
}
