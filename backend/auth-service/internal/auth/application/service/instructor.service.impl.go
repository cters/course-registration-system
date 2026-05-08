package service

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/domain/repository"
)

type sInstructorService struct {
	instructorRepo repository.InstructorRepository
}

func (s *sInstructorService) GetInstructorById(ctx context.Context, instructorID string) (*entity.Instructor, error) {
	return s.instructorRepo.GetInstructorById(ctx, instructorID)
}

func (s *sInstructorService) GetInstructorsByIds(ctx context.Context, instructorIDs []string) ([]*entity.Instructor, error) {
	return s.instructorRepo.GetInstructorsByIds(ctx, instructorIDs)
}

func InstructorServiceImpl(instructorRepo repository.InstructorRepository) IInstructorService {
	return &sInstructorService{
		instructorRepo: instructorRepo,
	}
}
