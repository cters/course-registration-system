package http

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/application/service"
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
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request data", "Course ID is required")
	}

	// Convert courseID to int32
	courseIdInt32, err := strconv.Atoi(courseID)
	if err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request data", "Course ID must be an integer")
	}

	// Call the service layer to fetch the course details
	codeStatus, out, err := ch.courseInfo.GetCourseById(ctx, int32(courseIdInt32))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewAPIError(http.StatusNotFound, "Course not found", err.Error())
		}
		return nil, response.NewAPIError(http.StatusInternalServerError, "Failed to retrieve course", err.Error())
	}

	// Return the course details in the response
	return response.StatusResponse{
		Status:  codeStatus,
		Message: "Course retrieved successfully",
		Data:    out,
	}, nil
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
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request data", "Course ID is required")
	}

	// Convert courseID to int32
	courseIdInt32, err := strconv.Atoi(courseID)
	if err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request data", "Course ID must be an integer")
	}

	// Call the service layer to fetch the full course details
	codeStatus, out, err := ch.courseInfo.GetFullCourseInfoById(ctx, int32(courseIdInt32))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewAPIError(http.StatusNotFound, "Course not found", err.Error())
		}
		return nil, response.NewAPIError(http.StatusInternalServerError, "Failed to retrieve full course info", err.Error())
	}

	// Return the full course details in the response
	return response.StatusResponse{
		Status:  codeStatus,
		Message: "Full course info retrieved successfully",
		Data:    out,
	}, nil
}

// GetCourseBySubjectIdAndTerm godoc
// @Summary Tìm danh sách khóa học theo môn học và học kỳ
// @Description Trả về danh sách các khóa học dựa trên subject_id và term
// @Tags Course
// @Accept json
// @Produce json
// @Param subject_id query string false "ID môn học"
// @Param semester query string true "Học kỳ (term)"
// @Success 200 {object} response.StatusResponse{data=dto.GetCourseBySubjectIdAndTermRes}
// @Failure 400 {object} response.APIError
// @Failure 404 {object} response.APIError
// @Failure 500 {object} response.APIError
// @Router /course [get]
func (ch *CourseHandler) GetCourseBySubjectIdAndTerm(ctx *gin.Context) (res interface{}, err error) {
	// var req dto.GetCourseBySubjectIdAndTermReq
	// if err := ctx.ShouldBindJSON(&req); err != nil {
	// 	return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request data", err.Error())
	// }
	subjectID := ctx.Query("subject_id")
	term := ctx.Query("semester")

	codeResult, out, err := ch.courseInfo.GetCourseBySubjectIdAndTerm(ctx, subjectID, term)
	if err != nil {
		return nil, response.NewAPIError(codeResult, "Failed to retrieve courses", err.Error())
	}

	// Return the list of courses in the response
	return response.StatusResponse{
		Status:  codeResult,
		Message: "Courses retrieved successfully",
		Data:    out,
	}, nil
}

// CreateCourse godoc
// @Summary Tạo mới một khóa học
// @Description Tạo khóa học mới với thông tin môn học, học kỳ và số lượng tối đa
// @Tags Course
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param payload body dto.CreateCourseReq true "Thông tin khóa học"
// @Success 200 {object} response.StatusResponse
// @Failure 400 {object} response.APIError
// @Failure 500 {object} response.APIError
// @Router /course/create [post]
func (ch *CourseHandler) CreateCourse(ctx *gin.Context) (res interface{}, err error) {
	var req dto.CreateCourseReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request data", err.Error())
	}

	codeStatus, err := ch.courseAdmin.CreateCourse(ctx, &req)
	if err != nil {
		return nil, response.NewAPIError(codeStatus, "Failed to create course", err.Error())
	}

	return response.StatusResponse{
		Status:  codeStatus,
		Message: "Course created successfully",
		Data:    nil,
	}, nil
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
// @Failure 500 {object} response.APIError
// @Router /course/update [post]
func (ch *CourseHandler) UpdateCourse(ctx *gin.Context) (res interface{}, err error) {
	var req dto.UpdateCourseReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request data", err.Error())
	}

	codeStatus, out, err := ch.courseAdmin.UpdateCourse(ctx, &req)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewAPIError(http.StatusNotFound, "Course not found", err.Error())
		}
		return nil, response.NewAPIError(http.StatusInternalServerError, "Failed to update course", err.Error())
	}

	return response.StatusResponse{
		Status:  codeStatus,
		Message: "Course updated successfully",
		Data:    out,
	}, nil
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
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request data", err.Error())
	}

	codeStatus, err := ch.courseAdmin.DeleteCourse(ctx, req.CourseID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewAPIError(http.StatusNotFound, "Course not found", err.Error())
		}
		return nil, response.NewAPIError(http.StatusInternalServerError, "Failed to delete course", err.Error())
	}

	return response.StatusResponse{
		Status:  codeStatus,
		Message: "Course deleted successfully",
		Data:    nil,
	}, nil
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
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request data", "Subject code is required")
	}

	codeStatus, out, err := ch.courseInfo.SearchSubjectsByCode(ctx, subjectCode)
	if err != nil {
		return nil, response.NewAPIError(codeStatus, "Failed to search subjects", err.Error())
	}

	return response.StatusResponse{
		Status:  codeStatus,
		Message: "Subjects retrieved successfully",
		Data:    out,
	}, nil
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
