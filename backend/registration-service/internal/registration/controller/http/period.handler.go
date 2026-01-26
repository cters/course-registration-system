package http

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/utils"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/utils/auth"
)

type RegistrationPeriodHandler struct {
	periodService       service.RegistrationPeriodService
	cookieManager *auth.CookieManager
	tokenManager  *auth.TokenManager
}

// GetRegistrationPeriodById godoc
// @Summary Get registration period by ID
// @Description Lấy thông tin đợt đăng ký theo ID
// @Tags Registration Period 
// @Produce json
// @Param periodID path int true "Period ID"
// @Success 200 {object} response.StatusResponse{data=dto.RegistrationPeriodsRes} "Registration period details"
// @Failure 400 {object} response.APIError "Invalid period ID"
// @Failure 404 {object} response.APIError "Period not found"
// @Failure 500 {object} response.APIError "Failed to get registration period"
// @Router /period/{periodID} [get]
func (rr *RegistrationPeriodHandler) GetRegistrationPeriodById(ctx *gin.Context) (res interface{}, err error) {
	periodIDRaw := ctx.Param("periodID")
	periodIDInt64, err := strconv.ParseInt(periodIDRaw, 10, 32)
	if err != nil {
		return nil, response.NewValidationError("periodID must be integer")
	}
	periodID := int32(periodIDInt64)

	period, err := rr.periodService.GetRegistrationPeriodById(ctx.Request.Context(), periodID)
	if err != nil {
		return nil, response.AsAPIError(err)
	}

	return period, nil
}


// CloseRegistrationPeriod godoc
// @Summary Close a registration period
// @Description Admin đóng đợt đăng ký (đặt is_active = false)
// @Tags Registration Period 
// @Produce json
// @Param periodID path int true "Period ID"
// @Success 200 {object} response.StatusResponse{data=dto.CloseRegistrationPeriodResponse} "Registration period closed"
// @Failure 400 {object} response.APIError "Invalid period ID"
// @Failure 500 {object} response.APIError "Failed to close period"
// @Router /period/{periodID}/close [patch]
func (rr *RegistrationPeriodHandler) CloseRegistrationPeriod(ctx *gin.Context) (res interface{}, err error) {
	periodIDRaw := ctx.Param("periodID")
	periodIDInt64, err := strconv.ParseInt(periodIDRaw, 10, 32)
	if err != nil {
		return nil, response.NewValidationError("periodID must be integer")
	}
	periodID := int32(periodIDInt64)

	if err := rr.periodService.CloseRegistrationPeriod(ctx.Request.Context(), periodID); err != nil {
		return nil, response.AsAPIError(err)
	}

	response := dto.CloseRegistrationPeriodResponse{
		PeriodID: periodID,
		IsActive: false,
	}
	return response, nil
}


// OpenRegistrationPeriod godoc
// @Summary Open a registration period
// @Description Admin mở đợt đăng ký (đặt is_active = true)
// @Tags Registration Period 
// @Produce json
// @Param periodID path int true "Period ID"
// @Success 200 {object} response.StatusResponse{data=dto.OpenRegistrationPeriodResponse} "Registration period opened"
// @Failure 400 {object} response.APIError "Invalid period ID"
// @Failure 500 {object} response.APIError "Failed to open period"
// @Router /period/{periodID}/open [patch]
func (rr *RegistrationPeriodHandler) OpenRegistrationPeriod(ctx *gin.Context) (res interface{}, err error) {
		periodIDRaw := ctx.Param("periodID")
		periodIDInt64, err := strconv.ParseInt(periodIDRaw, 10, 32)
		if err != nil {
		return nil, response.NewValidationError("periodID must be integer")
		}
		periodID := int32(periodIDInt64)

		if err := rr.periodService.OpenRegistrationPeriod(ctx.Request.Context(), periodID); err != nil {
		return nil, response.AsAPIError(err)
		}

		response := dto.OpenRegistrationPeriodResponse{
				PeriodID: periodID,
				IsActive: true,
		}
		return response, nil
}


// CreateRegistrationPeriod godoc
// @Summary Create registration period
// @Description Admin tạo đợt đăng ký mới
// @Tags Registration Period 
// @Accept json
// @Produce json
// @Param request body dto.CreateRegistrationPeriodReq true "Create registration period request"
// @Success 201 {object} response.StatusResponse{data=dto.RegistrationPeriodsRes} "Registration period created"
// @Failure 400 {object} response.APIError "Invalid request"
// @Failure 401 {object} response.APIError "Unauthorized"
// @Failure 500 {object} response.APIError "Failed to create registration period"
// @Router /period/create [post]
func (rr *RegistrationPeriodHandler) CreateRegistrationPeriod(ctx *gin.Context) (res interface{}, err error) {
	var req dto.CreateRegistrationPeriodReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewValidationError(err.Error())
	}
	validation, exists := ctx.Get("validation")
	if exists {
		if apiErr := utils.ValidateStruct(req, validation.(*validator.Validate)); apiErr != nil {
			return nil, apiErr
		}
	}
	
	period, err := rr.periodService.CreateRegistrationPeriod(ctx.Request.Context(), &req)
	if err != nil {
		return nil, response.AsAPIError(err)
	}

	return response.NewCreatedResponse(period), nil
}


// GetRegistrationPeriods godoc
// @Summary Get registration periods
// @Description Lấy danh sách đợt đăng ký môn học với hỗ trợ lọc và phân trang
// @Tags Registration Period 
// @Accept json
// @Produce json
	// @Param semester_id query integer false "Lọc theo ID kỳ học"
	// @Param is_active query boolean false "Lọc theo trạng thái (true/false)"
	// @Param page query integer false "Trang hiện tại" default(1)
	// @Param limit query integer false "Số bản ghi mỗi trang" default(20)
// @Success 200 {object} response.StatusResponse{data=dto.PaginatedRegistrationPeriodsRes} "Paginated list of registration periods"
// @Failure 400 {object} response.APIError "Invalid request data"
// @Failure 500 {object} response.APIError "Failed to get registration periods"
// @Router /period [get]
func (rr *RegistrationPeriodHandler) GetRegistrationPeriods(ctx *gin.Context) (res interface{}, err error) {
	var filter dto.GetRegistrationPeriodsFilterReq
	if err := ctx.ShouldBindQuery(&filter); err != nil {
		return nil, response.NewValidationError(err.Error())
	}

	// Set default pagination values
	if filter.Page == 0 {
		filter.Page = 1
	}
	if filter.Limit == 0 {
		filter.Limit = 20
	}

	// Ensure limit doesn't exceed maximum
	if filter.Limit > 100 {
		filter.Limit = 100
	}

	periods, err := rr.periodService.GetRegistrationPeriodsWithFilter(ctx.Request.Context(), &filter)
	if err != nil {
		return nil, response.AsAPIError(err)
	}
	return periods, nil
}


func NewRegistrationPeriodHandler(
	periodService service.RegistrationPeriodService,
	cookieManager *auth.CookieManager,
	tokenManager *auth.TokenManager,
) *RegistrationPeriodHandler {
	return &RegistrationPeriodHandler{
		periodService:       periodService,
		cookieManager: cookieManager,
		tokenManager:  tokenManager,
	}
}
