package integration

import (
	"encoding/json"

	pkgresp "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg/response"
)

// standardResponse mirrors runtime StatusResponse used by handler wrappers
type standardResponse struct {
	Success bool              `json:"success"`
	Data    json.RawMessage   `json:"data"`
	Error   *pkgresp.APIError `json:"error"`
}
