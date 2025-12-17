package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
	httpDto "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/domain/entity"
	authRepo "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/domain/valueobject"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/pkg"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/pkg/response"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/utils"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/utils/auth"
	crypto "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/utils/crypto"
	"go.uber.org/zap"
)

type authService struct {
	authRepo     authRepo.AuthRepository
	config       setting.Config
	tokenManager *auth.TokenManager
	logger       *zap.Logger
	redisClient  *redis.Client
}

func (a *authService) Me(ctx context.Context, token string) (*httpDto.MeRes, error) {
	claims, err := a.tokenManager.ParseJwtTokenSubject(token)
	if err != nil {
		return nil, response.NewUnauthorizedError("invalid or expired token")
	}

	sessionKey := fmt.Sprintf("user_session:%d", claims.UserID)
	sub, err := a.redisClient.Get(ctx, sessionKey).Result()
	if err != nil || sub != claims.Subject {
		return nil, response.NewUnauthorizedError("session revoked or rotated")
	}

	user, err := a.authRepo.GetUserById(ctx, claims.UserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewNotFoundError("user")
		}
		return nil, response.NewInternalServerError(fmt.Errorf("get user by id: %w", err))

	}

	if user == nil {
		return nil, response.NewNotFoundError("user")
	}

	return &httpDto.MeRes{
		UserID:      int64(user.UserID),
		UserAccount: user.UserAccount,
		Username:    user.UserName,
		UserEmail:   user.UserEmail,
		UserPhone:   user.UserPhone,
	}, nil
}

// CreateAccount implements AuthService.
func (a *authService) CreateAccount(ctx context.Context, account *httpDto.CreateAccountReq) (*httpDto.CreateAccountRes, error) {
	// 0. Validate domain value objects
	emailVO, err := valueobject.NewEmail(account.Email)
	if err != nil {
		return nil, response.NewValidationError(err.Error())
	}
	if err := valueobject.ValidatePassword(account.Password); err != nil {
		return nil, response.NewValidationError(err.Error())
	}

	// Check username exists
	userFound, err := a.authRepo.CheckUserExist(ctx, emailVO.String())
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("check email exist: %w", err))
	}
	if userFound {
		return nil, response.NewConflictError("email already exists")
	}

	salt, err := crypto.GenerateSalt(16)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("generate salt: %w", err))
	}
	hashedPassword := crypto.HashPassword(account.Password, salt)

	userAccount := valueobject.UserAccountFromEmail(emailVO)

	// Set default values for new fields
	nationality := account.Nationality
	if nationality == "" {
		nationality = "Vietnamese"
	}
	ethnicity := account.Ethnicity
	if ethnicity == "" {
		ethnicity = "Kinh"
	}
	religion := account.Religion
	if religion == "" {
		religion = "None"
	}

	newAccount := &entity.Account{
		UserEmail:        emailVO.String(),
		UserAccount:      userAccount,
		UserPassword:     hashedPassword,
		UserSalt:         salt,
		UserName:         account.Name,
		UserPhone:        account.Phone,
		UserGender:       account.Gender,
		UserAddress:      account.Address,
		UserStatus:       "active",
		UserIdentityCard: account.IdentityCard,
		UserNationality:  nationality,
		UserEthnicity:    ethnicity,
		UserReligion:     religion,
		UserIsForeign:    account.IsForeign,
	}

	createdID, err := a.authRepo.CreateAccountWithTx(ctx, newAccount)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("create account: %w", err))
	}

	return &httpDto.CreateAccountRes{
		UserID:      createdID, // giả định repo trả về kiểu int64/uint
		UserAccount: userAccount,
		Username:    account.Name,
		UserEmail:   emailVO.String(),
		UserPhone:   account.Phone,
	}, nil
}

// Login implements AuthService.
func (a *authService) Login(ctx context.Context, login *httpDto.UserLoginReq) (*httpDto.UserLoginRes, error) {
	// 1. Tìm user bằng email
	userFound, err := a.authRepo.GetUserByEmail(ctx, login.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewNotFoundError("user not found")
		}
		return nil, response.NewInternalServerError(fmt.Errorf("failed to get user: %w", err))
	}

	// 2. Xác thực mật khẩu
	if !crypto.MatchingPassword(userFound.UserPassword, login.Password, userFound.UserSalt) {
		return nil, response.NewAPIError(
			http.StatusUnauthorized,
			response.ErrUnauthorized,
			"Incorrect email or password",
			nil,
		)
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
		return nil, response.NewInternalServerError(fmt.Errorf("json marshal: %w", err))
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
		fmt.Printf("Redis Eval error: %v\n", err)
		return nil, response.NewInternalServerError(fmt.Errorf("redis script: %w", err))
	}

	// 7. Tạo token JWT
	token, err := a.tokenManager.CreateToken(subToken, userFound.UserName, userFound.UserID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("token creation: %w", err))
	}

	// 8. Trả response
	return &httpDto.UserLoginRes{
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
	claims, err := a.tokenManager.ParseJwtTokenSubject(token)
	if err != nil {
		return response.NewUnauthorizedError("invalid or expired token")
	}

	sessionKey := fmt.Sprintf("user_session:%d", claims.UserID)
	subToken := claims.Subject
	userKey := "user:" + subToken

	const script = `
		local sessionKey = KEYS[1]
		local userKey    = KEYS[2]
		local expectTok  = ARGV[1]

		local current = redis.call('GET', sessionKey)
		if type(current) == 'string' and current == expectTok then
		redis.call('DEL', sessionKey)
		end
		redis.call('DEL', userKey)
		return 1
	`

	if _, err := a.redisClient.Eval(ctx, script, []string{sessionKey, userKey}, subToken).Result(); err != nil {
		return response.NewInternalServerError(fmt.Errorf("redis script: %w", err))
	}
	return nil
}

// GetUserById implements AuthService.
func (a *authService) GetUserById(ctx context.Context, userID int32) (*httpDto.GetUserByIdRes, error) {
	user, err := a.authRepo.GetUserById(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewNotFoundError("user")
		}
		return nil, response.NewInternalServerError(fmt.Errorf("get user by id: %w", err))

	}

	if user == nil {
		return nil, response.NewNotFoundError("user")
	}

	return &httpDto.GetUserByIdRes{
		UserID:      user.UserID,
		UserAccount: user.UserAccount,
		Username:    user.UserName,
		UserEmail:   user.UserEmail,
		UserPhone:   user.UserPhone,
		// Role:        role,
	}, nil
}

func (a *authService) GetStudentEnrollmentFacts(ctx context.Context, studentID string) (*entity.StudentEnrollmentFacts, error) {
	facts, err := a.authRepo.GetStudentEnrollmentFacts(ctx, studentID)
	if err != nil {
		return nil, err
	}
	return facts, nil
}

func NewAuthService(
	authRepo authRepo.AuthRepository,
	config setting.Config,
	tokenManager *auth.TokenManager,
	logger *zap.Logger,
	redisClient *redis.Client,
) AuthService {
	return &authService{
		authRepo:     authRepo,
		config:       config,
		tokenManager: tokenManager,
		logger:       logger,
		redisClient:  redisClient,
	}
}
