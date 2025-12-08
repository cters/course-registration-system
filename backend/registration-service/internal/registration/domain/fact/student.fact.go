package fact

type StudentFact struct {
	StudentID    string 
	StudentType string
	ProgramType string
	DepartmentID int32

	// Trình độ học tập
	TrainingLevel int32		// 1, 2, 3, 4, 5 (năm học)
	CumulativeGPA float32	// Điểm trung bình tích lũy
	SemesterGPA  float32	// Điểm trung bình học kỳ gần nhất
	AccumulatedCredits int32	// Số tín chỉ tích lũy
	TotalRequiredCredits int32	// Tổng số tín chỉ yêu cầu

	// Trạng thái
	Status string	// active, inactive, graduated, suspended
	WarningCount int32	// Số lần cảnh cáo học vụ
	SemestersCompleted int32	// Số học kỳ đã hoàn thành
	MaxSemestersAllowed int32	// Số học kỳ tối đa được phép học

	// Các thuộc tính đặc biệt
	IsForeigner bool	// Có phải sinh viên nước ngoài không
	HasDisciplinaryAction bool	// Có vi phạm kỷ luật không
	HasTuitionDebt bool	// Có nợ học phí không	
}