package service

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
	httpDto "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/domain/entity"
	authRepo "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/domain/valueobject"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/infrastructure/cache"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/infrastructure/serialization"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/pkg"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/pkg/response"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/utils"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/utils/auth"
	crypto "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/utils/crypto"
	"go.uber.org/zap"
)

type authService struct {
	authRepo     authRepo.AuthRepository
	cacheExecutor *cache.AsyncCacheExecutor
	config       setting.Config
	tokenManager *auth.TokenManager
	logger       *zap.Logger
	redisClient  *redis.Client
}

var loginSessionScript = redis.NewScript(`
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
`)

func (a *authService) getUserProfileFromCache(ctx context.Context, userID int32) (*entity.Account, error) {
	cacheKey := fmt.Sprintf(cache.UserProfileCacheKeyPattern, userID)
	cached, err := a.redisClient.Get(ctx, cacheKey).Result()
	if err == redis.Nil {
		return nil, nil // Cache miss, not an error
	}
	if err != nil {
		cache.LogCacheError(a.logger, "get_user_profile", err)
		return nil, nil // Graceful fallback to DB on Redis error
	}

	// PERF: Use CacheableUserProfile struct for fast deserialization (jsoniter optimized)
	var cachedData cache.CacheableUserProfile
	decoder := serialization.JSON.NewDecoder(bytes.NewReader([]byte(cached)))
	if err := decoder.Decode(&cachedData); err != nil {
		cache.LogCacheError(a.logger, "decode_user_profile", err)
		return nil, nil // Graceful fallback to DB on unmarshal error
	}
	
	// PERF: Convert to entity.Account without intermediate allocations
	user := &entity.Account{
		UserID:           cachedData.UserID,
		UserAccount:      cachedData.UserAccount,
		UserEmail:        cachedData.UserEmail,
		UserName:         cachedData.UserName,
		UserPhone:        cachedData.UserPhone,
		UserGender:       cachedData.UserGender,
		UserAddress:      cachedData.UserAddress,
		UserStatus:       cachedData.UserStatus,
		UserIdentityCard: cachedData.UserIdentityCard,
		UserNationality:  cachedData.UserNationality,
		UserEthnicity:    cachedData.UserEthnicity,
		UserReligion:     cachedData.UserReligion,
		UserIsForeign:    cachedData.UserIsForeign,
		StudentID: cachedData.StudentID,
	}
	return user, nil
}

// getUserLoginInfoFromCache retrieves user login info from Redis cache
func (a *authService) getUserLoginInfoFromCache(ctx context.Context, email string) (*entity.Account, error) {
	cacheKey := fmt.Sprintf(cache.UserLoginInfoCacheKeyPattern, email)
	cached, err := a.redisClient.Get(ctx, cacheKey).Result()
	if err == redis.Nil {
		return nil, nil // Cache miss
	}
	if err != nil {
		cache.LogCacheError(a.logger, "get_user_login_info", err)
		return nil, nil // Graceful fallback
	}

	var cachedData cache.CacheableUserLoginInfo
	decoder := serialization.JSON.NewDecoder(bytes.NewReader([]byte(cached)))
	if err := decoder.Decode(&cachedData); err != nil {
		cache.LogCacheError(a.logger, "decode_user_login_info", err)
		return nil, nil
	}

	return &entity.Account{
		UserID:       cachedData.UserID,
		UserAccount:  cachedData.UserAccount,
		UserEmail:    cachedData.UserEmail,
		UserName:     cachedData.UserName,
		UserPhone:    cachedData.UserPhone,
		UserPassword: cachedData.UserPassword,
		UserSalt:     cachedData.UserSalt,
		UserStatus:   cachedData.UserStatus,
		StudentID:    cachedData.StudentID,
	}, nil
}

// setUserLoginInfoCache stores user login info in Redis cache
func (a *authService) setUserLoginInfoCache(ctx context.Context, user *entity.Account) error {
	cacheKey := fmt.Sprintf(cache.UserLoginInfoCacheKeyPattern, user.UserEmail)

	cacheData := &cache.CacheableUserLoginInfo{
		UserID:       user.UserID,
		UserAccount:  user.UserAccount,
		UserEmail:    user.UserEmail,
		UserName:     user.UserName,
		UserPhone:    user.UserPhone,
		UserPassword: user.UserPassword,
		UserSalt:     user.UserSalt,
		UserStatus:   user.UserStatus,
		StudentID:    user.StudentID,
	}

	buf := cache.AcquireBuffer()
	defer cache.ReleaseBuffer(buf)

	encoder := serialization.JSON.NewEncoder(buf)
	if err := encoder.Encode(cacheData); err != nil {
		cache.LogCacheError(a.logger, "encode_user_login_info", err)
		return nil
	}

	if err := a.redisClient.Set(ctx, cacheKey, buf.Bytes(), cache.UserLoginInfoCacheTTL).Err(); err != nil {
		cache.LogCacheError(a.logger, "set_user_login_info", err)
		return nil
	}
	return nil
}

// setUserProfileCache stores user profile in Redis cache (non-sensitive fields only)
// PERF: Uses CacheableUserProfile struct instead of map for faster JSON marshalling
// PERF: Reuses buffer pool to reduce GC pressure
func (a *authService) setUserProfileCache(ctx context.Context, user *entity.Account) error {
	cacheKey := fmt.Sprintf(cache.UserProfileCacheKeyPattern, user.UserID)
	
	// PERF: Fixed-size struct instead of map[string]interface{} (no runtime type checks)
	cacheData := &cache.CacheableUserProfile{
		UserID:           user.UserID,
		UserAccount:      user.UserAccount,
		UserEmail:        user.UserEmail,
		UserName:         user.UserName,
		UserPhone:        user.UserPhone,
		UserGender:       user.UserGender,
		UserAddress:      user.UserAddress,
		UserStatus:       user.UserStatus,
		UserIdentityCard: user.UserIdentityCard,
		UserNationality:  user.UserNationality,
		UserEthnicity:    user.UserEthnicity,
		UserReligion:     user.UserReligion,
		UserIsForeign:    user.UserIsForeign,
		StudentID:       user.StudentID,
	}
	
	// PERF: Get buffer from pool to reduce allocation pressure
	buf := cache.AcquireBuffer()
	defer cache.ReleaseBuffer(buf)
	
	// PERF: jsoniter Marshal with buffer (2-3x faster than encoding/json)
	encoder := serialization.JSON.NewEncoder(buf)
	if err := encoder.Encode(cacheData); err != nil {
		cache.LogCacheError(a.logger, "encode_user_profile", err)
		return nil // Non-critical, continue without cache
	}
	
	// Use buffer bytes instead of creating new byte slice
	if err := a.redisClient.Set(ctx, cacheKey, buf.Bytes(), cache.UserProfileCacheTTL).Err(); err != nil {
		cache.LogCacheError(a.logger, "set_user_profile", err)
		return nil // Non-critical, continue without cache
	}
	return nil
}

// getStudentEnrollmentFactsFromCache retrieves student enrollment facts from Redis cache
// PERF: Uses CacheableStudentFacts struct with jsoniter decoder for consistent fast deserialization
func (a *authService) getStudentEnrollmentFactsFromCache(ctx context.Context, studentID string) (*entity.StudentEnrollmentFacts, error) {
	cacheKey := fmt.Sprintf(cache.StudentEnrollmentFactsCacheKey, studentID)
	cached, err := a.redisClient.Get(ctx, cacheKey).Result()
	if err == redis.Nil {
		return nil, nil // Cache miss, not an error
	}
	if err != nil {
		cache.LogCacheError(a.logger, "get_student_facts", err)
		return nil, nil // Graceful fallback to DB on Redis error
	}

	// PERF: Use CacheableStudentFacts struct for fast deserialization (jsoniter optimized)
	var cachedData cache.CacheableStudentFacts
	decoder := serialization.JSON.NewDecoder(bytes.NewReader([]byte(cached)))
	if err := decoder.Decode(&cachedData); err != nil {
		cache.LogCacheError(a.logger, "decode_student_facts", err)
		return nil, nil // Graceful fallback to DB on unmarshal error
	}
	
	// PERF: Convert to entity.StudentEnrollmentFacts without intermediate allocations
	facts := &entity.StudentEnrollmentFacts{
		HasEnglishCertificate: cachedData.HasEnglishCertificate,
		AcademicYear:          cachedData.AcademicYear,
		StudentType:           cachedData.StudentType,
		MaxCredits:            cachedData.MaxCredits,
	}
	return facts, nil
}

// setStudentEnrollmentFactsCache stores student enrollment facts in Redis cache
// PERF: Uses CacheableStudentFacts struct with jsoniter for consistent fast serialization
func (a *authService) setStudentEnrollmentFactsCache(ctx context.Context, studentID string, facts *entity.StudentEnrollmentFacts) error {
	cacheKey := fmt.Sprintf(cache.StudentEnrollmentFactsCacheKey, studentID)
	
	// PERF: Fixed-size struct instead of map for faster JSON marshalling
	cacheData := &cache.CacheableStudentFacts{
		StudentID:                 studentID,
		HasEnglishCertificate:     facts.HasEnglishCertificate,
		AcademicYear:              facts.AcademicYear,
		StudentType:               facts.StudentType,
		MaxCredits:                facts.MaxCredits,
	}
	
	// PERF: Get buffer from pool to reduce allocation pressure
	buf := cache.AcquireBuffer()
	defer cache.ReleaseBuffer(buf)
	
	// PERF: jsoniter Marshal with buffer (2-3x faster than encoding/json)
	encoder := serialization.JSON.NewEncoder(buf)
	if err := encoder.Encode(cacheData); err != nil {
		cache.LogCacheError(a.logger, "encode_student_facts", err)
		return nil // Non-critical, continue without cache
	}
	
	if err := a.redisClient.Set(ctx, cacheKey, buf.Bytes(), cache.StudentEnrollmentFactsTTL).Err(); err != nil {
		cache.LogCacheError(a.logger, "set_student_facts", err)
		return nil // Non-critical, continue without cache
	}
	return nil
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

	// Try to get user profile from cache first (optimization for hot endpoint)
	user, err := a.getUserProfileFromCache(ctx, claims.UserID)
	if err == nil && user != nil {
		// Cache hit - return immediately without DB query
		return &httpDto.MeRes{
			UserID:      int64(user.UserID),
			UserAccount: user.UserAccount,
			Username:    user.UserName,
			UserEmail:   user.UserEmail,
			UserPhone:   user.UserPhone,
			StudentID: user.StudentID,
		}, nil
	}

	// Cache miss or error - fetch from database
	user, err = a.authRepo.GetUserById(ctx, claims.UserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewNotFoundError("user")
		}
		return nil, response.NewInternalServerError(fmt.Errorf("get user by id: %w", err))
	}

	if user == nil {
		return nil, response.NewNotFoundError("user")
	}

	userCopy := user
	a.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
		return a.setUserProfileCache(ctxAsync, userCopy)
	})

	return &httpDto.MeRes{
		UserID:      int64(user.UserID),
		UserAccount: user.UserAccount,
		Username:    user.UserName,
		UserEmail:   user.UserEmail,
		UserPhone:   user.UserPhone,
		StudentID: user.StudentID,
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
		StudentID:   "",
	}, nil
}

// Login implements AuthService.
func (a *authService) Login(ctx context.Context, login *httpDto.UserLoginReq) (*httpDto.UserLoginRes, error) {
	// 1. Tìm user bằng email (Cache-Aside)
	userFound, err := a.getUserLoginInfoFromCache(ctx, login.Email)
	if err != nil || userFound == nil {
		// Cache miss or error - fetch from database
		userFound, err = a.authRepo.GetUserByEmail(ctx, login.Email)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, response.NewNotFoundError("user not found")
			}
			return nil, response.NewInternalServerError(fmt.Errorf("failed to get user: %w", err))
		}
		if userFound == nil {
			return nil, response.NewNotFoundError("user not found")
		}

		// Async cache update
		userFoundCopy := userFound
		a.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
			return a.setUserLoginInfoCache(ctxAsync, userFoundCopy)
		})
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

	// 4. PERF: Use struct instead of map[string]interface{} for JSON marshalling
	// This eliminates runtime type checks and improves CPU cache locality
	sessionData := &cache.UserSessionData{
		SessionToken: subToken,
		UserID:       userFound.UserID,
		UserAccount:  userFound.UserAccount,
		UserName:     userFound.UserName,
		UserEmail:    userFound.UserEmail,
		UserPhone:    userFound.UserPhone,
		StudentID:    userFound.StudentID,
		Status:       "active",
		CreatedAt:    time.Now().Unix(),
	}
	
	// PERF: Use buffer pool to reduce allocations
	buf := cache.AcquireBuffer()
	defer cache.ReleaseBuffer(buf)
	
	// PERF: jsoniter marshalling is 2-3x faster than encoding/json
	encoder := serialization.JSON.NewEncoder(buf)
	if err := encoder.Encode(sessionData); err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("json marshal: %w", err))
	}
	userDataJSON := buf.Bytes()

	// 5. Thực thi Lua script (EVALSHA after first run)
	_, err = loginSessionScript.Run(ctx, a.redisClient, []string{sessionKey}, ttlSeconds, subToken, userDataJSON).Result()
	if err != nil {
		a.logger.Warn("redis session script failed", zap.Error(err))
		return nil, response.NewInternalServerError(fmt.Errorf("redis script: %w", err))
	}

	// 7. Tạo token JWT
	token, err := a.tokenManager.CreateToken(subToken, userFound.UserName, userFound.UserID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("token creation: %w", err))
	}

	// 8. PERF: Asynchronously cache user profile (warm up cache with bounded concurrency)
	// Capture in closure to ensure async op sees stable data (by-value capture)
	userFoundCopy := userFound
	a.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
		return a.setUserProfileCache(ctxAsync, userFoundCopy)
	})

	// 9. Trả response
	return &httpDto.UserLoginRes{
		UserID:      userFound.UserID,
		UserAccount: userFound.UserAccount,
		Username:    userFound.UserName,
		UserEmail:   userFound.UserEmail,
		UserPhone:   userFound.UserPhone,
		StudentID:   userFound.StudentID,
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
	// Try to get user profile from cache first
	user, err := a.getUserProfileFromCache(ctx, userID)
	if err == nil && user != nil {
		// Cache hit - return immediately without DB query
		return &httpDto.GetUserByIdRes{
			UserID:      user.UserID,
			UserAccount: user.UserAccount,
			Username:    user.UserName,
			UserEmail:   user.UserEmail,
			UserPhone:   user.UserPhone,
			StudentID:   user.StudentID,
		}, nil
	}

	// Cache miss or error - fetch from database
	user, err = a.authRepo.GetUserById(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewNotFoundError("user")
		}
		return nil, response.NewInternalServerError(fmt.Errorf("get user by id: %w", err))
	}

	if user == nil {
		return nil, response.NewNotFoundError("user")
	}

	// PERF: Asynchronously cache the profile using bounded semaphore
	// Capture in closure to ensure async op sees stable data (by-value capture)
	userCopy := user
	a.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
		return a.setUserProfileCache(ctxAsync, userCopy)
	})

	return &httpDto.GetUserByIdRes{
		UserID:      user.UserID,
		UserAccount: user.UserAccount,
		Username:    user.UserName,
		UserEmail:   user.UserEmail,
		UserPhone:   user.UserPhone,
		StudentID:   user.StudentID,
	}, nil
}

func (a *authService) GetStudentEnrollmentFacts(ctx context.Context, studentID string) (*entity.StudentEnrollmentFacts, error) {
	// Try to get student enrollment facts from cache first (high cache hit rate expected)
	facts, err := a.getStudentEnrollmentFactsFromCache(ctx, studentID)
	if err == nil && facts != nil {
		// Cache hit - return immediately without DB query
		return facts, nil
	}

	// Cache miss or error - fetch from database
	facts, err = a.authRepo.GetStudentEnrollmentFacts(ctx, studentID)
	if err != nil {
		return nil, err
	}

	// PERF: Asynchronously cache the facts using bounded semaphore
	// Capture in closure to ensure async op sees stable data (by-value capture)
	factsCopy := facts
	a.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
		return a.setStudentEnrollmentFactsCache(ctxAsync, studentID, factsCopy)
	})

	return facts, nil
}

func NewAuthService(
	authRepo authRepo.AuthRepository,
	config setting.Config,
	tokenManager *auth.TokenManager,
	logger *zap.Logger,
	redisClient *redis.Client,
) AuthService {
	// PERF: Initialize semaphore with capacity to limit concurrent cache operations
	const MaxConcurrentCacheOps = 100
	
	return &authService{
		authRepo:     authRepo,
		config:       config,
		tokenManager: tokenManager,
		logger:       logger,
		redisClient:  redisClient,
		cacheExecutor: cache.NewAsyncExecutor(MaxConcurrentCacheOps, 50*time.Millisecond, logger),
	}
}
