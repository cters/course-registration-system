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
		StudentID:         account.StudentID.String,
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
	query := `SELECT * FROM mv_user_rule_facts m WHERE m.student_id = $1`
	
	row := ar.ReadDB.QueryRowContext(ctx, query, studentID)
	
	var f entity.StudentEnrollmentFacts
	var deptId sql.NullInt32
	var deptCode sql.NullString
	var deptName sql.NullString
	var stdType sql.NullString
	var acaStatus sql.NullString
	var acaYear sql.NullInt32
	var stdAcaLvl sql.NullString
	var engCert sql.NullBool
	var itCert sql.NullBool
	var gpa sql.NullFloat64
	var credit sql.NullInt32
	var maxCredit sql.NullInt32
	var prog sql.NullString
	var warn sql.NullInt32
	var prio sql.NullInt32
	var mil sql.NullBool
	var phy sql.NullBool
	var isFor sql.NullBool
	
	err := row.Scan(
		&f.UserID,
		&f.StudentID,
		&f.UserAccount,
		&f.UserEmail,
		&f.UserStatus,
		&isFor,
		&deptId,
		&deptCode,
		&deptName,
		&stdType,
		&acaStatus,
		&acaYear,
		&stdAcaLvl,
		&engCert,
		&itCert,
		&gpa,
		&credit,
		&maxCredit,
		&prog,
		&warn,
		&prio,
		&mil,
		&phy,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("student not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get student enrollment facts: %w", err)
	}
	
	f.UserIsForeign = isFor.Bool
	f.DepartmentID = deptId.Int32
	f.DepartmentCode = deptCode.String
	f.DepartmentName = deptName.String
	f.StudentType = stdType.String
	f.AcademicStatus = acaStatus.String
	f.AcademicYear = acaYear.Int32
	f.StudentAcademicLevel = stdAcaLvl.String
	f.HasEnglishCertificate = engCert.Bool
	f.HasItCertificate = itCert.Bool
	f.StudentGPA = gpa.Float64
	f.StudentCredit = credit.Int32
	f.MaxCredits = maxCredit.Int32
	f.StudentProgram = prog.String
	f.WarningCount = warn.Int32
	f.PriorityGroup = prio.Int32
	f.HasMilitaryEducation = mil.Bool
	f.HasPhysicalEducation = phy.Bool
	
	return &f, nil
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

func (ar *authRepository) GetAllStudentEnrollmentFacts(ctx context.Context) ([]*entity.StudentEnrollmentFacts, error) {
query := `
SELECT 
m.student_id,
m.has_english_certificate,
m.academic_year,
m.student_type,
m.student_max_credits
FROM mv_user_rule_facts m
WHERE m.student_id IS NOT NULL 
`

rows, err := ar.ReadDB.QueryContext(ctx, query)
if err != nil {
return nil, fmt.Errorf("failed to query all student facts: %w", err)
}
defer rows.Close()

var result []*entity.StudentEnrollmentFacts
for rows.Next() {
var studentID string
var hasEnglishCertificate bool
var enrollmentYear int32
var studentType string
var maxCredits int32

if err := rows.Scan(&studentID, &hasEnglishCertificate, &enrollmentYear, &studentType, &maxCredits); err != nil {
return nil, fmt.Errorf("failed to scan row: %w", err)
}

result = append(result, &entity.StudentEnrollmentFacts{
StudentID:             studentID,
HasEnglishCertificate: hasEnglishCertificate,
AcademicYear:          enrollmentYear,
StudentType:           studentType,
MaxCredits:            maxCredits,
})
}

if err := rows.Err(); err != nil {
return nil, err
}

return result, nil
}
