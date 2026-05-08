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
	"golang.org/x/sync/singleflight"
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

-- Kiểm tra và xóa session cũ nếu cần (chỉ cần ghi đè)
redis.call('SET', sessionKey, newToken, 'EX', ttl)

return 1
`)

var (
	profileGroup      singleflight.Group
	studentFactsGroup singleflight.Group
)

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
		UserID:                  cachedData.UserID,
		StudentID:               cachedData.StudentID,
		UserAccount:             cachedData.UserAccount,
		UserEmail:               cachedData.UserEmail,
		UserStatus:              cachedData.UserStatus,
		UserIsForeign:           cachedData.UserIsForeign,
		DepartmentID:            cachedData.DepartmentID,
		DepartmentCode:          cachedData.DepartmentCode,
		DepartmentName:          cachedData.DepartmentName,
		StudentType:             cachedData.StudentType,
		AcademicStatus:          cachedData.AcademicStatus,
		AcademicYear:            cachedData.AcademicYear,
		StudentAcademicLevel:    cachedData.StudentAcademicLevel,
		HasEnglishCertificate:   cachedData.HasEnglishCertificate,
		HasItCertificate:        cachedData.HasItCertificate,
		StudentGPA:              cachedData.StudentGPA,
		StudentCredit:           cachedData.StudentCredit,
		MaxCredits:              cachedData.MaxCredits,
		StudentProgram:          cachedData.StudentProgram,
		WarningCount:            cachedData.WarningCount,
		PriorityGroup:           cachedData.PriorityGroup,
		HasMilitaryEducation:    cachedData.HasMilitaryEducation,
		HasPhysicalEducation:    cachedData.HasPhysicalEducation,
	}
	return facts, nil
}

// setStudentEnrollmentFactsCache stores student enrollment facts in Redis cache
// PERF: Uses CacheableStudentFacts struct with jsoniter for consistent fast serialization
func (a *authService) setStudentEnrollmentFactsCache(ctx context.Context, studentID string, facts *entity.StudentEnrollmentFacts) error {
	cacheKey := fmt.Sprintf(cache.StudentEnrollmentFactsCacheKey, studentID)
	
	// PERF: Fixed-size struct instead of map for faster JSON marshalling
	cacheData := &cache.CacheableStudentFacts{
		UserID:                  facts.UserID,
		StudentID:               facts.StudentID,
		UserAccount:             facts.UserAccount,
		UserEmail:               facts.UserEmail,
		UserStatus:              facts.UserStatus,
		UserIsForeign:           facts.UserIsForeign,
		DepartmentID:            facts.DepartmentID,
		DepartmentCode:          facts.DepartmentCode,
		DepartmentName:          facts.DepartmentName,
		StudentType:             facts.StudentType,
		AcademicStatus:          facts.AcademicStatus,
		AcademicYear:            facts.AcademicYear,
		StudentAcademicLevel:    facts.StudentAcademicLevel,
		HasEnglishCertificate:   facts.HasEnglishCertificate,
		HasItCertificate:        facts.HasItCertificate,
		StudentGPA:              facts.StudentGPA,
		StudentCredit:           facts.StudentCredit,
		MaxCredits:              facts.MaxCredits,
		StudentProgram:          facts.StudentProgram,
		WarningCount:            facts.WarningCount,
		PriorityGroup:           facts.PriorityGroup,
		HasMilitaryEducation:    facts.HasMilitaryEducation,
		HasPhysicalEducation:    facts.HasPhysicalEducation,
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
	
	now := time.Now()
	nextMidnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	ttl := time.Until(nextMidnight)

	if err := a.redisClient.Set(ctx, cacheKey, buf.Bytes(), ttl).Err(); err != nil {
		cache.LogCacheError(a.logger, "set_student_facts", err)
		return nil // Non-critical, continue without cache
	}
	return nil
}

func (a *authService) getUserProfileWithSingleflight(ctx context.Context, userID int32) (*entity.Account, error) {
	// Try to get user profile from cache first
	user, err := a.getUserProfileFromCache(ctx, userID)
	if err == nil && user != nil {
		return user, nil
	}

	// Cache miss -> Singleflight
	sfKey := fmt.Sprintf("db_profile_%d", userID)
	v, err, _ := profileGroup.Do(sfKey, func() (interface{}, error) {
		dbUser, dbErr := a.authRepo.GetUserById(context.WithoutCancel(ctx), userID)
		if dbErr != nil {
			return nil, dbErr
		}
		if dbUser == nil {
			return nil, nil
		}

		userCopy := dbUser
		a.cacheExecutor.Do(context.Background(), func(ctxAsync context.Context) error {
			return a.setUserProfileCache(ctxAsync, userCopy)
		})

		return dbUser, nil
	})

	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, nil // Not found
	}
	return v.(*entity.Account), nil
}

func (a *authService) Me(ctx context.Context, token string) (*httpDto.MeRes, error) {
	claims, err := a.tokenManager.ParseJwtTokenSubject(token)
	if err != nil {
		return nil, response.NewUnauthorizedError("invalid or expired token")
	}

	sessionKey := fmt.Sprintf(cache.UserSessionCacheKeyPattern, claims.UserID)
	sub, err := a.redisClient.Get(ctx, sessionKey).Result()
	if err != nil || sub != claims.Subject {
		return nil, response.NewUnauthorizedError("session revoked or rotated")
	}

	user, err := a.getUserProfileWithSingleflight(ctx, claims.UserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewNotFoundError("user")
		}
		return nil, response.NewInternalServerError(fmt.Errorf("get user profile: %w", err))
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
	emailHash := crypto.GetHash(login.Email)
	negKey := fmt.Sprintf(cache.NegativeLoginCacheKeyPattern, emailHash)

	// 1. Check Negative Cache
	if a.redisClient.Exists(ctx, negKey).Val() > 0 {
		return nil, response.NewAPIError(
			http.StatusUnauthorized,
			response.ErrUnauthorized,
			"Incorrect email or password",
			nil,
		)
	}

	// 2. Fetch direct from DB (NO CACHED PASSWORDS)
	userFound, err := a.authRepo.GetUserByEmail(ctx, login.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || userFound == nil {
			a.redisClient.Set(ctx, negKey, "1", cache.NegativeLoginCacheTTL)
			return nil, response.NewAPIError(
				http.StatusUnauthorized,
				response.ErrUnauthorized,
				"Incorrect email or password",
				nil,
			)
		}
		return nil, response.NewInternalServerError(fmt.Errorf("failed to get user: %w", err))
	}
	if userFound == nil {
		a.redisClient.Set(ctx, negKey, "1", cache.NegativeLoginCacheTTL)
		return nil, response.NewAPIError(
			http.StatusUnauthorized,
			response.ErrUnauthorized,
			"Incorrect email or password",
			nil,
		)
	}

	// 3. Confirm password
	if !crypto.MatchingPassword(userFound.UserPassword, login.Password, userFound.UserSalt) {
		return nil, response.NewAPIError(
			http.StatusUnauthorized,
			response.ErrUnauthorized,
			"Incorrect email or password",
			nil,
		)
	}

	// 4. Chuẩn bị dữ liệu cho session
	userID := userFound.UserID
	sessionKey := fmt.Sprintf(cache.UserSessionCacheKeyPattern, userID)
	ttl := time.Duration(a.config.RedisExpire) * time.Minute
	subToken := utils.GenerateTokenUUID(int(userID))
	ttlSeconds := int(ttl.Seconds())

	// 5. Thực thi Lua script (EVALSHA after first run)
	_, err = loginSessionScript.Run(ctx, a.redisClient, []string{sessionKey}, ttlSeconds, subToken).Result()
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

	sessionKey := fmt.Sprintf(cache.UserSessionCacheKeyPattern, claims.UserID)
	subToken := claims.Subject

	const script = `
		local sessionKey = KEYS[1]
		local expectTok  = ARGV[1]

		local current = redis.call('GET', sessionKey)
		if type(current) == 'string' and current == expectTok then
		redis.call('DEL', sessionKey)
		end
		return 1
	`

	if _, err := a.redisClient.Eval(ctx, script, []string{sessionKey}, subToken).Result(); err != nil {
		return response.NewInternalServerError(fmt.Errorf("redis script: %w", err))
	}
	return nil
}

// GetUserById implements AuthService.
func (a *authService) GetUserById(ctx context.Context, userID int32) (*httpDto.GetUserByIdRes, error) {
	user, err := a.getUserProfileWithSingleflight(ctx, userID)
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
		StudentID:   user.StudentID,
	}, nil
}

func (a *authService) GetStudentEnrollmentFacts(ctx context.Context, studentID string) (*entity.StudentEnrollmentFacts, error) {
	facts, err := a.getStudentEnrollmentFactsFromCache(ctx, studentID)
	if err == nil && facts != nil {
		return facts, nil
	}

	sfKey := "db_facts_" + studentID
	v, err, _ := studentFactsGroup.Do(sfKey, func() (interface{}, error) {
		dbFacts, dbErr := a.authRepo.GetStudentEnrollmentFacts(context.WithoutCancel(ctx), studentID)
		if dbErr != nil {
			return nil, dbErr
		}
		if dbFacts == nil {
			return nil, nil
		}

		factsCopy := dbFacts
		a.cacheExecutor.Do(context.Background(), func(ctxAsync context.Context) error {
			return a.setStudentEnrollmentFactsCache(ctxAsync, studentID, factsCopy)
		})

		return dbFacts, nil
	})

	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, nil // Not found
	}
	return v.(*entity.StudentEnrollmentFacts), nil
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

// WarmUpStudentEnrollmentFacts reads all facts from MV and sets them in Redis cache via Pipeline
func (a *authService) WarmUpStudentEnrollmentFacts(ctx context.Context) error {
	a.logger.Info("Starting cache warm-up for student enrollment facts...")

	// 1. Fetch all facts from DB
	facts, err := a.authRepo.GetAllStudentEnrollmentFacts(ctx)
	if err != nil {
		a.logger.Error("Failed to fetch all student enrollment facts from DB", zap.Error(err))
		return err
	}

	if len(facts) == 0 {
		a.logger.Info("No student enrollment facts found to warm up.")
		return nil
	}

	// 2. Calculate TTL up to next midnight
	now := time.Now()
	nextMidnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	ttl := time.Until(nextMidnight)

	// 3. Set them to cache using pipeline
	pipe := a.redisClient.Pipeline()
	successCount := 0

	for i, fact := range facts {
		if fact == nil || fact.StudentID == "" {
			continue
		}

		cacheKey := fmt.Sprintf(cache.StudentEnrollmentFactsCacheKey, fact.StudentID)
		cacheData := &cache.CacheableStudentFacts{
			UserID:                  fact.UserID,
			StudentID:               fact.StudentID,
			UserAccount:             fact.UserAccount,
			UserEmail:               fact.UserEmail,
			UserStatus:              fact.UserStatus,
			UserIsForeign:           fact.UserIsForeign,
			DepartmentID:            fact.DepartmentID,
			DepartmentCode:          fact.DepartmentCode,
			DepartmentName:          fact.DepartmentName,
			StudentType:             fact.StudentType,
			AcademicStatus:          fact.AcademicStatus,
			AcademicYear:            fact.AcademicYear,
			StudentAcademicLevel:    fact.StudentAcademicLevel,
			HasEnglishCertificate:   fact.HasEnglishCertificate,
			HasItCertificate:        fact.HasItCertificate,
			StudentGPA:              fact.StudentGPA,
			StudentCredit:           fact.StudentCredit,
			MaxCredits:              fact.MaxCredits,
			StudentProgram:          fact.StudentProgram,
			WarningCount:            fact.WarningCount,
			PriorityGroup:           fact.PriorityGroup,
			HasMilitaryEducation:    fact.HasMilitaryEducation,
			HasPhysicalEducation:    fact.HasPhysicalEducation,
		}

		buf := cache.AcquireBuffer()
		encoder := serialization.JSON.NewEncoder(buf)
		if err := encoder.Encode(cacheData); err == nil {
			pipe.Set(ctx, cacheKey, buf.Bytes(), ttl)
			successCount++
		}
		cache.ReleaseBuffer(buf)
		
		// Flush pipeline every 500 items to avoid OOM and Redis single-threaded blocking
		if (i+1)%500 == 0 {
			if _, err := pipe.Exec(ctx); err != nil {
				a.logger.Error("Pipeline execution failed during warm-up batch", zap.Error(err))
				return err
			}
			// Recreate the pipeline to clear the buffer
			pipe = a.redisClient.Pipeline()
		}
	}

	// Flush any remaining items in the pipeline buffer
	if pipe.Len() > 0 {
		if _, err := pipe.Exec(ctx); err != nil {
			a.logger.Error("Pipeline execution failed during warm-up final batch", zap.Error(err))
			return err
		}
	}

	a.logger.Info("Successfully warmed up cache for student enrollment facts", 
		zap.Int("total_facts", len(facts)),
		zap.Int("success_count", successCount),
	)

	return nil
}
