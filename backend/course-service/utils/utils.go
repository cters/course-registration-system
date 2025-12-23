package utils

import (
	"database/sql"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

func GenerateTokenUUID(userId int) string {
	newUUID := uuid.New()

	// convert to string, remove "-"
	uuidString := strings.ReplaceAll((newUUID).String(), "", "")
	return strconv.Itoa(userId) + "token" + uuidString
}

// Legacy functions: Convert sql.Null to pointers (nullable output)
func NullInt64ToPtr(n sql.NullInt64) *int64 {
    if n.Valid {
        return &n.Int64
    }
    return nil
}

func NullInt32ToPtr(n sql.NullInt32) *int32 {
    if n.Valid {
        return &n.Int32
    }
    return nil
}

func NullStringToPtr(n sql.NullString) *string {
    if n.Valid {
        return &n.String
    }
    return nil
}

func NullTimeToPtr(n sql.NullTime) *time.Time {
    if n.Valid {
        return &n.Time
    }
    return nil
}

func ToNullInt64(v *int64) sql.NullInt64 {
    if v != nil {
        return sql.NullInt64{Int64: *v, Valid: true}
    }
    return sql.NullInt64{Valid: false}
}

func ToNullInt32(v *int32) sql.NullInt32 {
    if v != nil {
        return sql.NullInt32{Int32: *v, Valid: true}
    }
    return sql.NullInt32{Valid: false}
}

func ToNullString(v *string) sql.NullString {
    if v != nil {
        return sql.NullString{String: *v, Valid: true}
    }
    return sql.NullString{Valid: false}
}

func FromNullString(n sql.NullString) *string {
    if n.Valid {
        return &n.String
    }
    return nil
}

func FromNullInt32(n sql.NullInt32) *int32 {
    if n.Valid {
        return &n.Int32
    }
    return nil
}

// NullStringWithDefault converts sql.NullString to string with fallback default
func NullStringWithDefault(n sql.NullString, defaultValue string) string {
	if n.Valid {
		return n.String
	}
	return defaultValue
}

// NullInt32WithDefault converts sql.NullInt32 to int32 with fallback default
func NullInt32WithDefault(n sql.NullInt32, defaultValue int32) int32 {
	if n.Valid {
		return n.Int32
	}
	return defaultValue
}

// NullInt64WithDefault converts sql.NullInt64 to int64 with fallback default
func NullInt64WithDefault(n sql.NullInt64, defaultValue int64) int64 {
	if n.Valid {
		return n.Int64
	}
	return defaultValue
}

// NullTimeWithDefault converts sql.NullTime to time.Time with fallback default
func NullTimeWithDefault(n sql.NullTime, defaultValue time.Time) time.Time {
	if n.Valid {
		return n.Time
	}
	return defaultValue
}

func NullableString(s string) *string {
    if s == ""{
        return nil
    }
    return &s
}

// DerefString dereferences a pointer to string, returns default value if nil
func DerefString(ptr *string, defaultVal string) string {
	if ptr != nil {
		return *ptr
	}
	return defaultVal
}

// DerefInt32 dereferences a pointer to int32, returns default value if nil
func DerefInt32(ptr *int32, defaultVal int32) int32 {
	if ptr != nil {
		return *ptr
	}
	return defaultVal
}