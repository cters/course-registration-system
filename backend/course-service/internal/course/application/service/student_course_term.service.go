package service

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/utils/bitmask"
)

type StudentCourseTermService interface {
	// GetStudentCourseHistory retrieves all courses taken by a student
	GetStudentCourseHistory(ctx context.Context, studentID string) ([]*entity.StudentCourseTerm, error)

	// GetStudentCoursesInSemester retrieves courses taken by a student in a specific semester
	GetStudentCoursesInSemester(ctx context.Context, studentID string, semesterID int) ([]*entity.StudentCourseTerm, error)

	// GetStudentPassedCourses retrieves courses passed by a student (grade >= 3.0)
	GetStudentPassedCourses(ctx context.Context, studentID string) ([]*entity.StudentCourseTerm, error)

	// CheckIfStudentTakeCourse checks if a student has taken a specific course
	CheckIfStudentTakeCourse(ctx context.Context, studentID string, courseID int) (bool, error)

	// RecordStudentCourseTerm creates a record when student completes a course
	RecordStudentCourseTerm(ctx context.Context, sct *entity.StudentCourseTerm) error

	// UpdateStudentCourseGrade updates grade and status for a completed course
	UpdateStudentCourseGrade(ctx context.Context, id int, grade float64, status string, creditsEarned float64) error

	// GetCourseStudents retrieves all students who took a specific course
	GetCourseStudents(ctx context.Context, courseID int) ([]*entity.StudentCourseTerm, error)

	// GetStudentCourseHistoryByCourse retrieves all semesters where student took a specific course
	GetStudentCourseHistoryByCourse(ctx context.Context, studentID string, courseID int) ([]*entity.StudentCourseTerm, error)

	// CheckIfStudentTakesSubject checks if student has taken a specific subject
	CheckIfStudentTakesSubject(ctx context.Context, studentID string, subjectID string) (bool, error)

	// GetSubjectStudents retrieves all students who took a specific subject
	GetSubjectStudents(ctx context.Context, subjectID string) ([]*entity.StudentCourseTerm, error)

	// GetStudentTotalCreditsEarned calculates total credits a student has earned
	GetStudentTotalCreditsEarned(ctx context.Context, studentID string) (float64, error)

	// HasStudentPassedSubject checks if student has passed a specific subject
	HasStudentPassedSubject(ctx context.Context, studentID string, subjectID string) (bool, error)

	// GetStudentPrerequisiteInfo gets comprehensive prerequisite info for a student
	GetStudentPrerequisiteInfo(ctx context.Context, studentID string, subjectID string) (*entity.StudentPrerequisiteInfo, error)

	// GetStudentPassedSubjectsMask returns bitmask of all subjects a student has passed
	// Each bit position corresponds to a subject's bitmask_index
	GetStudentPassedSubjectsMask(ctx context.Context, studentID string) (*StudentPassedMaskResult, error)

	// GetSubjectPrerequisiteMask returns prerequisite bitmasks for a subject
	GetSubjectPrerequisiteMask(ctx context.Context, subjectID string) (*repository.SubjectPrerequisiteMasks, error)
}

// StudentPassedMaskResult contains the computed bitmask and metadata
type StudentPassedMaskResult struct {
	PassedSubjectsMask  []uint64
	PassedSubjectIDs    []string
	TotalCreditsEarned  float64
}

type studentCourseTermService struct {
	repo              repository.StudentCourseTermRepository
	prerequisiteRepo  repository.PrerequisiteRepository
}

func NewStudentCourseTermService(repo repository.StudentCourseTermRepository, prerequisiteRepo repository.PrerequisiteRepository) StudentCourseTermService {
	return &studentCourseTermService{
		repo:             repo,
		prerequisiteRepo: prerequisiteRepo,
	}
}

func (s *studentCourseTermService) GetStudentCourseHistory(ctx context.Context, studentID string) ([]*entity.StudentCourseTerm, error) {
	return s.repo.FindByStudentID(ctx, studentID)
}

func (s *studentCourseTermService) GetStudentCoursesInSemester(ctx context.Context, studentID string, semesterID int) ([]*entity.StudentCourseTerm, error) {
	return s.repo.FindByStudentInSemester(ctx, studentID, semesterID)
}

func (s *studentCourseTermService) GetStudentPassedCourses(ctx context.Context, studentID string) ([]*entity.StudentCourseTerm, error) {
	return s.repo.FindByStudentStatusAndGrade(ctx, studentID)
}

func (s *studentCourseTermService) CheckIfStudentTakeCourse(ctx context.Context, studentID string, courseID int) (bool, error) {
	return s.repo.CheckIfStudentTakeCourse(ctx, studentID, courseID)
}

func (s *studentCourseTermService) RecordStudentCourseTerm(ctx context.Context, sct *entity.StudentCourseTerm) error {
	return s.repo.Create(ctx, sct)
}

func (s *studentCourseTermService) UpdateStudentCourseGrade(ctx context.Context, id int, grade float64, status string, creditsEarned float64) error {
	sct := &entity.StudentCourseTerm{
		ID:            id,
		Grade:         &grade,
		Status:        status,
		CreditsEarned: &creditsEarned,
	}
	return s.repo.Update(ctx, sct)
}

func (s *studentCourseTermService) GetCourseStudents(ctx context.Context, courseID int) ([]*entity.StudentCourseTerm, error) {
	return s.repo.FindByCourseID(ctx, courseID)
}

func (s *studentCourseTermService) GetStudentCourseHistoryByCourse(ctx context.Context, studentID string, courseID int) ([]*entity.StudentCourseTerm, error) {
	return s.repo.FindStudentCourseHistory(ctx, studentID, courseID)
}

func (s *studentCourseTermService) CheckIfStudentTakesSubject(ctx context.Context, studentID string, subjectID string) (bool, error) {
	return s.repo.CheckIfStudentTakesSubject(ctx, studentID, subjectID)
}

func (s *studentCourseTermService) GetSubjectStudents(ctx context.Context, subjectID string) ([]*entity.StudentCourseTerm, error) {
	return s.repo.FindBySubjectID(ctx, subjectID)
}

func (s *studentCourseTermService) GetStudentTotalCreditsEarned(ctx context.Context, studentID string) (float64, error) {
return s.repo.GetStudentTotalCreditsEarned(ctx, studentID)
}

func (s *studentCourseTermService) HasStudentPassedSubject(ctx context.Context, studentID string, subjectID string) (bool, error) {
return s.repo.HasStudentPassedSubject(ctx, studentID, subjectID)
}

func (s *studentCourseTermService) GetStudentPrerequisiteInfo(ctx context.Context, studentID string, subjectID string) (*entity.StudentPrerequisiteInfo, error) {
	info := &entity.StudentPrerequisiteInfo{}

	// Get total credits earned
	totalCredits, err := s.repo.GetStudentTotalCreditsEarned(ctx, studentID)
	if err != nil {
		return nil, err
	}
	info.TotalCreditsEarned = totalCredits

	// Check if student has taken this subject
	hasTaken, err := s.repo.CheckIfStudentTakesSubject(ctx, studentID, subjectID)
	if err != nil {
		return nil, err
	}
	info.HasTakenSubject = hasTaken

	// Check if student has passed this subject
	hasPassed, err := s.repo.HasStudentPassedSubject(ctx, studentID, subjectID)
	if err != nil {
		return nil, err
	}
	info.HasPassedSubject = hasPassed

	// Get prerequisite subjects
	prerequisites, err := s.prerequisiteRepo.GetPrerequisitesByType(ctx, subjectID, "prerequisite")
	if err != nil {
		return nil, err
	}
	info.PrerequisiteSubjects = s.populateStudentSubjectStatus(ctx, studentID, prerequisites)

	// Get corequisite subjects
	corequisites, err := s.prerequisiteRepo.GetPrerequisitesByType(ctx, subjectID, "corequisite")
	if err != nil {
		return nil, err
	}
	info.CorequisiteSubjects = s.populateStudentSubjectStatus(ctx, studentID, corequisites)

	// Get recommended subjects
	recommended, err := s.prerequisiteRepo.GetPrerequisitesByType(ctx, subjectID, "recommended")
	if err != nil {
		return nil, err
	}
	info.RecommendedSubjects = s.populateStudentSubjectStatus(ctx, studentID, recommended)

	return info, nil
}

// populateStudentSubjectStatus fills in student's taken/passed status for each subject
func (s *studentCourseTermService) populateStudentSubjectStatus(ctx context.Context, studentID string, subjects []*entity.PrerequisiteSubject) []*entity.PrerequisiteSubject {
	if subjects == nil {
		return nil
	}

	for _, subject := range subjects {
		// Check if student has taken this subject
		taken, err := s.repo.CheckIfStudentTakesSubject(ctx, studentID, subject.SubjectID)
		if err != nil {
			continue
		}
		subject.HasTaken = taken

		// Check if student has passed this subject
		passed, err := s.repo.HasStudentPassedSubject(ctx, studentID, subject.SubjectID)
		if err != nil {
			continue
		}
		subject.HasPassed = passed
	}

	return subjects
}

// GetStudentPassedSubjectsMask computes the bitmask of all subjects a student has passed
// Each bit i is set if student has passed the subject with bitmask_index = i
func (s *studentCourseTermService) GetStudentPassedSubjectsMask(ctx context.Context, studentID string) (*StudentPassedMaskResult, error) {
	// Get all passed subjects with their bitmask indices
	passedSubjects, err := s.repo.GetStudentPassedSubjectsWithBitmaskIndex(ctx, studentID)
	if err != nil {
		return nil, err
	}

	result := &StudentPassedMaskResult{
		PassedSubjectsMask:  nil,
		PassedSubjectIDs:    make([]string, 0, len(passedSubjects)),
		TotalCreditsEarned:  0,
	}

	// Compute the bitmask by setting each subject's bit position
	for _, subject := range passedSubjects {
		if subject.BitmaskIndex >= 0 {
			result.PassedSubjectsMask = bitmask.Set(result.PassedSubjectsMask, int(subject.BitmaskIndex))
			result.PassedSubjectIDs = append(result.PassedSubjectIDs, subject.SubjectID)
			result.TotalCreditsEarned += subject.Credits
		}
	}

	return result, nil
}

// GetSubjectPrerequisiteMask returns prerequisite bitmasks for a subject
func (s *studentCourseTermService) GetSubjectPrerequisiteMask(ctx context.Context, subjectID string) (*repository.SubjectPrerequisiteMasks, error) {
	return s.prerequisiteRepo.GetSubjectPrerequisiteMasks(ctx, subjectID)
}
