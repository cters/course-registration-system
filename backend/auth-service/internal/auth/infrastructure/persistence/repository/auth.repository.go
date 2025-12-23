package repository

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/infrastructure/persistence/sqlc"
)

type authRepository struct {
	WriteDB *sql.DB
	ReadDB  *sql.DB
	writeQueries *sqlc.Queries
	readQueries  *sqlc.Queries
}

// CreateAccountWithTx implements repository.AuthRepository.
func (ar *authRepository) CreateAccountWithTx(ctx context.Context, account *entity.Account) (int32, error) {
	tx, err := ar.WriteDB.BeginTx(ctx, nil)
	if err != nil {
		return http.StatusInternalServerError, err
	}

	qtx := ar.writeQueries.WithTx(tx)
	var UserID int32
	defer func() {
		if p := recover(); p != nil {
			// Xử lý panic: rollback và re-panic
			_ = tx.Rollback()
			panic(p)
		} else if err != nil {
			// Xử lý lỗi: rollback
			_ = tx.Rollback()
		} else {
			// Không có lỗi: commit
			err = tx.Commit()
			if err != nil {
				// Xử lý lỗi khi commit
				err = fmt.Errorf("failed to commit transaction: %w", err)
			}
		}
	}()

	params := sqlc.AddUserParams{
		UserEmail:        account.UserEmail,
		UserAccount:      account.UserAccount,
		UserPassword:     account.UserPassword,
		UserSalt:         account.UserSalt,
		UserName:         account.UserName,
		UserPhone:        account.UserPhone,
		UserGender:       account.UserGender,
		UserAddress:      account.UserAddress,
		UserStatus:       account.UserStatus,
		UserIdentityCard: account.UserIdentityCard,
		UserNationality:  account.UserNationality,
		UserEthnicity:    account.UserEthnicity,
		UserReligion:     account.UserReligion,
		UserIsForeign:    account.UserIsForeign,
	}

	UserID, err = qtx.AddUser(ctx, params)
	if err != nil {
		return http.StatusInternalServerError, fmt.Errorf("failed to create user: %w", err)
	}

	return UserID, nil
}

func (ar *authRepository) CheckUserExist(ctx context.Context, email string) (bool, error) {
	result, err := ar.readQueries.CheckUserExist(ctx, email)
	if err != nil {
		return false, fmt.Errorf("failed to check user existence: %w", err)
	}
	return result, nil
}

func (ar *authRepository) GetUserByEmail(ctx context.Context, email string) (*entity.Account, error) {
	account, err := ar.readQueries.GetUserByEmail(ctx, email)
	fmt.Println("StudentID from DB:", account.StudentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	if account.UserID == 0 {
		return nil, nil // User not found
	}

	return &entity.Account{
		UserID:           account.UserID,
		UserEmail:        account.UserEmail,
		UserAccount:      account.UserAccount,
		UserPassword:     account.UserPassword,
		UserSalt:         account.UserSalt,
		UserName:         account.UserName,
		UserPhone:        account.UserPhone,
		UserGender:       account.UserGender,
		UserAddress:      account.UserAddress,
		UserStatus:       account.UserStatus,
		UserIdentityCard: account.UserIdentityCard,
		UserNationality:  account.UserNationality,
		UserEthnicity:    account.UserEthnicity,
		UserReligion:     account.UserReligion,
		UserIsForeign:    account.UserIsForeign,
		StudentID: account.StudentID.String,
	}, nil
}

func (ar *authRepository) GetUserById(ctx context.Context, userID int32) (*entity.Account, error) {
	account, err := ar.readQueries.GetUserById(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	if account.UserID == 0 {
		return nil, nil // User not found
	}

	return &entity.Account{
		UserID:           account.UserID,
		UserEmail:        account.UserEmail,
		UserAccount:      account.UserAccount,
		UserName:         account.UserName,
		UserPhone:        account.UserPhone,
		UserGender:       account.UserGender,
		UserAddress:      account.UserAddress,
		UserStatus:       account.UserStatus,
		UserIdentityCard: account.UserIdentityCard,
		UserNationality:  account.UserNationality,
		UserEthnicity:    account.UserEthnicity,
		UserReligion:     account.UserReligion,
		UserIsForeign:    account.UserIsForeign,
		StudentID: account.StudentID.String,
	}, nil
}

func (ar *authRepository) GetStudentEnrollmentFacts(ctx context.Context, studentID string) (*entity.StudentEnrollmentFacts, error) {
	query := `
		SELECT 
			gs.student_english_certificate,
			gs.student_enrollment_year,
			gs.student_type,
			gs.student_max_credits
		FROM go_student gs
		WHERE gs.student_id = $1
	`
	
	row := ar.ReadDB.QueryRowContext(ctx, query, studentID)
	
	var hasEnglishCertificate bool
	var enrollmentYear int32
	var studentType string
	var maxCredits int32
	
	err := row.Scan(&hasEnglishCertificate, &enrollmentYear, &studentType, &maxCredits)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("student not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get student enrollment facts: %w", err)
	}
	
	return &entity.StudentEnrollmentFacts{
		HasEnglishCertificate: hasEnglishCertificate,
		AcademicYear:          enrollmentYear,
		StudentType:           studentType,
		MaxCredits:            maxCredits,
	}, nil
}

func NewAuthRepository(
	writeDB *sql.DB,
	readDB *sql.DB,
	writeQueries *sqlc.Queries, 
	readQueries *sqlc.Queries,
) repository.AuthRepository {
	return &authRepository{
		WriteDB:      writeDB,
		ReadDB:       readDB,
		writeQueries: writeQueries,
		readQueries:  readQueries,
	}
}
