package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	httpDto "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/domain/entity"
	authRepo "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/domain/repository"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/pkg"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/utils"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/utils/auth"
	crypto "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/utils/crypto"
	"go.uber.org/zap"
)

type authService struct {
	authRepo authRepo.AuthRepository	
	config setting.Config
	tokenManager *auth.TokenManager
	logger *zap.Logger
	redisClient *redis.Client
}

// CreateAccount implements AuthService.
func (a *authService) CreateAccount(ctx context.Context, account *httpDto.CreateAccountReq) (int, error) {
	// Check username exists 
	userFound, err := a.authRepo.CheckUserExist(ctx, account.Email)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	if userFound {
		return http.StatusConflict, errors.New("email already exist")
	}

	// role := "guest"
	// if account.Role != nil {
	// 	role = *account.Role
	// }

	salt, err := crypto.GenerateSalt(16)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	hashedPassword := crypto.HashPassword(account.Password, salt)

	newAccount := &entity.Account{
		UserEmail: account.Email,
		UserAccount: strings.Split(account.Email, "@")[0],
		UserPassword: hashedPassword,
		UserSalt: salt,
		UserName: account.Name,
		UserPhone: account.Phone,
	}

	_, err = a.authRepo.CreateAccountWithTx(ctx, newAccount)
	if err != nil {
		return http.StatusInternalServerError, fmt.Errorf("failed to create account: %w", err) 
	}

	// _, err = qtx.AssignRoleToUser(ctx, database.AssignRoleToUserParams{
	// 	UserID: _UserID,
	// 	RoleID: roleFound.RoleID,
	// })
	// if err != nil {
	// 	return  response.ErrCodeInternal, fmt.Errorf("failed to assign role: %w",err)
	// }
	return http.StatusCreated, nil
}

// Login implements AuthService.
func (a *authService) Login(ctx context.Context, login *httpDto.UserLoginReq) (int, *httpDto.UserLoginRes, error) {
	// 1. Tìm user bằng email
	userFound, err := a.authRepo.GetUserByEmail(ctx, login.Email)
	if err != nil {
		return http.StatusNotFound, nil, err
	}

	// 2. Xác thực mật khẩu
	if !crypto.MatchingPassword(userFound.UserPassword, login.Password, userFound.UserSalt) {
		return http.StatusUnauthorized, nil, errors.New("incorrect password")
	}

	// 3. Chuẩn bị dữ liệu cho session
	userID := userFound.UserID
	sessionKey := fmt.Sprintf("user_session:%d", userID)
	ttl := time.Duration(a.config.RedisExpire) * time.Minute
	subToken := utils.GenerateTokenUUID(int(userID))
	ttlSeconds := int(ttl.Seconds())

	// 4. Chuẩn bị dữ liệu user dạng JSON
	userData := map[string]interface{}{
		"user_id":      userFound.UserID,
		"user_account": userFound.UserAccount,
		"user_name":    userFound.UserName,
		"user_email":   userFound.UserEmail,
		"user_phone":   userFound.UserPhone,
	}
	userDataJSON, err := json.Marshal(userData)
	if err != nil {
		return http.StatusInternalServerError, nil, fmt.Errorf("json marshal error: %w", err)
	}

	// 5. Lua script xử lý session atomic
	script := `
local sessionKey = KEYS[1]
local ttl = tonumber(ARGV[1])
local newToken = ARGV[2]
local userDataJSON = ARGV[3]

-- Kiểm tra và xóa session cũ
local oldToken = redis.call('GET', sessionKey)
if type(oldToken) == 'string' and oldToken ~= '' then
    redis.call('DEL', 'user:' .. oldToken)
end

-- Lưu session mới
redis.call('SET', sessionKey, newToken, 'EX', ttl)
redis.call('SET', 'user:' .. newToken, userDataJSON, 'EX', ttl)

return 1
`

	// 6. Thực thi Lua script
	_, err = a.redisClient.Eval(ctx, script, []string{sessionKey}, ttlSeconds, subToken, userDataJSON).Result()
	if err != nil {
		return http.StatusInternalServerError, nil, fmt.Errorf("redis script error: %w", err)
	}

	// 7. Tạo token JWT
	token, err := a.tokenManager.CreateToken(subToken, userFound.UserName, userFound.UserID)
	if err != nil {
		return http.StatusUnauthorized, nil, err
	}

	// 8. Trả response
	return http.StatusOK, &httpDto.UserLoginRes{
		UserID:      userFound.UserID,
		UserAccount: userFound.UserAccount,
		Username:    userFound.UserName,
		UserEmail:   userFound.UserEmail,
		UserPhone:   userFound.UserPhone,
		Token:       token,
	}, nil
}


// Logout implements AuthService.
func (a *authService) Logout(ctx context.Context, token string) error {
	return nil
}

// GetUserById implements AuthService.
func (a *authService) GetUserById(ctx context.Context, userID int32) (int, *httpDto.GetUserByIdRes, error) {
	user, err := a.authRepo.GetUserById(ctx, userID)
	if err != nil {
		return http.StatusInternalServerError, nil, fmt.Errorf("failed to get user: %w", err)
	}
	
	if user == nil {
		return http.StatusNotFound, nil, errors.New("user not found")
	}

	// For now, we'll return "student" as default role
	// In a real implementation, you'd query the user roles table
	role := "student"

	return http.StatusOK, &httpDto.GetUserByIdRes{
		UserID:      user.UserID,
		UserAccount: user.UserAccount,
		Username:    user.UserName,
		UserEmail:   user.UserEmail,
		UserPhone:   user.UserPhone,
		Role:        role,
	}, nil
}

func NewAuthService(
	authRepo authRepo.AuthRepository, 
	config setting.Config,
	tokenManager *auth.TokenManager,
	logger *zap.Logger,
	redisClient *redis.Client,
) AuthService {
	return &authService{
		authRepo: authRepo,
		config: config,
		tokenManager: tokenManager,
		logger: logger,
		redisClient: redisClient,
	}
}
