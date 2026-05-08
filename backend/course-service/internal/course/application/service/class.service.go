package service

import (
	"context"

	httpDto "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
)

type (
	IClassService interface {
		GetClassById(ctx context.Context, classID int32) (output *httpDto.GetClassRes, err error)

		CreateClass(ctx context.Context, in *httpDto.CreateClassReq) (output *httpDto.CreateClassRes, err error)

		UpdateClass(ctx context.Context, in *httpDto.UpdateClassReq) (output *httpDto.UpdateClassRes, err error)

		DeleteClass(ctx context.Context, classID int32) (err error)

		GetClassesByCourseID(ctx context.Context, courseID int32) (output []*httpDto.GetClassRes, err error)

		GetClassDetails(ctx context.Context, classID int32) (output *httpDto.ClassDetailsRes, err error)

		GetClassFact(ctx context.Context, classID int32) (output *httpDto.ClassFactRes, err error)

		// GetSubjectsMaskByClassIDs returns the combined bitmask of subjects from given class IDs
		GetSubjectsMaskByClassIDs(ctx context.Context, classIDs []int32) (*repository.SubjectsMaskResult, error)

		// GetEnrollmentFacts returns ALL facts needed for enrollment in a single call
		// Combines: ClassFact + StudentPassedSubjectsMask + SubjectPrerequisiteMask + RegisteringSubjectsMask
		GetEnrollmentFacts(ctx context.Context, studentID string, classID int32, existingClassIDs []int32) (*httpDto.EnrollmentFactsRes, error)
	}
)
