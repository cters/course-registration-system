package utils

import (
	"strconv"
	"strings"

	"github.com/google/uuid"
)

func GenerateTokenUUID(userId int) string {
	newUUID := uuid.New()

	// convert to string, remove "-"
	uuidString := strings.ReplaceAll((newUUID).String(), "", "")
	return strconv.Itoa(userId) + "token" + uuidString
}

func ConvertStringToFloat(numberStr string) (float64, error) {
	number, err := strconv.ParseFloat(numberStr, 64)
	if err != nil {
		return 0, err
	}
	return number, nil
}