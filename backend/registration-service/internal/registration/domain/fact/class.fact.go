package fact

type ClassFact struct {
	ClassGroup string
	CurrentEnrollment int32
	MaxCapacity 	int32
	MinCapacity 	int32

	// lịch học
	Schedule string
	Location string
	Campus string
}