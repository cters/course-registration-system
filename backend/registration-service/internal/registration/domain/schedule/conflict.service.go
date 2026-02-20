package schedule

type ConflictService struct {}

func NewConflictService() *ConflictService {
	return &ConflictService{}
}

func (s *ConflictService) CheckConflict(
	candidateBitsets []*ScheduleBitset,
	existingBitsets []*ScheduleBitset,
	excludeClassID *int32,
) (bool, *ConflictDetail) {
	if len(candidateBitsets) == 0 || len(existingBitsets) == 0 {
		return false, nil
	}

	policy := NewScheduleConflictPolicy().
		WithExistingSchedules(existingBitsets).
		WithCandidateSchedules(candidateBitsets)

	if excludeClassID != nil {
		policy.WithExcludeClassID(*excludeClassID)
	}

	if policy.HasConflict() {
		return true, policy.GetConflictDetail()
	}

	return false, nil
}