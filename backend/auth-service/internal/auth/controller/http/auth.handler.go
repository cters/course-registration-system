package http

import (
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
// @Success 200 {object} response.StatusResponse{data=dto.CreateAccountRes}
// @Failure 400 {object} response.APIError
// @Failure 409 {object} response.APIError
// @Failure 500 {object} response.APIError
// @Router /auth/register [post]
func (ah *AuthHandler) CreateAccount(ctx *gin.Context) (res interface{}, err error) {
	var req dto.CreateAccountReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewValidationError(err.Error())
	}

	validation, ok := ctx.Get("validation")
	if !ok {
		return nil, response.NewValidationError("validation engine missing")
	}
	if apiErr := utils.ValidateStruct(req, validation.(*validator.Validate)); apiErr != nil {
		return nil, apiErr
	}

	res, err = ah.service.CreateAccount(ctx, &req)
	if err != nil {
		return nil, err
	}
	
	return response.NewCreatedResponse(res), nil 
}


// Login godoc
// @Summary Đăng nhập người dùng
// @Description Đăng nhập bằng email & mật khẩu, nhận access token (JWT)
// @Tags Auth
// @Accept json
// @Produce json
// @Param payload body dto.UserLoginReq true "Thông tin đăng nhập người dùng"
// @Success 200 {object} dto.UserLoginRes
// @Failure 400 {object} response.APIError
// @Failure 401 {object} response.APIError
// @Failure 404 {object} response.APIError
// @Failure 500 {object} response.APIError
// @Router /auth/login [post]
func (ah *AuthHandler) Login(ctx *gin.Context) (res interface{}, err error) {
	var req dto.UserLoginReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewValidationError(err.Error())
	}

	validation, ok := ctx.Get("validation")
	if !ok {
		return nil, response.NewValidationError("validation engine missing")
	}

	if apiErr := utils.ValidateStruct(req, validation.(*validator.Validate)); apiErr != nil {
		return nil, apiErr
	}

	loginRes, err := ah.service.Login(ctx, &req)
	if err != nil {
		return nil, err
	}
	ah.cookieManager.SetTokenCookie(ctx, loginRes.Token)

	return loginRes, nil 
}


// Logout godoc
// @Summary Đăng xuất người dùng
// @Description Đăng xuất người dùng hiện tại, xóa token khỏi cookie
// @Tags Auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.StatusResponse{data=dto.MessageRes} "Đăng xuất thành công"
// @Failure 401 {object} response.APIError "Không xác thực được người dùng"
// @Failure 500 {object} response.APIError "Lỗi máy chủ khi đăng xuất"
// @Router /auth/logout [post]
func (ah *AuthHandler) Logout(ctx *gin.Context) (res interface{}, err error) {
	token, err := ah.cookieManager.GetTokenFromCookie(ctx)
	if err != nil {
		return nil, response.NewUnauthorizedError("missing or invalid token")
	}

	if err := ah.service.Logout(ctx, token); err != nil {
		return nil, err
	}

	ah.cookieManager.ClearTokenCookie(ctx)

	return dto.MessageRes{Message: "Logout successful"}, nil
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
		return nil, response.NewValidationError("User ID must be a number")
	}
	if userID <= 0 {
		return nil, response.NewValidationError("User ID must be a positive integer")
	}

	user, err := ah.service.GetUserById(ctx, int32(userID))
	if err != nil {
		return nil, err 
	}

	return user, nil 
}


// Me godoc
// @Summary Thông tin người dùng hiện tại
// @Tags Auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.StatusResponse{data=dto.MeRes}
// @Failure 401 {object} response.APIError
// @Router /auth/me [get]
func (ah *AuthHandler) Me(ctx *gin.Context) (interface{}, error) {
	token, err := ah.cookieManager.GetTokenFromCookie(ctx); 
	if err != nil || token == ""{
		return nil, response.NewUnauthorizedError("missing or invalid token")
	}

	u, svcErr := ah.service.Me(ctx, token)
	if svcErr != nil {
		return nil, svcErr
	}
	return &dto.MeRes{
		UserID:      u.UserID,
		UserAccount: u.UserAccount,
		Username:    u.Username,
		UserEmail:   u.UserEmail,
		UserPhone:   u.UserPhone,
	}, nil
}



func NewAuthHandler(service service.AuthService, cookieManager *auth.CookieManager) *AuthHandler {
	return &AuthHandler{
		service: service,
		cookieManager: cookieManager,
	}
}