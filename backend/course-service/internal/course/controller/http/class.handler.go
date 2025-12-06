package http

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg/response"
)

type ClassHandler struct {
	classService service.IClassService
}

// GetClassById godoc
// @Summary      Get class by ID
// @Description  Retrieve class details by class ID
// @Tags         class
// @Accept       json
// @Produce      json
// @Param        class_id   path      int  true  "Class ID"
// @Success      200 {object} response.StatusResponse{data=dto.GetClassRes}
// @Failure      400 {object} response.APIError
// @Failure      404 {object} response.APIError
// @Failure      500 {object} response.APIError
// @Router       /class/{class_id} [get]
func (ch *ClassHandler) GetClassById(ctx *gin.Context) (res interface{}, err error) {
	// Parse course ID from the request parameters
	classID := ctx.Param("class_id")
	if classID == "" {
		return nil, response.NewAPIError(http.StatusBadRequest, response.ErrValidationFailed, "Invalid request data", "Class ID is required")
	}

	// Convert classID to int32
	classIdInt32, err := strconv.Atoi(classID)
	if err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, response.ErrValidationFailed, "Invalid request data", "Class ID must be an integer")
	}

	// Call the service layer to fetch the course details
	out, err := ch.classService.GetClassById(ctx, int32(classIdInt32))
	if err != nil {
		return nil, err
	}
	// Return the course details in the response
	return out, nil
} 

// GetClassesByCourse godoc
// @Summary      Get class by course ID
// @Description  Retrieve class details by course ID
// @Tags         class
// @Accept       json
// @Produce      json
// @Param        course_id   path      int  true  "Course ID"
// @Success      200 {object} response.StatusResponse{data=[]dto.GetClassRes}
// @Failure      400 {object} response.APIError
// @Failure      404 {object} response.APIError
// @Failure      500 {object} response.APIError
// @Router       /class/course/{course_id} [get]
func (ch *ClassHandler) GetClassesByCourse(ctx *gin.Context) (res interface{}, err error) {
	courseID := ctx.Param("course_id")

	courseIDInt32, err := strconv.Atoi(courseID)
	if err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, response.ErrValidationFailed, "Invalid request data", "Course ID must be an integer")
	}

	out, err := ch.classService.GetClassesByCourseID(ctx, int32(courseIDInt32))
	if err != nil {
		return nil, err
	}

	return out, nil
}

// CreateClass godoc
// @Summary      Create a new class
// @Description  Create a new class record
// @Tags         class
// @Accept       json
// @Produce      json
// @Param        request body dto.CreateClassReq true "Class creation payload"
// @Success      201 {object} response.StatusResponse{data=dto.CreateClassRes}
// @Failure      400 {object} response.APIError
// @Failure      500 {object} response.APIError
// @Router       /class/create [post]
func (ch *ClassHandler) CreateClass(ctx *gin.Context) (res interface{}, err error) {
	var req dto.CreateClassReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewValidationError(err.Error())
	}

	out, err := ch.classService.CreateClass(ctx, &req)
	if err != nil {
		return nil, err
	}

	return response.NewCreatedResponse(out),nil 
}

// UpdateClass godoc
// @Summary      Update class
// @Description  Update class details
// @Tags         class
// @Accept       json
// @Produce      json
// @Param        request body dto.UpdateClassReq true "Class update payload"
// @Success      200 {object} response.StatusResponse{data=dto.UpdateClassRes}
// @Failure      400 {object} response.APIError
// @Failure      404 {object} response.APIError
// @Failure      500 {object} response.APIError
// @Router       /class/update [post]
func (ch *ClassHandler) UpdateClass(ctx *gin.Context) (res interface{}, err error) {
	var req dto.UpdateClassReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewValidationError(err.Error())

	}

	out, err := ch.classService.UpdateClass(ctx, &req)
	if err != nil {
		return nil, err
	}

	return out, nil
}

// DeleteClass godoc
// @Summary      Delete class
// @Description  Delete a class by ID
// @Tags         class
// @Accept       json
// @Produce      json
// @Param        request body dto.DeleteClassReq true "Class delete payload"
// @Success      200 {object} response.StatusResponse{data=dto.MessageRes}
// @Failure      400 {object} response.APIError
// @Failure      404 {object} response.APIError
// @Failure      500 {object} response.APIError
// @Router       /class/delete [post]
func (ch *ClassHandler) DeleteClass(ctx *gin.Context) (res interface{}, err error) {
	var req dto.DeleteClassReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, response.ErrValidationFailed, "Invalid request data", err.Error())
	}

	err = ch.classService.DeleteClass(ctx, req.ClassID)
	if err != nil {
		return nil, err
	}

	return dto.MessageRes{Message: "Class deleted successfully"}, nil
}

// GetClassDetails godoc
// @Summary      Get detailed class information
// @Description  Retrieve detailed class information including subject, lecturer, schedule, etc.
// @Tags         class
// @Accept       json
// @Produce      json
// @Param        class_id   path      int  true  "Class ID"
// @Success      200 {object} response.StatusResponse{data=dto.ClassDetailsRes}
// @Failure      400 {object} response.APIError
// @Failure      404 {object} response.APIError
// @Failure      500 {object} response.APIError
// @Router       /class/{class_id}/details [get]
func (ch *ClassHandler) GetClassDetails(ctx *gin.Context) (res interface{}, err error) {
	classIDStr := ctx.Param("class_id")
	if classIDStr == "" {
		return nil, response.NewValidationError("class_id is required")
	}
	classID, err := strconv.ParseInt(classIDStr, 10, 64)
	if err != nil || classID <= 0 {
		return nil, response.NewValidationError("class_id must be a positive integer")
	}

	// Call the service layer to fetch the detailed class information
	out, err := ch.classService.GetClassDetails(ctx, int32(classID))
	if err != nil {
		return nil, err
	}

	return out, nil
}

func NewClassHandler(
	classService service.IClassService,
) *ClassHandler {
	return &ClassHandler{
		classService: classService,
	}
}
