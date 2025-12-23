package http

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/application/service"
	appdto "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/application/service/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg/response"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/utils/auth"
)

type CourseHandler struct {
	courseAdmin   service.ICourseAdmin
	courseInfo    service.ICourseInfo
	cookieManager *auth.CookieManager
	tokenManager  *auth.TokenManager
}

// GetCourseById godoc
// @Summary Lấy thông tin khóa học theo ID
// @Description Trả về thông tin chi tiết của một khóa học dựa trên course_id
// @Tags Course
// @Accept json
// @Produce json
// @Param course_id path int true "ID khóa học"
// @Success 200 {object} response.StatusResponse{data=dto.GetCourseByIdRes}
// @Failure 400 {object} response.APIError
// @Failure 404 {object} response.APIError
// @Failure 500 {object} response.APIError
// @Router /course/{course_id} [get]
func (ch *CourseHandler) GetCourseById(ctx *gin.Context) (res interface{}, err error) {
	// Parse course ID from the request parameters
	courseID := ctx.Param("course_id")
	if courseID == "" {
		return nil, response.NewValidationError("course_id is required")
	}

	// Convert courseID to int32
	courseIdInt32, err := strconv.Atoi(courseID)
	if err != nil {
		return nil, response.NewValidationError("course_id must be a positive 32-bit integer")
	}

	// Call the service layer to fetch the course details
	out, err := ch.courseInfo.GetCourseById(ctx, int32(courseIdInt32))
	if err != nil {
		return nil, err
	}

	// Return the course details in the response
	return mapAppCourseToHTTP(out), nil
}

// GetFullCourseInfoById godoc
// @Summary Lấy full thông tin khóa học theo ID
// @Description Trả về thông tin chi tiết đầy đủ (bao gồm môn học, giảng viên, phòng học, lịch học, ...) dựa trên course_id
// @Tags Course
// @Accept json
// @Produce json
// @Param course_id path int true "ID khóa học"
// @Success 200 {object} response.StatusResponse{data=dto.GetFullCourseInfoByIdRes}
// @Failure 400 {object} response.APIError
// @Failure 404 {object} response.APIError
// @Failure 500 {object} response.APIError
// @Router /course/full/{course_id} [get]
func (ch *CourseHandler) GetFullCourseInfoById(ctx *gin.Context) (res interface{}, err error) {
	// Parse course ID from the request parameters
	courseID := ctx.Param("course_id")
	if courseID == "" {
		return nil, response.NewValidationError("course_id is required")
	}

	// Convert courseID to int32
	courseIdInt32, err := strconv.Atoi(courseID)
	if err != nil {
		return nil, response.NewValidationError("course_id must be a positive 32-bit integer")
	}

	// Call the service layer to fetch the full course details
	out, err := ch.courseInfo.GetFullCourseInfoById(ctx, int32(courseIdInt32))
	if err != nil {
		return nil, err
	}

	// Return the full course details in the response
	return mapAppFullCourseToHTTP(out), nil
}

// GetCourseBySubjectIdAndSemesterId godoc
// @Summary Tìm danh sách khóa học theo môn học và học kỳ
// @Description Trả về danh sách các khóa học dựa trên subject_id và term
// @Tags Course
// @Accept json
// @Produce json
// @Param subject_id query string false "ID môn học"
// @Param semester_id query int true "Học kỳ (term)"
// @Success 200 {object} response.StatusResponse{data=dto.GetCourseBySubjectIdAndTermRes}
// @Failure 400 {object} response.APIError
// @Failure 404 {object} response.APIError
// @Failure 500 {object} response.APIError
// @Router /course [get]
func (ch *CourseHandler) GetCourseBySubjectIdAndSemesterId(ctx *gin.Context) (res interface{}, err error) {
	subjectID := ctx.Query("subject_id")
	semesterID, err := strconv.Atoi(ctx.Query("semester_id"))
	if err != nil {
		return nil, response.NewValidationError("semester_id must be a valid integer")
	}

	out, err := ch.courseInfo.GetCourseBySubjectIdAndSemesterId(ctx, subjectID, int32(semesterID))
	if err != nil {
		return nil, err
	}

	// Return the list of courses in the response
	return mapSearchCoursesToHTTP(out), nil
}

// CreateCourse godoc
// @Summary Tạo mới một khóa học
// @Description Tạo khóa học mới với thông tin môn học, học kỳ và số lượng tối đa
// @Tags Course
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param payload body dto.CreateCourseReq true "Thông tin khóa học"
// @Success 201 {object} response.StatusResponse{data=dto.CreateCourseRes}
// @Failure 400 {object} response.APIError
// @Failure 500 {object} response.APIError
// @Router /course/create [post]
func (ch *CourseHandler) CreateCourse(ctx *gin.Context) (res interface{}, err error) {
	var req dto.CreateCourseReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewValidationError(err.Error())
	}

	out, err := ch.courseAdmin.CreateCourse(ctx, &req)
	if err != nil {
		return nil, err
	}

	return response.NewCreatedResponse(out), nil
}

// UpdateCourse godoc
// @Summary Cập nhật thông tin khóa học
// @Description Cập nhật thông tin chi tiết của khóa học đã tồn tại
// @Tags Course
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param payload body dto.UpdateCourseReq true "Thông tin cập nhật khóa học"
// @Success 200 {object} response.StatusResponse{data=dto.UpdateCourseRes}
// @Failure 400 {object} response.APIError
// @Failure 404 {object} response.APIError
// @Failure 409 {object} response.APIError
// @Failure 500 {object} response.APIError
// @Router /course/update [post]
func (ch *CourseHandler) UpdateCourse(ctx *gin.Context) (res interface{}, err error) {
	var req dto.UpdateCourseReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewValidationError(err.Error())
	}

	out, err := ch.courseAdmin.UpdateCourse(ctx, &req)
	if err != nil {
		return nil, err
	}

	return out, nil
}

// DeleteCourse godoc
// @Summary Xóa một khóa học
// @Description Xóa khóa học theo ID
// @Tags Course
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param payload body dto.DeleteCourseReq true "ID khóa học cần xóa"
// @Success 200 {object} response.StatusResponse
// @Failure 400 {object} response.APIError
// @Failure 404 {object} response.APIError
// @Failure 500 {object} response.APIError
// @Router /course/delete [post]
func (ch *CourseHandler) DeleteCourse(ctx *gin.Context) (res interface{}, err error) {
	var req dto.DeleteCourseReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewValidationError(err.Error())
	}

	err = ch.courseAdmin.DeleteCourse(ctx, req.CourseID)
	if err != nil {
		return nil, err
	}

	return dto.MessageRes{Message: "Course deleted successfully"}, nil
}

// SearchSubjectsByCode godoc
// @Summary Tìm kiếm môn học theo mã môn học
// @Description Tìm kiếm và trả về danh sách môn học khớp với mã môn học được cung cấp
// @Tags Subject
// @Accept json
// @Produce json
// @Param subject_code query string true "Mã môn học cần tìm kiếm"
// @Success 200 {object} response.StatusResponse{data=[]dto.SearchSubjectRes}
// @Failure 400 {object} response.APIError
// @Failure 500 {object} response.APIError
// @Router /subject/search [get]
func (ch *CourseHandler) SearchSubjectsByCode(ctx *gin.Context) (res interface{}, err error) {
	subjectCode := ctx.Query("subject_code")
	if subjectCode == "" {
		return nil, response.NewAPIError(http.StatusBadRequest, response.ErrValidationFailed, "Invalid request data", "Subject code is required")
	}

	out, err := ch.courseInfo.SearchSubjectsByCode(ctx, subjectCode)
	if err != nil {
		return nil, err
	}

	// Map to HTTP-friendly DTO for search responses (SubjectNote as string)
	return mapAppSubjectsToSearchRes(out), nil
}

func NewCourseHandler(
	courseAdmin service.ICourseAdmin,
	courseInfo service.ICourseInfo,
	cookieManager *auth.CookieManager,
	tokenManager *auth.TokenManager,
) *CourseHandler {
	return &CourseHandler{
		courseAdmin:   courseAdmin,
		courseInfo:    courseInfo,
		cookieManager: cookieManager,
		tokenManager:  tokenManager,
	}
}

func mapSearchCoursesToHTTP(appCourses *appdto.SearchCoursesBySubjectCodeAppDTOs) *dto.GetCourseBySubjectIdAndTermRes {
	if appCourses == nil {
		return nil
	}
	out := make([]dto.SearchCourseBySubjectIdAndTerm, 0, len(*appCourses))
	for _, course := range *appCourses {
		out = append(out, dto.SearchCourseBySubjectIdAndTerm{
			CourseID:          course.CourseID,
			SubjectID:         course.SubjectID,
			SemesterID:    course.SemesterID,
			SubjectTitle:      course.SubjectTitle,
			SubjectCredit:     course.SubjectCredit,
		})
	}
	return &dto.GetCourseBySubjectIdAndTermRes{
		Courses: out,
	}
}

func mapAppCourseToHTTP(appCourse *appdto.Course) *dto.GetCourseByIdRes {
	if appCourse == nil {
		return nil
	}
	return &dto.GetCourseByIdRes{
		CourseID:          appCourse.CourseID,
		SubjectID:         appCourse.SubjectID,
		SemesterID:    appCourse.SemesterID,
	}
}

func mapAppFullCourseToHTTP(appCourse *appdto.FullCourseInfo) *dto.GetFullCourseInfoByIdRes {
	if appCourse == nil {
		return nil
	}
	return &dto.GetFullCourseInfoByIdRes{
		CourseID:          appCourse.CourseID,
		SubjectID:         appCourse.SubjectID,
		SemesterID:    appCourse.SemesterID,
		SubjectTitle:      appCourse.SubjectTitle,
		SubjectCredit:     appCourse.SubjectCredit,
		SubjectNote:       appCourse.SubjectNote,
	}
}

func mapAppCoursesToHTTP(appCourses *appdto.Courses) *dto.Courses {
	if appCourses == nil {
		return nil
	}
	out := make(dto.Courses, 0, len(*appCourses))
	for _, course := range *appCourses {
		out = append(out, dto.Course{
			CourseID:          course.CourseID,
			SubjectID:         course.SubjectID,
			SemesterID:    course.SemesterID,
		})
	}
	result := dto.Courses(out)
	return &result
}

func mapAppSubjectsToSearchRes(subjects []*appdto.Subject) []*dto.SearchSubjectRes {
	out := make([]*dto.SearchSubjectRes, 0, len(subjects))
	for _, subject := range subjects {
		out = append(out, &dto.SearchSubjectRes{
			SubjectID:     subject.SubjectID,
			SubjectTitle:  subject.SubjectTitle,
			SubjectCredit: int16(subject.SubjectCredit),
			SubjectNote:   subject.SubjectNote,
		})
	}
	return out
}
