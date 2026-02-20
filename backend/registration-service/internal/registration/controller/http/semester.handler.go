package http

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/usecase/semester"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/utils"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/utils/auth"
)

type SemesterHandler struct {
	createSemesterUsecase  *semester.CreateSemesterUsecase
	listSemestersUsecase   *semester.ListSemestersUsecase
	getSemesterByIDUsecase *semester.GetSemesterByIDUsecase
	cookieManager          *auth.CookieManager
	tokenManager           *auth.TokenManager
}

// CreateSemester godoc
// @Summary Create semester
// @Description Admin tạo học kỳ mới
// @Tags semester
// @Accept json
// @Produce json
// @Param request body dto.CreateSemesterReq true "Create semester request"
// @Success 201 {object} response.StatusResponse{data=dto.CreateSemesterRes} "Semester created"
// @Failure 400 {object} response.APIError "Invalid request"
// @Failure 401 {object} response.APIError "Unauthorized"
// @Failure 500 {object} response.APIError "Failed to create semester"
// @Router /semester/create [post]
func (sh *SemesterHandler) CreateSemester(ctx *gin.Context) (res interface{}, err error) {
	var req dto.CreateSemesterReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewValidationError(err.Error())
	}
	validation, exists := ctx.Get("validation")
	if exists {
		if apiErr := utils.ValidateStruct(req, validation.(*validator.Validate)); apiErr != nil {
			return nil, apiErr
		}
	}

	sem, err := sh.createSemesterUsecase.Execute(ctx.Request.Context(), &req)
	if err != nil {
		return nil, err
	}

	return response.NewCreatedResponse(sem), nil
}


// ListSemester godoc
// @Summary List all semester
// @Description Liệt kê tất cả học kỳ 
// @Tags semester
// @Accept json
// @Produce json
// @Success 200 {object} response.StatusResponse{data=dto.SemestersRes} "List of semesters"
// @Failure 400 {object} response.APIError "Invalid request"
// @Failure 401 {object} response.APIError "Unauthorized"
// @Failure 500 {object} response.APIError "Failed to get semester"
// @Router /semester [get]
func (sh *SemesterHandler) ListSemesters(ctx *gin.Context) (res interface{}, err error) {
	semesters, err := sh.listSemestersUsecase.Execute(ctx.Request.Context())
	if err != nil {
		return nil, err
	}
	return semesters, nil
}


// GetSemesterByID godoc
// @Summary Get semester by ID
// @Description Lấy thông tin học kỳ theo ID
// @Tags semester
// @Accept json
// @Produce json
// @Param semesterID path int true "Semester ID"
// @Success 200 {object} response.StatusResponse{data=dto.SemesterRes} "Semester details"
// @Failure 400 {object} response.APIError "Invalid semester ID"
// @Failure 401 {object} response.APIError "Unauthorized"
// @Failure 500 {object} response.APIError "Failed to get semester"
// @Router /semester/{semesterID} [get]
func (sh *SemesterHandler) GetSemesterByID(ctx *gin.Context) (res interface{}, err error) {
	semesterIDInt32, err := strconv.Atoi(ctx.Param("semesterID") )
	if err != nil {
		return nil, response.NewValidationError("Invalid semester ID")
	}	

	sem, err := sh.getSemesterByIDUsecase.Execute(ctx.Request.Context(), int32(semesterIDInt32))
	if err != nil {
		return nil, err
	}
	return sem, nil
}

func NewSemesterHandler(
	createSemesterUsecase *semester.CreateSemesterUsecase,
	listSemestersUsecase *semester.ListSemestersUsecase,
	getSemesterByIDUsecase *semester.GetSemesterByIDUsecase,
	cookieManager *auth.CookieManager,
	tokenManager *auth.TokenManager,
) *SemesterHandler {
	return &SemesterHandler{
		createSemesterUsecase:  createSemesterUsecase,
		listSemestersUsecase:   listSemestersUsecase,
		getSemesterByIDUsecase: getSemesterByIDUsecase,
		cookieManager:          cookieManager,
		tokenManager:           tokenManager,
	}
}