package http

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/pkg/response"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/utils"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/utils/auth"
)

type AuthHandler struct {
	service service.AuthService
	cookieManager *auth.CookieManager
}


// CreateAccount godoc
// @Summary Tạo tài khoản người dùng mới
// @Description Tạo tài khoản người dùng với thông tin đăng ký
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body dto.CreateAccountReq true "Thông tin đăng ký người dùng"
// @Success 200 {object} response.StatusResponse
// @Failure 400 {object} response.APIError
// @Failure 409 {object} response.APIError
// @Failure 500 {object} response.APIError
// @Router /auth/register [post]
func (ah *AuthHandler) CreateAccount(ctx *gin.Context) (res interface{}, err error) {
	// Implementation for creating an account
	var req dto.CreateAccountReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request data", err.Error()) 
	}
	validation, exists := ctx.Get("validation")
	if !exists {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request", "Validation not found")
	}
	if apiErr := utils.ValidateStruct(req, validation.(*validator.Validate)); apiErr != nil {
		return nil, apiErr
	}

	codeStatus, err := ah.service.CreateAccount(ctx, &req)
	if err != nil {
		return nil, response.NewAPIError(http.StatusInternalServerError, "Failed to create account", err.Error())
	}
	
	return response.StatusResponse{
		Status: codeStatus,
		Message: "Account created successfully",
		Data: nil,
	}, nil
}


// Login godoc
// @Summary Đăng nhập người dùng
// @Description Đăng nhập người dùng với email và mật khẩu, nhận về token truy cập
// @Tags Auth
// @Accept json
// @Produce json
// @Param payload body dto.UserLoginReq true "Thông tin đăng nhập người dùng"
// @Success 200 {object} response.StatusResponse{data=dto.UserLoginRes}
// @Failure 400 {object} response.APIError
// @Failure 401 {object} response.APIError
// @Failure 500 {object} response.APIError
// @Router /auth/login [post]
func (ah *AuthHandler) Login(ctx *gin.Context) (res interface{}, err error) {
	// Implementation for user login
	var req dto.UserLoginReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request data", err.Error())
	}

	validation, exists := ctx.Get("validation")
	if !exists {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request", "Validation not found")
	}

	if apiErr := utils.ValidateStruct(req, validation.(*validator.Validate)); apiErr != nil {
		return nil, apiErr
	}

	statusCode, loginRes, err := ah.service.Login(ctx, &req)
	if err != nil {
		return nil, response.NewAPIError(statusCode, "Failed to login", err.Error())
	}	

	ah.cookieManager.SetTokenCookie(ctx, loginRes.Token)

	return response.StatusResponse{
		Status: statusCode,
		Message: "Login successful",
		Data: loginRes,
	}, nil
}


// Logout godoc
// @Summary Đăng xuất người dùng
// @Description Đăng xuất người dùng hiện tại, xóa token khỏi cookie
// @Tags Auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.StatusResponse "Đăng xuất thành công"
// @Failure 401 {object} response.APIError "Không xác thực được người dùng"
// @Failure 500 {object} response.APIError "Lỗi máy chủ khi đăng xuất"
// @Router /auth/logout [post]
func (ah *AuthHandler) Logout(ctx *gin.Context) (res interface{}, err error) {
	// Implementation for user logout
	token, err := ah.cookieManager.GetTokenFromCookie(ctx)
	if err != nil {
		return nil, response.NewAPIError(http.StatusUnauthorized, "Unauthorized", "Invalid or missing token")
	}

	if err := ah.service.Logout(ctx, token); err != nil {
		return nil, response.NewAPIError(http.StatusInternalServerError, "Failed to logout", err.Error())
	}

	ah.cookieManager.ClearTokenCookie(ctx)

	return response.StatusResponse{
		Status: http.StatusOK,
		Message: "Logout successful",
	}, nil
}

// GetUserById godoc
// @Summary Lấy thông tin người dùng theo ID
// @Description Lấy thông tin chi tiết của người dùng dựa trên ID
// @Tags Auth
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} response.StatusResponse{data=dto.GetUserByIdRes}
// @Failure 400 {object} response.APIError
// @Failure 404 {object} response.APIError
// @Failure 500 {object} response.APIError
// @Router /auth/user/{id} [get]
func (ah *AuthHandler) GetUserById(ctx *gin.Context) (res interface{}, err error) {
	userIDStr := ctx.Param("id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid user ID", "User ID must be a number")
	}

	statusCode, user, err := ah.service.GetUserById(ctx, int32(userID))
	if err != nil {
		return nil, response.NewAPIError(statusCode, "Failed to get user", err.Error())
	}

	return response.StatusResponse{
		Status:  statusCode,
		Message: "User retrieved successfully",
		Data:    user,
	}, nil
}


func NewAuthHandler(service service.AuthService, cookieManager *auth.CookieManager) *AuthHandler {
	return &AuthHandler{
		service: service,
		cookieManager: cookieManager,
	}
}