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
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request data", "Class ID is required")
	}

	// Convert classID to int32
	classIdInt32, err := strconv.Atoi(classID)
	if err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request data", "Class ID must be an integer")
	}

	// Call the service layer to fetch the course details
	codeStatus, out, err := ch.classService.GetClassById(ctx, int32(classIdInt32))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewAPIError(http.StatusNotFound, "Class not found", err.Error())
		}
		return nil, response.NewAPIError(http.StatusInternalServerError, "Failed to retrieve course", err.Error())
	}

	// Return the course details in the response
	return response.StatusResponse{
		Status:  codeStatus,
		Message: "Class retrieved successfully",
		Data:    out,
	}, nil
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
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request data", "Course ID must be an integer")
	}

	codeStatus, out, err := ch.classService.GetClassesByCourse(ctx, int32(courseIDInt32))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewAPIError(http.StatusNotFound, "Classes not found", err.Error())
		}
		return nil, response.NewAPIError(http.StatusInternalServerError, "Failed to retrieve classes", err.Error())
	}

	return response.StatusResponse{
		Status:  codeStatus,
		Message: "Classes retrieved successfully",
		Data:    out,
	}, nil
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
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request data", err.Error())
	}

	codeStatus, out, err := ch.classService.CreateClass(ctx, &req)
	if err != nil {
		return nil, response.NewAPIError(codeStatus, "Failed to create course", err.Error())
	}

	return response.StatusResponse{
		Status:  codeStatus,
		Message: "Class created successfully",
		Data:    out,
	}, nil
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
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request data", err.Error())
	}

	codeStatus, out, err := ch.classService.UpdateClass(ctx, &req)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewAPIError(http.StatusNotFound, "Course not found", err.Error())
		}
		return nil, response.NewAPIError(http.StatusInternalServerError, "Failed to update course", err.Error())
	}

	return response.StatusResponse{
		Status:  codeStatus,
		Message: "Class updated successfully",
		Data:    out,
	}, nil
}

// DeleteClass godoc
// @Summary      Delete class
// @Description  Delete a class by ID
// @Tags         class
// @Accept       json
// @Produce      json
// @Param        request body dto.DeleteClassReq true "Class delete payload"
// @Success      200 {object} response.StatusResponse
// @Failure      400 {object} response.APIError
// @Failure      404 {object} response.APIError
// @Failure      500 {object} response.APIError
// @Router       /class/delete [post]
func (ch *ClassHandler) DeleteClass(ctx *gin.Context) (res interface{}, err error) {
	var req dto.DeleteClassReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request data", err.Error())
	}

	codeStatus, err := ch.classService.DeleteClass(ctx, req.ClassID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewAPIError(http.StatusNotFound, "Class not found", err.Error())
		}
		return nil, response.NewAPIError(http.StatusInternalServerError, "Failed to delete course", err.Error())
	}

	return response.StatusResponse{
		Status:  codeStatus,
		Message: "Class deleted successfully",
		Data:    nil,
	}, nil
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
	// Parse class ID from the request parameters
	classID := ctx.Param("class_id")
	if classID == "" {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request data", "Class ID is required")
	}

	// Convert classID to int32
	classIdInt32, err := strconv.Atoi(classID)
	if err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request data", "Class ID must be an integer")
	}

	// Call the service layer to fetch the detailed class information
	codeStatus, out, err := ch.classService.GetClassDetails(ctx, int32(classIdInt32))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewAPIError(http.StatusNotFound, "Class not found", err.Error())
		}
		return nil, response.NewAPIError(http.StatusInternalServerError, "Failed to retrieve class details", err.Error())
	}

	// Return the detailed class information in the response
	return response.StatusResponse{
		Status:  codeStatus,
		Message: "Class details retrieved successfully",
		Data:    out,
	}, nil
}

func NewClassHandler(
	classService service.IClassService,
) *ClassHandler {
	return &ClassHandler{
		classService: classService,
	}
}
